// Package config centralises runtime configuration read from the environment.
package config

import "os"

// DefaultDSN points at the local development database brought up by the docker
// compose stack.
const DefaultDSN = "postgres://msh:msh@localhost:5432/msh?sslmode=disable"

// DSN returns the PostgreSQL connection string, honouring DATABASE_URL when set.
func DSN() string {
	if v := os.Getenv("DATABASE_URL"); v != "" {
		return v
	}
	return DefaultDSN
}

// Getenv returns the value of key or the supplied fallback when unset.
func Getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
