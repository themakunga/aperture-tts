package tui

import (
	"context"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"
	"time"

	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/themakunga/aperture-tts/internal/chat"
	"github.com/themakunga/aperture-tts/internal/config"
	"github.com/themakunga/aperture-tts/internal/markup"
	"github.com/themakunga/aperture-tts/internal/speech"
)

var characters = []string{"glados", "wheatley", "cave"}
var languages = []string{"es", "en"}

const apertureLogo = `⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⢀⣀⣀⣀⣀⣠⣄⣀⣀⣀⣀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀
⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⢀⠀⢤⣶⣾⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣶⣦⣤⡀⢀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀
⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⣠⣴⣾⣿⣷⣮⣉⠻⢿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣷⠸⣷⣦⣄⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀
⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⣠⣴⣿⣿⣿⣿⣿⣿⣿⣿⣷⣦⡉⠻⢿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⡄⣿⣿⣿⣿⣶⣄⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀
⠀⠀⠀⠀⠀⠀⠀⠀⠀⣠⣾⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣷⣤⡉⠻⢿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣇⢸⣿⣿⣿⣿⣿⣷⣤⡀⠀⠀⠀⠀⠀⠀⠀⠀
⠀⠀⠀⠀⠀⠀⠀⣠⣾⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣷⣄⡙⠻⣿⣿⣿⣿⣿⣿⣿⣿⣿⠈⣿⣿⣿⣿⣿⣿⣿⣷⣄⠀⠀⠀⠀⠀⠀⠀
⠀⠀⠀⠀⠀⢀⣾⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⠿⠿⠿⠷⠀⠙⠻⣿⣿⣿⣿⣿⣿⣿⡆⢻⣿⣿⣿⣿⣿⣿⣿⣿⣷⡀⠀⠀⠀⠀⠀
⠀⠀⠀⠀⣠⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⡿⠿⠟⠛⠛⠋⠉⠉⠁⠀⠀⠀⠀⠀⠀⠀⠀⠀⠙⠻⣿⣿⣿⣿⣇⢸⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣄⠀⠀⠀⠀
⠀⠀⠀⣰⣿⣿⢿⠿⠿⠛⣛⣛⣉⣭⣭⣤⣶⣶⠆⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠙⠿⣿⣿⠀⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⡆⠀⠀⠀
⠀⠀⢠⣥⣴⣶⣶⣿⣿⣿⣿⣿⣿⣿⣿⣿⡿⠁⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠈⠙⠇⢹⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⡿⠀⠀⠀
⠀⢀⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⠏⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⢸⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⠟⣴⣿⡀⠀
⠀⣼⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⡿⠃⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⣿⣿⣿⣿⣿⣿⣿⡿⢃⣾⣿⣿⣧⠀
⢀⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⡟⠁⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⢹⣿⣿⣿⣿⣿⡟⢡⣾⣿⣿⣿⣿⠀
⢸⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⠋⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠈⣿⣿⣿⣿⠏⣴⣿⣿⣿⣿⣿⣿⡆
⢸⣿⣿⣿⣿⣿⣿⣿⣿⡿⢃⣾⡇⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⢿⣿⡿⢁⣾⣿⣿⣿⣿⣿⣿⣿⡇
⢸⣿⣿⣿⣿⣿⣿⡿⢃⣾⣿⣧⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⢸⡿⢡⣾⣿⣿⣿⣿⣿⣿⣿⣿⡇
⢸⣿⣿⣿⣿⣿⣿⠟⣡⣿⣿⣿⣿⡀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠈⣰⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⠇
⠈⣿⣿⣿⣿⣿⢋⣴⣿⣿⣿⣿⣿⡇⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⢀⣴⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⠀
⠀⢻⣿⣿⡿⣡⣾⣿⣿⣿⣿⣿⣿⣿⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⢠⣾⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⡏⠀
⠀⠈⣿⠟⣰⣿⣿⣿⣿⣿⣿⣿⣿⣿⡄⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⣰⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⠁⠀
⠀⠀⠁⣼⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⡇⢰⣄⡀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⢀⣾⣿⣿⣿⣿⣿⣿⣿⣿⣿⠟⠿⢛⠃⠀⠀
⠀⠀⠀⠹⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⠀⣿⣿⣶⣄⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⢠⡿⠿⠿⢟⢛⣛⣩⣭⣭⣶⣶⣷⣿⣿⠟⠀⠀⠀
⠀⠀⠀⠀⠘⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⡆⢹⣿⣿⣿⣿⣶⣄⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⣀⣀⣀⣤⣤⣴⣶⣶⣾⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⠏⠀⠀⠀⠀
⠀⠀⠀⠀⠀⠈⢿⣿⣿⣿⣿⣿⣿⣿⣿⣧⠸⣿⣿⣿⣿⣿⣿⣿⣦⣄⠀⢤⣴⣶⣾⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⡿⠃⠀⠀⠀⠀⠀
⠀⠀⠀⠀⠀⠀⠀⠙⣿⣿⣿⣿⣿⣿⣿⡀⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣦⣈⠛⢿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⡿⠏⠀⠀⠀⠀⠀⠀⠀
⠀⠀⠀⠀⠀⠀⠀⠀⠈⠻⢿⣿⣿⣿⣿⣿⡇⢹⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣦⣈⠛⢿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⡿⠛⠁⠀⠀⠀⠀⠀⠀⠀⠀
⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠙⠿⣿⣿⣿⣷⠘⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣷⣦⣉⠻⢿⣿⣿⣿⣿⣿⣿⣿⠿⠋⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀
⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠙⠻⢿⡄⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣷⣤⡉⠻⢿⣿⡿⠟⠋⠁⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀
⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠈⠛⠻⠿⢿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⡿⠿⠷⠂⠁⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀
⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠈⠉⠉⠉⠉⠉⠉⠉⠉⠉⠉⠉⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀`

