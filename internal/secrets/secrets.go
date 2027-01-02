package secrets

import (
	"errors"
	"os"
)

// WriteFile creates a private file without replacing an existing path.
// It removes the new file if writing or closing fails.
func WriteFile(path string, data []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}

	_, err = file.Write(data)
	if err = errors.Join(err, file.Close()); err != nil {
		return errors.Join(err, os.Remove(path))
	}

	return nil
}
