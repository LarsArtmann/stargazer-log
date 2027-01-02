package views_test

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/LarsArtmann/stargazer-log/internal/routing/routingtest"
	"github.com/LarsArtmann/stargazer-log/views"
)

// TestMount_ServesTheCompiledStylesheet is the render-verify of the shell's
// styling: the document links the stylesheet, the link answers with CSS
// (never the HTML fallback), the bytes carry the classes the shell and its
// components render, and a repeat request revalidates to 304.
func TestMount_ServesTheCompiledStylesheet(t *testing.T) {
	t.Parallel()

	registrar := routingtest.New()
	views.Mount(registrar, serviceName, "test", &fixtureCensus{snapshot: testSnapshot(), authed: true})
	mux := registrar.Mux

	page := httptest.NewRecorder()
	mux.ServeHTTP(page, newRootRequest(t, "/"))

	link := regexp.MustCompile(`<link rel="stylesheet" href="([^"]+)">`).FindStringSubmatch(page.Body.String())
	if link == nil {
		t.Fatalf("GET / carries no stylesheet link; head:\n%s", documentHead(page.Body.String()))
	}

	if link[1] != views.StylesheetRoute {
		t.Fatalf("the stylesheet link points at %q, want %q", link[1], views.StylesheetRoute)
	}

	served := httptest.NewRecorder()
	mux.ServeHTTP(served, newRootRequest(t, link[1]))

	if served.Code != http.StatusOK {
		t.Fatalf("GET %s status = %d, want %d", link[1], served.Code, http.StatusOK)
	}

	if got := served.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/css") {
		t.Fatalf("GET %s Content-Type = %q, want text/css", link[1], got)
	}

	if got := served.Header().Get("Cache-Control"); got != "no-cache" {
		t.Errorf("GET %s Cache-Control = %q, want %q", link[1], got, "no-cache")
	}

	etag := served.Header().Get("ETag")
	if etag == "" {
		t.Error("GET /app.css answers no ETag; the unhashed URL could not revalidate")
	}

	// One class from appshell's built-in card, one from templ-components,
	// one from the service's own brand template, and the dark variant.
	for _, want := range []string{".min-h-48", ".sr-only", `.gap-2\.5`, ".text-gray-900", ".dark"} {
		if !strings.Contains(served.Body.String(), want) {
			t.Errorf("the compiled stylesheet is missing class %q", want)
		}
	}

	if etag == "" {
		return
	}

	revalidate := newRootRequest(t, link[1])
	revalidate.Header.Set("If-None-Match", etag)
	again := httptest.NewRecorder()
	mux.ServeHTTP(again, revalidate)

	if again.Code != http.StatusNotModified {
		t.Errorf("GET %s with If-None-Match = %d, want %d", link[1], again.Code, http.StatusNotModified)
	}
}
