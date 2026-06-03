package tui

import (
	"fmt"
	"strings"

	"github.com/ItsMeEAera/claude-switcher/api"
	"github.com/ItsMeEAera/claude-switcher/config"
	"github.com/ItsMeEAera/claude-switcher/keychain"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type AppState int

const (
	StateMain AppState = iota
	StateAdd
	StateEdit
	StateDeleteConfirm
)

type checkStatus struct {
	checking bool
	err      error
	done     bool
}

type statusResult struct {
	name string
	err  error
}

type AppModel struct {
	state      AppState
	cfg        *config.Config
	cursor     int
	statuses   map[string]*checkStatus
	spinner    spinner.Model
	form       FormModel
	editTarget string
	selected   *config.Profile
	quitting   bool
	width      int
}

func NewApp(cfg *config.Config, initialState AppState) AppModel {
	s := spinner.New()
	s.Spinner = spinner.MiniDot
	s.Style = lipgloss.NewStyle().Foreground(Dim)

	return AppModel{
		state:    initialState,
		cfg:      cfg,
		statuses: make(map[string]*checkStatus),
		spinner:  s,
		width:    60,
	}
}

func (m AppModel) Selected() *config.Profile {
	return m.selected
}

func (m AppModel) Init() tea.Cmd {
	cmds := []tea.Cmd{m.spinner.Tick}
	switch m.state {
	case StateMain:
		cmds = append(cmds, m.startChecks()...)
	case StateAdd:
		m.form = NewForm()
		cmds = append(cmds, m.form.Init())
	}
	return tea.Batch(cmds...)
}

func (m AppModel) startChecks() []tea.Cmd {
	var cmds []tea.Cmd
	for _, p := range m.cfg.Profiles {
		m.statuses[p.Name] = &checkStatus{checking: true}
		p := p
		cmds = append(cmds, func() tea.Msg {
			err := api.CheckEndpoint(p.BaseURL, p.APIKey)
			return statusResult{name: p.Name, err: err}
		})
	}
	return cmds
}

func (m AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		return m, nil
	case statusResult:
		if st, ok := m.statuses[msg.name]; ok {
			st.checking = false
			st.done = true
			st.err = msg.err
		}
		return m, nil
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}

	switch m.state {
	case StateMain:
		return m.updateMain(msg)
	case StateAdd, StateEdit:
		return m.updateForm(msg)
	case StateDeleteConfirm:
		return m.updateDelete(msg)
	}
	return m, nil
}

func (m AppModel) updateMain(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			m.quitting = true
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.cfg.Profiles)-1 {
				m.cursor++
			}
		case "enter":
			if len(m.cfg.Profiles) > 0 {
				m.selected = &m.cfg.Profiles[m.cursor]
				m.cfg.Active = m.selected.Name
				config.Save(m.cfg)
				return m, tea.Quit
			}
		case "a":
			m.state = StateAdd
			m.form = NewForm()
			return m, m.form.Init()
		case "e":
			if len(m.cfg.Profiles) > 0 {
				p := &m.cfg.Profiles[m.cursor]
				m.state = StateEdit
				m.editTarget = p.Name
				m.form = NewFormWithValues(p)
				return m, m.form.Init()
			}
		case "d":
			if len(m.cfg.Profiles) > 0 {
				m.state = StateDeleteConfirm
			}
		case "r":
			m.statuses = make(map[string]*checkStatus)
			return m, tea.Batch(m.startChecks()...)
		}
	}
	return m, nil
}

func (m AppModel) updateForm(msg tea.Msg) (tea.Model, tea.Cmd) {
	updated, cmd := m.form.Update(msg)
	m.form = updated.(FormModel)

	if m.form.Done() {
		if m.form.Cancelled() {
			m.state = StateMain
			return m, nil
		}
		profile := m.form.Profile()
		if profile != nil {
			if profile.KeyRef == "" {
				profile.KeyRef = config.KeyRefForName(profile.Name)
			}
			if m.state == StateEdit {
				if m.editTarget != profile.Name && m.cfg.FindProfile(profile.Name) != nil {
					m.form.err = fmt.Sprintf("profile %q already exists", profile.Name)
					m.form.done = false
					return m, nil
				}
				if err := keychain.Set(profile.KeyRef, profile.APIKey); err != nil {
					m.form.err = fmt.Sprintf("keychain error: %v", err)
					m.form.done = false
					return m, nil
				}
				if old := m.cfg.FindProfile(m.editTarget); old != nil && old.KeyRef != "" && old.KeyRef != profile.KeyRef {
					_ = keychain.Delete(old.KeyRef)
				}
				m.cfg.DeleteProfile(m.editTarget)
				m.cfg.Profiles = append(m.cfg.Profiles, *profile)
				if m.cfg.Active == m.editTarget {
					m.cfg.Active = profile.Name
				}
			} else {
				if err := m.cfg.AddProfile(*profile); err != nil {
					m.form.err = err.Error()
					m.form.done = false
					return m, nil
				}
				if err := keychain.Set(profile.KeyRef, profile.APIKey); err != nil {
					m.form.err = fmt.Sprintf("keychain error: %v", err)
					m.form.done = false
					return m, nil
				}
				if m.cfg.Active == "" {
					m.cfg.Active = profile.Name
				}
			}
			config.Save(m.cfg)
			m.statuses[profile.Name] = &checkStatus{checking: true}
			p := *profile
			m.state = StateMain
			return m, func() tea.Msg {
				err := api.CheckEndpoint(p.BaseURL, p.APIKey)
				return statusResult{name: p.Name, err: err}
			}
		}
		m.state = StateMain
		return m, nil
	}
	return m, cmd
}

