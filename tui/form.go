package tui

import (
	"fmt"
	"strings"

	"github.com/ItsMeEAera/claude-switcher/config"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type FormModel struct {
	inputs   []textinput.Model
	focused  int
	done     bool
	cancel   bool
	err      string
	editing  bool
	origName string
}

func NewForm() FormModel {
	return newForm("", "", "", false)
}

func NewFormWithValues(p *config.Profile) FormModel {
	return newForm(p.Name, p.BaseURL, p.APIKey, true)
}

func newForm(name, url, key string, editing bool) FormModel {
	nameInput := textinput.New()
	nameInput.Placeholder = "my-provider"
	nameInput.Focus()
	nameInput.CharLimit = 64
	nameInput.Width = 50
	nameInput.SetValue(name)

	urlInput := textinput.New()
	urlInput.Placeholder = "https://api.example.com"
	urlInput.CharLimit = 256
	urlInput.Width = 50
	urlInput.SetValue(url)

	keyInput := textinput.New()
	keyInput.Placeholder = "sk-..."
	keyInput.CharLimit = 256
	keyInput.Width = 50
	keyInput.EchoMode = textinput.EchoPassword
	keyInput.SetValue(key)

	return FormModel{
		inputs:   []textinput.Model{nameInput, urlInput, keyInput},
		editing:  editing,
		origName: name,
	}
}

func (m FormModel) IsEditing() bool {
	return m.editing
}

func (m FormModel) OrigName() string {
	return m.origName
}

func (m FormModel) Profile() *config.Profile {
	if m.cancel || !m.done {
		return nil
	}
	return &config.Profile{
		Name:    strings.TrimSpace(m.inputs[0].Value()),
		BaseURL: config.NormalizeBaseURL(m.inputs[1].Value()),
		APIKey:  strings.TrimSpace(m.inputs[2].Value()),
	}
}

func (m FormModel) Cancelled() bool {
	return m.cancel
}

func (m FormModel) Done() bool {
	return m.done
}

func (m FormModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m FormModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			m.cancel = true
			m.done = true
			return m, nil
		case "tab", "down":
			m.focused = (m.focused + 1) % len(m.inputs)
			return m, m.updateFocus()
		case "shift+tab", "up":
			m.focused = (m.focused - 1 + len(m.inputs)) % len(m.inputs)
			return m, m.updateFocus()
		case "enter":
			if m.focused == len(m.inputs)-1 {
				if err := m.validate(); err != "" {
					m.err = err
					return m, nil
				}
				m.done = true
				return m, nil
			}
			m.focused++
			return m, m.updateFocus()
		}
	}

	cmd := m.updateInput(msg)
	return m, cmd
}

func (m *FormModel) updateFocus() tea.Cmd {
	var cmds []tea.Cmd
	for i := range m.inputs {
		if i == m.focused {
			cmds = append(cmds, m.inputs[i].Focus())
		} else {
			m.inputs[i].Blur()
		}
	}
	return tea.Batch(cmds...)
}

func (m *FormModel) updateInput(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	m.inputs[m.focused], cmd = m.inputs[m.focused].Update(msg)
	return cmd
}

func (m FormModel) validate() string {
	if strings.TrimSpace(m.inputs[0].Value()) == "" {
		return "name is required"
	}
	if strings.TrimSpace(m.inputs[1].Value()) == "" {
		return "base URL is required"
	}
	if strings.TrimSpace(m.inputs[2].Value()) == "" {
		return "API key is required"
	}
	return ""
}

func (m FormModel) View() string {
	title := "  Add Profile"
	if m.editing {
		title = "  Edit Profile"
	}

	var b strings.Builder
	b.WriteString(TitleStyle.Render(title))
	b.WriteString("\n\n")

	labels := []string{"  Name", "  Base URL", "  API Key"}
	for i, label := range labels {
		style := InactiveStyle
		if i == m.focused {
			style = ActiveStyle
		}
		b.WriteString(style.Render(label))
		b.WriteString("\n")
		b.WriteString("  " + m.inputs[i].View())
		b.WriteString("\n\n")
	}

	if m.err != "" {
		b.WriteString(ErrorStyle.Render(fmt.Sprintf("  ✗ %s", m.err)))
		b.WriteString("\n")
	}

	b.WriteString(HelpStyle.Render("  tab next • enter submit • esc cancel"))
	return b.String()
}
