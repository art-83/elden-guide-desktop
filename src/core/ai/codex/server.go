package codex

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"time"

	"github.com/art-83/elden-guide-desktop/src/models"
)

type Server struct {
	gate     chan struct{}
	cmd      *exec.Cmd
	in       io.WriteCloser
	out      *bufio.Scanner
	closed   bool
	binary   string
	sequence int
}

func NewServer(binary string) *Server {
	if binary == "" {
		binary = "codex"
	}
	return &Server{gate: make(chan struct{}, 1), binary: binary}
}

type packet map[string]any
type reply struct {
	ID     int
	Method string
	Error  json.RawMessage
	Result struct{ Thread struct{ ID string } }
	Params struct {
		ThreadID string
		Item     struct{ Type, Text, Phase string }
		Turn     struct{ Status string }
	}
}

func (s *Server) reset() {
	if s.cmd == nil {
		return
	}
	s.in.Close()
	s.cmd.Process.Kill()
	s.cmd.Wait()
	os.RemoveAll(s.cmd.Dir)
	s.cmd = nil
}

func (s *Server) Close() {
	s.gate <- struct{}{}
	defer func() { <-s.gate }()
	s.closed = true
	s.reset()
}

func (s *Server) next() (reply, error) {
	var r reply
	if !s.out.Scan() {
		return r, io.ErrUnexpectedEOF
	}
	if json.Unmarshal(s.out.Bytes(), &r) != nil || len(r.Error) > 0 || r.Method != "" && r.ID != 0 {
		return r, errors.New("invalid or rejected Codex response")
	}
	return r, nil
}

func (s *Server) request(method string, params packet) (reply, error) {
	s.sequence++
	if err := json.NewEncoder(s.in).Encode(packet{"id": s.sequence, "method": method, "params": params}); err != nil {
		return reply{}, err
	}
	for {
		r, err := s.next()
		if err != nil || r.ID == s.sequence {
			return r, err
		}
	}
}

func (s *Server) start() error {
	dir, err := os.MkdirTemp("", "elden-server-*")
	if err != nil {
		return err
	}
	cmd := exec.Command(s.binary, "app-server", "--listen", "stdio://")
	cmd.Dir = dir
	cmd.WaitDelay = time.Second
	in, err := cmd.StdinPipe()
	if err != nil {
		os.RemoveAll(dir)
		return err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		in.Close()
		os.RemoveAll(dir)
		return err
	}
	if err = cmd.Start(); err != nil {
		in.Close()
		out.Close()
		os.RemoveAll(dir)
		return err
	}
	s.cmd, s.in, s.out = cmd, in, bufio.NewScanner(out)
	s.out.Buffer(nil, 4<<20)
	return nil
}

func (s *Server) Answer(ctx context.Context, question, language string, passages []string) (claims []models.WikiClaim, err error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case s.gate <- struct{}{}:
	}
	defer func() { <-s.gate }()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if s.closed {
		return nil, errors.New("closed Codex server")
	}
	fresh := s.cmd == nil
	if fresh {
		if err = s.start(); err != nil {
			return nil, err
		}
	}
	proc := s.cmd.Process
	stop := context.AfterFunc(ctx, func() { proc.Kill() })
	defer func() {
		if !stop() || ctx.Err() != nil {
			claims = nil
			err = ctx.Err()
		}
		if err != nil {
			s.reset()
		}
	}()
	if fresh {
		if _, err = s.request("initialize", packet{"clientInfo": packet{"name": "elden_guide", "version": "1.0.0"}, "capabilities": packet{"experimentalApi": true}}); err != nil {
			return nil, err
		}
		if err = json.NewEncoder(s.in).Encode(packet{"method": "initialized", "params": packet{}}); err != nil {
			return nil, err
		}
	}
	r, err := s.request("thread/start", packet{"ephemeral": true, "model": DefaultModel, "sandbox": "read-only", "approvalPolicy": "never", "baseInstructions": instructions, "environments": []string{}, "selectedCapabilityRoots": []string{}, "config": packet{"features": packet{"shell_tool": false, "multi_agent": false, "apps": false}, "mcp_servers": packet{}, "web_search": "disabled"}})
	if err != nil {
		return nil, err
	}
	id := r.Result.Thread.ID
	if id == "" {
		return nil, errors.New("missing Codex thread")
	}
	input, _ := json.Marshal(packet{"language": language, "question": question, "passages": passages})
	if _, err = s.request("turn/start", packet{"threadId": id, "input": []packet{{"type": "text", "text": string(input)}}, "outputSchema": json.RawMessage(schema), "effort": ReasoningEffort}); err != nil {
		return nil, err
	}
	final := ""
	for {
		event, err := s.next()
		if err != nil {
			return nil, err
		}
		if event.Params.ThreadID != id {
			continue
		}
		switch event.Method {
		case "item/completed":
			item := event.Params.Item
			if item.Type == "agentMessage" && (item.Phase == "" || item.Phase == "final_answer") {
				final = item.Text
			}
		case "turn/completed":
			if event.Params.Turn.Status != "completed" {
				return nil, errors.New("failed Codex turn")
			}
			if _, err = s.request("thread/unsubscribe", packet{"threadId": id}); err != nil {
				return nil, err
			}
			return parseClaims(final)
		}
	}
}
