package tui

import (
	"bytes"
	"strings"
	"testing"

	"github.com/tianyuxue/clab-tui/internal/control"
	"github.com/tianyuxue/clab-tui/internal/engine"
)

type controlTestStdin struct{ bytes.Buffer }

func (controlTestStdin) Close() error { return nil }

func newControlModel() *Model {
	m := New(nil, nil)
	m.sessionModel.SetSize(60, 12)
	return m
}

func TestControlSessionInputAndScreen(t *testing.T) {
	m := newControlModel()
	in := &controlTestStdin{}
	m.sessionModel.AddSession(&engine.SessionHandle{ID: "1", NodeName: "h1", Stdin: in})

	resp, _ := m.handleControl(control.Request{Version: 1, ID: "1", Command: "session", Node: "h1"})
	if resp.Error != nil {
		t.Fatalf("session: %#v", resp.Error)
	}
	resp, _ = m.handleControl(control.Request{Version: 1, ID: "2", Command: "input", Text: "ping\n"})
	if resp.Error != nil || in.String() != "ping\n" {
		t.Fatalf("input: %#v %q", resp.Error, in.String())
	}
	m.sessionModel.Feed("1", []byte("100% packet loss\r\n"))
	resp, _ = m.handleControl(control.Request{Version: 1, ID: "3", Command: "screen"})
	if resp.Error != nil || !strings.Contains(resp.Text, "100% packet loss") {
		t.Fatalf("screen: %#v %q", resp.Error, resp.Text)
	}
}

func TestControlQuitClosesSessions(t *testing.T) {
	m := newControlModel()
	closed := false
	m.sessionModel.AddSession(&engine.SessionHandle{
		ID: "1", NodeName: "h1", Stdin: &controlTestStdin{},
		Close: func() error { closed = true; return nil },
	})
	if _, _ = m.handleControl(control.Request{Version: 1, ID: "1", Command: "quit"}); !closed {
		t.Fatal("quit did not close sessions")
	}
}

func TestControlCaptureAndTraceValidation(t *testing.T) {
	m := newControlModel()
	if resp, _ := m.handleControl(control.Request{Version: 1, ID: "1", Command: "capture", Action: "start"}); resp.Error == nil {
		t.Fatal("expected capture start without target to fail")
	}
	if resp, _ := m.handleControl(control.Request{Version: 1, ID: "2", Command: "capture", Action: "pause"}); resp.Error == nil {
		t.Fatal("expected pause without pane to fail")
	}
	if resp, _ := m.handleControl(control.Request{Version: 1, ID: "3", Command: "trace", Action: "nope"}); resp.Error == nil {
		t.Fatal("expected invalid trace action to fail")
	}
}
