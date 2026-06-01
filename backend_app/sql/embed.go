package dbschema

import _ "embed"

// Schema is PostgreSQL DDL applied at server startup (CREATE TABLE IF NOT EXISTS).
//
//go:embed schema.sql
var Schema string
