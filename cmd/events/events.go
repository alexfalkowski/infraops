package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/alexfalkowski/infraops/v2/internal/events"
	"github.com/alexfalkowski/infraops/v2/internal/log"
)

// run parses the destination and confirmed deployment fields, then publishes the event.
func run() error {
	set := flag.NewFlagSet("events", flag.ContinueOnError)
	set.Usage = func() {
		fmt.Fprintln(set.Output(), "Usage: events -url <endpoint> -action <action> -id <id> -time <time>")
		fmt.Fprintln(set.Output(), "              -service <name> -environment <id> -artifact <package-url>")
		fmt.Fprintf(set.Output(), "\nSet %s to the Einblick Standard Webhooks signing secret.\n\n", events.SigningEnv)
		set.PrintDefaults()
	}
	target := set.String("url", "", "full internal Einblick /events URL")
	stamp := set.String("time", "", "rollout occurrence time in RFC3339 format")

	var event events.Event
	set.StringVar(&event.Action, "action", "", "deployed, upgraded, or rolledback")
	set.StringVar(&event.ID, "id", "", "original event ID without periods")
	set.StringVar(&event.Service, "service", "", "exact OpenTelemetry service.name")
	set.StringVar(&event.Environment, "environment", "", "deployment environment ID")
	set.StringVar(&event.Artifact, "artifact", "", "deployed image Package URL")

	if err := set.Parse(os.Args[1:]); err != nil {
		return err
	}

	if set.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}

	occurred, err := time.Parse(time.RFC3339Nano, *stamp)
	if err != nil {
		return errors.New("-time must be an RFC3339 timestamp")
	}

	event.Time = occurred

	deployment, err := events.NewDeployment(*target)
	if err != nil {
		return err
	}
	return deployment.Publish(context.Background(), event)
}

func main() {
	logger := log.NewLogger()

	if err := run(); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}

		logger.Error("could not publish deployment event", "error", err)
		os.Exit(1)
	}
}
