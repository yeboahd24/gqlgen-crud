package models

import (
	"database/sql"
	"fmt"
	"time"
)

type Book struct {
	ID            int       `json:"id"`
	Title         string    `json:"title"`
	Author        string    `json:"author"`
	PublishedYear int       `json:"publishedYear"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

type BookRepository struct {
	db *sql.DB
}

func NewBookRepository(db *sql.DB) *BookRepository {
	return &BookRepository{db: db}
}

func (r *BookRepository) GetAll() ([]*Book, error) {
	query := `
        SELECT id, title, author, published_year, created_at, updated_at 
        FROM books 
        ORDER BY id DESC
    `

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query books: %w", err)
	}
	defer rows.Close()

	var books []*Book
	for rows.Next() {
		book := &Book{}
		err := rows.Scan(
			&book.ID,
			&book.Title,
			&book.Author,
			&book.PublishedYear,
			&book.CreatedAt,
			&book.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan book: %w", err)
		}
		books = append(books, book)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return books, nil
}

func (r *BookRepository) GetByID(id int) (*Book, error) {
	query := `
        SELECT id, title, author, published_year, created_at, updated_at 
        FROM books 
        WHERE id = $1
    `

	book := &Book{}
	err := r.db.QueryRow(query, id).Scan(
		&book.ID,
		&book.Title,
		&book.Author,
		&book.PublishedYear,
		&book.CreatedAt,
		&book.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to query book: %w", err)
	}

	return book, nil
}

func (r *BookRepository) Create(title, author string, publishedYear int) (*Book, error) {
	query := `
        INSERT INTO books (title, author, published_year, updated_at) 
        VALUES ($1, $2, $3, CURRENT_TIMESTAMP) 
        RETURNING id, title, author, published_year, created_at, updated_at
    `

	book := &Book{}
	err := r.db.QueryRow(query, title, author, publishedYear).Scan(
		&book.ID,
		&book.Title,
		&book.Author,
		&book.PublishedYear,
		&book.CreatedAt,
		&book.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create book: %w", err)
	}

	return book, nil
}

func (r *BookRepository) Update(id int, title, author string, publishedYear int) (*Book, error) {
	query := `
        UPDATE books 
        SET title = $1, author = $2, published_year = $3, updated_at = CURRENT_TIMESTAMP 
        WHERE id = $4 
        RETURNING id, title, author, published_year, created_at, updated_at
    `

	book := &Book{}
	err := r.db.QueryRow(query, title, author, publishedYear, id).Scan(
		&book.ID,
		&book.Title,
		&book.Author,
		&book.PublishedYear,
		&book.CreatedAt,
		&book.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to update book: %w", err)
	}

	return book, nil
}

func (r *BookRepository) Delete(id int) (bool, error) {
	query := `DELETE FROM books WHERE id = $1`

	result, err := r.db.Exec(query, id)
	if err != nil {
		return false, fmt.Errorf("failed to delete book: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("failed to get rows affected: %w", err)
	}

	return rowsAffected > 0, nil
}
