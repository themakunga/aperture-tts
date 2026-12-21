package tui

import (
	"context"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/themakunga/aperture-tts/internal/config"
)

func TestSelectionAndSubmit(t *testing.T) {
	cfg := config.Config{}
	cfg.UI.Theme = "cyberpunk"
	m := newModel(context.Background(), cfg)
	if themes[m.theme].name != "cyberpunk" {
		t.Fatal("configured theme not selected")
	}
	next, _ := m.Update(tea.KeyPressMsg(tea.Key{Code: 'n', Mod: tea.ModCtrl}))
	m = next.(model)
	if characters[m.character] != "wheatley" {
		t.Fatal("character did not change")
	}
	next, _ = m.Update(tea.KeyPressMsg(tea.Key{Code: 't', Mod: tea.ModCtrl}))
	m = next.(model)
	if themes[m.theme].name != "solarized-dark" {
		t.Fatal("theme did not change")
	}
	m.input.SetValue("Hello")
	next, cmd := m.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter, Mod: tea.ModShift}))
	if cmd == nil || !next.(model).busy {
		t.Fatal("shift-enter did not start synthesis")
	}
}
