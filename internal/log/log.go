package log

import (
	"io"
	"log/slog"
)

// NewLogger returns a slog.Logger configured with a text handler writing to output.
//
// Callers are expected to use slog-style structured logging (key/value pairs).
func NewLogger(output io.Writer) *slog.Logger {
	return slog.New(slog.NewTextHandler(output, nil))
}
