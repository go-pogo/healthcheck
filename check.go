// Copyright (c) 2022, Roel Schut. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package healthcheck

import (
	"context"
	"sync"
	"time"

	"github.com/go-pogo/errors"
)

// HealthChecker checks the status of a service.
type HealthChecker interface {
	CheckHealth(ctx context.Context) Status
}

// HealthCheckerFunc checks the status of a service.
type HealthCheckerFunc func(ctx context.Context) Status

func (fn HealthCheckerFunc) CheckHealth(ctx context.Context) Status { return fn(ctx) }

// Registerer registers [HealthChecker](s).
type Registerer interface {
	Register(name string, check HealthChecker)
}

// HealthCheckerRegisterer registers [HealthChecker](s) to a [Registerer].
type HealthCheckerRegisterer interface {
	RegisterHealthCheckers(r Registerer)
}

var (
	_ Registerer    = (*Checker)(nil)
	_ HealthChecker = (*Checker)(nil)
)

type Checker struct {
	Timeout time.Duration
	// Parallel indicates whether to run health checks in parallel.
	Parallel bool

	log     Logger
	mut     sync.RWMutex
	checks  map[string]HealthChecker
	details map[string]Status
	status  AtomicStatus
}

func New(opts ...Option) (*Checker, error) {
	c := Checker{Timeout: 3 * time.Second}
	if err := c.with(opts); err != nil {
		return nil, err
	}
	if len(c.checks) > 2 {
		c.Parallel = true
	}
	if c.log == nil {
		c.log = NopLogger()
	}
	return &c, nil
}

func (c *Checker) With(opts ...Option) error {
	c.mut.Lock()
	defer c.mut.Unlock()
	return c.with(opts)
}

func (c *Checker) with(opts []Option) error {
	var err error
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		err = errors.Append(err, opt(c))
	}
	return nil

}

// Status returns the current health [Status] based on the statuses of all
// registered [HealthChecker](s).
func (c *Checker) Status() Status { return c.status.Load() }

// Deprecated: Statuses is an alias of Details.
func (c *Checker) Statuses() map[string]Status { return c.Details() }

// Details returns a map of the statuses of all registered [HealthChecker](s).
func (c *Checker) Details() map[string]Status {
	c.mut.RLock()
	defer c.mut.RUnlock()
	return c.copyDetails()
}

func (c *Checker) copyDetails() map[string]Status {
	stats := make(map[string]Status, len(c.details))
	for k, v := range c.details {
		stats[k] = v
	}
	return stats
}

const panicNilHealthChecker = "healthcheck: HealthChecker should not be nil"

// Register a [HealthChecker] with the given name.
func (c *Checker) Register(name string, check HealthChecker) {
	if check == nil {
		panic(panicNilHealthChecker)
	}

	c.mut.Lock()
	defer c.mut.Unlock()
	c.register(name, check)
}

func (c *Checker) register(name string, check HealthChecker) {
	if c.checks == nil {
		c.checks = map[string]HealthChecker{name: check}
	} else {
		c.checks[name] = check
	}
}

// Unregister the [HealthChecker] with the given name.
func (c *Checker) Unregister(name string) {
	c.mut.Lock()
	defer c.mut.Unlock()

	if c.checks != nil {
		delete(c.checks, name)
	}
}

// CheckHealth triggers a health check for all registered [HealthChecker](s).
func (c *Checker) CheckHealth(ctx context.Context) Status {
	c.mut.RLock()
	if len(c.checks) == 0 {
		defer c.mut.RUnlock()
		c.setStatus(StatusHealthy)
		return StatusHealthy
	}

	c.mut.RUnlock()
	c.mut.Lock()
	defer c.mut.Unlock()

	if c.details == nil {
		c.details = make(map[string]Status, len(c.checks))
	}

	if c.Timeout > 0 {
		// add a timeout to the context if none is set
		if t, ok := ctx.Deadline(); !ok || c.Timeout < time.Until(t) {
			var cancelFn context.CancelFunc
			ctx, cancelFn = context.WithTimeout(ctx, c.Timeout)
			defer cancelFn()
		}
	}

	// check health status for each registered service
	if len(c.checks) == 1 || !c.Parallel {
		for name, hc := range c.checks {
			c.details[name] = hc.CheckHealth(ctx)
		}
	} else {
		var wg sync.WaitGroup
		wg.Add(len(c.checks))
		for name, hc := range c.checks {
			go func(name string, hc HealthChecker) {
				defer wg.Done()
				c.details[name] = hc.CheckHealth(ctx)
			}(name, hc)
		}
		wg.Wait()
	}

	result := StatusUnknown
	for _, stat := range c.details {
		result = Combine(result, stat)
		if result == StatusUnhealthy {
			break
		}
	}

	c.setStatus(result)
	return result
}

func (c *Checker) setStatus(stat Status) {
	if old := c.status.Swap(stat); old != stat {
		c.log.LogHealthChanged(stat, old, c.copyDetails())
	}
}
