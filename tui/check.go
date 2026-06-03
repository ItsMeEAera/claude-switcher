package tui

import (
	"fmt"
	"strings"

	"github.com/ItsMeEAera/claude-switcher/api"
	"github.com/ItsMeEAera/claude-switcher/config"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type CheckModel struct {
	profiles []config.Profile
	statuses map[string]*checkStatus
	spinner  spinner.Model
	done     bool
}

func NewCheck(profiles []config.Profile) CheckModel {
	s := spinner.New()
	s.Spinner = spinner.MiniDot
	s.Style = lipgloss.NewStyle().Foreground(Dim)

	return CheckModel{
		profiles: profiles,
		statuses: make(map[string]*checkStatus),
		spinner:  s,
	}
}

func (m CheckModel) Init() tea.Cmd {
	for _, p := range m.profiles {
		m.statuses[p.Name] = &checkStatus{checking: true}
	}

	cmds := []tea.Cmd{m.spinner.Tick}
	for _, p := range m.profiles {
		p := p
		cmds = append(cmds, func() tea.Msg {
			err := api.CheckEndpoint(p.BaseURL, p.APIKey)
			return statusResult{name: p.Name, err: err}
		})
	}
	return tea.Batch(cmds...)
}

func (m CheckModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		}
	case statusResult:
		if st, ok := m.statuses[msg.name]; ok {
			st.checking = false
			st.done = true
			st.err = msg.err
		}
		if m.allDone() {
			m.done = true
			return m, tea.Quit
		}
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m CheckModel) View() string {
	var b strings.Builder
	b.WriteString("\n")
	b.WriteString("  " + TitleStyle.Render("claude-switcher") + "  " + SubtitleStyle.Render("checking endpoints") + "\n\n")

	for _, p := range m.profiles {
		b.WriteString(fmt.Sprintf("  %s  %s\n", m.renderCheckBadge(p.Name), profileNameStyle(p.Name, false)))
		b.WriteString(fmt.Sprintf("     %s\n", URLStyle.Render(extractHost(p.BaseURL))))
	}

	if !m.done {
		b.WriteString("\n")
		b.WriteString("  " + HelpStyle.Render("q quit"))
	}
	b.WriteString("\n")
	return b.String()
}

func (m CheckModel) HasErrors() bool {
	for _, st := range m.statuses {
		if st.err != nil {
			return true
		}
	}
	return false
}

func (m CheckModel) allDone() bool {
	if len(m.profiles) == 0 {
		return true
	}
	for _, p := range m.profiles {
		st, ok := m.statuses[p.Name]
		if !ok || !st.done {
			return false
		}
	}
	return true
}

func (m CheckModel) renderCheckBadge(name string) string {
	st, ok := m.statuses[name]
	if !ok || st.checking {
		return m.spinner.View()
	}
	if st.err != nil {
		return ErrorStyle.Render("✗ " + st.err.Error())
	}
	return SuccessStyle.Render("✓ online")
}

func profileNameStyle(name string, selected bool) string {
	if selected {
		return lipgloss.NewStyle().Foreground(White).Bold(true).Render(name)
	}
	return InactiveStyle.Render(name)
}
