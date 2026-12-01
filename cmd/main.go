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

package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/POGO-Supertext-Capstone/Supertext/internal/database"
	"github.com/POGO-Supertext-Capstone/Supertext/internal/systemd"
	"github.com/POGO-Supertext-Capstone/Supertext/web"
	"github.com/joho/godotenv"
)

func health_check(ds *database.DataStore) error {
	if _, err := ds.GetVersion(); err != nil {
		return fmt.Errorf("databse: %w", err)
	}

	client := http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get("http://127.0.0.1" + listenAddr + "/")
	if err != nil {
		return fmt.Errorf("home page: %w", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("home page: %s", resp.Status)
	}
	return nil
}

// listenAddr is where the server accepts connections
// On the Raspberry Pi the firewall also sends the hotspot's port 80 traffic here
const listenAddr = ":8081"

func main() {
	err := godotenv.Load()
	if err != nil && !os.IsNotExist(err) {
		log.Fatalf("Error loading .env file: %s", err)
	}
	_, devMode := os.LookupEnv("DEV")

	ds, err := database.Open()
	if err != nil {
		log.Fatalf("Failed to open DataStore: %s", err)
	}
	defer ds.Close()

	// "/" also answers the connectivity checks that phones and laptops make
	// when they join the hotspot, see web.V1_index
	http.Handle("/", database.HandlerFunc(ds, web.V1_index))
	http.Handle("GET /v1/upload", database.HandlerFunc(ds, web.V1_upload_get))
	http.Handle("POST /v1/upload", database.HandlerFunc(ds, web.V1_upload_post))

	http.Handle("/web/", web.StaticHandler(devMode))

	// open the port before telling systemd the server is ready, so "ready"
	// means requests can actually be answered
	listener, err := net.Listen("tcp", listenAddr)
	if err != nil {
		log.Fatalf("Failed to listen on %s: %s", listenAddr, err)
	}
	systemd.Ready()
	systemd.StartWatchdog(context.Background(), func() error { return health_check(ds) })

	log.Fatal(http.Serve(listener, nil))
}
