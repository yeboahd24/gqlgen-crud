package graph

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require
// here.

import (
	"github.com/yeboahd24/gqlgen-crud/models"

	"github.com/yeboahd24/gqlgen-crud/graph/generated"
)

type Resolver struct {
	BookRepo *models.BookRepository
}

// Book returns generated.BookResolver implementation.
func (r *Resolver) Book() generated.BookResolver {
	return &bookResolver{r}
}
