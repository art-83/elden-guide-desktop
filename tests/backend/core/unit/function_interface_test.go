package backend_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/core/functions"
)

type echoService struct{}

func (echoService) Execute(args ...any) (any, error) {
	return args, nil
}

func TestFunctionInterface(t *testing.T) {
	failure := errors.New("service failed")
	services := map[string]contracts.Service{
		"world.echo": echoService{},
		"world.fail": functions.Handler(func(args ...any) (any, error) {
			if len(args) != 0 {
				t.Fatal("expected no arguments")
			}
			return nil, failure
		}),
	}
	gateway := functions.NewFunctionInterface(services)
	delete(services, "world.echo")
	args := []any{"Limgrave", 1.0, true, nil}
	result, err := gateway.Execute("world.echo", args)
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := result.([]any); !ok || !slices.Equal(got, args) {
		t.Fatalf("unexpected arguments: %v", result)
	}
	if _, err := gateway.Execute("world.fail", nil); !errors.Is(err, failure) {
		t.Fatalf("expected service error, got %v", err)
	}
	if _, err := gateway.Execute("world.unknown", nil); err == nil {
		t.Fatal("expected an unknown function error")
	}
}
