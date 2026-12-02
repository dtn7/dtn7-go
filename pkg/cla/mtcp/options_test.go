// SPDX-FileCopyrightText: 2026 Catalina Pineda Posada
//
// SPDX-License-Identifier: GPL-3.0-or-later

package mtcp

import (
	"testing"
	"time"
)

func TestSetUserTimeout(t *testing.T) {
	t.Cleanup(func() { _ = SetUserTimeout(DefaultUserTimeout) })

	if UserTimeout() != DefaultUserTimeout {
		t.Fatalf("default user timeout is %v, expected %v", UserTimeout(), DefaultUserTimeout)
	}
	for _, timeout := range []time.Duration{0, 500 * time.Millisecond, 30 * time.Second} {
		if err := SetUserTimeout(timeout); err != nil {
			t.Fatalf("SetUserTimeout(%v): %v", timeout, err)
		}
		if UserTimeout() != timeout {
			t.Fatalf("user timeout is %v after setting %v", UserTimeout(), timeout)
		}
	}
	for _, timeout := range []time.Duration{-time.Second, 1000 * time.Hour} {
		if err := SetUserTimeout(timeout); err == nil {
			t.Fatalf("SetUserTimeout(%v) was accepted", timeout)
		}
	}
}
