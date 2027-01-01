package flag

import (
	"errors"
	"flag"
	"io"
)

// Usage lists the supported operations and safe input and output options.
const Usage = `Usage:
  secrets generate random [-length 32] [-encoding base64url|base64|hex|alphanumeric] [-out file]
  secrets generate password [-length 32] [-out file]
  secrets generate opaque -service name -id client [-out file]
  secrets generate webhook|aes|hmac [-out file]
  secrets generate rsa|ed25519 -out directory
  secrets generate tls -dns name -out directory
  secrets hash bcrypt|sha256|sha512 [-out file]
  secrets update htpasswd|opaque-csv -id name [-registry file] [-rotate] [-out file]
  secrets check htpasswd|opaque-csv -id name [-out file]

Hashes read exact bytes from redirected stdin. Bcrypt accepts 1 to 72 bytes.
Length counts random bytes before encoding, or characters for alphanumeric text.
Opaque credentials are JSON with bearer and hash fields.
Update reads the hash from stdin and writes the complete registry.
Omit -registry to start a file. Replacing an entry requires -rotate.
Check reads the complete file from stdin and returns the selected entry's hash.
Use a pipe or -out for secrets. Files are created with mode 0600 and never replaced.
Key pairs require an existing directory.`

// ErrHelp indicates that the caller should print Usage and exit successfully.
var ErrHelp = flag.ErrHelp

// Values holds the arguments for one secrets operation.
type Values struct {
	// Kind selects the credential, hash algorithm or registry format.
	Kind string
	// Out names a new file or a key directory. An empty path selects stdout for single values.
	Out string
	// Encoding selects the text representation of random data.
	Encoding string
	// Service identifies the target of an opaque bearer.
	Service string
	// ID identifies the client or account.
	ID string
	// DNS is the name covered by the self-signed certificate.
	DNS string
	// Registry names the existing file to update. An empty path starts a new registry.
	Registry string
	// Length counts random bytes before encoding or alphanumeric characters.
	Length int
	// Update requests a registry edit instead of a lookup.
	Update bool
	// Rotate permits replacing an existing registry entry.
	Rotate bool
}

// Parse validates args after the program name without echoing user-supplied values.
func Parse(args []string) (*Values, error) {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		return nil, ErrHelp
	}
	if len(args) < 2 {
		return nil, errors.New("missing operation, see secrets -h")
	}

	// The standard flag parser can include rejected values in diagnostics.
	set := flag.NewFlagSet("secrets", flag.ContinueOnError)
	set.SetOutput(io.Discard)
	v := &Values{Kind: args[1]}
	set.StringVar(&v.Out, "out", "", "new file or existing key directory")
	if err := v.configure(set, args[0]); err != nil {
		return nil, err
	}

	err := set.Parse(args[2:])
	if errors.Is(err, ErrHelp) {
		return nil, ErrHelp
	}
	if err != nil || set.NArg() != 0 {
		return nil, errors.New("invalid arguments, see secrets -h")
	}
	return v, nil
}

func (v *Values) configure(set *flag.FlagSet, action string) error {
	switch action + " " + v.Kind {
	case "update htpasswd", "update opaque-csv", "check htpasswd", "check opaque-csv":
		set.StringVar(&v.ID, "id", "", "account name or public client ID")
		v.Update = action == "update"
		if v.Update {
			set.StringVar(&v.Registry, "registry", "", "existing registry file")
			set.BoolVar(&v.Rotate, "rotate", false, "replace an existing entry")
		}
	case "hash bcrypt", "hash sha256", "hash sha512":
	default:
		if action != "generate" {
			return errors.New("unknown command, see secrets -h")
		}
		return v.configureGeneration(set)
	}
	return nil
}

func (v *Values) configureGeneration(set *flag.FlagSet) error {
	switch v.Kind {
	case "random":
		set.StringVar(&v.Encoding, "encoding", "base64url", "output encoding")
		set.IntVar(&v.Length, "length", 32, "random bytes or alphanumeric characters")
	case "password":
		v.Encoding = "alphanumeric"
		set.IntVar(&v.Length, "length", 32, "password characters")
	case "aes":
		v.Length, v.Encoding = 32, "alphanumeric"
	case "hmac":
		v.Length, v.Encoding = 64, "alphanumeric"
	case "webhook":
		v.Length, v.Encoding = 32, "base64"
	case "opaque":
		set.StringVar(&v.Service, "service", "", "target service")
		set.StringVar(&v.ID, "id", "", "public client ID")
	case "tls":
		set.StringVar(&v.DNS, "dns", "", "certificate DNS name")
	case "rsa", "ed25519":
	default:
		return errors.New("unknown command, see secrets -h")
	}
	return nil
}
