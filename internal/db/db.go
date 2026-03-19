package db

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/url"
	"strings"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jackc/pgx/v5/pgconn"
)

type PostgresStorage struct {
	db *sql.DB
}

func NewPostgresStorage(dsn string) *PostgresStorage {
	targetDB, parseErr := dbNameFromDSN(dsn)
	if parseErr != nil {
		log.Fatal(parseErr)
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal(err)
	}

	if pingErr := db.Ping(); pingErr != nil {
		// If the target database doesn't exist, create it by connecting to a "system" DB first.
		var pgErr *pgconn.PgError
		if errors.As(pingErr, &pgErr) && pgErr.SQLState() == "3D000" {
			if err := createDatabaseIfMissing(dsn, targetDB); err != nil {
				log.Fatal(err)
			}

			// Retry connection after creating the database.
			if err := db.Close(); err != nil {
				log.Println("warning: failed to close failed connection:", err)
			}
			db, err = sql.Open("pgx", dsn)
			if err != nil {
				log.Fatal(err)
			}

			if retryPingErr := db.Ping(); retryPingErr != nil {
				log.Fatal(retryPingErr)
			}
		} else {
			log.Fatal(pingErr)
		}
	}

	fmt.Println("Connected!")
	return &PostgresStorage{db: db}
}

func (s *PostgresStorage) Init() (*sql.DB, error) {
	// initialize the tables
	if err := s.createUsersTable(); err != nil {
		return nil, err
	}

	if err := s.createBooksTable(); err != nil {
		return nil, err
	}

	if err := s.createHighlightsTable(); err != nil {
		return nil, err
	}

	return s.db, nil
}

func (s *PostgresStorage) createUsersTable() error {
	_, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER GENERATED ALWAYS AS IDENTITY,
			email VARCHAR(255) NOT NULL,
			firstName VARCHAR(255) NOT NULL,
			lastName VARCHAR(255) NOT NULL,
			createdAt TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

			PRIMARY KEY (id),
			UNIQUE (email)
		);
	`)

	return err

}

func (s *PostgresStorage) createBooksTable() error {
	_, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS books (
			isbn VARCHAR(255) NOT NULL,
			title VARCHAR(255) NOT NULL,
			authors VARCHAR(255) NOT NULL,
			createdAt TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

			PRIMARY KEY (isbn),
			UNIQUE (isbn)
		);
	`)

	return err
}

func (s *PostgresStorage) createHighlightsTable() error {
	_, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS highlights (
			id INTEGER GENERATED ALWAYS AS IDENTITY,
			text TEXT,
			location VARCHAR(255) NOT NULL,
			note TEXT,
			userId INTEGER NOT NULL,
			bookId VARCHAR(255) NOT NULL,
			createdAt TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

			PRIMARY KEY (id),
			FOREIGN KEY (userId) REFERENCES users(id),
			FOREIGN KEY (bookId) REFERENCES books(isbn)
		);
	`)

	return err
}

func dbNameFromDSN(dsn string) (string, error) {
	u, err := url.Parse(dsn)
	if err != nil {
		return "", err
	}

	// Typical DSN: postgres://user:pass@host:5432/dbname?sslmode=disable
	dbName := strings.TrimPrefix(u.Path, "/")
	return dbName, nil
}

func setDatabaseInDSN(dsn, newDB string) (string, error) {
	u, err := url.Parse(dsn)
	if err != nil {
		return "", err
	}
	u.Path = "/" + newDB
	return u.String(), nil
}

func quoteIdentifier(ident string) string {
	// Safe-ish quoting for simple identifiers; we escape embedded quotes.
	return `"` + strings.ReplaceAll(ident, `"`, `""`) + `"`
}

func createDatabaseIfMissing(dsn, targetDB string) error {
	// Try to connect to a known system DB. "postgres" exists on most installs.
	systemDSN, err := setDatabaseInDSN(dsn, "postgres")
	if err != nil {
		return err
	}

	adminDB, err := sql.Open("pgx", systemDSN)
	if err != nil {
		return err
	}
	defer adminDB.Close()

	if err := adminDB.Ping(); err != nil {
		// Fallback: some setups might not allow connecting to "postgres" but template1 is always present.
		systemDSN, err = setDatabaseInDSN(dsn, "template1")
		if err != nil {
			return err
		}
		adminDB, err = sql.Open("pgx", systemDSN)
		if err != nil {
			return err
		}
		defer adminDB.Close()

		if err := adminDB.Ping(); err != nil {
			return err
		}
	}

	var exists bool
	if err := adminDB.QueryRow(
		"SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)",
		targetDB,
	).Scan(&exists); err != nil {
		return err
	}

	if exists {
		return nil
	}

	_, err = adminDB.Exec(fmt.Sprintf("CREATE DATABASE %s", quoteIdentifier(targetDB)))
	return err
}