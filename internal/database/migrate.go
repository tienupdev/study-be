package database

import (
	"database/sql"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"study-db/migrations"
)

// RunMigrations opens a short-lived connection and applies every embedded
// "*.up.sql" migration that has not yet been recorded in the schema_migrations
// table, then closes the connection. Each SQL statement within a migration file
// is executed individually because lib/pq only runs the first statement per
// Exec call.
func RunMigrations(host, port, user, password, dbName, sslMode string) error {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, dbName, sslMode,
	)
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return fmt.Errorf("open migration connection: %w", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		return fmt.Errorf("ping migration connection: %w", err)
	}

	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version    VARCHAR(255) NOT NULL PRIMARY KEY,
		applied_at TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`); err != nil {
		return fmt.Errorf("create schema_migrations table: %w", err)
	}

	entries, err := fs.ReadDir(migrations.UpMigrations, ".")
	if err != nil {
		return fmt.Errorf("read embedded migrations: %w", err)
	}

	var files []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".up.sql") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)

	for _, name := range files {
		version := strings.TrimSuffix(name, ".up.sql")
		applied, err := isApplied(db, version)
		if err != nil {
			return err
		}
		if applied {
			continue
		}

		content, err := migrations.UpMigrations.ReadFile(name)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", name, err)
		}

		if err := executeStatements(db, string(content)); err != nil {
			return fmt.Errorf("apply migration %s: %w", name, err)
		}
		if _, err := db.Exec(
			"INSERT INTO schema_migrations (version) VALUES ($1)", version,
		); err != nil {
			return fmt.Errorf("record migration %s: %w", name, err)
		}
	}
	return nil
}

// executeStatements splits a SQL script by semicolons and executes each
// non-empty statement individually. This is required because lib/pq only
// executes the first statement per Exec call.
func executeStatements(db *sql.DB, sqlScript string) error {
	statements := splitSQL(sqlScript)
	for _, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

// splitSQL splits a SQL script into individual statements at semicolons.
// Semicolons inside single-quoted strings are not treated as delimiters.
func splitSQL(sqlScript string) []string {
	var statements []string
	var current strings.Builder
	inSingleQuote := false

	for i := 0; i < len(sqlScript); i++ {
		ch := sqlScript[i]

		if inSingleQuote {
			current.WriteByte(ch)
			if ch == '\'' && i+1 < len(sqlScript) && sqlScript[i+1] == '\'' {
				current.WriteByte(sqlScript[i+1])
				i++ // skip escaped quote
			} else if ch == '\'' {
				inSingleQuote = false
			}
			continue
		}

		if ch == '\'' {
			inSingleQuote = true
			current.WriteByte(ch)
			continue
		}

		if ch == ';' {
			statements = append(statements, current.String())
			current.Reset()
			continue
		}

		current.WriteByte(ch)
	}

	if current.Len() > 0 {
		statements = append(statements, current.String())
	}

	return statements
}

func isApplied(db *sql.DB, version string) (bool, error) {
	var v string
	err := db.QueryRow(
		"SELECT version FROM schema_migrations WHERE version = $1", version,
	).Scan(&v)
	if err == nil {
		return true, nil
	}
	if err == sql.ErrNoRows {
		return false, nil
	}
	return false, fmt.Errorf("check migration %s: %w", version, err)
}
