package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/nille/wikitimeline/game"
	"github.com/nille/wikitimeline/wiki"
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#00FFFF")).
			Align(lipgloss.Center)

	subtitleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#888888"))

	eventStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#555555")).
			Padding(0, 1).
			Width(70)

	selectedStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#00FFFF")).
			Padding(0, 1).
			Width(70)

	grabbedStyle = lipgloss.NewStyle().
			Border(lipgloss.DoubleBorder()).
			BorderForeground(lipgloss.Color("#FFFF00")).
			Padding(0, 1).
			Width(70)

	correctStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#00FF00")).
			Padding(0, 1).
			Width(70)

	wrongStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#FF0000")).
			Padding(0, 1).
			Width(70)

	yearStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFF00"))

	scoreStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#00FF00"))

	dimStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#666666"))

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#555555"))
)

// Messages
type roundLoadedMsg struct {
	events  []wiki.Event
	correct []wiki.Event
}
type errMsg struct{ err error }

type Model struct {
	state  *game.State
	client *wiki.Client
	width  int
	height int
	err    error
}

func NewModel(rounds int) Model {
	return Model{
		state:  game.New(rounds),
		client: wiki.NewClient(),
	}
}

func (m Model) Init() tea.Cmd {
	return m.loadRound()
}

func (m Model) loadRound() tea.Cmd {
	client := m.client
	return func() tea.Msg {
		events, correct, err := game.FetchRound(client)
		if err != nil {
			return errMsg{err}
		}
		return roundLoadedMsg{events: events, correct: correct}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case roundLoadedMsg:
		m.state.SetRound(msg.events, msg.correct)
		return m, nil

	case errMsg:
		m.err = msg.err
		return m, nil

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, keys.Quit):
			return m, tea.Quit
		case key.Matches(msg, keys.ForceQuit):
			return m, tea.Quit
		}

		if m.state.Loading {
			return m, nil
		}

		if m.state.Done {
			switch {
			case key.Matches(msg, keys.Restart):
				m.state = game.New(m.state.Rounds)
				return m, m.loadRound()
			}
			return m, nil
		}

		if m.state.Revealed {
			switch {
			case key.Matches(msg, keys.Next):
				if m.state.NextRound() {
					return m, m.loadRound()
				}
				return m, nil
			}
			return m, nil
		}

		switch {
		case key.Matches(msg, keys.Up):
			m.state.MoveUp()
		case key.Matches(msg, keys.Down):
			m.state.MoveDown()
		case key.Matches(msg, keys.Grab):
			m.state.ToggleGrab()
		case key.Matches(msg, keys.Submit):
			m.state.Submit()
		}
	}

	return m, nil
}

func (m Model) View() string {
	if m.err != nil {
		return fmt.Sprintf("\n  Error: %v\n\n  Press q to quit.\n", m.err)
	}

	if m.state.Loading {
		return m.viewLoading()
	}

	if m.state.Done {
		return m.viewDone()
	}

	return m.viewPlaying()
}

func (m Model) viewLoading() string {
	var b strings.Builder
	b.WriteString("\n")
	b.WriteString(titleStyle.Render("🕰  WikiTimeline"))
	b.WriteString("\n\n")
	b.WriteString(subtitleStyle.Render("  ⏳ Finding events with dates... please wait"))
	b.WriteString("\n")
	return b.String()
}

func (m Model) viewPlaying() string {
	var b strings.Builder

	header := fmt.Sprintf("🕰  WikiTimeline  —  Round %d/%d  —  Score: %d/%d",
		m.state.Round, m.state.Rounds, m.state.Score, m.state.Total)
	b.WriteString("\n")
	b.WriteString(titleStyle.Render(header))
	b.WriteString("\n")

	if !m.state.Revealed {
		b.WriteString(subtitleStyle.Render("  Sort these events from oldest to newest"))
	} else {
		b.WriteString(subtitleStyle.Render("  Results — correct positions shown"))
	}
	b.WriteString("\n\n")

	for i, ev := range m.state.Events {
		b.WriteString(m.renderEvent(i, ev))
		b.WriteString("\n")
	}

	b.WriteString("\n")
	if m.state.Revealed {
		if m.state.Round < m.state.Rounds {
			b.WriteString(helpStyle.Render("  Enter → next round  •  q → quit"))
		} else {
			b.WriteString(helpStyle.Render("  Enter → final score  •  q → quit"))
		}
	} else {
		grab := "Space → grab"
		if m.state.Grabbed {
			grab = "Space → drop"
		}
		b.WriteString(helpStyle.Render(fmt.Sprintf("  ↑↓ → move  •  %s  •  Enter → submit  •  q → quit", grab)))
	}
	b.WriteString("\n")

	return b.String()
}

