package voice

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/art-83/elden-guide-desktop/src/contracts"
)

type ListConversations struct{ Store contracts.Conversations }
type ReadConversation struct{ Store contracts.Conversations }
type DeleteConversation struct{ Store contracts.Conversations }
type RenameConversation struct{ Store contracts.Conversations }

func arguments(store contracts.Conversations, args []any, n int) ([]string, error) {
	if store == nil {
		return nil, errors.New("conversation storage unavailable")
	}
	if len(args) != n {
		return nil, errors.New("invalid conversation arguments")
	}
	parts := make([]string, n)
	for i, arg := range args {
		v, ok := arg.(string)
		if !ok || utf8.RuneCountInString(v) > 120 {
			return nil, errors.New("invalid conversation argument")
		}
		parts[i] = strings.TrimSpace(v)
	}
	return parts, nil
}

func (s ListConversations) Execute(args ...any) (any, error) {
	if _, err := arguments(s.Store, args, 0); err != nil {
		return nil, err
	}
	return s.Store.List()
}

func (s ReadConversation) Execute(args ...any) (any, error) {
	p, err := arguments(s.Store, args, 1)
	if err != nil {
		return nil, err
	}
	return s.Store.Read(p[0])
}

func (s DeleteConversation) Execute(args ...any) (any, error) {
	p, err := arguments(s.Store, args, 1)
	if err != nil {
		return nil, err
	}
	return nil, s.Store.Delete(p[0])
}

func (s RenameConversation) Execute(args ...any) (any, error) {
	p, err := arguments(s.Store, args, 2)
	if err != nil {
		return nil, err
	}
	if p[1] == "" {
		return nil, errors.New("conversation title required")
	}
	return nil, s.Store.Rename(p[0], p[1])
}