func (m AppModel) updateDelete(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "y", "Y":
			p := m.cfg.Profiles[m.cursor]
			name := p.Name
			m.cfg.DeleteProfile(name)
			if p.KeyRef == "" {
				p.KeyRef = config.KeyRefForName(p.Name)
			}
			_ = keychain.Delete(p.KeyRef)
			delete(m.statuses, name)
			config.Save(m.cfg)
			if m.cursor >= len(m.cfg.Profiles) && m.cursor > 0 {
				m.cursor--
			}
			m.state = StateMain
		case "n", "N", "esc", "q":
			m.state = StateMain
		}
	}
	return m, nil
}

func (m AppModel) View() string {
	if m.quitting {
		return ""
	}
	switch m.state {
	case StateAdd, StateEdit:
		return m.form.View()
	case StateDeleteConfirm:
		return m.viewDelete()
	default:
		return m.viewMain()
	}
}

func (m AppModel) viewMain() string {
	var b strings.Builder

	b.WriteString("\n")
	b.WriteString("  " + TitleStyle.Render("claude-switcher") + "  " + SubtitleStyle.Render("pick a profile") + "\n")
	b.WriteString("\n")

	if len(m.cfg.Profiles) == 0 {
		b.WriteString(HelpStyle.Render("  no profiles yet — press a to add one\n"))
	} else {
		for i, p := range m.cfg.Profiles {
			b.WriteString(m.renderRow(i, p))
		}
	}

	b.WriteString("\n")
	b.WriteString("  " + HelpStyle.Render("↑↓ move  enter use  a add  e edit  d del  r check  q quit"))
	b.WriteString("\n")

	return b.String()
}

func (m AppModel) renderRow(idx int, p config.Profile) string {
	isSelected := idx == m.cursor
	isActive := p.Name == m.cfg.Active

	// pointer
	ptr := "  "
	if isSelected {
		ptr = CursorStyle.Render("❯ ")
	}

	// bullet
	bullet := InactiveStyle.Render("○")
	if isActive {
		bullet = ActiveStyle.Render("◉")
	}

	// name
	var name string
	if isActive {
		name = ActiveStyle.Render(p.Name)
	} else if isSelected {
		name = lipgloss.NewStyle().Foreground(White).Bold(true).Render(p.Name)
	} else {
		name = InactiveStyle.Render(p.Name)
	}

	// status badge
	badge := m.renderBadge(p.Name)

	// first line: pointer + bullet + name + badge
	line1 := fmt.Sprintf("%s%s  %s  %s\n", ptr, bullet, name, badge)

	// second line: url
	host := extractHost(p.BaseURL)
	line2 := fmt.Sprintf("     %s\n", URLStyle.Render(host))

	row := line1 + line2

	if isSelected {
		lines := strings.Split(strings.TrimRight(row, "\n"), "\n")
		for i, l := range lines {
			lines[i] = lipgloss.NewStyle().Background(BgHighlight).Render(l)
		}
		return strings.Join(lines, "\n") + "\n"
	}

	return row
}

func (m AppModel) renderBadge(name string) string {
	st, ok := m.statuses[name]
	if !ok {
		return HelpStyle.Render("—")
	}
	if st.checking {
		return m.spinner.View() + " " + HelpStyle.Render("checking")
	}
	if st.err != nil {
		return ErrorStyle.Render("✗ " + st.err.Error())
	}
	return SuccessStyle.Render("✓ online")
}

func (m AppModel) viewDelete() string {
	name := m.cfg.Profiles[m.cursor].Name
	var b strings.Builder
	b.WriteString("\n")
	b.WriteString("  " + TitleStyle.Render("delete profile") + "\n\n")
	b.WriteString(fmt.Sprintf("  remove %s?\n\n", ErrorStyle.Render(name)))
	b.WriteString("  " + HelpStyle.Render("y yes  n no"))
	b.WriteString("\n")
	return b.String()
}

func extractHost(rawURL string) string {
	u := strings.TrimPrefix(rawURL, "https://")
	u = strings.TrimPrefix(u, "http://")
	u = strings.TrimRight(u, "/")
	if idx := strings.Index(u, "/"); idx != -1 {
		u = u[:idx]
	}
	return u
}
