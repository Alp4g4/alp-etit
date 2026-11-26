// Package views holds the layout, the pages, and the view models a handler's
// presenter builds for them. It imports neither internal/domain nor
// internal/application: a view model is already display-ready strings.
//
// Shared UI components (button, field, alert) live in views/components and
// are implemented once; a page assembles them but never restyles them.
package views
