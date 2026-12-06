package main

import (
	"path/filepath"
	"testing"

	"github.com/alexfalkowski/infraops/v2/internal/test"
	"github.com/stretchr/testify/require"
)

func TestCreate(t *testing.T) {
	for _, fixture := range fixtures() {
		t.Run(fixture.name, func(t *testing.T) {
			stub := &test.ResourceStub{}
			stub.FailAllResources()

			require.NoError(t, test.RunWithMocks(run(fixture.path), &test.Stub{}))
			require.Error(t, test.RunWithMocks(run(fixture.path), stub))
		})
	}
}

func TestConfiguredStartupProbe(t *testing.T) {
	stub := &test.ResourceStub{}
	require.NoError(t, test.RunWithMocks(run(filepath.Join("..", "..", "internal", "test", "apps.hjson")), stub))

	for _, deployment := range stub.Resources("kubernetes:apps/v1:Deployment") {
		metadata := test.Property(t, deployment, "metadata").ObjectValue()
		if test.Property(t, metadata, "name").StringValue() != "atlas" {
			continue
		}

		spec := test.Property(t, deployment, "spec").ObjectValue()
		template := test.Property(t, spec, "template").ObjectValue()
		pod := test.Property(t, template, "spec").ObjectValue()
		containers := test.Property(t, pod, "containers").ArrayValue()
		require.NotEmpty(t, containers)
		probe := test.Property(t, containers[0].ObjectValue(), "startupProbe").ObjectValue()
		require.Equal(t, 10, int(test.Property(t, probe, "periodSeconds").NumberValue()))
		require.Equal(t, 9, int(test.Property(t, probe, "failureThreshold").NumberValue()))
		return
	}

	require.FailNow(t, "atlas deployment was not registered")
}

type fixture struct {
	name string
	path string
}

func fixtures() []fixture {
	return []fixture{
		{name: "area", path: "apps.hjson"},
		{name: "shared", path: filepath.Join("..", "..", "internal", "test", "apps.hjson")},
	}
}
