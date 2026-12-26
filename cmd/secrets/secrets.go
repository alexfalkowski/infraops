package main

import (
	"os"

	"github.com/alexfalkowski/infraops/v2/cmd/secrets/internal/cmd"
)

func main() {
	os.Exit(cmd.Run(os.Stdin, os.Stdout, os.Stderr, os.Args[1:]))
}
