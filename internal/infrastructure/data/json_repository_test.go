package data

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"nutrition-sauce-server/internal/domain/food"
)

func writeCatalog(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "food.json")
	require.NoError(t, os.WriteFile(path, []byte(body), 0600))
	return path
}

func TestJSONRepositoryLoadsQueriesAndPreservesNutrients(t *testing.T) {
	body := `{"foods":[
 {"id":"b","canonical_name":"Rice","category":"grain","nutrients":{"protein":{"label":"Protein","unit":"g","taco":7.0,"usda":null,"outros":0}}},
 {"id":"a","canonical_name":"Rice","category":"grain","nutrients":{"protein":{"label":"Protein","unit":"g","taco":null,"usda":8.0,"outros":null}}},
 {"id":"c","canonical_name":"Bean","category":"legume","nutrients":{}}
 ]}`
	repo, err := NewJSONRepository(writeCatalog(t, body))
	require.NoError(t, err)
	page, err := repo.Search(context.Background(), food.FoodSearch{Query: "RICE", Limit: 1})
	require.NoError(t, err)
	require.Equal(t, 2, page.Total)
	require.Equal(t, "a", page.Items[0].ID)
	item, err := repo.GetByID(context.Background(), "b")
	require.NoError(t, err)
	nutrient := item.Nutrients["protein"]
	require.NotNil(t, nutrient.TACO)
	require.Equal(t, 7.0, *nutrient.TACO)
	require.Nil(t, nutrient.USDA)
	require.NotNil(t, nutrient.Outros)
	require.Zero(t, *nutrient.Outros)
	categories, err := repo.ListCategories(context.Background())
	require.NoError(t, err)
	require.Equal(t, []string{"grain", "legume"}, categories)
}

func TestJSONRepositoryRejectsMissingAndMalformedCatalogs(t *testing.T) {
	_, err := NewJSONRepository(filepath.Join(t.TempDir(), "missing.json"))
	require.Error(t, err)
	for _, body := range []string{"{", `{}`, `{"foods":[{}]}`} {
		_, err := NewJSONRepository(writeCatalog(t, body))
		require.Error(t, err)
	}
}
