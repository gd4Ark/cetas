package tui

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/colmugx/cetas/cetas-go/internal/i18n"
)

func ctrlC() tea.KeyPressMsg { return tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl} }

// hasQuit executes the command tree and reports whether any branch quits.
func hasQuit(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	switch msg := cmd().(type) {
	case tea.QuitMsg:
		return true
	case tea.BatchMsg:
		for _, c := range msg {
			if hasQuit(c) {
				return true
			}
		}
	}
	return false
}

// The first ctrl+c only arms exit; the second press inside the window quits.
func TestCtrlCRequiresTwoPresses(t *testing.T) {
	m := *interactionModel(t, 80, 24, "")

	next, _ := m.Update(ctrlC())
	m = next.(model)
	if m.lastCtrlC.IsZero() {
		t.Fatal("first ctrl+c did not arm the exit")
	}
	if m.status != i18n.T("status.ctrl_c_exit") {
		t.Fatalf("first ctrl+c status = %q, want the exit hint", m.status)
	}

	next, cmd := m.Update(ctrlC())
	m = next.(model)
	if !hasQuit(cmd) {
		t.Fatal("second ctrl+c did not quit")
	}
}

// A late second press re-arms instead of quitting.
func TestCtrlCWindowExpires(t *testing.T) {
	m := *interactionModel(t, 80, 24, "")
	next, _ := m.Update(ctrlC())
	m = next.(model)
	m.lastCtrlC = time.Now().Add(-ctrlCExitWindow - time.Second)

	next, cmd := m.Update(ctrlC())
	m = next.(model)
	if hasQuit(cmd) {
		t.Fatal("expired ctrl+c quit instead of re-arming")
	}
	if m.status != i18n.T("status.ctrl_c_exit") {
		t.Fatalf("expired ctrl+c status = %q, want the exit hint again", m.status)
	}
	if time.Since(m.lastCtrlC) > time.Second {
		t.Fatal("expired ctrl+c did not refresh the arm time")
	}
}

// A draft is cleared first and does not count as the quit confirmation.
func TestCtrlCClearsDraftBeforeArming(t *testing.T) {
	m := *interactionModel(t, 80, 24, "")
	m.textarea.SetValue("draft")

	next, _ := m.Update(ctrlC())
	m = next.(model)
	if m.textarea.Value() != "" {
		t.Fatalf("ctrl+c with a draft left %q", m.textarea.Value())
	}
	if !m.lastCtrlC.IsZero() {
		t.Fatal("clearing a draft must not arm the exit")
	}

	next, _ = m.Update(ctrlC())
	m = next.(model)
	if m.lastCtrlC.IsZero() {
		t.Fatal("first empty ctrl+c did not arm the exit")
	}
	_, cmd := m.Update(ctrlC())
	if !hasQuit(cmd) {
		t.Fatal("the second empty ctrl+c did not quit")
	}
}
