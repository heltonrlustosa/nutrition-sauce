package food

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	domainfood "nutrition-sauce-server/internal/domain/food"
)

type fakeRepository struct {
	search     domainfood.FoodSearch
	page       domainfood.FoodPage
	item       domainfood.Food
	categories []string
	err        error
}

func (f *fakeRepository) Search(_ context.Context, s domainfood.FoodSearch) (domainfood.FoodPage, error) {
	f.search = s
	return f.page, f.err
}
func (f *fakeRepository) GetByID(_ context.Context, id string) (domainfood.Food, error) {
	if f.err != nil {
		return domainfood.Food{}, f.err
	}
	return f.item, nil
}
func (f *fakeRepository) ListCategories(context.Context) ([]string, error) {
	return f.categories, f.err
}

func TestCatalogSearchDefaultsAndTrimsFilters(t *testing.T) {
	repo := &fakeRepository{page: domainfood.FoodPage{Total: 1}}
	got, err := NewCatalog(repo).Search(context.Background(), domainfood.FoodSearch{Query: " rice ", Category: " grains "})
	require.NoError(t, err)
	require.Equal(t, 20, repo.search.Limit)
	require.Equal(t, "rice", repo.search.Query)
	require.Equal(t, "grains", repo.search.Category)
	require.Equal(t, repo.page, got)
}

func TestCatalogSearchRejectsInvalidPagination(t *testing.T) {
	for _, s := range []domainfood.FoodSearch{{Limit: -1}, {Limit: 101}, {Offset: -1}} {
		_, err := NewCatalog(&fakeRepository{}).Search(context.Background(), s)
		require.ErrorIs(t, err, ErrInvalidSearch)
	}
}

func TestCatalogPassesThroughNutrientsAndErrors(t *testing.T) {
	zero := 0.0
	item := domainfood.Food{ID: "rice", Nutrients: domainfood.Nutrients{"protein": {Label: "Protein", Unit: "g", TACO: &zero, USDA: nil}}}
	repo := &fakeRepository{item: item}
	got, err := NewCatalog(repo).GetByID(context.Background(), "rice")
	require.NoError(t, err)
	require.Equal(t, item, got)
	repo.err = domainfood.ErrNotFound
	_, err = NewCatalog(repo).GetByID(context.Background(), "missing")
	require.ErrorIs(t, err, domainfood.ErrNotFound)
	repo.err = errors.New("storage")
	_, err = NewCatalog(repo).ListCategories(context.Background())
	require.EqualError(t, err, "storage")
}
