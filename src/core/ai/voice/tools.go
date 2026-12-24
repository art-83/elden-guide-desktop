package voice

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/art-83/elden-guide-desktop/src/core/ai/melina"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Codex can call tools from a script, which receives the picture as a data URL string.
// The model sees nothing unless the script passes that string to image().
const showImage = " A script receives the picture as a data URL string. Run image(await tools.game_screenshot({})) to see it. Never print it with text()."

type localTools struct {
	client      *mcp.ClientSession
	server      *mcp.ServerSession
	definitions []object
	enabled     []*mcp.Tool
	// Reads share the gate. Each action runs alone.
	gate sync.RWMutex
}

func (t *localTools) close() {
	if t.client != nil {
		_ = t.client.Close()
	}
	if t.server != nil {
		_ = t.server.Close()
	}
}

func connectTools(ctx context.Context, server *mcp.Server, wiki bool) (*localTools, error) {
	t := &localTools{definitions: []object{}}
	if wiki && melina.Enabled("wiki_search") {
		t.definitions = append(t.definitions, wikiTool())
	}
	if server == nil {
		return t, nil
	}
	a, b := mcp.NewInMemoryTransports()
	var err error
	t.server, err = server.Connect(ctx, a, nil)
	if err != nil {
		return nil, err
	}
	t.client, err = mcp.NewClient(&mcp.Implementation{Name: "melina", Version: "1"}, nil).Connect(ctx, b, nil)
	if err != nil {
		t.close()
		return nil, err
	}
	list, err := t.client.ListTools(ctx, nil)
	if err != nil {
		t.close()
		return nil, err
	}
	for _, tool := range list.Tools {
		if !melina.Enabled(tool.Name) {
			continue
		}
		t.enabled = append(t.enabled, tool)
		if tool.Name == "wiki_search" {
			continue
		}
		description := tool.Description
		if tool.Name == "game_screenshot" {
			description += showImage
		}
		t.definitions = append(t.definitions, object{"type": "function", "name": tool.Name, "description": description, "inputSchema": tool.InputSchema})
	}
	return t, nil
}

func (t *localTools) call(ctx context.Context, name string, raw json.RawMessage) (object, error) {
	if t.client == nil || len(raw) > 4096 {
		return nil, errors.New("invalid tool request")
	}
	if t.readOnly(name) {
		t.gate.RLock()
		defer t.gate.RUnlock()
	} else {
		t.gate.Lock()
		defer t.gate.Unlock()
	}
	timeout := 5 * time.Second
	if name == "close_game" {
		timeout = 17 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	r, err := t.client.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: raw})
	if err != nil || len(r.Content) == 0 {
		return nil, errors.New("local tool unavailable")
	}
	switch content := r.Content[0].(type) {
	case *mcp.TextContent:
		if r.IsError {
			return nil, errors.New(content.Text)
		}
		return object{"type": "inputText", "text": content.Text}, nil
	case *mcp.ImageContent:
		if name == "game_screenshot" && !r.IsError && content.MIMEType == "image/jpeg" && len(content.Data) > 0 {
			return object{"type": "inputImage", "imageUrl": "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(content.Data)}, nil
		}
	}
	return nil, errors.New("unexpected tool result")
}

func (t *localTools) readOnly(name string) bool {
	return slices.ContainsFunc(t.enabled, func(tool *mcp.Tool) bool {
		return tool.Name == name && tool.Annotations != nil && tool.Annotations.ReadOnlyHint
	})
}

func (t *localTools) names() []string {
	names := make([]string, 0, len(t.definitions))
	for _, definition := range t.definitions {
		names = append(names, definition["name"].(string))
	}
	return names
}
