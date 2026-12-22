package tui

import (
	"context"
	"strings"
	"testing"
	"time"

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

func TestNavigationEditingAndSpeed(t *testing.T) {
	m := newModel(context.Background(), config.Config{})
	if themes[m.theme].name != "aperture" || m.speed != 100 {
		t.Fatal("unexpected defaults")
	}
	next, _ := m.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyDown}))
	m = next.(model)
	if characters[m.character] != "wheatley" {
		t.Fatal("down did not select next voice")
	}
	next, _ = m.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyRight}))
	m = next.(model)
	if m.speed != 110 {
		t.Fatalf("speed = %d", m.speed)
	}
	next, _ = m.Update(tea.KeyPressMsg(tea.Key{Code: 'e', Mod: tea.ModCtrl}))
	m = next.(model)
	if !m.editing || !m.input.Focused() {
		t.Fatal("edit mode did not focus the input")
	}
	next, _ = m.Update(tea.KeyPressMsg(tea.Key{Code: 'a', Text: "a"}))
	m = next.(model)
	if m.input.Value() != "a" {
		t.Fatalf("input = %q", m.input.Value())
	}
	next, _ = m.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEsc}))
	if next.(model).editing {
		t.Fatal("escape did not leave edit mode")
	}
}

func TestQuitKeyDoesNotInterruptEditing(t *testing.T) {
	m := newModel(context.Background(), config.Config{})
	_, cmd := m.Update(tea.KeyPressMsg(tea.Key{Code: 'q', Text: "q"}))
	if cmd == nil {
		t.Fatal("q did not request exit")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("q did not return a quit message")
	}
	next, _ := m.Update(tea.KeyPressMsg(tea.Key{Code: 'e', Mod: tea.ModCtrl}))
	next, _ = next.(model).Update(tea.KeyPressMsg(tea.Key{Code: 'q', Text: "q"}))
	if next.(model).input.Value() != "q" {
		t.Fatal("q was not entered while editing")
	}
}

func TestPlaybackTextProgress(t *testing.T) {
	m := newModel(context.Background(), config.Config{})
	m.playing = true
	m.started = time.Unix(100, 0)
	m.duration = 4 * time.Second
	m.transcript = []rune("12345678")
	next, cmd := m.Update(playbackTick(m.started.Add(2 * time.Second)))
	if next.(model).visible != 4 || cmd == nil {
		t.Fatal("playback progress not updated")
	}
	next, _ = next.(model).Update(played{})
	if next.(model).visible != 8 || next.(model).playing {
		t.Fatal("playback did not complete")
	}
	if got := spokenText(`<speak>Hola.<break time="1s"/><emphasis>Adiós.</emphasis></speak>`); got != "Hola. Adiós." {
		t.Fatalf("spoken text: %q", got)
	}
}

func TestRecentLinesShowLatestText(t *testing.T) {
	got := recentLines("first\nsecond\nthird", 12, 2)
	if strings.Contains(got, "first") || !strings.Contains(got, "second") || !strings.Contains(got, "third") {
		t.Fatalf("unexpected visible lines: %q", got)
	}
}

func TestLogoFitsTerminal(t *testing.T) {
	m := newModel(context.Background(), config.Config{})
	m.width, m.height = 240, 60
	logoLine := "⢀⣀⣀⣀⣀⣠⣄⣀⣀⣀⣀"
	if !strings.Contains(m.View().Content, logoLine) {
		t.Fatal("large terminal does not show the requested logo")
	}
	m.width, m.height = 80, 24
	view := m.View().Content
	if strings.Contains(view, logoLine) || !strings.Contains(view, "APERTURE SCIENCE") {
		t.Fatal("small terminal does not use the compact logo")
	}
}

func TestPanelLayout(t *testing.T) {
	for _, size := range []struct{ width, height int }{{100, 30}, {240, 60}} {
		m := newModel(context.Background(), config.Config{})
		next, _ := m.Update(tea.WindowSizeMsg{Width: size.width, Height: size.height})
		lines := strings.Split(next.(model).View().Content, "\n")
		var bottoms []int
		for i, line := range lines {
			for range strings.Count(line, "└") {
				bottoms = append(bottoms, i)
			}
		}
		if len(bottoms) != 2 || bottoms[0] != bottoms[1] {
			t.Fatalf("%dx%d: panel bottoms at %v\n%s", size.width, size.height, bottoms, strings.Join(lines, "\n"))
		}
	}
	m := newModel(context.Background(), config.Config{})
	next, _ := m.Update(tea.WindowSizeMsg{Width: 50, Height: 30})
	view := next.(model).View().Content
	if a, b := strings.Index(view, "TRANSMISSION"), strings.Index(view, "VOICE SELECT"); a < 0 || b < a {
		t.Fatal("narrow terminal should place voice selection below transmission")
	}
}
