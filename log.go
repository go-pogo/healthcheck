// Copyright (c) 2023, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package healthcheck

import (
	"log/slog"
)

type Logger interface {
	LogHealthChanged(newStatus, oldStatus Status, statuses map[string]Status)
}

// DefaultLogger returns a [Logger] that uses [slog.Default] to log health
// status events.
func DefaultLogger() Logger { return NewLogger(slog.Default()) }

const panicNewNilLogger = "healthcheck.NewLogger: slog.Logger should not be nil"

// NewLogger returns a [Logger] that uses a [slog.Logger] to log health
// status events.
func NewLogger(l *slog.Logger) Logger {
	if l == nil {
		panic(panicNewNilLogger)
	}
	return &logger{l}
}

type logger struct{ *slog.Logger }

func (l *logger) LogHealthChanged(status, oldStatus Status, details map[string]Status) {
	args := make([]any, 0, len(details))
	for name, stat := range details {
		args = append(args, slog.String(name, stat.String()))
	}

	l.Info("health changed",
		slog.String("old_status", oldStatus.String()),
		slog.String("new_status", status.String()),
		slog.Group("details", args...),
	)
}

// NopLogger returns a [Logger] that does nothing.
func NopLogger() Logger { return new(nopLogger) }

type nopLogger struct{}

func (*nopLogger) LogHealthChanged(_, _ Status, _ map[string]Status) {}
