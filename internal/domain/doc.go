// Package domain is the root of the business layer: what the application
// is, independent of any database, framework, or transport.
//
// It contains no code of its own. Each business concept gets its own
// sub-package here (for example internal/domain/user), holding its entity,
// its value objects, its domain errors, and the rule methods on the entity.
// A domain package imports only the standard library and other domain
// packages.
package domain
