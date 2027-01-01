package secrets

import (
	"bytes"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"io"
	"regexp"
	"slices"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

var (
	opaqueHeader = []string{"id", "subject", "hash", "expires_at"}
	accountName  = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]*$`)
	bcryptHash   = regexp.MustCompile(`^\$2[aby]\$[0-9]{2}\$[./A-Za-z0-9]{53}$`)
)

// RegistryHash validates every record and returns the hash for id.
// Opaque clients must use service:<id> and a SHA-256 digest.
func RegistryHash(kind string, input io.Reader, id string) ([]byte, error) {
	rows, index, err := readRegistry(kind, input, id)
	if err != nil {
		return nil, err
	}
	if index < 0 {
		return nil, errors.New("missing registry entry")
	}
	if kind == "htpasswd" {
		return []byte(rows[index][1]), nil
	}
	return []byte(strings.ToLower(rows[index][2])), nil
}

// UpdateRegistry adds id to a registry or replaces its hash when rotate is true.
// Empty input starts a new file. Rotation preserves the client's expiry.
func UpdateRegistry(kind string, input io.Reader, id, hash string, rotate bool) ([]byte, error) {
	rows, index, err := readRegistry(kind, input, id)
	if err != nil {
		return nil, err
	}
	if index >= 0 && !rotate {
		return nil, errors.New("credential exists, specify -rotate to replace it")
	}

	row := []string{id, hash}
	if kind == "opaque-csv" {
		row = []string{id, "service:" + id, hash, ""}
	}
	if err := validateRecord(kind, row); err != nil {
		return nil, err
	}
	if index < 0 {
		rows = append(rows, row)
	} else {
		if kind == "opaque-csv" {
			row[3] = rows[index][3]
		}
		rows[index] = row
	}

	return encodeRegistry(kind, rows)
}

func encodeRegistry(kind string, rows [][]string) ([]byte, error) {
	var output bytes.Buffer
	if kind == "htpasswd" {
		for _, record := range rows {
			output.WriteString(record[0] + ":" + record[1] + "\n")
		}
	} else {
		writer := csv.NewWriter(&output)
		if err := writer.Write(opaqueHeader); err != nil {
			return nil, err
		}
		if err := writer.WriteAll(rows); err != nil {
			return nil, err
		}
	}
	return output.Bytes(), nil
}

func readRegistry(kind string, input io.Reader, id string) ([][]string, int, error) {
	rows, err := decodeRegistry(kind, input)
	if err != nil {
		return nil, -1, err
	}
	index := -1
	seen := make(map[string]bool)
	for i, row := range rows {
		if err := validateRecord(kind, row); err != nil {
			return nil, -1, err
		}
		if seen[row[0]] {
			return nil, -1, errors.New("duplicate registry entry")
		}
		seen[row[0]] = true
		if row[0] == id {
			index = i
		}
	}
	return rows, index, nil
}

func decodeRegistry(kind string, input io.Reader) ([][]string, error) {
	var rows [][]string
	switch kind {
	case "htpasswd":
		data, err := io.ReadAll(input)
		if err != nil {
			return nil, err
		}
		for line := range strings.SplitSeq(string(data), "\n") {
			if line != "" {
				rows = append(rows, strings.SplitN(line, ":", 2))
			}
		}
		return rows, nil
	case "opaque-csv":
		records, err := csv.NewReader(input).ReadAll()
		if err != nil {
			return nil, errors.New("invalid opaque CSV")
		}
		if len(records) == 0 {
			return nil, nil
		} else if !slices.Equal(records[0], opaqueHeader) {
			return nil, errors.New("invalid opaque CSV header")
		}
		return records[1:], nil
	default:
		return nil, errors.New("unsupported registry")
	}
}

func validateRecord(kind string, row []string) error {
	if kind == "htpasswd" {
		if len(row) != 2 || !accountName.MatchString(row[0]) {
			return errors.New("invalid htpasswd account")
		}
		cost, err := bcrypt.Cost([]byte(row[1]))
		if err != nil || cost < bcrypt.DefaultCost || !bcryptHash.MatchString(row[1]) {
			return errors.New("expected bcrypt hash with cost of at least 10")
		}
		return nil
	}
	return validateOpaqueRecord(row)
}

func validateOpaqueRecord(row []string) error {
	if !opaqueName.MatchString(row[0]) || row[1] != "service:"+row[0] {
		return errors.New("invalid opaque client or subject")
	}
	if _, err := hex.DecodeString(row[2]); err != nil || len(row[2]) != 64 {
		return errors.New("invalid opaque token hash")
	}
	if row[3] != "" {
		if _, err := time.Parse(time.RFC3339, row[3]); err != nil || !strings.HasSuffix(row[3], "Z") {
			return errors.New("invalid opaque token expiry")
		}
	}
	return nil
}
