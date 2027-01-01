package secrets

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"hash"
	"io"
	"math/big"
	"regexp"

	"golang.org/x/crypto/bcrypt"
)

var opaqueName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9.-]*$`)

// GenerateRandom encodes length random bytes as hex, base64 or unpadded base64url.
// For alphanumeric text, length specifies the number of characters.
func GenerateRandom(length int, encoding string) ([]byte, error) {
	if length < 1 || length > 65536 {
		return nil, errors.New("length must be between 1 and 65536")
	}
	data := make([]byte, length)
	if encoding == "alphanumeric" {
		const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
		limit := big.NewInt(int64(len(alphabet)))
		for i := range data {
			n, err := rand.Int(rand.Reader, limit)
			if err != nil {
				return nil, err
			}
			data[i] = alphabet[n.Int64()]
		}
		return data, nil
	}

	rand.Read(data)
	switch encoding {
	case "base64url":
		return base64.RawURLEncoding.AppendEncode(nil, data), nil
	case "base64":
		return base64.StdEncoding.AppendEncode(nil, data), nil
	case "hex":
		return hex.AppendEncode(nil, data), nil
	default:
		return nil, errors.New("unsupported random encoding")
	}
}

// GenerateOpaque returns the client bearer and the server's SHA-256 digest of it.
func GenerateOpaque(service, id string) (bearer, hash string, err error) {
	if !opaqueName.MatchString(service) || !opaqueName.MatchString(id) {
		return "", "", errors.New("service and id must start with a letter or digit and contain only letters, digits, dots or hyphens")
	}

	secret, err := GenerateRandom(32, "base64url")
	if err != nil {
		return "", "", err
	}
	bearer = service + "_" + id + "_" + string(secret)
	digest := sha256.Sum256([]byte(bearer))
	return bearer, hex.EncodeToString(digest[:]), nil
}

// Hash reads input verbatim and returns a bcrypt password hash or a hexadecimal
// SHA-256 or SHA-512 digest. Bcrypt passwords must contain 1 to 72 bytes.
func Hash(kind string, input io.Reader) ([]byte, error) {
	var digest hash.Hash
	switch kind {
	case "bcrypt":
		password, err := io.ReadAll(io.LimitReader(input, 73))
		if err != nil {
			return nil, err
		}
		if len(password) == 0 || len(password) > 72 {
			return nil, errors.New("bcrypt requires 1 to 72 bytes")
		}
		return bcrypt.GenerateFromPassword(password, bcrypt.DefaultCost)
	case "sha256":
		digest = sha256.New()
	case "sha512":
		digest = sha512.New()
	default:
		return nil, errors.New("unsupported hash")
	}
	if _, err := io.Copy(digest, input); err != nil {
		return nil, err
	}
	return hex.AppendEncode(nil, digest.Sum(nil)), nil
}
