package data

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"nutrition-sauce-server/internal/domain/food"
)

func writeFoodFixture(t *testing.T, foods []food.Food) string {
	t.Helper()
	content, err := json.Marshal(struct {
		Foods []food.Food `json:"foods"`
	}{Foods: foods})
	require.NoError(t, err)

	path := filepath.Join(t.TempDir(), "food.json")
	require.NoError(t, os.WriteFile(path, content, 0o600))
	return path
}

func sampleFood(id, name, category string) food.Food {
	alternativeNames := []string{}
	if name == "Rice" {
		alternativeNames = []string{"brown rice"}
	}
	zero := 0.0
	value := 12.5
	return food.Food{
		ID:               id,
		CanonicalName:    name,
		AlternativeNames: alternativeNames,
		Category:         category,
		Tags:             []string{"whole-grain"},
		AllergenInfo:     []string{},
		Names:            food.Names{"pt-BR": "arroz"},
		Nutrients: food.Nutrients{
			"protein": {
				Label:  "Protein",
				Unit:   "g",
				TACO:   &value,
				USDA:   nil,
				Outros: &zero,
			},
		},
	}
}

func TestJSONRepositorySearchIsStableAndMatchesLocalizedNames(t *testing.T) {
	repository, err := NewJSONRepository(writeFoodFixture(t, []food.Food{
		sampleFood("rice-b", "Rice", "grain"),
		sampleFood("rice-a", "Rice", "grain"),
		sampleFood("bean", "Bean", "legume"),
	}))
	require.NoError(t, err)

	page, err := repository.Search(context.Background(), food.FoodSearch{
		Query: "RICE",
		Limit: 1,
	})
	require.NoError(t, err)
	require.Equal(t, 2, page.Total)
	require.Equal(t, "rice-a", page.Items[0].ID)

	next, err := repository.Search(context.Background(), food.FoodSearch{
		Query:  "brown",
		Limit:  1,
		Offset: 1,
	})
	require.NoError(t, err)
	require.Equal(t, 2, next.Total)
	require.Equal(t, "rice-b", next.Items[0].ID)

	localized, err := repository.Search(context.Background(), food.FoodSearch{
		Query:    "arroz",
		Category: "grain",
		Limit:    10,
	})
	require.NoError(t, err)
	require.Equal(t, 2, localized.Total)
	require.Len(t, localized.Items, 2)
}

func TestJSONRepositoryPreservesNutrientsAndReturnsCopies(t *testing.T) {
	repository, err := NewJSONRepository(writeFoodFixture(t, []food.Food{
		sampleFood("rice", "Rice", "grain"),
	}))
	require.NoError(t, err)

	item, err := repository.GetByID(context.Background(), "rice")
	require.NoError(t, err)
	nutrient := item.Nutrients["protein"]
	require.NotNil(t, nutrient.TACO)
	require.Equal(t, 12.5, *nutrient.TACO)
	require.Nil(t, nutrient.USDA)
	require.NotNil(t, nutrient.Outros)
	require.Zero(t, *nutrient.Outros)

	*nutrient.TACO = 99
	item.Nutrients["new"] = food.NutrientValue{Label: "New", Unit: "g"}
	item.Names["pt-BR"] = "changed"
	item.Tags[0] = "changed"

	again, err := repository.GetByID(context.Background(), "rice")
	require.NoError(t, err)
	require.Equal(t, 12.5, *again.Nutrients["protein"].TACO)
	require.NotContains(t, again.Nutrients, "new")
	require.Equal(t, "arroz", again.Names["pt-BR"])
	require.Equal(t, "whole-grain", again.Tags[0])
}

func TestJSONRepositoryMissingInvalidAndNotFound(t *testing.T) {
	_, err := NewJSONRepository(filepath.Join(t.TempDir(), "missing.json"))
	require.Error(t, err)

	for _, contents := range []string{"{", `{}`, `{"foods":[{}]}`} {
		path := filepath.Join(t.TempDir(), "invalid.json")
		require.NoError(t, os.WriteFile(path, []byte(contents), 0o600))
		_, err := NewJSONRepository(path)
		require.Error(t, err)
	}

	repository, err := NewJSONRepository(writeFoodFixture(t, []food.Food{}))
	require.NoError(t, err)
	_, err = repository.GetByID(context.Background(), "missing")
	require.ErrorIs(t, err, food.ErrNotFound)
	page, err := repository.Search(context.Background(), food.FoodSearch{Query: "absent", Limit: 10})
	require.NoError(t, err)
	require.Empty(t, page.Items)
	require.Zero(t, page.Total)
}

func TestJSONRepositoryListsSortedCategories(t *testing.T) {
	repository, err := NewJSONRepository(writeFoodFixture(t, []food.Food{
		sampleFood("rice", "Rice", "grain"),
		sampleFood("bean", "Bean", "legume"),
		sampleFood("corn", "Corn", "grain"),
	}))
	require.NoError(t, err)

	categories, err := repository.ListCategories(context.Background())
	require.NoError(t, err)
	require.Equal(t, []string{"grain", "legume"}, categories)
}
