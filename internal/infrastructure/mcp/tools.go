package mcp

import (
	"context"
	"errors"
	"fmt"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	applicationfood "nutrition-sauce-server/internal/application/food"
	domainfood "nutrition-sauce-server/internal/domain/food"
)

type searchFoodsInput struct {
	Query    string `json:"query,omitempty"`
	Category string `json:"category,omitempty"`
	Limit    *int   `json:"limit,omitempty"`
	Offset   *int   `json:"offset,omitempty"`
}

type searchFoodsOutput struct {
	Items  []domainfood.Food `json:"items"`
	Total  int               `json:"total"`
	Limit  int               `json:"limit"`
	Offset int               `json:"offset"`
}

type getFoodInput struct {
	ID string `json:"id"`
}

type getFoodOutput struct {
	Food domainfood.Food `json:"food"`
}

type listCategoriesInput struct{}

type listCategoriesOutput struct {
	Categories []string `json:"categories"`
}

// RegisterFoodTools adds the catalog tools to an MCP server.
func RegisterFoodTools(server *mcpsdk.Server, catalog *applicationfood.Catalog) {
	mcpsdk.AddTool(server, &mcpsdk.Tool{
		Name:        "search_foods",
		Description: "Search foods by name and category in the Nutrition Sauce catalog.",
		InputSchema: objectSchema(map[string]any{
			"query":    map[string]any{"type": "string"},
			"category": map[string]any{"type": "string"},
			"limit":    map[string]any{"type": "integer", "minimum": 1, "maximum": 100},
			"offset":   map[string]any{"type": "integer", "minimum": 0},
		}),
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, input searchFoodsInput) (*mcpsdk.CallToolResult, searchFoodsOutput, error) {
		limit := 0
		if input.Limit != nil {
			if *input.Limit < 1 || *input.Limit > 100 {
				return nil, searchFoodsOutput{}, fmt.Errorf("%w: limit must be between 1 and 100", applicationfood.ErrInvalidSearch)
			}
			limit = *input.Limit
		}
		offset := 0
		if input.Offset != nil {
			offset = *input.Offset
			if offset < 0 {
				return nil, searchFoodsOutput{}, fmt.Errorf("%w: offset must be zero or greater", applicationfood.ErrInvalidSearch)
			}
		}

		page, err := catalog.Search(ctx, domainfood.FoodSearch{
			Query:    input.Query,
			Category: input.Category,
			Limit:    limit,
			Offset:   offset,
		})
		if err != nil {
			return nil, searchFoodsOutput{}, safeToolError(err)
		}
		return nil, searchFoodsOutput{
			Items:  normalizeFoods(page.Items),
			Total:  page.Total,
			Limit:  page.Limit,
			Offset: page.Offset,
		}, nil
	})

	mcpsdk.AddTool(server, &mcpsdk.Tool{
		Name:        "get_food",
		Description: "Get one food and its recorded nutrient data by catalog ID.",
		InputSchema: objectSchema(map[string]any{
			"id": map[string]any{"type": "string", "minLength": 1},
		}, "id"),
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, input getFoodInput) (*mcpsdk.CallToolResult, getFoodOutput, error) {
		if input.ID == "" {
			return nil, getFoodOutput{}, errors.New("id is required")
		}
		item, err := catalog.GetByID(ctx, input.ID)
		if err != nil {
			return nil, getFoodOutput{}, safeToolError(err)
		}
		return nil, getFoodOutput{Food: normalizeFood(item)}, nil
	})

	mcpsdk.AddTool(server, &mcpsdk.Tool{
		Name:        "list_categories",
		Description: "List the distinct food categories in the Nutrition Sauce catalog.",
		InputSchema: objectSchema(map[string]any{}),
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, _ listCategoriesInput) (*mcpsdk.CallToolResult, listCategoriesOutput, error) {
		categories, err := catalog.ListCategories(ctx)
		if err != nil {
			return nil, listCategoriesOutput{}, safeToolError(err)
		}
		return nil, listCategoriesOutput{Categories: categories}, nil
	})
}


func normalizeFoods(items []domainfood.Food) []domainfood.Food {
	normalized := make([]domainfood.Food, len(items))
	for i, item := range items {
		normalized[i] = normalizeFood(item)
	}
	return normalized
}

func normalizeFood(item domainfood.Food) domainfood.Food {
	if item.AlternativeNames == nil {
		item.AlternativeNames = []string{}
	}
	if item.Tags == nil {
		item.Tags = []string{}
	}
	if item.AllergenInfo == nil {
		item.AllergenInfo = []string{}
	}
	if item.Names == nil {
		item.Names = domainfood.Names{}
	}
	if item.Nutrients == nil {
		item.Nutrients = domainfood.Nutrients{}
	}
	return item
}

func objectSchema(properties map[string]any, required ...string) map[string]any {
	schema := map[string]any{
		"type":                 "object",
		"properties":           properties,
		"additionalProperties": false,
	}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

func safeToolError(err error) error {
	switch {
	case errors.Is(err, applicationfood.ErrInvalidSearch):
		return err
	case errors.Is(err, domainfood.ErrNotFound):
		return errors.New("food not found")
	default:
		return errors.New("catalog operation failed")
	}
}
