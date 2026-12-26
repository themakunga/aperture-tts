package tui

import (
	"context"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/themakunga/aperture-tts/internal/chat"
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

func TestChatResponseKeepsHistoryAndDraftOnError(t *testing.T) {
	m := newModel(context.Background(), config.Config{})
	m.chatMode = true
	m.busy = true
	m.input.SetValue("Hello")
	next, cmd := m.Update(chatReply{text: "Hi", user: "Hello", character: "glados", language: "en", rate: 1})
	m = next.(model)
	if cmd == nil || len(m.history) != 2 || m.input.Value() != "" || !strings.Contains(m.View().Content, "Hi") {
		t.Fatal("chat response was not retained")
	}
	m.input.SetValue("Draft")
	next, _ = m.Update(chatReply{err: context.DeadlineExceeded})
	if next.(model).busy || next.(model).input.Value() != "Draft" {
		t.Fatal("failed reply lost the draft")
	}
}

func TestChatDisplaysSpeakerAndRightAlignedUser(t *testing.T) {
	m := newModel(context.Background(), config.Config{})
	m.chatMode = true
	m.history = []chat.Message{{Role: "user", Content: "Hello"}, {Role: "assistant", Content: "Hi", Name: "wheatley"}}
	view := m.View().Content
	plain := ansi.Strip(view)
	if !strings.Contains(plain, "WHEATLEY") || !strings.Contains(plain, "YOU") || !strings.Contains(plain, "╭") || !strings.Contains(plain, "     ╭") || !strings.Contains(view, "\x1b[1;38;") {
		t.Fatalf("unexpected chat layout: %s", view)
	}
}

func TestChatScroll(t *testing.T) {
	m := newModel(context.Background(), config.Config{})
	m.chatMode = true
	m.history = []chat.Message{{Role: "user", Content: "first"}, {Role: "assistant", Name: "glados", Content: "second"}, {Role: "user", Content: "third"}, {Role: "assistant", Name: "wheatley", Content: "last"}}
	up := tea.KeyPressMsg(tea.Key{Code: tea.KeyUp, Mod: tea.ModShift})
	down := tea.KeyPressMsg(tea.Key{Code: tea.KeyDown, Mod: tea.ModShift})
	for range 100 {
		next, _ := m.Update(up)
		m = next.(model)
	}
	if !strings.Contains(ansi.Strip(m.View().Content), "first") {
		t.Fatal("oldest message not visible")
	}
	limit := m.scroll
	next, _ := m.Update(up)
	if next.(model).scroll != limit {
		t.Fatal("scroll passed the beginning")
	}
	for range 100 {
		next, _ := m.Update(down)
		m = next.(model)
	}
	if m.scroll != 0 || !strings.Contains(ansi.Strip(m.View().Content), "last") {
		t.Fatal("latest message not visible")
	}
}

func TestLongReplyStartsAtBeginningAndCanScrollToEnd(t *testing.T) {
	m := newModel(context.Background(), config.Config{})
	m.chatMode = true
	longReply := "first marker\n" + strings.Repeat("middle line\n", 20) + "last marker"
	next, _ := m.Update(chatReply{text: longReply, user: "hello", character: "glados", language: "en", rate: 1})
	m = next.(model)
	if !strings.Contains(ansi.Strip(m.View().Content), "first marker") {
		t.Fatal("long reply starts outside the viewport")
	}
	down := tea.KeyPressMsg(tea.Key{Code: tea.KeyDown, Mod: tea.ModShift})
	for range 100 {
		next, _ = m.Update(down)
		m = next.(model)
	}
	if !strings.Contains(ansi.Strip(m.View().Content), "last marker") {
		t.Fatal("end of long reply is unreachable")
	}
}

func TestChatUsesAvailableHeight(t *testing.T) {
	m := newModel(context.Background(), config.Config{})
	m.chatMode = true
	next, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 50})
	if next.(model).historyHeight() <= 12 {
		t.Fatal("chat history is capped despite available space")
	}
}

func TestShortChatAlignsToBottom(t *testing.T) {
	m := newModel(context.Background(), config.Config{})
	m.chatMode = true
	m.history = []chat.Message{{Role: "user", Content: "Hello"}}
	lines := strings.Split(ansi.Strip(m.View().Content), "\n")
	for i, line := range lines {
		if strings.Contains(line, "NAVIGATION") {
			if i == 0 || !strings.Contains(lines[i-1], "╰") {
				t.Fatal("message is not aligned to the bottom")
			}
			return
		}
	}
	t.Fatal("navigation line not found")
}

func TestChatInputAtBottomOfPanel(t *testing.T) {
	for _, size := range []struct{ width, height int }{{80, 24}, {240, 60}} {
		m := newModel(context.Background(), config.Config{})
		m.chatMode = true
		next, _ := m.Update(tea.WindowSizeMsg{Width: size.width, Height: size.height})
		m = next.(model)
		lines := strings.Split(ansi.Strip(m.View().Content), "\n")
		mode, bottom := -1, -1
		for i, line := range lines {
			if strings.Contains(line, "NAVIGATION") {
				mode = i
			}
			if strings.Contains(line, "└") {
				bottom = i
			}
		}
		if mode < 0 || bottom-mode != lipgloss.Height(m.input.View())+1 {
			t.Fatalf("%dx%d: mode at %d, bottom at %d", size.width, size.height, mode, bottom)
		}
	}
}

func TestEnterSubmitsChat(t *testing.T) {
	m := newModel(context.Background(), config.Config{})
	m.chatMode = true
	m.input.SetValue("Hello")
	next, cmd := m.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}))
	if cmd == nil || !next.(model).busy {
		t.Fatal("enter did not submit chat")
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
