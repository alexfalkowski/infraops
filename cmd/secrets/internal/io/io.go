package io

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"

	"github.com/alexfalkowski/infraops/v2/internal/secrets"
)

// CheckStream rejects character devices to keep secrets off the terminal.
func CheckStream(file *os.File) error {
	info, err := file.Stat()
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeCharDevice != 0 {
		return errors.New("refusing terminal input or output, use a pipe or file")
	}
	return nil
}

// ReadUpdate reads a hash verbatim and loads the current registry when supplied.
func ReadUpdate(stdin *os.File, path string) (*bytes.Reader, string, error) {
	// Read one extra byte so an oversized input cannot become a valid SHA-256 digest.
	hash, err := io.ReadAll(io.LimitReader(stdin, 65))
	if err != nil {
		return nil, "", err
	}
	var registry []byte
	if path != "" {
		registry, err = os.ReadFile(path)
		if err != nil {
			return nil, "", err
		}
		if len(registry) == 0 {
			return nil, "", errors.New("existing registry is empty")
		}
	}
	return bytes.NewReader(registry), string(hash), nil
}

// WriteOpaque sends the client bearer and server digest together as JSON.
func WriteOpaque(stdout *os.File, path, bearer, hash string) error {
	value, err := json.Marshal(map[string]string{"bearer": bearer, "hash": hash})
	if err != nil {
		return err
	}
	return Write(stdout, path, value)
}

// Write creates a private file or writes the exact bytes to redirected stdout.
func Write(stdout *os.File, path string, value []byte) error {
	if path != "" {
		return secrets.WriteFile(path, value)
	}
	if err := CheckStream(stdout); err != nil {
		return err
	}
	_, err := stdout.Write(value)
	return err
}
