package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/alexfalkowski/infraops/v2/cmd/secrets/internal/flag"
	"github.com/alexfalkowski/infraops/v2/cmd/secrets/internal/io"
	"github.com/alexfalkowski/infraops/v2/internal/log"
	"github.com/alexfalkowski/infraops/v2/internal/secrets"
)

// Run executes one command and returns its exit code. Help and errors go to stderr.
// The caller retains ownership of all three streams.
func Run(stdin, stdout, stderr *os.File, args []string) int {
	values, err := flag.Parse(args)
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(stderr, flag.Usage)
		return 0
	}
	if err == nil {
		err = execute(stdin, stdout, values)
	}
	if err != nil {
		log.NewLogger(stderr).Error("could not process secret", "error", err)
		return 1
	}
	return 0
}

func execute(stdin, stdout *os.File, values *flag.Values) error {
	var (
		value []byte
		err   error
	)
	switch values.Kind {
	case "rsa", "ed25519", "tls":
		return secrets.GeneratePair(values.Kind, values.DNS, values.Out)
	case "opaque":
		bearer, hash, err := secrets.GenerateOpaque(values.Service, values.ID)
		if err != nil {
			return err
		}
		return io.WriteOpaque(stdout, values.Out, bearer, hash)
	case "htpasswd", "opaque-csv", "bcrypt", "sha256", "sha512":
		value, err = processInput(stdin, values)
	default:
		value, err = secrets.GenerateRandom(values.Length, values.Encoding)
	}
	if err != nil {
		return err
	}
	return io.Write(stdout, values.Out, value)
}

func processInput(stdin *os.File, values *flag.Values) ([]byte, error) {
	if err := io.CheckStream(stdin); err != nil {
		return nil, err
	}
	if values.Update {
		registry, hash, err := io.ReadUpdate(stdin, values.Registry)
		if err != nil {
			return nil, err
		}
		return secrets.UpdateRegistry(values.Kind, registry, values.ID, hash, values.Rotate)
	}
	if values.Kind == "htpasswd" || values.Kind == "opaque-csv" {
		return secrets.RegistryHash(values.Kind, stdin, values.ID)
	}
	return secrets.Hash(values.Kind, stdin)
}
