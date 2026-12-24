package voice

import (
	"context"
	"encoding/json"
	"slices"

	mcpwiki "github.com/art-83/elden-guide-desktop/src/core/ai/mcp/tools/wiki"
	"github.com/art-83/elden-guide-desktop/src/core/ai/melina"
	"github.com/art-83/elden-guide-desktop/src/services/wiki"
)

func wikiTool() object {
	return object{"type": "function", "name": "wiki_search", "description": mcpwiki.Description, "inputSchema": object{"type": "object", "properties": object{"query": object{"type": "string"}}, "required": []string{"query"}, "additionalProperties": false}}
}

func (m *Manager) tool(ctx context.Context, tools *localTools, lang, name string, raw json.RawMessage) object {
	response := func(text string, ok bool) object {
		return object{"contentItems": []object{{"type": "inputText", "text": text}}, "success": ok}
	}
	if !slices.Contains(tools.names(), name) {
		return response("Unavailable tool", false)
	}
	if name != "wiki_search" {
		item, err := tools.call(ctx, name, raw)
		if err != nil {
			return response(err.Error(), false)
		}
		return object{"contentItems": []object{item}, "success": true}
	}
	var args struct{ Query string }
	if m.index == nil || json.Unmarshal(raw, &args) != nil || args.Query == "" || len(args.Query) > 512 {
		return response("Invalid wiki request", false)
	}
	text := m.lookup(ctx, lang, args.Query)
	return response(text, text != "")
}

func (m *Manager) lookup(ctx context.Context, lang, query string) string {
	m.mu.Lock()
	m.state.Sources = nil
	m.state.Build = ""
	m.mu.Unlock()
	shared, local, err := wiki.LookupPassages(ctx, m.index, lang, query)
	if err != nil {
		return ""
	}
	if shared.Ambiguous {
		return melina.Ambiguous
	}
	if len(shared.Passages) == 0 {
		return ""
	}
	m.mu.Lock()
	m.state.Sources = local.Hits
	m.state.Build = local.Build
	m.mu.Unlock()
	data, _ := json.Marshal(shared.Passages)
	return melina.Evidence + " " + string(data)
}
