package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// phones and laptops find the hotspot's sign-in page by asking for a known
// page and getting a redirect back
// if V1_index ever answered these with a 404 or an empty page,
// no device would show its "Sign in" prompt
func TestV1IndexRedirectsToPortal(t *testing.T) {
	paths := []string{
		"/generate_204",        // Android
		"/hotspot-detect.html", // Apple
		"/connecttest.txt",     // Windows
		"/redirect",            // Windows, after its check fails
		"/some/other/page",
	}
	for _, path := range paths {
		rec := httptest.NewRecorder()
		V1_index(rec, httptest.NewRequest(http.MethodGet, "http://connectivitycheck.gstatic.com"+path, nil))

		if rec.Code != http.StatusFound || rec.Header().Get("Location") != portal_url {
			t.Errorf("GET %s: got %d to %q, want %d to %q",
				path, rec.Code, rec.Header().Get("Location"), http.StatusFound, portal_url)
		}
	}
}

// the server runs from the repo folder, where web/static is
func TestV1IndexServesHomePage(t *testing.T) {
	t.Chdir("..")

	rec := httptest.NewRecorder()
	V1_index(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /: got %d, want %d", rec.Code, http.StatusOK)
	}
}
