package mcp

import (
	"context"
	"strings"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
	applicationfood "nutrition-sauce-server/internal/application/food"
	domainfood "nutrition-sauce-server/internal/domain/food"
)

type toolTestRepository struct{}

func (toolTestRepository) Search(context.Context, domainfood.FoodSearch) (domainfood.FoodPage, error) {
	zero := 0.0
	return domainfood.FoodPage{Items: []domainfood.Food{{ID: "rice", CanonicalName: "Rice", Nutrients: domainfood.Nutrients{"protein": {Label: "Protein", Unit: "g", TACO: &zero}}}}, Total: 1, Limit: 20}, nil
}
func (toolTestRepository) GetByID(context.Context, string) (domainfood.Food, error) {
	zero := 0.0
	return domainfood.Food{ID: "rice", CanonicalName: "Rice", Nutrients: domainfood.Nutrients{"protein": {Label: "Protein", Unit: "g", TACO: &zero}}}, nil
}
func (toolTestRepository) ListCategories(context.Context) ([]string, error) {
	return []string{"grain"}, nil
}

func TestRegisterFoodToolsContracts(t *testing.T) {
	ctx := context.Background()
	server := mcpsdk.NewServer(&mcpsdk.Implementation{Name: "test", Version: "1"}, nil)
	RegisterFoodTools(server, applicationfood.NewCatalog(toolTestRepository{}))
	st, ct := mcpsdk.NewInMemoryTransports()
	_, err := server.Connect(ctx, st, nil)
	require.NoError(t, err)
	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test-client", Version: "1"}, nil)
	session, err := client.Connect(ctx, ct, nil)
	require.NoError(t, err)
	defer session.Close()

	listed, err := session.ListTools(ctx, &mcpsdk.ListToolsParams{})
	require.NoError(t, err)
	names := make([]string, 0, len(listed.Tools))
	for _, tool := range listed.Tools {
		names = append(names, tool.Name)
		require.NotNil(t, tool.InputSchema)
	}
	require.ElementsMatch(t, []string{"search_foods", "get_food", "list_categories"}, names)

	for _, name := range []string{"search_foods", "get_food", "list_categories"} {
		result, err := session.CallTool(ctx, &mcpsdk.CallToolParams{Name: name, Arguments: map[string]any{}})
		if name == "get_food" {
			result, err = session.CallTool(ctx, &mcpsdk.CallToolParams{Name: name, Arguments: map[string]any{"id": "rice"}})
		}
		require.NoError(t, err)
		require.NotNil(t, result)
		require.False(t, result.IsError)
	}
	result, err := session.CallTool(ctx, &mcpsdk.CallToolParams{Name: "get_food", Arguments: map[string]any{"id": "rice"}})
	require.NoError(t, err)
	require.NotEmpty(t, result.Content)
	text, ok := result.Content[0].(*mcpsdk.TextContent)
	require.True(t, ok)
	require.True(t, strings.Contains(text.Text, "protein"))
	require.True(t, strings.Contains(text.Text, "taco"))
	require.True(t, strings.Contains(text.Text, "0"))

	invalid, err := session.CallTool(ctx, &mcpsdk.CallToolParams{Name: "get_food", Arguments: map[string]any{}})
	require.NoError(t, err)
	require.True(t, invalid.IsError)
}
