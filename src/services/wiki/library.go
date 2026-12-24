package wiki

import (
	"context"
	"errors"

	"github.com/art-83/elden-guide-desktop/src/contracts"
)

// Install takes no path from the interface. The user picks the file or folder in a native dialog.
type Install struct {
	Context context.Context
	Library contracts.WikiLibrary
}

func (s Install) Execute(args ...any) (any, error) {
	if len(args) != 1 || args[0] != "file" && args[0] != "folder" {
		return nil, errors.New("wiki.install needs file or folder")
	}
	return s.Library.Choose(s.Context, args[0] == "folder")
}

type Editions struct {
	Context context.Context
	Library contracts.WikiLibrary
}

func (s Editions) Execute(args ...any) (any, error) {
	if len(args) != 0 {
		return nil, errors.New("wiki.editions takes no arguments")
	}
	return s.Library.Editions(s.Context)
}

type Activate struct {
	Context context.Context
	Library contracts.WikiLibrary
}

func (s Activate) Execute(args ...any) (any, error) {
	if len(args) != 1 {
		return nil, errors.New("wiki.activate needs one edition")
	}
	id, ok := args[0].(string)
	if !ok {
		return nil, errors.New("wiki.activate needs one edition")
	}
	return nil, s.Library.Activate(s.Context, id)
}

type Remove struct {
	Context context.Context
	Library contracts.WikiLibrary
}

func (s Remove) Execute(args ...any) (any, error) {
	if len(args) != 1 {
		return nil, errors.New("wiki.remove needs one edition")
	}
	id, ok := args[0].(string)
	if !ok {
		return nil, errors.New("wiki.remove needs one edition")
	}
	return nil, s.Library.Remove(s.Context, id)
}

type Progress struct{ Library contracts.WikiLibrary }

func (s Progress) Execute(args ...any) (any, error) {
	if len(args) != 0 {
		return nil, errors.New("wiki.progress takes no arguments")
	}
	return s.Library.Progress(), nil
}
