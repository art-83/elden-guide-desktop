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

	"github.com/art-83/elden-guide-desktop/src/models"
)

type VectorWorker struct {
	root    string
	gate    chan struct{}
	command *exec.Cmd
	input   io.WriteCloser
	output  *json.Decoder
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
		if l.closed {
			<-l.gate
			return errors.New("inference closed")
		}
		return nil
	}
}
func (l *VectorWorker) stop() {
	if l.command != nil {
		l.input.Close()
		_ = l.command.Process.Kill()
		_ = l.command.Wait()
		l.command = nil
	}
}
func (l *VectorWorker) Close() {
	l.gate <- struct{}{}
	l.closed = true
	l.stop()
	<-l.gate
}

// Release stops the process so the database can be replaced. The next query starts it again.
func (l *VectorWorker) Release() {
	l.gate <- struct{}{}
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
	l.command = cmd
	l.input = in
	l.output = json.NewDecoder(out)
	return nil
}
func (l *VectorWorker) Nearest(ctx context.Context, q models.WikiQuery, build string) ([]models.VectorHit, error) {
	if err := l.lock(ctx); err != nil {
		return nil, err
	}
	defer func() { <-l.gate }()
	if l.command == nil {
		if err := l.start(); err != nil {
			return nil, err
		}
	}
	var hits []models.VectorHit
	done := make(chan error, 1)
	go func() {
		err := json.NewEncoder(l.input).Encode(map[string]any{"map": q.Mode == "map", "language": q.Language, "query": q.Query, "category": q.Category, "corpus": build})
		if err == nil {
			err = l.output.Decode(&hits)
		}
		done <- err
	}()
	select {
	case <-ctx.Done():
		l.stop()
		<-done
		return nil, ctx.Err()
	case err := <-done:
		if err != nil {
			l.stop()
		}
		return hits, err
	}
}
