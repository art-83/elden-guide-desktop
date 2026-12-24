package characters

import (
	"context"

	"github.com/art-83/elden-guide-desktop/src/services/inventory"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func RegisterInventory(server *mcp.Server, items inventory.Items) {
	mcp.AddTool(server, readTool("inventory_items", "Items and quantities owned in the last save: carried, key items and storage chest. Set name or category to list items. Omit both for category counts. Specify slot if ambiguous. Report stale data."), func(ctx context.Context, _ *mcp.CallToolRequest, in struct {
		Slot     *int   `json:"slot,omitempty"`
		Name     string `json:"name,omitempty" jsonschema:"Words from the English or Portuguese item name."`
		Category string `json:"category,omitempty" jsonschema:"A category returned by the counts, such as talismans."`
	}) (*mcp.CallToolResult, any, error) {
		owned, err := items.Get(ctx, in.Slot)
		if err != nil {
			return nil, nil, err
		}
		data := map[string]any{"slot": owned.Slot, "name": owned.Name, "updatedAt": owned.UpdatedAt, "stale": owned.Stale}
		if in.Name != "" || in.Category != "" {
			data["items"] = inventory.Filter(owned.Items, in.Category, in.Name)
			return result(data, nil)
		}
		counts := map[string]int{}
		for _, item := range owned.Items {
			category := item.Category
			if category == "" {
				category = "unknown"
			}
			counts[category]++
		}
		data["categories"] = counts
		return result(data, nil)
	})
}
