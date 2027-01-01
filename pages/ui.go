package pages

import (
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/seth-shi/go-v2ex/v2/commands"
	"github.com/seth-shi/go-v2ex/v2/consts"
	"github.com/seth-shi/go-v2ex/v2/g"
	"github.com/seth-shi/go-v2ex/v2/messages"
	"github.com/seth-shi/go-v2ex/v2/nav"
	"github.com/seth-shi/go-v2ex/v2/styles"
	"go.dalton.dog/bubbleup/v2"
)

type Model struct {
	alert  bubbleup.AlertModel
	footer FooterComponents
}

func NewUI(appVersion string) Model {
	return Model{
		alert:  newAlertModel(80),
		footer: NewFooter(appVersion),
	}
}

func newAlertModel(width int) bubbleup.AlertModel {
	maxAlertWidth := min(max(width/2, 24), 50)
	base := bubbleup.NewAlertModel(maxAlertWidth, false, 4*time.Second)
	registerDefaultAlertTypes(base)
	return base.
		WithMinWidth(min(18, maxAlertWidth)).
		WithPosition(bubbleup.TopRightPosition)
}

func isPageCapturingInput() bool {
	switch p := nav.CurrentPage().(type) {
	case settingPage, helpPage, bossPage:
		// Modal / overlay pages own all single-key inputs (including Space, ?, =, u, v, ,).
		return true
	case nav.InputCapturer:
		return p.CapturesInput()
	default:
		return false
	}
}

func isPageInterceptingEscape() bool {
	if interceptor, ok := nav.CurrentPage().(nav.EscapeInterceptor); ok {
		return interceptor.InterceptEscape()
	}
	return false
}

func activeWindowTitle() string {
	if titled, ok := nav.CurrentPage().(nav.TitledPage); ok {
		if t := titled.WindowTitle(); t != "" {
			return t
		}
	}
	return "Go V2EX"
}

func (m Model) Init() tea.Cmd {

	return tea.Batch(
		tea.RequestBackgroundColor,
		tea.Sequence(
			m.footer.Init(),
			m.alert.Init(),
			nav.Push(newSplashPage()),
		),
	)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	var (
		cmds     []tea.Cmd
		c        tea.Cmd
		alertCmd tea.Cmd
	)

	switch msg := msg.(type) {
	case tea.BackgroundColorMsg:
		styles.SetDarkBackground(msg.IsDark())
	case messages.RequestError:
		return m, nav.Update(msg)
	case historyUpdated:
		if msg.Err != nil {
			cmds = append(cmds, commands.AlertError(msg.Err))
		}
	case tea.WindowSizeMsg:
		g.Window.SetSize(msg)
		m.alert = newAlertModel(msg.Width - 2)
	case tea.KeyPressMsg:
		// Ctrl+C always exits immediately from anywhere.
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}

		// Explicit modal page exit rules so keys like Space, ?, =, u, , are NEVER hijacked inside modals.
		switch curr := nav.CurrentPage().(type) {
		case settingPage:
			if msg.String() == "`" || (msg.String() == "esc" && !curr.InterceptEscape()) {
				return m, nav.Back()
			}
		case helpPage:
			if msg.String() == "?" || msg.String() == "q" || msg.String() == "esc" || msg.String() == "space" {
				return m, nav.Back()
			}
		case bossPage:
			if key.Matches(msg, consts.AppKeyMap.Space) || msg.String() == "q" {
				return m, nav.Back()
			}
			if msg.String() == "esc" {
				return m, tea.Quit
			}
		case splashPage:
			if msg.String() == "esc" {
				return m, tea.Quit
			}
			if curr.showWelcome {
				if key.Matches(msg, consts.AppKeyMap.SettingPage) {
					return m, nav.Push(newSettingPage())
				}
				if key.Matches(msg, consts.AppKeyMap.HelpPage) {
					return m, nav.Push(newHelpPage())
				}
			}
		default:
			// Regular browse pages: topicPage, detailPage, historyPage.
			if msg.String() == "esc" {
				if !isPageInterceptingEscape() {
					if nav.IsActivePage(newTopicPage()) || len(nav.Histories()) == 0 {
						return m, tea.Quit
					}
					return m, nav.Back()
				}
			} else if !isPageCapturingInput() {
				switch {
				case key.Matches(msg, consts.AppKeyMap.History):
					switch nav.CurrentPage().(type) {
					case topicPage, detailPage, historyPage:
						return m, nav.PushOrBack(newHistoryPage())
					}
				case key.Matches(msg, consts.AppKeyMap.Space):
					return m, nav.Push(newBossPage())
				case key.Matches(msg, consts.AppKeyMap.HelpPage):
					return m, nav.Push(newHelpPage())
				case key.Matches(msg, consts.AppKeyMap.SettingPage):
					return m, nav.Push(newSettingPage())
				case key.Matches(msg, consts.AppKeyMap.KeyQ):
					if nav.IsActivePage(newTopicPage()) {
						return m, tea.Quit
					}
					return m, nav.Back()
				}
			}
		}
	}

	// 警告框
	cmds = append(cmds, alertCmd)
	alert, c := m.alert.Update(msg)
	cmds = append(cmds, c)
	if a, ok := alert.(bubbleup.AlertModel); ok {
		m.alert = a
	}

	// 底部内容更新
	m.footer, c = m.footer.Update(msg)
	cmds = append(cmds, c)
	// 路由控制
	cmds = append(cmds, nav.Update(msg))

	return m, tea.Batch(cmds...)
}

func (m Model) View() tea.View {

	var (
		w, h = g.Window.GetSize()
	)

	var (
		footer       = m.footer.View()
		footerHeight = lipgloss.Height(footer)
		body         = lipgloss.
				NewStyle().
				Height(max(h-footerHeight, 1)).
				MaxHeight(max(h-footerHeight, 1)).
				MaxWidth(max(w, 1)).
				Render(nav.View())
		content = body
	)
	if footer != "" {
		content = lipgloss.JoinVertical(lipgloss.Top, body, footer)
	}

	v := tea.NewView(m.alert.Render(content))
	v.AltScreen = true
	v.WindowTitle = activeWindowTitle()
	return v
}
