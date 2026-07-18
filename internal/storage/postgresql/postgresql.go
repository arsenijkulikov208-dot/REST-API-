package postgresql

import (
	"database/sql"
	"fmt"
	"errors" 
	
	"url-shortener/internal/storage"

	"github.com/jackc/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type Storage struct {
	db *sql.DB
}

func New(storagePath string) (*Storage, error) {
	const op = "storage.postgresql.New"

	db, err := sql.Open("pgx", storagePath)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("%s: ping failed: %w", op, err)
	}

	return &Storage{db: db}, nil
}

func (s *Storage) Init() error {
	const op = "storage.postgresql.Init"

	stmt, err := s.db.Prepare(`
		CREATE TABLE IF NOT EXISTS url(
			id SERIAL PRIMARY KEY,
			alias TEXT NOT NULL UNIQUE,
			url TEXT NOT NULL
		);
	`)
	if err != nil {
		return fmt.Errorf("%s: prepare statement failed: %w", op, err)
	}
	defer stmt.Close()

	_, err = stmt.Exec()
	if err != nil {
		return fmt.Errorf("%s: execute table creation failed: %w", op, err)
	}

	_, err = s.db.Exec(`CREATE INDEX IF NOT EXISTS idx_alias ON url(alias);`)
	if err != nil {
		return fmt.Errorf("%s: create index failed: %w", op, err)
	}

	return nil
}

func (s *Storage) SaveURL(urlToSave string, alias string) (int64, error) {
	const op = "storage.postgresql.SaveURL"

	var id int64
	query := `INSERT INTO url(url, alias) VALUES($1, $2) RETURNING id`

	err := s.db.QueryRow(query, urlToSave, alias).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" { // Code 23505 — unique_violation in Postgres
				return 0, fmt.Errorf("%s: %w", op, storage.ErrURLExists)
			}
		}
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}

func (s *Storage) GetURL(alias string) (string, error){
	const op = "storage.posthresql.GetURL"

	stmt, err := s.db.Prepare(`SELECT url FROM url WHERE alias = $1`)
	if err != nil{
		return "", fmt.Errorf("%s: prepare statement failed: %w", op, err)
	}

	var resUSL string

	err =stmt.QueryRow(alias).Scan(&resUSL)
	if errors.Is(err, sql.ErrNoRows) {
		return "", storage.ErrNotFound
	}
	if err != nil{
		return "", fmt.Errorf("%s: execute query failed: %w", op, err)
	}

	return resUSL, nil
}

//func (s *Storage) DeleteURL(alias string) error {