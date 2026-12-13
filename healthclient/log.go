// Copyright (c) 2025, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package healthclient

import (
	"log/slog"

	"github.com/go-pogo/healthcheck"
)

type Logger interface {
	LogHealthChecked(stat healthcheck.Status)
	LogHealthCheckFailed(stat healthcheck.Status, err error)
}

// DefaultLogger returns a [Logger] that uses [slog.Default] to log health
// status events.
func DefaultLogger() Logger { return NewLogger(slog.Default()) }

const panicNewNilLogger = "healthcheck.NewLogger: log.Logger should not be nil"

// NewLogger returns a [Logger] that uses a [slog.Logger] to log health
// status events.
func NewLogger(l *slog.Logger) Logger {
	if l == nil {
		panic(panicNewNilLogger)
	}
	return &logger{l}
}

type logger struct{ *slog.Logger }

func (l *logger) LogHealthChecked(stat healthcheck.Status) {
	l.Debug("health checked",
		slog.String("status", stat.String()),
		slog.Int("code", stat.StatusCode()),
	)
}

func (l *logger) LogHealthCheckFailed(stat healthcheck.Status, err error) {
	l.Warn("health check failed",
		slog.String("status", stat.String()),
		slog.Int("code", stat.StatusCode()),
		slog.Any("error", err),
	)
}

// NopLogger returns a [Logger] that does nothing.
func NopLogger() Logger { return new(nopLogger) }

type nopLogger struct{}

func (*nopLogger) LogHealthChecked(_ healthcheck.Status) {}

func (*nopLogger) LogHealthCheckFailed(_ healthcheck.Status, _ error) {}
