// Package usecases is the root of the application layer: what the
// application does, one intent at a time.
//
// It contains no code of its own. Each business concept gets its own
// sub-package here (for example internal/application/usecases/user), one
// file per use case, defining the use case, its input, the ports it needs,
// and the application errors it can return. A usecases package imports the
// domain and the ports it depends on, never infrastructure or delivery.
package usecases
