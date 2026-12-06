package app

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	v2 "github.com/alexfalkowski/infraops/v2/api/infraops/v2"
	"github.com/alexfalkowski/infraops/v2/internal/config"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

const maxStartupTimeout = 8 * time.Minute

// ErrVersionMismatch indicates that an application's deployed version does not match the
// configured version.
//
// Note: this error is defined for callers to use as a sentinel; it is not necessarily
// produced by functions in this file.
var ErrVersionMismatch = errors.New("version mismatch")

// ReadConfiguration reads the Kubernetes applications configuration from path.
//
// The file is expected to be HJSON matching the v2.Kubernetes protobuf schema.
func ReadConfiguration(path string) (*v2.Kubernetes, error) {
	var configuration v2.Kubernetes
	return &configuration, config.Read(path, &configuration)
}

// WriteConfiguration writes configuration to path in the repository's canonical HJSON form.
//
// The underlying writer preserves the destination file mode and appends a trailing newline.
func WriteConfiguration(path string, configuration *v2.Kubernetes) error {
	return config.Write(path, configuration)
}

// ConvertApplication converts a protobuf v2.Application into the internal App model.
//
// This conversion normalizes optional fields (for example env vars) into Go-friendly
// structures that are later used to create Kubernetes resources.
func ConvertApplication(a *v2.Application) *App {
	app := &App{
		ID:             a.GetId(),
		Kind:           a.GetKind(),
		Name:           a.GetName(),
		Namespace:      a.GetNamespace(),
		Domain:         a.GetDomain(),
		Version:        a.GetVersion(),
		Strategy:       a.GetStrategy(),
		StartupTimeout: a.GetStartupTimeout(),
		Replicas:       a.GetReplicas(),
		Resources:      resources.Resources(a.GetResource()),
		Secrets:        a.GetSecrets(),
	}

	storage := a.GetStorage()
	for _, key := range slices.Sorted(maps.Keys(storage)) {
		volume := storage[key]
		app.Storage = append(app.Storage, Storage{
			Key:      key,
			Capacity: volume.GetCapacity(),
			Path:     volume.GetPath(),
		})
	}

	envVars := a.GetEnvVars()
	if envVars != nil {
		app.EnvVars = make([]*EnvVar, len(envVars))

		for i, e := range envVars {
			envVar := &EnvVar{
				Name:  e.GetName(),
				Value: e.GetValue(),
			}

			app.EnvVars[i] = envVar
		}
	}

	return app
}

// CreateApplication creates all Kubernetes resources required for app in the target cluster.
//
// The Deployment depends on the ServiceAccount, ConfigMap, and storage claims so Pulumi
// orders their operations before the rollout. Any error aborts creation and is returned.
// Invalid startup timeouts are rejected before registering resources.
func CreateApplication(ctx *pulumi.Context, app *App) error {
	startupTimeout, err := app.GetStartupTimeout()
	if err != nil {
		return err
	}

	account, err := createServiceAccount(ctx, app)
	if err != nil {
		return err
	}

	if err := createNetworkPolicy(ctx, app); err != nil {
		return err
	}

	config, err := createConfigMap(ctx, app)
	if err != nil {
		return err
	}

	if err := createPodDisruptionBudget(ctx, app); err != nil {
		return err
	}
	claims, err := createStorage(ctx, app)
	if err != nil {
		return err
	}

	pod := podSpec(app, account.Metadata.Name().Elem(), config.Metadata.Name().Elem(), startupTimeout)
	if err := createDeployment(ctx, app, pod, claims); err != nil {
		return err
	}

	if app.IsWorker() {
		return nil
	}

	if err := createService(ctx, app); err != nil {
		return err
	}

	return createIngress(ctx, app)
}

// App describes an application that will be deployed to Kubernetes.
//
// It is derived from v2.Application and is used as the input to resource constructors
// within this package.
type App struct {
	// Resources are optional resource requests/limits to apply to the pod.
	Resources *Resources

	// ID is an optional identifier from configuration.
	ID string

	// Name is the Kubernetes application name (used for resource naming).
	Name string

	// Kind determines how the application is deployed.
	//
	// Supported values are "api" and "worker". Unsupported values are not prevalidated
	// and can produce mixed resource behavior during Pulumi preview/update.
	Kind string

	// Namespace is the Kubernetes namespace to deploy into.
	Namespace string

	// Domain is the base/apex domain suffix used to build the ingress host <name>.<domain>.
	Domain string

	// Version is the application version string used for deployment (for example as an image tag).
	Version string

	// Strategy selects "rolling" (also used when empty) or "recreate" for deployment rollouts.
	// Other values are rejected when creating the deployment. Recreate does not limit replicas.
	Strategy string

	// StartupTimeout is the approximate startup allowance, a positive Go duration of at most eight minutes.
	// An empty string uses the default five-failure threshold for the TCP startup probe.
	StartupTimeout string

	// Secrets is a list of secret names referenced by this application.
	Secrets []string

	// EnvVars are environment variables to be injected into the application container.
	EnvVars []*EnvVar

	// Storage lists the protected claims and writable mounts provisioned for the app.
	Storage []Storage

	// Replicas is the fixed number of application pods to run. Zero runs no pods.
	Replicas int32
}

// GetStartupTimeout returns the configured startup allowance as a duration.
// An empty setting returns zero. Values outside (0, 8m] and malformed durations return an error.
func (a *App) GetStartupTimeout() (time.Duration, error) {
	if a.StartupTimeout == "" {
		return 0, nil
	}

	duration, err := time.ParseDuration(a.StartupTimeout)
	if err != nil {
		return 0, fmt.Errorf("application %s: startup_timeout: %w", a.Name, err)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("application %s: startup_timeout must be a positive duration", a.Name)
	}
	if duration > maxStartupTimeout {
		return 0, fmt.Errorf("application %s: startup_timeout must not exceed %s", a.Name, maxStartupTimeout)
	}
	return duration, nil
}

// HasResources reports whether the application has resource requirements configured.
func (a *App) HasResources() bool {
	return a.Resources != nil
}

// IsWorker reports whether this application does not receive inbound traffic.
//
// Worker applications use the same deploy model as an "api" application except that no
// Service or Ingress is created for them.
func (a *App) IsWorker() bool {
	return a.Kind == "worker"
}

// Resources describes optional CPU/memory/storage ranges for an application's pod.
type Resources struct {
	// CPU is the optional minimum/maximum CPU quantity for pod requests and limits.
	CPU *Range

	// Memory is the optional minimum/maximum memory quantity for pod requests and limits.
	Memory *Range

	// Storage is the optional minimum/maximum ephemeral-storage quantity for pod requests and limits.
	Storage *Range
}

// Range represents a min/max range expressed as Kubernetes quantity strings.
type Range struct {
	// Min is the Kubernetes quantity used for the resource request.
	Min string

	// Max is the Kubernetes quantity used for the resource limit.
	Max string
}

// EnvVar represents an environment variable to inject into the application container.
type EnvVar struct {
	// Name is the name of the environment variable.
	Name string

	// Value is either a literal value or a secret reference in the form
	// "secret:<secretName>/<key>". Secret references become Kubernetes SecretKeyRefs
	// with Secret name "<secretName>-secret" and key "<key>"; the shape is not
	// prevalidated before Pulumi/Kubernetes application.
	Value string
}

// IsSecret reports whether the env var value refers to a secret.
//
// Secret values are encoded using the "secret:" prefix and are resolved by this package
// into Kubernetes Secret references during resource creation.
func (e *EnvVar) IsSecret() bool {
	return strings.HasPrefix(e.Value, "secret:")
}
