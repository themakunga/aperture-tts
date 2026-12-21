package tui

import (
	"context"
	"fmt"
	"os"
	"strings"

	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/themakunga/aperture-tts/internal/config"
	"github.com/themakunga/aperture-tts/internal/speech"
)

var characters = []string{"glados", "wheatley", "cave"}
var languages = []string{"es", "en"}
var themes = []struct{ name, accent, text, muted string }{
	{"tokyo-night", "#7aa2f7", "#c0caf5", "#565f89"},
	{"catppuccin-mocha", "#cba6f7", "#cdd6f4", "#7f849c"},
	{"cyberpunk", "#ff2a6d", "#05d9e8", "#d1f7ff"},
	{"solarized-dark", "#268bd2", "#93a1a1", "#657b83"},
}

type played struct{ err error }

type model struct {
	cfg                 config.Config
	ctx                 context.Context
	input               textarea.Model
	character, language int
	theme               int
	busy                bool
	status              string
}

func newModel(ctx context.Context, cfg config.Config) model {
	input := textarea.New()
	input.Placeholder = "Enter text or supported SSML..."
	input.SetWidth(70)
	input.SetHeight(8)
	input.CharLimit = 100000
	input.Focus()
	m := model{cfg: cfg, ctx: ctx, input: input}
	for i, theme := range themes {
		if theme.name == cfg.UI.Theme {
			m.theme = i
			break
		}
	}
	m.applyTheme()
	return m
}

func (m *model) applyTheme() {
	t := themes[m.theme]
	styles := textarea.DefaultDarkStyles()
	styles.Focused.Text = lipgloss.NewStyle().Foreground(lipgloss.Color(t.text))
	styles.Focused.CursorLine = lipgloss.NewStyle()
	styles.Focused.Prompt = lipgloss.NewStyle().Foreground(lipgloss.Color(t.accent))
	styles.Focused.LineNumber = lipgloss.NewStyle().Foreground(lipgloss.Color(t.muted))
	styles.Focused.CursorLineNumber = lipgloss.NewStyle().Foreground(lipgloss.Color(t.accent))
	styles.Focused.Placeholder = lipgloss.NewStyle().Foreground(lipgloss.Color(t.muted))
	styles.Cursor.Color = lipgloss.Color(t.accent)
	m.input.SetStyles(styles)
}

func (m model) Init() tea.Cmd { return textarea.Blink }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		width := msg.Width - 4
		if width < 10 {
			width = 10
		}
		m.input.SetWidth(width)
	case played:
		m.busy = false
		if msg.err != nil {
			m.status = msg.err.Error()
		} else {
			m.status = "Playback complete."
		}
		return m, nil
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "ctrl+n":
			m.character = (m.character + 1) % len(characters)
			return m, nil
		case "ctrl+p":
			m.character = (m.character + len(characters) - 1) % len(characters)
			return m, nil
		case "tab":
			m.language = (m.language + 1) % len(languages)
			return m, nil
		case "ctrl+t":
			m.theme = (m.theme + 1) % len(themes)
			m.applyTheme()
			return m, nil
		case "shift+enter", "ctrl+s":
			if m.busy {
				return m, nil
			}
			text := m.input.Value()
			if strings.TrimSpace(text) == "" {
				m.status = "Enter text first."
				return m, nil
			}
			m.busy = true
			m.status = "Synthesizing..."
			character, language := characters[m.character], languages[m.language]
			return m, func() tea.Msg {
				file, err := os.CreateTemp("", "aperture-tui-*.wav")
				if err != nil {
					return played{err}
				}
				path := file.Name()
				_ = file.Close()
				defer os.Remove(path)
				err = speech.Synthesize(m.ctx, m.cfg, character, language, text, path)
				if err == nil {
					err = speech.Play(m.ctx, m.cfg.Player, path)
				}
				return played{err}
			}
		}
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m model) View() tea.View {
	t := themes[m.theme]
	title := lipgloss.NewStyle().Foreground(lipgloss.Color(t.accent)).Bold(true).Render("APERTURE TTS")
	selection := lipgloss.NewStyle().Foreground(lipgloss.Color(t.text)).Render(fmt.Sprintf("Character: %s    Language: %s    Theme: %s", characters[m.character], languages[m.language], t.name))
	box := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color(t.accent)).Render(m.input.View())
	help := lipgloss.NewStyle().Foreground(lipgloss.Color(t.muted)).Render("Ctrl+N/P: character • Tab: language • Ctrl+T: theme\nShift+Enter or Ctrl+S: speak • Ctrl+C: quit")
	view := tea.NewView(fmt.Sprintf("%s\n\n%s\n\n%s\n\n%s\n%s", title, selection, box, help, m.status))
	view.AltScreen = true
	view.KeyboardEnhancements.ReportAllKeysAsEscapeCodes = true
	return view
}

func Run(cfg config.Config) error {
	if cfg.UI.Theme != "" {
		found := false
		for _, theme := range themes {
			if theme.name == cfg.UI.Theme {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("unknown theme %q", cfg.UI.Theme)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	_, err := tea.NewProgram(newModel(ctx, cfg)).Run()
	return err
}
