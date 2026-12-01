package data

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"nutrition-sauce-server/internal/domain/food"
)

// JSONRepository serves catalog data loaded from a JSON file.
type JSONRepository struct {
	foods      []food.Food
	byID       map[string]food.Food
	categories []string
}

var _ food.FoodRepository = (*JSONRepository)(nil)

// NewJSONRepository loads and validates the food catalog at path.
func NewJSONRepository(path string) (*JSONRepository, error) {
	contents, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read food catalog %q: %w", path, err)
	}

	var root map[string]json.RawMessage
	if err := json.Unmarshal(contents, &root); err != nil {
		return nil, fmt.Errorf("decode food catalog %q: %w", path, err)
	}
	foodsJSON, ok := root["foods"]
	if !ok || bytes.Equal(bytes.TrimSpace(foodsJSON), []byte("null")) {
		return nil, fmt.Errorf("decode food catalog %q: required field foods is missing or null", path)
	}
	var records []json.RawMessage
	if err := json.Unmarshal(foodsJSON, &records); err != nil {
		return nil, fmt.Errorf("decode food catalog %q: foods must be an array: %w", path, err)
	}

	repository := &JSONRepository{
		foods:      make([]food.Food, 0, len(records)),
		byID:       make(map[string]food.Food, len(records)),
		categories: make([]string, 0),
	}
	categorySet := make(map[string]struct{})
	for index, record := range records {
		item, err := decodeFood(record)
		if err != nil {
			return nil, fmt.Errorf("decode food catalog %q: foods[%d]: %w", path, index, err)
		}
		if _, exists := repository.byID[item.ID]; exists {
			return nil, fmt.Errorf("decode food catalog %q: foods[%d]: duplicate food id %q", path, index, item.ID)
		}

		repository.foods = append(repository.foods, item)
		repository.byID[item.ID] = item
		categorySet[item.Category] = struct{}{}
	}
	for category := range categorySet {
		repository.categories = append(repository.categories, category)
	}
	sort.Strings(repository.categories)

	return repository, nil
}

// GetByID returns a catalog item by its identifier.
func (r *JSONRepository) GetByID(ctx context.Context, id string) (food.Food, error) {
	if err := ctx.Err(); err != nil {
		return food.Food{}, err
	}
	item, ok := r.byID[id]
	if !ok {
		return food.Food{}, fmt.Errorf("food %q: %w", id, food.ErrNotFound)
	}
	return cloneFood(item), nil
}

// Search returns foods matching query and category, ordered for stable pagination.
func (r *JSONRepository) Search(ctx context.Context, search food.FoodSearch) (food.FoodPage, error) {
	if err := ctx.Err(); err != nil {
		return food.FoodPage{}, err
	}
	query := strings.ToLower(search.Query)
	matches := make([]food.Food, 0)
	for _, item := range r.foods {
		if search.Category != "" && item.Category != search.Category {
			continue
		}
		if query != "" && !matchesQuery(item, query) {
			continue
		}
		matches = append(matches, item)
	}
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].CanonicalName == matches[j].CanonicalName {
			return matches[i].ID < matches[j].ID
		}
		return matches[i].CanonicalName < matches[j].CanonicalName
	})

	page := food.FoodPage{
		Items:  make([]food.Food, 0),
		Total:  len(matches),
		Limit:  search.Limit,
		Offset: search.Offset,
	}
	if search.Offset >= len(matches) {
		return page, nil
	}
	end := search.Offset + search.Limit
	if end > len(matches) {
		end = len(matches)
	}
	page.Items = make([]food.Food, 0, end-search.Offset)
	for _, item := range matches[search.Offset:end] {
		page.Items = append(page.Items, cloneFood(item))
	}
	return page, nil
}

// ListCategories returns unique catalog categories in alphabetical order.
func (r *JSONRepository) ListCategories(ctx context.Context) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	categories := make([]string, len(r.categories))
	copy(categories, r.categories)
	return categories, nil
}

func decodeFood(record json.RawMessage) (food.Food, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(record, &fields); err != nil {
		return food.Food{}, fmt.Errorf("record must be an object: %w", err)
	}
	for _, name := range []string{"id", "canonical_name", "category", "nutrients"} {
		value, ok := fields[name]
		if !ok || bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			return food.Food{}, fmt.Errorf("required field %q is missing or null", name)
		}
	}

	var item food.Food
	if err := json.Unmarshal(record, &item); err != nil {
		return food.Food{}, fmt.Errorf("invalid record: %w", err)
	}
	if strings.TrimSpace(item.ID) == "" {
		return food.Food{}, fmt.Errorf("required field %q is empty", "id")
	}
	if strings.TrimSpace(item.CanonicalName) == "" {
		return food.Food{}, fmt.Errorf("required field %q is empty", "canonical_name")
	}
	if strings.TrimSpace(item.Category) == "" {
		return food.Food{}, fmt.Errorf("required field %q is empty", "category")
	}
	for key, nutrient := range item.Nutrients {
		if strings.TrimSpace(key) == "" {
			return food.Food{}, fmt.Errorf("nutrient key is empty")
		}
		if strings.TrimSpace(nutrient.Label) == "" {
			return food.Food{}, fmt.Errorf("nutrient %q: required field %q is empty", key, "label")
		}
		if strings.TrimSpace(nutrient.Unit) == "" {
			return food.Food{}, fmt.Errorf("nutrient %q: required field %q is empty", key, "unit")
		}
	}
	return item, nil
}

func matchesQuery(item food.Food, query string) bool {
	if strings.Contains(strings.ToLower(item.CanonicalName), query) {
		return true
	}
	for _, name := range item.AlternativeNames {
		if strings.Contains(strings.ToLower(name), query) {
			return true
		}
	}
	for _, name := range item.Names {
		if strings.Contains(strings.ToLower(name), query) {
			return true
		}
	}
	return false
}

func cloneFood(item food.Food) food.Food {
	item.AlternativeNames = cloneStrings(item.AlternativeNames)
	item.Tags = cloneStrings(item.Tags)
	item.AllergenInfo = cloneStrings(item.AllergenInfo)
	if item.ServingSize != nil {
		servingSize := *item.ServingSize
		item.ServingSize = &servingSize
	}
	if item.Names != nil {
		names := make(food.Names, len(item.Names))
		for locale, name := range item.Names {
			names[locale] = name
		}
		item.Names = names
	}
	if item.Nutrients != nil {
		nutrients := make(food.Nutrients, len(item.Nutrients))
		for key, value := range item.Nutrients {
			value.TACO = cloneFloat(value.TACO)
			value.USDA = cloneFloat(value.USDA)
			value.Outros = cloneFloat(value.Outros)
			nutrients[key] = value
		}
		item.Nutrients = nutrients
	}
	return item
}

func cloneFloat(value *float64) *float64 {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

func cloneStrings(values []string) []string {
	if values == nil {
		return nil
	}
	cloned := make([]string, len(values))
	copy(cloned, values)
	return cloned
}