func (m Model) renderEvent(idx int, ev wiki.Event) string {
	title := ev.Title
	if len(title) > 50 {
		title = title[:47] + "..."
	}

	extract := ev.Extract
	if len(extract) > 120 {
		extract = extract[:117] + "..."
	}

	var content string
	if m.state.Revealed {
		pos := "✗"
		if idx < len(m.state.Correct) && ev.Title == m.state.Correct[idx].Title {
			pos = "✓"
		}
		content = fmt.Sprintf("%s  %s  %s\n%s",
			pos,
			yearStyle.Render(fmt.Sprintf("[%d]", ev.Year)),
			lipgloss.NewStyle().Bold(true).Render(title),
			dimStyle.Render(extract))
	} else {
		kindTag := kindLabel(ev.DateKind)
		num := fmt.Sprintf("%d.", idx+1)
		content = fmt.Sprintf("%s  %s  %s\n%s",
			dimStyle.Render(num),
			lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFFFFF")).Render(title),
			dimStyle.Render(kindTag),
			dimStyle.Render(extract))
	}

	style := eventStyle
	if m.state.Revealed {
		if idx < len(m.state.Correct) && ev.Title == m.state.Correct[idx].Title {
			style = correctStyle
		} else {
			style = wrongStyle
		}
	} else if idx == m.state.Cursor {
		if m.state.Grabbed {
			style = grabbedStyle
		} else {
			style = selectedStyle
		}
	}

	return "  " + style.Render(content)
}

func (m Model) viewDone() string {
	var b strings.Builder
	b.WriteString("\n")
	b.WriteString(titleStyle.Render("🕰  WikiTimeline  —  Game Over!"))
	b.WriteString("\n\n")

	b.WriteString(fmt.Sprintf("  Final Score: %s\n",
		scoreStyle.Render(fmt.Sprintf("%d/%d (%.0f%%)", m.state.Score, m.state.Total, m.state.Accuracy()))))
	b.WriteString("\n")

	var rating string
	acc := m.state.Accuracy()
	switch {
	case acc >= 90:
		rating = "🏆 Historian!"
	case acc >= 70:
		rating = "📚 Scholar"
	case acc >= 50:
		rating = "🎓 Student"
	case acc >= 30:
		rating = "📖 Novice"
	default:
		rating = "🤷 Time traveler (lost)"
	}
	b.WriteString(fmt.Sprintf("  %s\n\n", rating))
	b.WriteString(helpStyle.Render("  r → play again  •  q → quit"))
	b.WriteString("\n")

	return b.String()
}

func kindLabel(kind string) string {
	switch kind {
	case "born":
		return "[Person · born ████]"
	case "founded":
		return "[Founded ████]"
	case "established":
		return "[Established ████]"
	default:
		return "[Event · ████]"
	}
}

type keyMap struct {
	Up        key.Binding
	Down      key.Binding
	Grab      key.Binding
	Submit    key.Binding
	Next      key.Binding
	Quit      key.Binding
	ForceQuit key.Binding
	Restart   key.Binding
}

var keys = keyMap{
	Up:        key.NewBinding(key.WithKeys("up", "k")),
	Down:      key.NewBinding(key.WithKeys("down", "j")),
	Grab:      key.NewBinding(key.WithKeys(" ")),
	Submit:    key.NewBinding(key.WithKeys("enter")),
	Next:      key.NewBinding(key.WithKeys("enter")),
	Quit:      key.NewBinding(key.WithKeys("q", "esc")),
	ForceQuit: key.NewBinding(key.WithKeys("ctrl+c")),
	Restart:   key.NewBinding(key.WithKeys("r")),
}
