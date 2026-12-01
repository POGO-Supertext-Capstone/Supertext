// Copyright (C) 2026 Jacob Hampton, Jamie Murphy, Lukas Werner, Tom Sharp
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

package web

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/POGO-Supertext-Capstone/Supertext/internal/database"
	"github.com/POGO-Supertext-Capstone/Supertext/internal/present"
)

// V1_View handles all requests for the
//
//	/v1/view endpoint. Returns the HTML page for the show
//
// viewer.
func V1_View(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "web/static/view.html")
}

// V1_Present_Get handles all requests for the
//
//	/v1/present endpoint. Returns the HTML page for the show
//
// presenter.
func V1_Present_Get(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "web/static/present.html")
}

// V1_Present_Post handles all POST requests coming through the
// /v1/present/* endpoints. Updates the current state of the show.
func V1_Present_Post(w http.ResponseWriter, r *http.Request) {
	sp := present.UseSlidePublisher(r)

	if strings.Contains(r.URL.Path, "/forward") {
		sp.Show = sp.Show + 1
	} else if strings.Contains(r.URL.Path, "/backward") {
		sp.Show = sp.Show - 1
	}

	sp.Notify(fmt.Sprintf("event: slideupdate\ndata: %d", sp.Show))

	fmt.Fprintf(w, "%d", sp.Show)
}

// V1_Slides handles all requests for the /v1/slides
// endpoint. Returns a structured response containing a show/slide body.
func V1_Slides(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	ds := database.UseDB(r)
	shows, err := ds.GetAllShows()
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// FIXME [sprint 4]: The show ID should be provided as a query/path parameter
	show, err := ds.GetShowJSON(shows[0])
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("HX-Trigger", "slides-loaded")
	fmt.Fprintf(w, "%s", show)
}

// V1_Stream handles all requests for the /v1/stream endpoint.
// Streams events to clients for real-time slide updates.
func V1_Stream(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming is not supported on this endpoint", http.StatusInternalServerError)
		return
	}

	sp := present.UseSlidePublisher(r)
	client := sp.Subscribe()

	defer sp.Unsubscribe(client)

	// Infinite-loop, waits for a message on the client channel or for the Request to have been
	// closed
	for {
		select {
		case <-r.Context().Done():
			return
		// When a message is received from the client, write it to the response and flush the buffer
		case msg := <-client:
			fmt.Fprintf(w, "%s\n\n", msg)
			flusher.Flush()
		}
	}
}
