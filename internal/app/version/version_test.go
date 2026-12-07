package version_test

import (
	"os"
	"path/filepath"
	"testing"

	v2 "github.com/alexfalkowski/infraops/v2/api/infraops/v2"
	"github.com/alexfalkowski/infraops/v2/internal/app/version"
	"github.com/alexfalkowski/infraops/v2/internal/config"
	"github.com/stretchr/testify/require"
)

func TestValidUpdate(t *testing.T) {
	path := copyFixture(t)

	require.NoError(t, version.Update("app1", "2.0.0", path))

	var configuration v2.Kubernetes
	require.NoError(t, config.Read(path, &configuration))

	applications := configuration.GetApplications()
	require.Len(t, applications, 2)
	require.Equal(t, "app1", applications[0].GetName())
	require.Equal(t, "2.0.0", applications[0].GetVersion())
	require.EqualValues(t, 3, applications[0].GetReplicas())
	require.Equal(t, "recreate", applications[0].GetStrategy())
	require.Equal(t, "app2", applications[1].GetName())
	require.Equal(t, "1.0.0", applications[1].GetVersion())
	require.EqualValues(t, 3, applications[1].GetReplicas())
	require.Equal(t, "rolling", applications[1].GetStrategy())
	storage := applications[1].GetStorage()
	require.Len(t, storage, 2)
	require.Equal(t, "1Gi", storage["data"].GetCapacity())
	require.Equal(t, "/data", storage["data"].GetPath())
	require.Equal(t, "2Gi", storage["archive"].GetCapacity())
	require.Equal(t, "/staging", storage["archive"].GetPath())
}

func TestInvalidUpdate(t *testing.T) {
	err := version.Update("app1", "1.1.0", "../test/none.hjson")
	require.Error(t, err)
}

func TestMissingUpdate(t *testing.T) {
	err := version.Update("none", "1.1.0", "../test/apps.hjson")
	require.ErrorIs(t, err, version.ErrNotFound)
}

func copyFixture(t *testing.T) string {
	t.Helper()

	data, err := os.ReadFile("../test/apps.hjson")
	require.NoError(t, err)

	file, err := os.CreateTemp(t.TempDir(), "apps-*.hjson")
	require.NoError(t, err)
	defer func() {
		require.NoError(t, file.Close())
	}()

	_, err = file.Write(data)
	require.NoError(t, err)

	return filepath.Clean(file.Name())
}
