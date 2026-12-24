package beacons

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/models"
	"github.com/art-83/elden-guide-desktop/src/services/wiki"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type WriteRequest struct {
	Location string   `json:"location,omitempty" jsonschema:"For entrances use only this exact English or Portuguese landmark title from world_points. Excludes loot and graces."`
	MarkerID int      `json:"marker_id,omitempty" jsonschema:"Positive overland wiki marker ID. For non-entrance targets only"`
	PixelX   *float64 `json:"pixel_x,omitempty" jsonschema:"Horizontal pixel on the overland map image"`
	PixelY   *float64 `json:"pixel_y,omitempty" jsonschema:"Vertical pixel on the overland map image"`
}

type WriteResult struct {
	ID    uint32     `json:"id"`
	Title string     `json:"title,omitempty"`
	List  BeaconList `json:"active"`
}

func RegisterWriteBeacon(server *mcp.Server, maps contracts.BeaconMap, game contracts.GameBeacons) {
	no := false
	mcp.AddTool(server, &mcp.Tool{
		Name:        "write_beacon",
		Description: "Place one beacon on the overland map of the running game, using location alone for a dungeon entrance, marker_id for another marker or both pixels for explicit image coordinates. Never use an item or grace as the entrance. The game must be open through the launcher with a character active. The game's autosave persists it. Never replaces a beacon: when all are in use, ask the user which one to remove.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &no, OpenWorldHint: &no},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in WriteRequest) (*mcp.CallToolResult, WriteResult, error) {
		title, point, err := resolveTarget(ctx, maps, in)
		if err != nil {
			return nil, WriteResult{}, err
		}
		id, active, err := game.Add(ctx, overlandLayer, point)
		if err != nil {
			return nil, WriteResult{}, err
		}
		return nil, WriteResult{ID: id, Title: title, List: describe(ctx, maps, active)}, nil
	})
}

func resolveTarget(ctx context.Context, maps contracts.BeaconMap, in WriteRequest) (string, models.MapPoint, error) {
	var title string
	x, y := in.PixelX, in.PixelY
	if in.Location != "" {
		name := strings.TrimSpace(in.Location)
		if name == "" || in.MarkerID != 0 || x != nil || y != nil {
			return "", models.MapPoint{}, errors.New("provide only the landmark name for an entrance")
		}
		id, err := maps.OverlandLocation(ctx, name)
		if err != nil {
			return "", models.MapPoint{}, errors.New("no unique overland location matches. Clarify the landmark instead of using item coordinates")
		}
		in.MarkerID, err = strconv.Atoi(id)
		if err != nil || in.MarkerID <= 0 {
			return "", models.MapPoint{}, errors.New("invalid location marker")
		}
	}
	switch {
	case in.MarkerID != 0 && (x != nil || y != nil), in.MarkerID < 0, in.MarkerID == 0 && (x == nil || y == nil):
		return "", models.MapPoint{}, errors.New("expected a positive marker ID or both pixel coordinates")
	case in.MarkerID != 0:
		point, err := maps.MapPoint(ctx, "wiki:overland:"+strconv.Itoa(in.MarkerID))
		if err != nil || point.PixelX == nil || point.PixelY == nil {
			return "", models.MapPoint{}, errors.New("overland marker unavailable")
		}
		title, x, y = point.Title, point.PixelX, point.PixelY
	}
	frame, err := maps.MapFrame(ctx, overland)
	if err != nil {
		return "", models.MapPoint{}, errors.New("overland map unavailable")
	}
	target, ok := wiki.BeaconFromPixel(*x, *y, frame)
	if !ok {
		return "", models.MapPoint{}, errors.New("position outside the overland map")
	}
	return title, target, nil
}
