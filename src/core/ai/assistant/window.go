package assistant

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"

	"github.com/art-83/elden-guide-desktop/src/core/functions"
)

const Flag = "--melina"
const prefix = "melina:"

type request struct {
	Name string
	Args []any
}
type response struct {
	Focus bool
	Value any
	Error string
}

type Window struct {
	mu      sync.Mutex
	ctx     context.Context
	gateway *functions.FunctionInterface
	input   *json.Encoder
	done    chan struct{}
}

func New(ctx context.Context, gateway *functions.FunctionInterface) *Window {
	return &Window{ctx: ctx, gateway: gateway}
}

func (w *Window) Open() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if err := w.ctx.Err(); err != nil {
		return err
	}
	if w.input != nil {
		return w.input.Encode(response{Focus: true})
	}
	path, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(w.ctx, path, Flag)
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		in.Close()
		return err
	}
	if err = cmd.Start(); err != nil {
		return err
	}
	w.input = json.NewEncoder(in)
	w.done = make(chan struct{})
	go func() {
		scanner := bufio.NewScanner(out)
		for scanner.Scan() {
			line, ok := strings.CutPrefix(scanner.Text(), prefix)
			if !ok {
				continue
			}
			var req request
			if json.Unmarshal([]byte(line), &req) != nil {
				break
			}
			reply := response{}
			value, err := Dispatch(w.gateway, req.Name, req.Args)
			if err != nil {
				reply.Error = err.Error()
			} else {
				reply.Value = value
			}
			w.mu.Lock()
			err = w.input.Encode(reply)
			w.mu.Unlock()
			if err != nil {
				break
			}
		}
		in.Close()
		_ = cmd.Wait()
		_, _ = w.gateway.Execute("world.exploration", []any{"silent"})
		_, _ = w.gateway.Execute("voice.stop", nil)
		w.mu.Lock()
		w.input = nil
		close(w.done)
		w.mu.Unlock()
	}()
	return nil
}

func (w *Window) Wait() {
	w.mu.Lock()
	done := w.done
	w.mu.Unlock()
	if done != nil {
		<-done
	}
}

func Dispatch(gateway *functions.FunctionInterface, name string, args []any) (any, error) {
	switch name {
	case "world.exploration", "voice.confirmWorkspace", "voice.start", "voice.mute", "voice.stop", "voice.state":
		return gateway.Execute(name, args)
	default:
		return nil, errors.New("unsupported assistant operation")
	}
}

type Client struct {
	mu      sync.Mutex
	output  io.Writer
	replies chan response
}

func NewClient(output io.Writer) *Client {
	return &Client{output: output, replies: make(chan response, 1)}
}

func (c *Client) Read(input io.Reader, focus func()) {
	defer close(c.replies)
	decoder := json.NewDecoder(input)
	for {
		var r response
		if decoder.Decode(&r) != nil {
			return
		}
		if r.Focus {
			focus()
			continue
		}
		c.replies <- r
	}
}

func (c *Client) Execute(name string, args []any) (any, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	data, err := json.Marshal(request{name, args})
	if err != nil {
		return nil, err
	}
	if _, err = io.WriteString(c.output, prefix+string(data)+"\n"); err != nil {
		return nil, err
	}
	reply, ok := <-c.replies
	if !ok {
		return nil, io.EOF
	}
	if reply.Error != "" {
		return nil, errors.New(reply.Error)
	}
	return reply.Value, nil
}
