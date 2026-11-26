// Package postgres implements, on PostgreSQL, the ports the application
// defines: one store per business concept, built on the code sqlc generates
// into sqlcgen from migrations/ and queries/.
//
// A store casts the generated model to the domain entity and translates
// driver errors into the application's or the domain's errors. Nothing
// outside this package imports sqlcgen or a pgx type.
package postgres
