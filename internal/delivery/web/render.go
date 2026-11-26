package web

import (
	"bytes"
	"log/slog"
	"net/http"

	"github.com/a-h/templ"

	"github.com/Alp4g4/alp-etit/internal/delivery/web/views"
	"github.com/Alp4g4/alp-etit/internal/delivery/web/views/components"
)

// isHTMX reports whether htmx sent the request and expects a fragment.
// A history restore asks for the full page, so it is not one.
func isHTMX(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true" && r.Header.Get("HX-History-Restore-Request") != "true"
}

// render writes the fragment to htmx and the full page otherwise. The page embeds
// the same fragment, so the two never drift apart.
func render(w http.ResponseWriter, r *http.Request, status int, page, fragment templ.Component) {
	c := page
	if isHTMX(r) {
		c = fragment
	}

	// Render into a buffer first: a failure mid-render can still become a 500.
	var buf bytes.Buffer
	if err := c.Render(r.Context(), &buf); err != nil {
		slog.Error("rendering", "path", r.URL.Path, "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Add("Vary", "HX-Request")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
}

// redirect ends a successful request: htmx follows HX-Redirect, a browser
// without JavaScript follows the 303.
func redirect(w http.ResponseWriter, r *http.Request, url string) {
	if isHTMX(r) {
		w.Header().Set("HX-Redirect", url)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	http.Redirect(w, r, url, http.StatusSeeOther)
}

// renderError shows an error the page cannot handle in place: in the alerts
// region for htmx, as a full error page otherwise.
func renderError(w http.ResponseWriter, r *http.Request, status int, message string) {
	if isHTMX(r) {
		w.Header().Set("HX-Retarget", "#alerts")
		w.Header().Set("HX-Reswap", "innerHTML")
	}
	render(w, r, status, views.ErrorPage(message), components.Alert(components.AlertDanger, message))
}
