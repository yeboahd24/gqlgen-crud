package graph

import (
	"context"
	"fmt"
	"strconv"

	"github.com/yeboahd24/gqlgen-crud/graph/generated"
	"github.com/yeboahd24/gqlgen-crud/graph/model"
	"github.com/yeboahd24/gqlgen-crud/models"
	"github.com/yeboahd24/gqlgen-crud/validation"
)

// Manually created resolvers

type mutationResolver struct{ *Resolver }

// CreateBook is the resolver for the createBook field.
func (r *mutationResolver) CreateBook(ctx context.Context, input model.CreateBookInput) (*models.Book, error) {
	// Sanitize inputs
	title := validation.SanitizeString(input.Title)
	author := validation.SanitizeString(input.Author)

	// Validate
	if err := validation.ValidateBookInput(validation.BookInput{
		Title:         title,
		Author:        author,
		PublishedYear: input.PublishedYear,
	}); err != nil {
		return nil, err
	}

	// Create book
	book, err := r.BookRepo.Create(title, author, input.PublishedYear)
	if err != nil {
		return nil, fmt.Errorf("failed to create book: %w", err)
	}

	return book, nil
}

// UpdateBook is the resolver for the updateBook field.
func (r *mutationResolver) UpdateBook(ctx context.Context, id string, input model.UpdateBookInput) (*models.Book, error) {
	// Validate ID
	if err := validation.ValidateID(id); err != nil {
		return nil, err
	}

	bookID, err := strconv.Atoi(id)
	if err != nil {
		return nil, fmt.Errorf("invalid id format: %w", err)
	}

	// Sanitize inputs
	title := validation.SanitizeString(input.Title)
	author := validation.SanitizeString(input.Author)

	// Validate
	if err := validation.ValidateBookInput(validation.BookInput{
		Title:         title,
		Author:        author,
		PublishedYear: input.PublishedYear,
	}); err != nil {
		return nil, err
	}

	// Update book
	book, err := r.BookRepo.Update(bookID, title, author, input.PublishedYear)
	if err != nil {
		return nil, fmt.Errorf("failed to update book: %w", err)
	}

	if book == nil {
		return nil, fmt.Errorf("book with id %s not found", id)
	}

	return book, nil
}

// DeleteBook is the resolver for the deleteBook field.
func (r *mutationResolver) DeleteBook(ctx context.Context, id string) (bool, error) {
	// Validate ID
	if err := validation.ValidateID(id); err != nil {
		return false, err
	}

	bookID, err := strconv.Atoi(id)
	if err != nil {
		return false, fmt.Errorf("invalid id format: %w", err)
	}

	// Delete book
	deleted, err := r.BookRepo.Delete(bookID)
	if err != nil {
		return false, fmt.Errorf("failed to delete book: %w", err)
	}

	if !deleted {
		return false, fmt.Errorf("book with id %s not found", id)
	}

	return true, nil
}

func (r *Resolver) Mutation() generated.MutationResolver {
	return &mutationResolver{r}
}
