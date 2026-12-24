package backend_test

import (
	"bytes"
	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/core/ai/assistant"
	"github.com/art-83/elden-guide-desktop/src/core/functions"
	"io"
	"strings"
	"testing"
)

func TestAssistantChannel(t *testing.T) {
	var out bytes.Buffer
	c := assistant.NewClient(&out)
	focused := false
	c.Read(strings.NewReader(`{"Focus":true}{"Value":"connected"}`), func() { focused = true })
	v, err := c.Execute("voice.state", []any{"activity"})
	if !focused || err != nil || v != "connected" || !strings.Contains(out.String(), "activity") {
		t.Fatal(v, err)
	}
	if _, err = c.Execute("voice.stop", nil); err != io.EOF {
		t.Fatal(err)
	}
	gateway := functions.NewFunctionInterface(map[string]contracts.Service{"voice.stop": functions.Handler(func(...any) (any, error) { return true, nil })})
	if _, err = assistant.Dispatch(gateway, "game.launch", nil); err == nil {
		t.Fatal("unrelated operation accepted")
	}
	if value, err := assistant.Dispatch(gateway, "voice.stop", nil); err != nil || value != true {
		t.Fatal(value, err)
	}
}
