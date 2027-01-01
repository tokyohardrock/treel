package tui

import (
	"fmt"
	"regexp"
	"strings"

	"charm.land/lipgloss/v2"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/tokyohardrock/treel/internal/renderer"
	"github.com/tokyohardrock/treel/internal/shared"
)

var (
	ansiRe         = regexp.MustCompile(`\x1b\[[0-9;]*m`)
	highlightStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("15")).
			Foreground(lipgloss.Color("0"))
	statusStyle = lipgloss.NewStyle().Reverse(true)
)

type treeModel struct {
	lines  []string
	cursor int
	offset int
	width  int
	height int
}

func (m treeModel) Init() tea.Cmd { return nil }

func (m treeModel) visible() int {
	return max(m.height-1, 1)
}

func (m *treeModel) clamp(cursorChange, offsetChange bool) {
	if len(m.lines) == 0 {
		return
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor > len(m.lines)-1 {
		m.cursor = len(m.lines) - 1
	}
	if m.offset < 0 {
		m.offset = 0
	}
	if m.offset > max(len(m.lines)-1-m.visible()+1, 0) {
		m.offset = max(len(m.lines)-1-m.visible()+1, 0)
	}
	if m.cursor < m.offset {
		if cursorChange {
			m.offset = m.cursor
			return
		}
		m.cursor = m.offset
	}
	if m.cursor >= m.offset+m.visible() {
		if cursorChange {
			m.offset = m.cursor - m.visible() + 1
			return
		}
		m.cursor = m.offset + m.visible() - 1
	}
}

func (m treeModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cursorChange, offsetChange := false, false
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			return m, tea.Quit
		case "up", "k":
			m.cursor--
			cursorChange = true
		case "down", "j":
			m.cursor++
			cursorChange = true
		case "ctrl+up":
			m.offset--
			offsetChange = true
		case "ctrl+down":
			m.offset++
			offsetChange = true
		case "pgup":
			m.cursor -= m.visible()
			cursorChange = true
		case "pgdown":
			m.cursor += m.visible()
			cursorChange = true
		case "g", "home":
			m.cursor = 0
			cursorChange = true
		case "G", "end":
			m.cursor = len(m.lines) - 1
			cursorChange = true
		}
	}

	m.clamp(cursorChange, offsetChange)
	return m, nil
}

func (m treeModel) View() string {
	if m.height == 0 {
		return ""
	}

	var b strings.Builder
	end := min(m.offset+m.visible(), len(m.lines))

	for i := m.offset; i < end; i++ {
		if i == m.cursor {
			plain := ansiRe.ReplaceAllString(m.lines[i], "")
			b.WriteString(highlightStyle.Width(m.width).MaxWidth(m.width).Render(plain))
		} else {
			b.WriteString(lipgloss.NewStyle().MaxWidth(m.width).Render(m.lines[i]))
		}
		b.WriteString("\n")
	}

	for i := end - m.offset; i < m.visible(); i++ {
		b.WriteString("\n")
	}

	status := fmt.Sprintf(" %d/%d  ↑/↓ move  ctrl+↑/ctrl+↓ page up/down  g/G top/bottom  q quit",
		m.cursor+1, len(m.lines))
	b.WriteString(statusStyle.Width(m.width).MaxWidth(m.width).Render(status))

	return b.String()
}

func Interactive(entries []shared.EntryMeadata) error {
	p := tea.NewProgram(treeModel{lines: renderer.Render(entries)}, tea.WithAltScreen())
	_, err := p.Run()
	return err
}
