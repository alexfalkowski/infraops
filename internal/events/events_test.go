package events_test

import (
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/alexfalkowski/infraops/v2/internal/events"
	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
	"github.com/stretchr/testify/require"
)

func TestPublishSignedDeployment(t *testing.T) {
	setSigningSecret(t)
	verifier, err := standardwebhooks.NewWebhook(os.Getenv(events.SigningEnv))
	require.NoError(t, err)

	type delivery struct {
		id   string
		body []byte
	}
	requests := make(chan delivery, 2)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /events", func(res http.ResponseWriter, req *http.Request) {
		if req.Header.Get("Content-Type") != "application/cloudevents+json" {
			http.Error(res, "expected a structured event", http.StatusBadRequest)
			return
		}
		body, err := io.ReadAll(req.Body)
		if err != nil || verifier.Verify(body, req.Header) != nil {
			http.Error(res, "invalid signed body", http.StatusBadRequest)
			return
		}
		requests <- delivery{id: req.Header.Get(standardwebhooks.HeaderWebhookID), body: body}
		res.WriteHeader(http.StatusNoContent)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	deployment, err := events.NewDeployment(server.URL + "/events")
	require.NoError(t, err)
	require.Empty(t, requests, "constructing the sender must not publish")

	for _, action := range []string{"deployed", "upgraded", "rolledback"} {
		t.Run(action, func(t *testing.T) {
			event := confirmedEvent()
			event.Action = action
			event.ID += "-" + action

			require.NoError(t, deployment.Publish(t.Context(), event))
			require.NoError(t, deployment.Publish(t.Context(), event))
			require.Len(t, requests, 2)
			sent := <-requests
			require.Equal(t, sent, <-requests, "replay must preserve the webhook ID and serialized event")
			require.Equal(t, event.ID, sent.id, "the webhook ID must match the event ID")

			requireDeploymentEvent(t, action, sent.body)
		})
	}
}

func TestPublishRejectsInvalidEvent(t *testing.T) {
	setSigningSecret(t)
	server := httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, _ *http.Request) {
		t.Error("invalid input reached the receiver")
		res.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)
	deployment, err := events.NewDeployment(server.URL + "/events")
	require.NoError(t, err)

	event := confirmedEvent()
	event.Action = "deleted"
	require.ErrorContains(t, deployment.Publish(t.Context(), event), "deployment action must be")

	event = confirmedEvent()
	event.Artifact = "docker.io/alexfalkowski/web:v2.40.0"
	require.ErrorContains(t, deployment.Publish(t.Context(), event), "artifact Package URL")

	event = confirmedEvent()
	event.ID = ""
	require.ErrorContains(t, deployment.Publish(t.Context(), event), "invalid deployment event")

	event.ID = "web.rollout"
	require.ErrorContains(t, deployment.Publish(t.Context(), event), "deployment event ID cannot contain periods")
}

func TestNewDeploymentRejectsInvalidSigningSecret(t *testing.T) {
	for _, secret := range []string{"", "file:/test-secret-reference"} {
		t.Setenv(events.SigningEnv, secret)
		_, err := events.NewDeployment("http://127.0.0.1/events")
		require.ErrorContains(t, err, events.SigningEnv)
		require.NotContains(t, err.Error(), "test-secret-reference")
	}
}

func TestPublishReportsDeliveryFailure(t *testing.T) {
	setSigningSecret(t)
	server := httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, _ *http.Request) {
		http.Error(res, "sensitive receiver details", http.StatusServiceUnavailable)
	}))
	deployment, err := events.NewDeployment(server.URL + "/events")
	require.NoError(t, err)

	event := confirmedEvent()
	err = deployment.Publish(t.Context(), event)
	require.ErrorContains(t, err, "missing delivery acknowledgement")
	require.NotContains(t, err.Error(), "sensitive receiver details")

	server.Close()
	require.ErrorContains(t, deployment.Publish(t.Context(), event), "missing delivery acknowledgement")

	deployment, err = events.NewDeployment("://")
	require.NoError(t, err)
	require.ErrorContains(t, deployment.Publish(t.Context(), event), "missing delivery acknowledgement")
}

func TestPublishStopsAtRedirect(t *testing.T) {
	setSigningSecret(t)
	redirected := httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, _ *http.Request) {
		t.Error("signed request reached a different destination")
		res.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(redirected.Close)
	server := httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
		http.Redirect(res, req, redirected.URL, http.StatusTemporaryRedirect)
	}))
	t.Cleanup(server.Close)

	deployment, err := events.NewDeployment(server.URL + "/events")
	require.NoError(t, err)
	require.ErrorContains(t, deployment.Publish(t.Context(), confirmedEvent()), "missing delivery acknowledgement")
}

func setSigningSecret(t *testing.T) {
	t.Helper()
	t.Setenv(events.SigningEnv, base64.StdEncoding.EncodeToString([]byte("test-only Standard Webhooks secret")))
}

func requireDeploymentEvent(t *testing.T, action string, sent []byte) {
	t.Helper()

	expected := fmt.Sprintf(`{
		"specversion": "1.0",
		"id": "web-deployment-123-%[1]s",
		"source": "https://github.com/alexfalkowski/infraops",
		"type": "dev.cdevents.service.%[1]s.0.3.0",
		"subject": "web",
		"time": "2026-01-01T12:00:00.123456789Z",
		"datacontenttype": "application/json",
		"data": {
			"context": {
				"specversion": "0.5.1",
				"id": "web-deployment-123-%[1]s",
				"source": "https://github.com/alexfalkowski/infraops",
				"type": "dev.cdevents.service.%[1]s.0.3.0",
				"timestamp": "2026-01-01T12:00:00.123456789Z"
			},
			"subject": {
				"id": "web",
				"source": "https://github.com/alexfalkowski/infraops",
				"content": {
					"environment": {"id": "production"},
					"artifactId": "pkg:docker/alexfalkowski/web@v2.40.0"
				}
			}
		}
	}`, action)
	require.JSONEq(t, expected, string(sent))
}

func confirmedEvent() events.Event {
	return events.Event{
		Time:        time.Date(2026, time.January, 1, 12, 0, 0, 123456789, time.UTC),
		ID:          "web-deployment-123",
		Action:      "upgraded",
		Service:     "web",
		Environment: "production",
		Artifact:    "pkg:docker/alexfalkowski/web@v2.40.0",
	}
}
