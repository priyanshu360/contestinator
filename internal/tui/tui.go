package tui

import (
	"fmt"
	"sync"
	"time"

	"contestinator/codeforces"

	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type tickMsg time.Time

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")).
			Padding(0, 0, 1, 0)

	problemStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("252")).
			Padding(0, 2)

	problemIndexStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("75"))

	problemRatingStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("241"))

	solvedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("76"))

	unsolvedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))

	timerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("208"))

	urlStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("245"))
)

type Model struct {
	problems       []codeforces.Problem
	username       string
	timeRemaining  time.Duration
	solvedProblems map[string]bool
	mu             sync.Mutex
	stopPolling    chan bool
}

func New(problems []codeforces.Problem, username string, minutes int) *Model {
	return &Model{
		problems:       problems,
		username:       username,
		timeRemaining:  time.Duration(minutes) * time.Minute,
		solvedProblems: make(map[string]bool),
		stopPolling:    make(chan bool),
	}
}

func (m *Model) Init() tea.Cmd {
	return tea.Batch(
		m.startTimer(),
		m.startPolling(),
	)
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" || msg.String() == "esc" {
			m.stopPolling <- true
			return m, tea.Quit
		}
		return m, nil

	case tickMsg:
		m.mu.Lock()
		m.timeRemaining -= time.Second
		if m.timeRemaining <= 0 {
			m.timeRemaining = 0
			m.stopPolling <- true
		}
		m.mu.Unlock()
		return m, nil

	case string:
		if msg == "update_submissions" {
			m.checkSubmissions()
		}
		return m, nil
	}
	return m, nil
}

func (m *Model) View() string {
	m.mu.Lock()
	defer m.mu.Unlock()

	solved := 0
	for _, p := range m.problems {
		key := fmt.Sprintf("%d%s", p.ContestID, p.Index)
		if m.solvedProblems[key] {
			solved++
		}
	}

	header := titleStyle.Render("Contestinator - Practice Session")

	var problemsView string
	for i, p := range m.problems {
		key := fmt.Sprintf("%d%s", p.ContestID, p.Index)
		isSolved := m.solvedProblems[key]

		status := "○"
		nameStyle := problemStyle
		if isSolved {
			status = "✓"
			solved++
			nameStyle = nameStyle.Foreground(lipgloss.Color("76"))
		}

		problemsView += fmt.Sprintf("%s %s %s (%s)%s\n",
			status,
			problemIndexStyle.Render(fmt.Sprintf("%d.", i+1)),
			nameStyle.Render(p.Name),
			problemRatingStyle.Render(fmt.Sprintf("%d", p.Rating)),
			urlStyle.Render("  "+codeforces.NewClient().GetProblemURL(p)),
		)
	}

	timeStr := formatTime(m.timeRemaining)
	timer := timerStyle.Render("Time: " + timeStr)
	status := fmt.Sprintf("Solved: %d/%d", solved, len(m.problems))

	footer := lipgloss.NewStyle().
		Foreground(lipgloss.Color("245")).
		Render("Press ESC or Ctrl+C to exit")

	return fmt.Sprintf(`%s
%s

%s

%s | %s
%s
`,
		header,
		problemStyle.Render("Problems:"),
		problemsView,
		timer,
		solvedStyle.Render(status),
		footer,
	)
}

func (m *Model) startTimer() tea.Cmd {
	ticker := time.NewTicker(time.Second)
	return func() tea.Msg {
		for {
			select {
			case <-ticker.C:
				return tickMsg(time.Now())
			case <-m.stopPolling:
				ticker.Stop()
				return nil
			}
		}
	}
}

func (m *Model) startPolling() tea.Cmd {
	return func() tea.Msg {
		ticker := time.NewTicker(30 * time.Second)
		for {
			select {
			case <-ticker.C:
				return "update_submissions"
			case <-m.stopPolling:
				ticker.Stop()
				return nil
			}
		}
	}
}

func (m *Model) checkSubmissions() {
	cf := codeforces.NewClient()
	submissions, err := cf.GetUserSubmissions(m.username)
	if err != nil {
		return
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	for _, sub := range submissions {
		key := fmt.Sprintf("%d%s", sub.Problem.ContestID, sub.Problem.Index)
		for _, p := range m.problems {
			problemKey := fmt.Sprintf("%d%s", p.ContestID, p.Index)
			if problemKey == key && sub.Verdict == "OK" {
				m.solvedProblems[problemKey] = true
			}
		}
	}
}

func formatTime(d time.Duration) string {
	mins := int(d.Minutes())
	secs := int(d.Seconds()) % 60
	return fmt.Sprintf("%02d:%02d", mins, secs)
}

func Run(problems []codeforces.Problem, username string, minutes int) error {
	m := New(problems, username, minutes)
	p := tea.NewProgram(m)
	if _, err := p.Run(); err != nil {
		return fmt.Errorf("error running TUI: %w", err)
	}
	return nil
}
