package views

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"fmt"
	"net/http"
	"time"
)

// StylesheetRoute is where the shell's document links its compiled Tailwind
// stylesheet and where the handler serves it. The appshell frame reads the
// same path through layout.PageProps.CSSPath (views/shell.go), so the link
// and the route move together.
const StylesheetRoute = "/app.css"

// appCSS is the compiled Tailwind stylesheet, built from css/app.css into
// static/app.css. The compiled bytes are committed; the flake's css-drift
// check fails when the entry or the scanned sources changed and the artifact
// was not rebuilt.
//
//go:embed static/app.css
var appCSS []byte

// stylesheet answers StylesheetRoute with the embedded stylesheet. The route
// carries no content hash, so the browser revalidates every time: no-cache
// with an ETag over the bytes, and 304 when the tag still matches.
func stylesheet(w http.ResponseWriter, r *http.Request) {
	sum := sha256.Sum256(appCSS)

	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("ETag", fmt.Sprintf(`"%x"`, sum))
	http.ServeContent(w, r, "app.css", time.Time{}, bytes.NewReader(appCSS))
}