var themes = []struct{ name, accent, text, muted, background string }{
	{"aperture", "#ff9a35", "#ffd2a0", "#b67a45", "#100f0d"},
	{"tokyo-night", "#7aa2f7", "#c0caf5", "#787fa8", "#1a1b26"},
	{"catppuccin-mocha", "#cba6f7", "#cdd6f4", "#a6adc8", "#1e1e2e"},
	{"cyberpunk", "#ff2a6d", "#05d9e8", "#a9e6eb", "#120a1c"},
	{"solarized-dark", "#268bd2", "#93a1a1", "#839496", "#002b36"},
}

type synthesized struct {
	path, text string
	duration   time.Duration
	err        error
}
type played struct{ err error }
type playbackTick time.Time
type chatReply struct {
	text, user, character, language string
	rate                            float64
	err                             error
}

type model struct {
	cfg                    config.Config
	ctx                    context.Context
	tempDir                string
	input                  textarea.Model
	character, language    int
	theme                  int
	width, height          int
	speed                  int
	editing, busy, playing bool
	status                 string
	transcript             []rune
	visible                int
	started                time.Time
	duration               time.Duration
	chatMode               bool
	chatConfig             chat.Config
	history                []chat.Message
	scroll                 int
}

func newModel(ctx context.Context, cfg config.Config) model {
	input := textarea.New()
	input.Placeholder = "Ctrl+E to write a message..."
	input.ShowLineNumbers = false
	input.SetHeight(4)
	input.CharLimit = 100000
	m := model{cfg: cfg, ctx: ctx, input: input, width: 80, height: 24, speed: 100}
	for i, theme := range themes {
		if theme.name == cfg.UI.Theme {
			m.theme = i
			break
		}
	}
	m.applyTheme()
	m.resize()
	return m
}

func (m *model) applyTheme() {
	t := themes[m.theme]
	styles := textarea.DefaultDarkStyles()
	styles.Focused.Text = lipgloss.NewStyle().Foreground(lipgloss.Color(t.text))
	styles.Blurred.Text = styles.Focused.Text
	styles.Focused.CursorLine = lipgloss.NewStyle()
	styles.Blurred.CursorLine = lipgloss.NewStyle()
	styles.Focused.Prompt = lipgloss.NewStyle().Foreground(lipgloss.Color(t.accent))
	styles.Blurred.Prompt = styles.Focused.Prompt
	styles.Focused.Placeholder = lipgloss.NewStyle().Foreground(lipgloss.Color(t.muted))
	styles.Blurred.Placeholder = styles.Focused.Placeholder
	styles.Cursor.Color = lipgloss.Color(t.accent)
	m.input.SetStyles(styles)
}

func (m *model) resize() {
	left, _ := panelWidths(m.width)
	width := left - 4
	if width < 8 {
		width = 8
	}
	m.input.SetWidth(width)
	height := (m.height - 14) / 2
	if height < 2 {
		height = 2
	}
	if height > 6 {
		height = 6
	}
	m.input.SetHeight(height)
}

