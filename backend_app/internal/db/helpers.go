package db

import "database/sql"

func nullStringValue(ns sql.NullString) interface{} {
	if !ns.Valid {
		return nil
	}
	return ns.String
}
