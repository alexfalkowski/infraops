package events

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/cdevents/sdk-go/pkg/api"
	v05 "github.com/cdevents/sdk-go/pkg/api/v05"
	webhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
)

const source = "https://github.com/alexfalkowski/infraops"

// SigningEnv names the environment variable holding the Standard Webhooks signing secret.
const SigningEnv = "INFRAOPS_WEBHOOK_SECRET"

var errUnacknowledged = errors.New("missing delivery acknowledgement from Einblick")

// Event describes a confirmed rollout. Retain the same fields when replaying it.
type Event struct {
	// Time is the original rollout occurrence time.
	Time time.Time
	// ID uniquely identifies the event within the InfraOps source and cannot contain a period.
	ID string
	// Action is deployed, upgraded, or rolledback.
	Action string
	// Service is the application's exact OpenTelemetry service.name.
	Service string
	// Environment identifies the deployment environment.
	Environment string
	// Artifact is the Package URL of the deployed image.
	Artifact string
}

// Deployment publishes confirmed events to Einblick.
type Deployment struct {
	client *http.Client
	signer *webhooks.Webhook
	target string
}

// NewDeployment configures a signed sender for the internal Einblick /events URL.
// It reads the signing secret from [SigningEnv].
func NewDeployment(target string) (*Deployment, error) {
	signer, err := webhooks.NewWebhook(os.Getenv(SigningEnv))
	if err != nil {
		return nil, fmt.Errorf("%s must contain a valid Standard Webhooks signing secret", SigningEnv)
	}

	client := &http.Client{
		Timeout: 30 * time.Second,
		// Signed requests are sent only to the supplied destination.
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	return &Deployment{client: client, signer: signer, target: target}, nil
}

// Publish constructs and sends one event. Pass the same event fields to retry a delivery.
func (d *Deployment) Publish(ctx context.Context, event Event) error {
	if strings.ContainsRune(event.ID, '.') {
		return errors.New("deployment event ID cannot contain periods")
	}

	payload, err := encodeDeployment(event)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.target, bytes.NewReader(payload))
	if err != nil {
		return errUnacknowledged
	}

	timestamp := time.Now()

	signature, err := d.signer.Sign(event.ID, timestamp, payload)
	if err != nil {
		return errors.New("could not sign deployment event")
	}

	req.Header.Set("Content-Type", "application/cloudevents+json")
	req.Header.Set(webhooks.HeaderWebhookID, event.ID)
	req.Header.Set(webhooks.HeaderWebhookTimestamp, strconv.FormatInt(timestamp.Unix(), 10))
	req.Header.Set(webhooks.HeaderWebhookSignature, signature)

	res, err := d.client.Do(req)
	if err != nil {
		return errUnacknowledged
	}
	defer res.Body.Close()

	if res.StatusCode < http.StatusOK || res.StatusCode >= http.StatusMultipleChoices {
		return errUnacknowledged
	}
	return nil
}

func encodeDeployment(event Event) ([]byte, error) {
	cdevent, err := newDeploymentEvent(event)
	if err != nil {
		return nil, err
	}

	cdevent.SetId(event.ID)
	cdevent.SetSource(source)
	cdevent.SetTimestamp(event.Time.UTC())
	cdevent.SetSubjectId(event.Service)

	cloud, err := api.AsCloudEvent(cdevent)
	if err != nil {
		return nil, errors.New("invalid deployment event ID, time, service name, environment ID, or artifact Package URL")
	}

	// AsCloudEvent sets the other shared fields but leaves the envelope time unset.
	cloud.SetTime(cdevent.GetTimestamp())

	if err := cloud.Validate(); err != nil {
		return nil, errors.New("invalid deployment CloudEvent")
	}

	payload, err := json.Marshal(cloud)
	if err != nil {
		return nil, errors.New("could not encode deployment event")
	}
	return payload, nil
}

func newDeploymentEvent(deployment Event) (api.CDEvent, error) {
	environment := &api.Reference{Id: deployment.Environment}

	switch deployment.Action {
	case "deployed":
		event, err := v05.NewServiceDeployedEvent()
		if err != nil {
			return nil, err
		}

		event.SetSubjectEnvironment(environment)
		event.SetSubjectArtifactId(deployment.Artifact)
		return event, nil
	case "upgraded":
		event, err := v05.NewServiceUpgradedEvent()
		if err != nil {
			return nil, err
		}

		event.SetSubjectEnvironment(environment)
		event.SetSubjectArtifactId(deployment.Artifact)
		return event, nil
	case "rolledback":
		event, err := v05.NewServiceRolledbackEvent()
		if err != nil {
			return nil, err
		}

		event.SetSubjectEnvironment(environment)
		event.SetSubjectArtifactId(deployment.Artifact)
		return event, nil
	default:
		return nil, errors.New("deployment action must be deployed, upgraded, or rolledback")
	}
}
