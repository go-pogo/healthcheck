// Copyright (c) 2023, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package healthcheck

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/go-pogo/errors"
)

// PathPattern is the default path for an http handler.
const PathPattern = "/healthy"

var okBytes = []byte("ok")

// SimpleHTTPHandler is a [http.Handler] that writes a default "ok" message.
func SimpleHTTPHandler() http.Handler {
	return http.HandlerFunc(func(wri http.ResponseWriter, req *http.Request) {
		wri.WriteHeader(StatusHealthy.StatusCode())
		_, _ = wri.Write(okBytes)
	})
}

// HTTPHandler returns an [http.Handler] that writes the health status of the
// provided [HealthChecker] hc. If hc is a [Checker], the response will be a
// JSON object containing the individual statuses of all registered
// [HealthChecker](s) in hc when health status is not [StatusHealthy].
func HTTPHandler(hc HealthChecker) http.Handler {
	if hc == nil {
		panic(panicNilHealthChecker)
	}
	if c, ok := hc.(*Checker); ok {
		return c
	}

	return http.HandlerFunc(func(wri http.ResponseWriter, req *http.Request) {
		stat := hc.CheckHealth(req.Context())
		wri.WriteHeader(stat.StatusCode())

		if stat == StatusHealthy {
			_, _ = wri.Write(okBytes)
		} else {
			_, _ = io.WriteString(wri, stat.String())
		}
	})
}

var _ http.Handler = (*Checker)(nil)

func (c *Checker) ServeHTTPError(wri http.ResponseWriter, req *http.Request) error {
	stat := c.CheckHealth(req.Context())
	if stat == StatusHealthy {
		wri.WriteHeader(stat.StatusCode())
		_, _ = wri.Write(okBytes)
		return nil
	}

	wri.WriteHeader(stat.StatusCode())
	wri.Header().Set("Content-Type", "application/json")

	err := json.NewEncoder(wri).Encode(c.Details())
	if err != nil {
		return errors.WithStack(err)
	}
	return nil
}

func (c *Checker) ServeHTTP(wri http.ResponseWriter, req *http.Request) {
	if err := c.ServeHTTPError(wri, req); err != nil {
		// http.Server catches panics and handles the error
		panic(err)
	}
}
