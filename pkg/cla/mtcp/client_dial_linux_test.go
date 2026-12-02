// SPDX-FileCopyrightText: 2026 Catalina Pineda Posada
//
// SPDX-License-Identifier: GPL-3.0-or-later

//go:build linux

package mtcp

import (
	"net"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func dialledUserTimeout(t *testing.T) int {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	conn, err := dial(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	rawConn, err := conn.(*net.TCPConn).SyscallConn()
	if err != nil {
		t.Fatal(err)
	}
	var value int
	var optErr error
	if err := rawConn.Control(func(fd uintptr) {
		value, optErr = unix.GetsockoptInt(int(fd), unix.IPPROTO_TCP, unix.TCP_USER_TIMEOUT)
	}); err != nil {
		t.Fatal(err)
	}
	if optErr != nil {
		t.Fatal(optErr)
	}
	return value
}

func TestDialSetsTheConfiguredUserTimeout(t *testing.T) {
	t.Cleanup(func() { _ = SetUserTimeout(DefaultUserTimeout) })

	if got := dialledUserTimeout(t); got != 2000 {
		t.Fatalf("default TCP_USER_TIMEOUT is %d ms, expected 2000", got)
	}
	if err := SetUserTimeout(10 * time.Second); err != nil {
		t.Fatal(err)
	}
	if got := dialledUserTimeout(t); got != 10000 {
		t.Fatalf("TCP_USER_TIMEOUT is %d ms, expected 10000", got)
	}
}
