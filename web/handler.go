package web

import (
	"net/http"
)

// portal_url is the Supertext home page on the hotspot
// 10.42.0.1 is the address the hardware repo gives the Raspberry Pi
const portal_url = "http://10.42.0.1:8081/"

// V1_index serves the home page for "/" and redirects every other path that no
// other route handles to it
//
// The redirect is also what makes the captive portal work
// When a phone or laptop joins the hotspot it asks for a known page
// (/generate_204 on Android, /hotspot-detect.html on Apple devices, /connecttest.txt and /redirect
// on Windows), and the hotspot's DNS and firewall send that request here
// Getting a redirect instead of the expected answer makes the device show its
// "Sign in" prompt, which opens Supertext
func V1_index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Redirect(w, r, portal_url, http.StatusFound)
		return
	}

	http.ServeFile(w, r, "web/static/index.html")
}
