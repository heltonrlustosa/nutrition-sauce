package food

import (
	"context"
	"errors"
	"fmt"
	"strings"

	domainfood "nutrition-sauce-server/internal/domain/food"
)

const (
	defaultSearchLimit = 20
	maxSearchLimit     = 100
)

// ErrInvalidSearch indicates that a catalog search contains invalid pagination.
var ErrInvalidSearch = errors.New("invalid food search")

// Catalog provides application operations for the food catalog.
type Catalog struct {
	repository domainfood.FoodRepository
}

// NewCatalog creates a catalog use case backed by repository.
func NewCatalog(repository domainfood.FoodRepository) *Catalog {
	return &Catalog{repository: repository}
}

// Search returns a page of foods matching the supplied filters.
func (c *Catalog) Search(ctx context.Context, search domainfood.FoodSearch) (domainfood.FoodPage, error) {
	if search.Limit < 0 || search.Limit > maxSearchLimit {
		return domainfood.FoodPage{}, fmt.Errorf("%w: limit must be between 1 and %d", ErrInvalidSearch, maxSearchLimit)
	}
	if search.Limit == 0 {
		search.Limit = defaultSearchLimit
	}
	if search.Offset < 0 {
		return domainfood.FoodPage{}, fmt.Errorf("%w: offset must be zero or greater", ErrInvalidSearch)
	}
	search.Query = strings.TrimSpace(search.Query)
	search.Category = strings.TrimSpace(search.Category)

	return c.repository.Search(ctx, search)
}

// GetByID returns the food with the given identifier.
func (c *Catalog) GetByID(ctx context.Context, id string) (domainfood.Food, error) {
	return c.repository.GetByID(ctx, id)
}

// ListCategories returns the categories present in the catalog.
func (c *Catalog) ListCategories(ctx context.Context) ([]string, error) {
	return c.repository.ListCategories(ctx)
}
