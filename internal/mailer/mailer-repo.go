package mailer

import (
	"database/sql"
	"fmt"
	"strings"
	"readwise-go/internal/types"
)

type Store struct {
	db *sql.DB
}

type Storage interface {
	CreateBook(types.Book) error
	CreateHighlights([]types.Highlight) error
	GetBookByISBN(string) (*types.Book, error)
	GetRandomHighlights(limit, userId int) ([]*types.Highlight, error)
	GetUsers() ([]*types.User, error)
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) CreateBook(b types.Book) error {
	_, err := s.db.Exec(`
		INSERT INTO books (isbn, title, authors) 
		VALUES ($1, $2, $3)
	`, b.ISBN, b.Title, b.Authors)

	if err != nil {
		return err
	}

	return nil
}

func (s *Store) CreateHighlights(hs []types.Highlight) error {
	values := []interface{}{}

	query := "INSERT INTO highlights (text, location, note, userId, bookId) VALUES "
	for i, h := range hs {
		base := i*5 + 1
		query += fmt.Sprintf("($%d, $%d, $%d, $%d, $%d),", base, base+1, base+2, base+3, base+4)
		values = append(values, h.Text, h.Location, h.Note, h.UserID, h.BookID)
	}

	query = strings.TrimSuffix(query, ",")

	_, err := s.db.Exec(query, values...)
	if err != nil {
		return err
	}

	return nil
}

func (s *Store) GetBookByISBN(isbn string) (*types.Book, error) {
	rows, err := s.db.Query(`
		SELECT * FROM books WHERE isbn = $1
	`, isbn)
	if err != nil {
		return nil, err
	}

	book := new(types.Book)
	for rows.Next() {
		if err := rows.Scan(&book.ISBN, &book.Title, &book.Authors, &book.CreatedAt); err != nil {
			return nil, err
		}
	}

	if book.ISBN == "" {
		return nil, fmt.Errorf("book not found")
	}

	return book, nil
}

func (s *Store) GetUsers() ([]*types.User, error) {
	rows, err := s.db.Query("SELECT * FROM users")
	if err != nil {
		return nil, err
	}

	users := make([]*types.User, 0)
	for rows.Next() {
		u := new(types.User)

		if err := rows.Scan(
			&u.ID,
			&u.Email,
			&u.FirstName,
			&u.LastName,
			&u.CreatedAt,
		); err != nil {
			return nil, err
		}

		users = append(users, u)
	}

	return users, nil
}

func (s *Store) GetRandomHighlights(n, userID int) ([]*types.Highlight, error) {
	rows, err := s.db.Query("SELECT * FROM highlights WHERE userId = $1 ORDER BY RANDOM() LIMIT $2", userID, n)
	if err != nil {
		return nil, err
	}

	var highlights []*types.Highlight
	for rows.Next() {
		h := new(types.Highlight)

		if err := rows.Scan(
			&h.ID,
			&h.Text,
			&h.Location,
			&h.Note,
			&h.UserID,
			&h.BookID,
			&h.CreatedAt,
		); err != nil {
			return nil, err
		}

		highlights = append(highlights, h)
	}

	return highlights, nil
}