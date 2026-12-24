package embeddings

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/art-83/elden-guide-desktop/src/models"
)

// A query that outlives this limit means the process is stuck.
const queryLimit = 30 * time.Second

// VectorWorker keeps one encoder process. The gate holder owns its pipes.
type VectorWorker struct {
	root    string
	gate    chan struct{}
	input   io.WriteCloser
	output  *json.Decoder
	mu      sync.Mutex
	command *exec.Cmd
	closed  bool
}

func NewVectorWorker(root string) *VectorWorker {
	return &VectorWorker{root: root, gate: make(chan struct{}, 1)}
}

func (l *VectorWorker) lock(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case l.gate <- struct{}{}:
		l.mu.Lock()
		defer l.mu.Unlock()
		if l.closed {
			<-l.gate
			return errors.New("inference closed")
		}
		return nil
	}
}

func (l *VectorWorker) stop() {
	l.mu.Lock()
	cmd := l.command
	l.command = nil
	l.mu.Unlock()
	if cmd != nil {
		l.input.Close()
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}
}

// interrupt ends any running query and takes the gate.
func (l *VectorWorker) interrupt() {
	for {
		l.mu.Lock()
		if l.command != nil {
			_ = l.command.Process.Kill()
		}
		l.mu.Unlock()
		select {
		case l.gate <- struct{}{}:
			return
		case <-time.After(20 * time.Millisecond):
		}
	}
}

func (l *VectorWorker) Close() {
	l.mu.Lock()
	l.closed = true
	l.mu.Unlock()
	l.Release()
}

// Release stops the process so the database can be replaced. The next query starts it again.
func (l *VectorWorker) Release() {
	l.interrupt()
	l.stop()
	<-l.gate
}

func (l *VectorWorker) start() error {
	if _, err := os.Stat(filepath.Join(l.root, "data/sqlite/wiki.sqlite")); err != nil {
		return err
	}
	python := "bin/rag/env/bin/python"
	if runtime.GOOS == "windows" {
		python = "bin/rag/env/Scripts/python.exe"
	}
	root, err := filepath.Abs(l.root)
	if err != nil {
		return err
	}
	cmd := exec.Command(filepath.Join(root, python), "-B", "-m", "src.core.ai.embeddings.server")
	cmd.Dir = root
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
	l.input = in
	l.output = json.NewDecoder(out)
	l.mu.Lock()
	l.command = cmd
	l.mu.Unlock()
	return nil
}

// Nearest returns when ctx ends, but the process keeps loading and answers later queries.
func (l *VectorWorker) Nearest(ctx context.Context, q models.WikiQuery, build string) ([]models.VectorHit, error) {
	if err := l.lock(ctx); err != nil {
		return nil, err
	}
	if l.command == nil {
		if err := l.start(); err != nil {
			<-l.gate
			return nil, err
		}
	}
	type answer struct {
		hits []models.VectorHit
		err  error
	}
	done := make(chan answer, 1)
	go func() {
		defer func() { <-l.gate }()
		process := l.command.Process
		stuck := time.AfterFunc(queryLimit, func() { _ = process.Kill() })
		defer stuck.Stop()
		var a answer
		a.err = json.NewEncoder(l.input).Encode(map[string]any{"map": q.Mode == "map", "language": q.Language, "query": q.Query, "category": q.Category, "corpus": build})
		if a.err == nil {
			a.err = l.output.Decode(&a.hits)
		}
		if a.err != nil {
			l.stop()
		}
		done <- a
	}()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case a := <-done:
		return a.hits, a.err
	}
}