func panelWidths(width int) (int, int) {
	if width < 64 {
		if width < 20 {
			return 20, 20
		}
		return width, width
	}
	left := (width - 1) / 2
	return left, width - left - 1
}

func tick() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(now time.Time) tea.Msg { return playbackTick(now) })
}
func (m model) Init() tea.Cmd { return textarea.Blink }

func (m model) synthesize(text, character, language string, rate float64) tea.Cmd {
	return func() tea.Msg {
		f, err := os.CreateTemp(m.tempDir, "speech-*.wav")
		if err != nil {
			return synthesized{err: err}
		}
		path := f.Name()
		_ = f.Close()
		err = speech.SynthesizeAtRate(m.ctx, m.cfg, character, language, text, path, rate)
		if err != nil {
			_ = os.Remove(path)
			return synthesized{err: err}
		}
		duration, err := speech.Duration(path)
		if err != nil {
			_ = os.Remove(path)
			return synthesized{err: err}
		}
		return synthesized{path: path, text: spokenText(text), duration: duration}
	}
}

func spokenText(input string) string {
	segments, err := markup.Parse(input)
	if err != nil {
		return input
	}
	var parts []string
	for _, part := range segments {
		if text := strings.TrimSpace(part.Text); text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, " ")
}

func recentLines(text string, width, height int) string {
	wrapped := lipgloss.NewStyle().Width(width).Render(text)
	lines := strings.Split(wrapped, "\n")
	if len(lines) > height {
		lines = lines[len(lines)-height:]
	}
	return strings.Join(lines, "\n")
}

func (m model) historyHeight() int {
	height := m.height - m.input.Height() - 12
	if m.width < 64 {
		height = m.height - m.input.Height() - 17
	}
	height = max(height, 3)
	if m.chatMode && m.height >= 24 {
		height = max(height, 8)
	}
	if m.chatMode {
		return height
	}
	return min(height, 12)
}

