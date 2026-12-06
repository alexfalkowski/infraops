package app

import (
	"time"

	"github.com/alexfalkowski/infraops/v2/internal/inputs"
	cv1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/core/v1"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

func containers(app *App, startupTimeout time.Duration) cv1.ContainerArray {
	volumeMounts := cv1.VolumeMountArray{
		cv1.VolumeMountArgs{
			MountPath: pulumi.String(configMatchingFilePath(app.Name)),
			Name:      pulumi.String(app.Name),
			SubPath:   pulumi.String(configFile(app.Name)),
		},
	}
	for _, v := range app.Secrets {
		volumeMounts = append(volumeMounts, secretVolumeMount(v))
	}
	for _, storage := range app.Storage {
		volumeMounts = append(volumeMounts, cv1.VolumeMountArgs{
			Name:      pulumi.String(storage.claimName(app.Name)),
			MountPath: pulumi.String(storage.Path),
			ReadOnly:  inputs.No,
		})
	}

	envs := cv1.EnvVarArray{serviceID()}
	container := cv1.ContainerArgs{
		Name:            pulumi.String(app.Name),
		Image:           image(app),
		ImagePullPolicy: inputs.Always,
		Args:            pulumi.StringArray{pulumi.String("server")},
		VolumeMounts:    volumeMounts,
		Env:             addEnvironments(app, envs),
		Ports:           containerPorts(app),
		LivenessProbe:   httpProbe(probePath(app.Name, "livez")),
		ReadinessProbe:  httpProbe(probePath(app.Name, "readyz")),
		StartupProbe:    startupProbe(startupTimeout),
		Lifecycle:       preStopDelay(),
		Resources:       createResources(app),
		SecurityContext: containerSecurity(),
	}
	return cv1.ContainerArray{container}
}

func preStopDelay() cv1.LifecycleArgs {
	return cv1.LifecycleArgs{
		PreStop: cv1.LifecycleHandlerArgs{
			Sleep: cv1.SleepActionArgs{
				Seconds: pulumi.Int(5),
			},
		},
	}
}

func containerSecurity() cv1.SecurityContextArgs {
	return cv1.SecurityContextArgs{
		ReadOnlyRootFilesystem:   inputs.Yes,
		AllowPrivilegeEscalation: inputs.No,
		Capabilities: cv1.CapabilitiesArgs{
			Drop: pulumi.StringArray{pulumi.String("ALL")},
		},
		SeccompProfile: cv1.SeccompProfileArgs{
			Type: pulumi.String("RuntimeDefault"),
		},
	}
}

func serviceID() cv1.EnvVarArgs {
	return cv1.EnvVarArgs{
		Name: pulumi.String("SERVICE_ID"),
		ValueFrom: &cv1.EnvVarSourceArgs{
			FieldRef: &cv1.ObjectFieldSelectorArgs{
				FieldPath: pulumi.String("metadata.uid"),
			},
		},
	}
}
