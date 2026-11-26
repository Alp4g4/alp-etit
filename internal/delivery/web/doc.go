// Package web is the server-rendered delivery mechanism: router.go wires the
// routes and CSRF protection, render.go holds the shared render/redirect/
// renderError plumbing, and one handler per business concept calls its use
// cases and renders a page or an htmx fragment from static/ and views/.
//
// A handler imports the application (use cases, inputs, application errors)
// and the domain. It never imports infrastructure directly.
package web
