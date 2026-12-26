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

Hashes read exact bytes from redirected stdin. Bcrypt accepts 1 to 72 bytes.
Length counts random bytes before encoding, or characters for alphanumeric text.
Opaque credentials are JSON with bearer and hash fields.
Use a pipe or -out for secrets. Files are created with mode 0600 and never replaced.
Key pairs require an existing directory.`

// ErrHelp indicates that the caller should print Usage and exit successfully.
var ErrHelp = flag.ErrHelp

// Values holds the arguments for one generation or hashing operation.
type Values struct {
	// Kind selects the credential or hash algorithm.
	Kind string
	// Out names a new file or a key directory. An empty path selects stdout for single values.
	Out string
	// Encoding selects the text representation of random data.
	Encoding string
	// Service identifies the target of an opaque bearer.
	Service string
	// ID identifies the opaque token client.
	ID string
	// DNS is the name covered by the self-signed certificate.
	DNS string
	// Length counts random bytes before encoding or alphanumeric characters.
	Length int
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
	case "generate random":
		set.StringVar(&v.Encoding, "encoding", "base64url", "output encoding")
		set.IntVar(&v.Length, "length", 32, "random bytes or alphanumeric characters")
	case "generate password":
		v.Encoding = "alphanumeric"
		set.IntVar(&v.Length, "length", 32, "password characters")
	case "generate aes":
		v.Length, v.Encoding = 32, "alphanumeric"
	case "generate hmac":
		v.Length, v.Encoding = 64, "alphanumeric"
	case "generate webhook":
		v.Length, v.Encoding = 32, "base64"
	case "generate opaque":
		set.StringVar(&v.Service, "service", "", "target service")
		set.StringVar(&v.ID, "id", "", "public client ID")
	case "generate tls":
		set.StringVar(&v.DNS, "dns", "", "certificate DNS name")
	case "generate rsa", "generate ed25519", "hash bcrypt", "hash sha256", "hash sha512":
	default:
		return errors.New("unknown command, see secrets -h")
	}
	return nil
}
