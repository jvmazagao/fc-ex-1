package sqlite

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
)

type SQLite struct {
	db *sql.DB
}

func NewSQLite(dbPath string) (*SQLite, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}
	return &SQLite{db: db}, nil
}

func (s *SQLite) Close() error {
	return s.db.Close()
}

func (s *SQLite) InitTables(tables []string) error {
	for _, table := range tables {
		_, err := s.db.Exec(table)
		if err != nil {
			return err
		}
	}

	return nil
}

func (s *SQLite) Db() *sql.DB {
	return s.db
}
