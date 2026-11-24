package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/tianyuxue/clab-tui/internal/control"
	"github.com/tianyuxue/clab-tui/internal/tui/tabs"
)

type controlRequestMsg struct {
	request control.Request
	reply   chan control.Response
}

func ControlHandler(program *tea.Program) control.Handler {
	return func(req control.Request) control.Response {
		reply := make(chan control.Response, 1)
		program.Send(controlRequestMsg{request: req, reply: reply})
		return <-reply
	}
}

func (m *Model) handleControl(req control.Request) (control.Response, tea.Cmd) {
	ok := func() control.Response {
		return control.Response{Version: control.Version, ID: req.ID, OK: true}
	}
	fail := func(code, message string) control.Response {
		return control.Response{
			Version: control.Version,
			ID:      req.ID,
			Error:   &control.Error{Code: code, Message: message},
		}
	}

	switch req.Command {
	case "hello":
		return ok(), nil
	case "quit":
		m.CloseSessions()
		return ok(), tea.Quit
	case "select":
		if !m.devTree.SelectResource(req.Node, req.Interface) {
			return fail("not_found", fmt.Sprintf("resource %s/%s not found", req.Node, req.Interface)), nil
		}
		m.emitControl(control.Event{Version: control.Version, Event: "selection.changed", ID: req.ID, Node: req.Node, Interface: req.Interface})
		return ok(), m.refreshDetail(m.detailNodeName())
	case "open":
		selection, selected := m.devTree.SelectedResource()
		if !selected {
			return fail("not_selected", "no topology resource is selected"), nil
		}
		switch req.Target {
		case "node-actions":
			if selection.Kind != tabs.ResourceNode {
				return fail("invalid_target", "node-actions requires a selected node"), nil
			}
		case "interface-actions":
			if selection.Kind != tabs.ResourceInterface {
				return fail("invalid_target", "interface-actions requires a selected interface"), nil
			}
		default:
			return fail("invalid_target", "unsupported open target"), nil
		}
		_, cmd := m.forwardKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
		m.emitControl(control.Event{Version: control.Version, Event: "menu.opened", ID: req.ID, Target: req.Target})
		return ok(), cmd
	case "choose":
		item, found := m.actionMenu.ItemByID(req.Action)
		if !found {
			return fail("not_found", "action is not available in the current menu"), nil
		}
		m.actionMenu.SelectID(item.ID)
		_, cmd := m.Update(tabs.ActionSelectedMsg{Item: item})
		m.emitControl(control.Event{Version: control.Version, Event: "action.chosen", ID: req.ID, Target: item.ID})
		return ok(), cmd
	case "close":
		if !m.actionMenu.Visible() && !m.whichKey.Visible() {
			return fail("not_open", "no menu or overlay is open"), nil
		}
		m.actionMenu.Hide()
		m.whichKey.Hide()
		m.emitControl(control.Event{Version: control.Version, Event: "menu.closed", ID: req.ID})
		return ok(), nil
	case "tab":
		if req.Tab < 1 || req.Tab > 4 {
			return fail("invalid_tab", "tab must be between 1 and 4"), nil
		}
		m.activeTab = tab(req.Tab - 1)
		m.emitControl(control.Event{Version: control.Version, Event: "tab.changed", ID: req.ID, Target: fmt.Sprint(req.Tab)})
		return ok(), m.maybeLoadTopology()
	case "session":
		if !m.sessionModel.Focus(req.Node) {
			return fail("not_found", fmt.Sprintf("session for %s not found", req.Node)), nil
		}
		m.activeTab = tabSessions
		m.emitControl(control.Event{Version: control.Version, Event: "session.selected", ID: req.ID, Node: req.Node})
		return ok(), nil
	case "capture":
		switch req.Action {
		case "start":
			if req.Node == "" || req.Interface == "" {
				return fail("invalid_target", "capture start requires node and interface"), nil
			}
			if m.capturePane.Visible() {
				m.stopCapture()
			}
			cmd := m.startCapture(m.curTopoLab, req.Node, req.Interface, req.Text)
			m.emitControl(control.Event{Version: control.Version, Event: "capture.started", ID: req.ID, Node: req.Node, Interface: req.Interface})
			return ok(), cmd
		case "pause":
			if !m.capturePane.Visible() {
				return fail("not_open", "capture pane is not open"), nil
			}
			m.capturePane.TogglePaused()
			return ok(), nil
		case "close":
			if !m.capturePane.Visible() {
				return fail("not_open", "capture pane is not open"), nil
			}
			m.stopCapture()
			m.emitControl(control.Event{Version: control.Version, Event: "capture.closed", ID: req.ID})
			return ok(), nil
		default:
			return fail("invalid_action", "capture action must be start, pause or close"), nil
		}
	case "trace":
		switch req.Action {
		case "start":
			if m.curTopoLab == "" {
				return fail("unavailable", "no topology is loaded"), nil
			}
			if m.tracing {
				m.stopTrace()
			}
			cmd := m.startTrace(req.Text)
			m.emitControl(control.Event{Version: control.Version, Event: "trace.started", ID: req.ID, Target: req.Text})
			return ok(), cmd
		case "stop":
			m.stopTrace()
			m.emitControl(control.Event{Version: control.Version, Event: "trace.stopped", ID: req.ID})
			return ok(), nil
		default:
			return fail("invalid_action", "trace action must be start or stop"), nil
		}
	case "clear_screen":
		if !m.sessionModel.ClearScreen() {
			return fail("session_unavailable", "no active session"), nil
		}
		return ok(), nil
	case "screen":
		if !m.sessionModel.HasSessions() {
			return fail("not_found", "no active session"), nil
		}
		return control.Response{
			Version: control.Version,
			ID:      req.ID,
			OK:      true,
			Text:    m.sessionModel.ScreenText(),
		}, nil
	case "input":
		if !m.sessionModel.HasSessions() {
			return fail("session_unavailable", "no active session"), nil
		}
		if !m.sessionModel.SendActive([]byte(req.Text)) {
			return fail("session_unavailable", "session stdin is not writable"), nil
		}
		m.emitControl(control.Event{Version: control.Version, Event: "session.input", ID: req.ID, Text: req.Text})
		return ok(), nil
	default:
		return fail("unknown_command", "unsupported control command"), nil
	}
}

func (m *Model) emitControl(event control.Event) {
	if m.controlEmit != nil {
		_ = m.controlEmit(event)
	}
}
