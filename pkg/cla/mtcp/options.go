// SPDX-FileCopyrightText: 2026 Catalina Pineda Posada
//
// SPDX-License-Identifier: GPL-3.0-or-later

package mtcp

import (
	"fmt"
	"math"
	"sync/atomic"
	"time"
)

// DefaultUserTimeout is the TCP_USER_TIMEOUT MTCP clients set on Linux unless
// SetUserTimeout is called.
const DefaultUserTimeout = 2 * time.Second

var userTimeout atomic.Int64

func init() {
	userTimeout.Store(int64(DefaultUserTimeout))
}

// SetUserTimeout sets the TCP_USER_TIMEOUT of MTCP client connections dialled
// from now on: how long sent data may stay unacknowledged before the kernel
// drops the connection. A bundle still in the send buffer when that happens has
// already been reported as sent, so a short timeout loses the bundles written
// during the first part of a silent link loss, and a longer one keeps the
// connection, and those bundles, through short silent losses. Zero leaves the
// operating system's default. It has an effect on Linux only.
func SetUserTimeout(timeout time.Duration) error {
	if timeout < 0 {
		return fmt.Errorf("MTCP user timeout must not be negative, got %v", timeout)
	}
	if timeout.Milliseconds() > math.MaxInt32 {
		return fmt.Errorf("MTCP user timeout %v is too large", timeout)
	}
	userTimeout.Store(int64(timeout))
	return nil
}

// UserTimeout returns the TCP_USER_TIMEOUT used for new MTCP client connections.
func UserTimeout() time.Duration {
	return time.Duration(userTimeout.Load())
}
