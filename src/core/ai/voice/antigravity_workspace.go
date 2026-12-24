package voice

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	mcpwiki "github.com/art-83/elden-guide-desktop/src/core/ai/mcp/tools/wiki"
	"github.com/art-83/elden-guide-desktop/src/core/ai/melina"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (c *gravityCall) workspace(ctx context.Context, dir, lang string) (func(), error) {
	tools, err := connectTools(ctx, c.tools, false)
	if err != nil {
		return nil, err
	}
	retained := false
	defer func() {
		if !retained {
			tools.close()
		}
	}()
	filtered := mcp.NewServer(&mcp.Implementation{Name: "melina", Version: "1"}, nil)
	var names []string
	for _, tool := range tools.enabled {
		names = append(names, tool.Name)
		if tool.Name == "wiki_search" {
			// The model can search for an English name without switching editions.
			scoped := *tool
			scoped.InputSchema = wikiTool()["inputSchema"]
			filtered.AddTool(&scoped, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
				var input mcpwiki.Request
				if len(req.Params.Arguments) > 4096 || json.Unmarshal(req.Params.Arguments, &input) != nil || input.Query == "" || len(input.Query) > 512 {
					return nil, errors.New("invalid wiki request")
				}
				input.Language = lang
				return tools.client.CallTool(ctx, &mcp.CallToolParams{Name: scoped.Name, Arguments: input})
			})
			continue
		}
		filtered.AddTool(tool, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			if !c.live.Load() || len(req.Params.Arguments) > 4096 {
				return nil, errors.New("invalid tool request")
			}
			return tools.client.CallTool(ctx, &mcp.CallToolParams{Name: tool.Name, Arguments: req.Params.Arguments})
		})
	}
	if err = os.WriteFile(filepath.Join(dir, "AGENTS.md"), []byte(melina.Antigravity(lang, c.style, names)), 0600); err != nil {
		return nil, err
	}
	allow := []string{}
	for _, name := range names {
		allow = append(allow, "mcp(melina/"+name+")")
	}
	settings := object{
		"voice":                   object{"voice": "Tari"},
		"allowNonWorkspaceAccess": false,
		"permissions":             object{"allow": allow, "deny": []string{"read_file(*)", "write_file(*)", "command(*)", "read_url(*)", "execute_url(*)", "download_url(*)"}},
	}
	write := func(name string, v object) error {
		data, err := json.Marshal(v)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dir, name), data, 0600)
	}
	if err = write("session.json", settings); err != nil {
		return nil, err
	}
	if c.tools == nil {
		return func() {}, nil
	}
	if err = os.Mkdir(filepath.Join(dir, ".agents"), 0700); err != nil {
		return nil, err
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	token := "Bearer " + rand.Text()
	config := object{"mcpServers": object{"melina": object{"serverUrl": "http://" + listener.Addr().String() + "/mcp", "headers": object{"Authorization": token}}}}
	if err = write(".agents/mcp_config.json", config); err != nil {
		listener.Close()
		return nil, err
	}
	handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return filtered }, &mcp.StreamableHTTPOptions{JSONResponse: true, Stateless: true})
	server := &http.Server{ReadHeaderTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/mcp" || r.Header.Get("Origin") != "" || r.Header.Get("Authorization") != token {
			http.NotFound(w, r)
			return
		}
		handler.ServeHTTP(w, r)
	})}
	go func() { _ = server.Serve(listener) }()
	retained = true
	return func() { _ = server.Close(); tools.close() }, nil
}
