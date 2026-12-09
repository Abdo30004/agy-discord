package tui

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/Abdo30004/agy-discord/internal/config"
	tea "github.com/charmbracelet/bubbletea"
)

func TestTUIModelNavigationAndTemplates(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	if err := config.Save(cfgPath, config.Default()); err != nil {
		t.Fatal(err)
	}

	m, err := New(cfgPath)
	if err != nil {
		t.Fatalf("New TUI failed: %v", err)
	}

	// Switch to Templates tab ('2')
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'2'}})
	m = next.(Model)
	if m.activeTab != tabTemplates {
		t.Fatalf("expected tabTemplates, got %v", m.activeTab)
	}

	// Start editing DetailsTemplate (Enter)
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(Model)
	if !m.editing || m.editField != "detailsTemplate" {
		t.Fatalf("expected editing detailsTemplate, got editing=%v field=%q", m.editing, m.editField)
	}

	// Replace value with custom placeholder string
	m.input.SetValue("Coding {workspace} ({model})")
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = next.(Model)
	if m.editing || !m.dirty {
		t.Fatalf("expected edit committed and dirty=true, got editing=%v dirty=%v", m.editing, m.dirty)
	}

	act := m.previewActivity()
	if act == nil || act.Details != "Coding agy-discord (gemini-4-hydrogen-high)" {
		t.Fatalf("unexpected live preview details: %+v", act)
	}

	// Toggle Visibility tab ('3') and flip ShowModel off
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'3'}})
	m = next.(Model)
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyDown}) // row 1 = Show Model
	m = next.(Model)
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeySpace})
	m = next.(Model)
	if m.cfg.ShowModel {
		t.Fatalf("expected ShowModel=false after toggle")
	}

	view := m.View()
	if !strings.Contains(view, "LIVE DISCORD PREVIEW") {
		t.Fatalf("expected live preview in View output")
	}
}
