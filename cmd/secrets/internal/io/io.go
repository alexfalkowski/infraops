package io

import (
	"encoding/json"
	"errors"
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
