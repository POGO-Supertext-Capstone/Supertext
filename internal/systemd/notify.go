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
//
// Package systemd lets the server talk to systemd, which runs it on the Raspberry Pi
// with Type=notify in the service file
// systemd waits for Ready before it treats the service as started,
// and with WatchdogSec= it restarts the service when the watchdog pings stop.
//
// Outside systemd (go run, tests) NOTIFY_SOCKET is not set, and every
// function here does nothing
package systemd

import (
	"context"
	"log"
	"net"
	"os"
	"strconv"
	"time"
)

// notify sends one message to systemd's notification socket
// it returns false with no error when the program is not running under systemd
func notify(state string) (bool, error) {
	socket := os.Getenv("NOTIFY_SOCKET")
	if socket == "" {
		return false, nil
	}

	conn, err := net.DialUnix("unixgram", nil, &net.UnixAddr{Name: socket, Net: "unixgram"})
	if err != nil {
		return false, err
	}
	defer conn.Close()

	if _, err := conn.Write([]byte(state)); err != nil {
		return false, err
	}
	return true, nil
}

// Ready tells systemd that start-up is finished: the database is open and the
// server is listening
func Ready() {
	if _, err := notify("READY=1"); err != nil {
		log.Printf("systemd: could not report ready: %s", err)
	}
}

// WatchdogInterval returns how often systemd expects to hear from the server,
// or 0 when the service has no WatchdogSec=
// systemd passes the interval in WATCHDOG_USEC,
// and WATCHDOG_PID says which process it is meant for
func WatchdogInterval() time.Duration {
	if pid := os.Getenv("WATCHDOG_PID"); pid != "" && pid != strconv.Itoa(os.Getpid()) {
		return 0
	}

	usec, err := strconv.ParseInt(os.Getenv("WATCHDOG_USEC"), 10, 64)
	if err != nil || usec <= 0 {
		return 0
	}
	return time.Duration(usec) * time.Microsecond
}

// StartWatchdog pings systemd three times per watchdog interval, but only after check succeeds
// if the server is still running but can no longer do its job,
// the pings stop and systemd restarts it
// it does nothing when the service has no watchdog, and it stops when ctx is cancelled
func StartWatchdog(ctx context.Context, check func() error) {
	interval := WatchdogInterval()
	if interval <= 0 {
		return
	}

	go func() {
		ticker := time.NewTicker(interval / 3)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}

			if err := check(); err != nil {
				log.Printf("systemd: health check failed, skipping watchdog ping: %s", err)
				continue
			}
			if _, err := notify("WATCHDOG=1"); err != nil {
				log.Printf("systemd: watchdog ping failed: %s", err)
			}
		}
	}()
}
