package database

import (
	"database/sql"
	_ "embed"
	"fmt"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

type Database struct {
	Conn *sql.DB
}

func GetDB() (*Database, error) {
	conn, err := sql.Open(
		"sqlite",
		"file:forum.db?_pragma=foreign_keys(1)")

	if err != nil {
		return nil, err
	}

	if err := conn.Ping(); err != nil {
		conn.Close()
		return nil, err
	}

	if err := Migrate(conn); err != nil {
		conn.Close()
		return nil, fmt.Errorf("apply schema: %w", err)
	}

	return &Database{Conn: conn}, nil
}
