package food

import (
	"context"
	"errors"
)

// ErrNotFound indicates that a food does not exist in the catalog.
var ErrNotFound = errors.New("food not found")

// FoodRepository defines catalog operations required by application use cases.
type FoodRepository interface {
	GetByID(ctx context.Context, id string) (Food, error)
	Search(ctx context.Context, search FoodSearch) (FoodPage, error)
	ListCategories(ctx context.Context) ([]string, error)
}