func (m model) chatLines(inner int) []string {
	t := themes[m.theme]
	var messages []string
	for _, message := range m.history {
		name := strings.ToUpper(message.Name)
		align := lipgloss.Left
		if message.Role == "user" {
			name, align = "YOU", lipgloss.Right
		}
		if name == "CAVE" {
			name = "CAVE JOHNSON"
		}
		contentWidth := max(1, inner*3/4-4)
		content := lipgloss.NewStyle().Foreground(lipgloss.Color(t.accent)).Bold(true).Render(name) + "\n" + message.Content
		bubble := lipgloss.NewStyle().Width(contentWidth).Padding(0, 1).
			Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color(t.muted)).Render(content)
		messages = append(messages, lipgloss.PlaceHorizontal(inner, align, bubble))
	}
	return strings.Split(strings.Join(messages, "\n"), "\n")
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.resize()
	case chatReply:
		if msg.err != nil {
			m.busy = false
			m.status = msg.err.Error()
			return m, nil
		}
		m.history = append(m.history, chat.Message{Role: "user", Content: msg.user}, chat.Message{Role: "assistant", Content: msg.text, Name: msg.character})
		left, _ := panelWidths(m.width)
		latest := m
		latest.history = m.history[len(m.history)-1:]
		m.scroll = max(0, len(latest.chatLines(max(8, left-4)))-m.historyHeight())
		if m.input.Value() == msg.user {
			m.input.Reset()
		}
		m.status = "Synthesizing..."
		return m, m.synthesize("<speak>"+html.EscapeString(msg.text)+"</speak>", msg.character, msg.language, msg.rate)
	case synthesized:
		if msg.err != nil {
			m.busy = false
			m.status = msg.err.Error()
			return m, nil
		}
		m.playing = true
		m.started = time.Now()
		m.duration = msg.duration
		m.transcript = []rune(msg.text)
		m.visible = 0
		m.status = "Playing · text timing is approximate"
		return m, tea.Batch(tick(), func() tea.Msg {
			defer os.Remove(msg.path)
			return played{speech.Play(m.ctx, m.cfg.Player, msg.path)}
		})
	case playbackTick:
		if !m.playing {
			return m, nil
		}
		elapsed := time.Time(msg).Sub(m.started)
		if elapsed < 0 {
			elapsed = 0
		}
		if m.duration > 0 {
			m.visible = int(float64(len(m.transcript)) * elapsed.Seconds() / m.duration.Seconds())
		}
		if m.visible > len(m.transcript) {
			m.visible = len(m.transcript)
		}
		return m, tick()
	case played:
		m.busy = false
		m.playing = false
		if msg.err != nil {
			m.status = msg.err.Error()
		} else {
			m.visible = len(m.transcript)
			m.status = "Playback complete."
		}
		return m, nil
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "ctrl+e":
			m.editing = !m.editing
			if m.editing {
				cmd := m.input.Focus()
				return m, cmd
			}
			m.input.Blur()
			return m, nil
		case "esc":
			if m.editing {
				m.editing = false
				m.input.Blur()
				return m, nil
			}
		case "tab":
			m.language = (m.language + 1) % len(languages)
			return m, nil
		case "ctrl+t":
			m.theme = (m.theme + 1) % len(themes)
			m.applyTheme()
			return m, nil
		case "shift+up", "shift+down":
			if !m.chatMode {
				break
			}
			left, _ := panelWidths(m.width)
			limit := max(0, len(m.chatLines(max(8, left-4)))-m.historyHeight())
			m.scroll = min(m.scroll, limit)
			if msg.String() == "shift+up" {
				m.scroll = min(m.scroll+1, limit)
			} else {
				m.scroll = max(0, m.scroll-1)
			}
			return m, nil
		case "enter", "shift+enter", "ctrl+s":
			if msg.String() == "enter" && !m.chatMode {
				break
			}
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
			m.visible = 0
			m.transcript = nil
			character, language, rate := characters[m.character], languages[m.language], float64(m.speed)/100
			if m.chatMode {
				m.status = "Waiting for response..."
				history := append(append([]chat.Message(nil), m.history...), chat.Message{Role: "user", Content: text})
				return m, func() tea.Msg {
					response, err := chat.Reply(m.ctx, m.chatConfig, history, language, character)
					if err == nil {
						return chatReply{text: response, user: text, character: character, language: language, rate: rate}
					}
					return chatReply{err: err}
				}
			}
			return m, m.synthesize(text, character, language, rate)
		}
		if !m.editing {
			switch msg.String() {
			case "q":
				return m, tea.Quit
			case "up", "ctrl+p":
				m.character = (m.character + len(characters) - 1) % len(characters)
			case "down", "ctrl+n":
				m.character = (m.character + 1) % len(characters)
			case "left":
				if m.speed > 50 {
					m.speed -= 10
				}
			case "right":
				if m.speed < 200 {
					m.speed += 10
				}
			}
			return m, nil
		}
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m model) View() tea.View {
	t := themes[m.theme]
	accent := lipgloss.NewStyle().Foreground(lipgloss.Color(t.accent))
	muted := lipgloss.NewStyle().Foreground(lipgloss.Color(t.muted))
	text := lipgloss.NewStyle().Foreground(lipgloss.Color(t.text))
	bar := accent.Bold(true).Render(" APERTURE TTS  /  VOICE INTERFACE") + "\n" + muted.Render(" CTRL+E EDIT  SHIFT+ENTER PLAY  ↑↓ VOICE  ←→ SPEED  TAB LANG  ^T THEME  Q/^C EXIT")
	if m.chatMode {
		bar = accent.Bold(true).Render(" APERTURE CHAT  /  CONVERSATION") + "\n" + muted.Render(" CTRL+E EDIT  ENTER SEND  SHIFT+↑↓ SCROLL  ↑↓ VOICE  ←→ SPEED  TAB LANG  ^T THEME  Q/^C EXIT")
		if m.chatConfig.Provider == "chatgpt" {
			bar += "\n" + muted.Render(" CHATGPT PLAN  ·  Manage usage: https://chatgpt.com/settings/usage")
		}
	}
	leftWidth, rightWidth := panelWidths(m.width)
	inner := leftWidth - 4
	if inner < 8 {
		inner = 8
	}
	historyHeight := m.historyHeight()
	visible := "Waiting for a message."
	if len(m.transcript) > 0 {
		visible = string(m.transcript[:m.visible])
	}
	history := lipgloss.NewStyle().Foreground(lipgloss.Color(t.text)).Width(inner).Height(historyHeight).MaxHeight(historyHeight).Render(recentLines(visible, inner, historyHeight))
	if m.chatMode && len(m.history) > 0 {
		lines := m.chatLines(inner)
		end := len(lines) - min(m.scroll, max(0, len(lines)-historyHeight))
		lines = lines[max(0, end-historyHeight):end]
		history = lipgloss.NewStyle().Foreground(lipgloss.Color(t.text)).Width(inner).Height(historyHeight).MaxHeight(historyHeight).AlignVertical(lipgloss.Bottom).Render(strings.Join(lines, "\n"))
	}
	mode := "NAVIGATION · Ctrl+E to edit"
	if m.editing {
		mode = "EDITING · Esc to navigate"
	}
	header := accent.Bold(true).Render("TRANSMISSION") + "\n" + muted.Render("Playback text · approximate timing")
	if m.chatMode {
		header = accent.Bold(true).Render("CONVERSATION") + "\n" + muted.Render("Messages remain in this session")
	}
	footer := history + "\n" + muted.Render(mode) + "\n" + m.input.View()
	leftContent := header + "\n\n" + footer
	frame := lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(lipgloss.Color(t.accent))
	left := frame.Width(leftWidth - 2).Render(leftContent)
	var voices []string
	for i, character := range characters {
		marker := "  "
		if i == m.character {
			marker = "› "
		}
		line := marker + strings.ToUpper(character)
		if i == m.character {
			voices = append(voices, accent.Bold(true).Render(line))
		} else {
			voices = append(voices, muted.Render(line))
		}
	}
	logo := "    ◢████◣\n  ◢██◤  ◥██◣\n  ██◣ ◉ ◢██\n  ◥██◣  ◢██◤\n    ◥████◤\n APERTURE SCIENCE"
	if rightWidth-2 >= lipgloss.Width(apertureLogo) && m.height >= lipgloss.Height(apertureLogo)+17 {
		logo = apertureLogo + "\n APERTURE SCIENCE"
	}
	rightContent := accent.Bold(true).Render("VOICE SELECT") + "\n\n" + strings.Join(voices, "\n") + "\n\n" + text.Render(fmt.Sprintf("LANGUAGE  %s", strings.ToUpper(languages[m.language]))) + "\n" + text.Render(fmt.Sprintf("SPEED     %.1fx", float64(m.speed)/100)) + "\n" + muted.Render("Applies to next playback") + "\n\n" + accent.Render(logo) + "\n\n" + muted.Render("THEME  "+t.name)
	if m.width < 64 {
		rightContent = accent.Bold(true).Render("VOICE SELECT") + "  " + text.Render(strings.ToUpper(characters[m.character])) + "  " + text.Render(strings.ToUpper(languages[m.language])) + "\n" + text.Render(fmt.Sprintf("SPEED %.1fx", float64(m.speed)/100)) + "  " + accent.Render("◢◤ APERTURE SCIENCE")
	}
	right := frame.Width(rightWidth - 2).Render(rightContent)
	var panels string
	if m.width < 64 {
		panels = lipgloss.JoinVertical(lipgloss.Left, left, right)
	} else {
		height := max(lipgloss.Height(left), lipgloss.Height(right))
		if m.chatMode {
			leftContent = header + strings.Repeat("\n", 2+height-lipgloss.Height(left)) + footer
		}
		left = frame.Width(leftWidth - 2).Height(height).Render(leftContent)
		right = frame.Width(rightWidth - 2).Height(height).Render(rightContent)
		panels = lipgloss.JoinHorizontal(lipgloss.Top, left, " ", right)
	}
	status := m.status
	if status == "" {
		status = "Ready"
	}
	view := tea.NewView(bar + "\n\n" + panels + "\n" + muted.Render(status))
	view.AltScreen = true
	view.BackgroundColor = lipgloss.Color(t.background)
	view.KeyboardEnhancements.ReportAllKeysAsEscapeCodes = true
	return view
}

func Run(cfg config.Config) error {
	return run(cfg, nil)
}

func RunChat(cfg config.Config, chatCfg chat.Config) error {
	return run(cfg, &chatCfg)
}

func run(cfg config.Config, chatCfg *chat.Config) error {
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
	dir, err := os.MkdirTemp("", "aperture-tui-*")
	if err != nil {
		cancel()
		return err
	}
	defer func() {
		cancel()
		_ = os.RemoveAll(dir)
	}()
	m := newModel(ctx, cfg)
	if chatCfg != nil {
		m.chatMode = true
		m.chatConfig = *chatCfg
	}
	m.tempDir = filepath.Clean(dir)
	_, err = tea.NewProgram(m).Run()
	return err
}
