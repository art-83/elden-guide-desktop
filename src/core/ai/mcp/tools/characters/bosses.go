package characters

import (
	"context"
	"errors"

	"github.com/art-83/elden-guide-desktop/src/services/bosses"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func RegisterBosses(server *mcp.Server, progress bosses.Progress) {
	mcp.AddTool(server, readTool("boss_progress", "Count bosses defeated, pending and unknown in the last save. Set status to list one group. Specify slot if ambiguous. Covers the current NG cycle. Unknown is not pending."), func(ctx context.Context, _ *mcp.CallToolRequest, in struct {
		Slot   *int   `json:"slot,omitempty"`
		Status string `json:"status,omitempty" jsonschema:"Group to list: defeated, pending or unknown. Omit for totals only."`
	}) (*mcp.CallToolResult, any, error) {
		switch in.Status {
		case "", "defeated", "pending", "unknown":
		default:
			return nil, nil, errors.New("status must be defeated, pending or unknown")
		}
		p, err := progress.Get(ctx, in.Slot)
		if err != nil {
			return nil, nil, err
		}
		data := map[string]any{
			"slot": p.Slot, "name": p.Name, "ngCycle": p.NGCycle, "updatedAt": p.UpdatedAt, "stale": p.Stale,
			"defeatedCount": len(p.Defeated), "pendingCount": len(p.Pending), "unknownCount": len(p.Unknown),
		}
		switch in.Status {
		case "defeated":
			data["bosses"] = p.Defeated
		case "pending":
			data["bosses"] = p.Pending
		case "unknown":
			data["bosses"] = p.Unknown
		}
		return result(data, nil)
	})
}
