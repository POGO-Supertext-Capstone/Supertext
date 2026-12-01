// Copyright (C) 2026 Jacob Hampton, Jamie Murphy, Tom Sharp, Lukas Werner
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package systemd

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

// fakeSystemd listens on a socket the way systemd does
// points NOTIFY_SOCKET at it, and returns the messages it receives
func fakeSystemd(t *testing.T) <-chan string {
	t.Helper()

	// a short folder name, because socket paths are limited to about 100
	// characters and t.TempDir() can be longer than that on macOS
	dir, err := os.MkdirTemp("", "sd")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })

	path := filepath.Join(dir, "notify.sock")
	conn, err := net.ListenUnixgram("unixgram", &net.UnixAddr{Name: path, Net: "unixgram"})
	if err != nil {
		// Windows has no unixgram sockets
		// systemd only exists on Linux, and these tests run there
		t.Skipf("cannot create a unixgram socket here: %s", err)
	}
	t.Cleanup(func() { conn.Close() })
	t.Setenv("NOTIFY_SOCKET", path)

	messages := make(chan string, 64)
	go func() {
		buf := make([]byte, 256)
		for {
			n, err := conn.Read(buf)
			if err != nil {
				return
			}
			messages <- string(buf[:n])
		}
	}()
	return messages
}

func receive(t *testing.T, messages <-chan string) string {
	t.Helper()
	select {
	case m := <-messages:
		return m
	case <-time.After(time.Second):
		t.Fatal("systemd received nothing")
		return ""
	}
}

func TestReadySendsReady(t *testing.T) {
	messages := fakeSystemd(t)
	Ready()
	if m := receive(t, messages); m != "READY=1" {
		t.Fatalf("got %q, want READY=1", m)
	}
}

func TestNothingHappensOutsideSystemd(t *testing.T) {
	t.Setenv("NOTIFY_SOCKET", "")
	t.Setenv("WATCHDOG_USEC", "")

	sent, err := notify("READY=1")
	if sent || err != nil {
		t.Fatalf("notify outside systemd: sent=%v err=%v, want false and no error", sent, err)
	}
	if d := WatchdogInterval(); d != 0 {
		t.Fatalf("WatchdogInterval outside systemd: got %s, want 0", d)
	}
}

func TestWatchdogIntervalIgnoresOtherProcesses(t *testing.T) {
	t.Setenv("WATCHDOG_USEC", "30000000")
	t.Setenv("WATCHDOG_PID", strconv.Itoa(os.Getpid()))
	if d := WatchdogInterval(); d != 30*time.Second {
		t.Fatalf("got %s, want 30s", d)
	}

	t.Setenv("WATCHDOG_PID", "1")
	if d := WatchdogInterval(); d != 0 {
		t.Fatalf("watchdog meant for PID 1: got %s, want 0", d)
	}
}

func TestWatchdogPingsOnlyWhileHealthy(t *testing.T) {
	messages := fakeSystemd(t)
	t.Setenv("WATCHDOG_USEC", "30000") // 30 ms, so the test runs quickly
	t.Setenv("WATCHDOG_PID", strconv.Itoa(os.Getpid()))

	var healthy atomic.Bool
	healthy.Store(true)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	StartWatchdog(ctx, func() error {
		if healthy.Load() {
			return nil
		}
		return errors.New("not healthy")
	})

	if m := receive(t, messages); m != "WATCHDOG=1" {
		t.Fatalf("got %q, want WATCHDOG=1", m)
	}

	// once the check fails, systemd must stop hearing from the server. the
	// sleep lets a ping that was already on its way arrive before the check
	healthy.Store(false)
	time.Sleep(200 * time.Millisecond)
	for len(messages) > 0 {
		<-messages
	}
	select {
	case m := <-messages:
		t.Fatalf("pinged systemd while unhealthy: %q", m)
	case <-time.After(100 * time.Millisecond):
	}
}
