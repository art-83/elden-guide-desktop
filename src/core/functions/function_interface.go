package functions

import (
	"fmt"
	"maps"

	"github.com/art-83/elden-guide-desktop/src/contracts"
)

type Handler func(args ...any) (any, error)

func (h Handler) Execute(args ...any) (any, error) {
	return h(args...)
}

type FunctionInterface struct {
	services map[string]contracts.Service
}

func NewFunctionInterface(services map[string]contracts.Service) *FunctionInterface {
	return &FunctionInterface{services: maps.Clone(services)}
}

func (f *FunctionInterface) Execute(name string, args []any) (any, error) {
	service := f.services[name]
	if service == nil {
		return nil, fmt.Errorf("unknown function %q", name)
	}
	return service.Execute(args...)
}
