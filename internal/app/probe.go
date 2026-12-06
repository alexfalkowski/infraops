package app

import (
	"fmt"
	"time"

	cv1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/core/v1"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

const startupProbePeriod = 10 * time.Second

func httpProbe(path string) cv1.ProbeArgs {
	return cv1.ProbeArgs{
		HttpGet: cv1.HTTPGetActionArgs{
			Path: pulumi.String(path),
			Port: pulumi.Int(8080),
		},
		InitialDelaySeconds: pulumi.Int(5),
		PeriodSeconds:       pulumi.Int(10),
		SuccessThreshold:    pulumi.Int(1),
		FailureThreshold:    pulumi.Int(3),
		TimeoutSeconds:      pulumi.Int(30),
	}
}

func startupProbe(timeout time.Duration) cv1.ProbeArgs {
	return cv1.ProbeArgs{
		TcpSocket: cv1.TCPSocketActionArgs{
			Port: pulumi.Int(8080),
		},
		InitialDelaySeconds:           pulumi.Int(5),
		PeriodSeconds:                 pulumi.Int(startupProbePeriod / time.Second),
		SuccessThreshold:              pulumi.Int(1),
		FailureThreshold:              pulumi.Int(startupThreshold(timeout)),
		TimeoutSeconds:                pulumi.Int(60),
		TerminationGracePeriodSeconds: pulumi.Int(30),
	}
}

func startupThreshold(timeout time.Duration) int {
	if timeout <= 0 {
		return 5
	}

	threshold := int(timeout / startupProbePeriod)
	if timeout%startupProbePeriod != 0 {
		threshold++
	}
	return threshold
}

func probePath(name, path string) string {
	return fmt.Sprintf("/%s/%s", name, path)
}
