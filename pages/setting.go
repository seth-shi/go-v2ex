package pages

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/reflow/wrap"
	"github.com/pkg/browser"
	"github.com/samber/lo"
	"github.com/seth-shi/go-v2ex/v2/api"
	"github.com/seth-shi/go-v2ex/v2/commands"
	"github.com/seth-shi/go-v2ex/v2/consts"
	"github.com/seth-shi/go-v2ex/v2/g"
	"github.com/seth-shi/go-v2ex/v2/messages"
	"github.com/seth-shi/go-v2ex/v2/model"
	"github.com/seth-shi/go-v2ex/v2/nav"
	"github.com/seth-shi/go-v2ex/v2/pkg"
	"github.com/seth-shi/go-v2ex/v2/styles"
)

const (
	tokenSettingsURL = "https://www.v2ex.com/settings/tokens"
	nodeDirectoryURL = "https://www.v2ex.com/planes"

	settingTabAccount = 0
	settingTabNodes   = 1
	settingTabNetwork = 2
)

var (
	focusedStyle = lipgloss.NewStyle().Foreground(styles.Theme.Accent)
	blurredStyle = lipgloss.NewStyle().Foreground(styles.Theme.Muted)
	noStyle      = lipgloss.NewStyle()

	_ nav.PageLife          = settingPage{}
	_ nav.InputCapturer     = settingPage{}
	_ nav.TitledPage        = settingPage{}
	_ nav.EscapeInterceptor = settingPage{}
)

type settingPage struct {
	section      int
	focusIndex   int
	nodeCursor   int
	inputs       []textinput.Model // [0]=Token, [1]=MyNodes, [2]=Proxy
	revealToken  bool
	timeout      uint
	themeMode    string
	showMode     int
	splitPreview bool
	loaded       bool
	dirty        bool
	verifying    bool
	verifyStatus string
	verifyErr    bool
}

func newInputStyles() textinput.Styles {
	s := textinput.DefaultStyles(styles.IsDarkBackground())
	s.Focused.Prompt = focusedStyle
	s.Focused.Text = focusedStyle
	s.Focused.Placeholder = blurredStyle
	s.Blurred.Prompt = noStyle
	s.Blurred.Text = noStyle
	s.Blurred.Placeholder = blurredStyle
	s.Cursor.Color = styles.Theme.Accent
	return s
}

func newSettingPage() settingPage {
	m := settingPage{
		inputs:       make([]textinput.Model, 3),
		timeout:      5,
		themeMode:    model.ThemeModeAuto,
		showMode:     consts.ShowModeAll,
		splitPreview: true,
	}

	inputStyles := newInputStyles()
	for i := range m.inputs {
		t := textinput.New()
		t.SetStyles(inputStyles)
		t.CharLimit = 500
		t.Prompt = ""

		switch i {
		case 0:
			t.Placeholder = "粘贴 V2EX Personal Access Token（可选）"
			t.EchoMode = textinput.EchoPassword
			t.EchoCharacter = '•'
			t.Focus()
		case 1:
			t.Placeholder = "programmer,qna,jobs,go"
		case 2:
			t.Placeholder = "留空使用系统环境 · 例 http://127.0.0.1:7890 或 socks5://127.0.0.1:1080"
		}

		m.inputs[i] = t
	}

	return m
}

func (m settingPage) WindowTitle() string {
	return "Go V2EX · 偏好设置"
}

func (m settingPage) CapturesInput() bool {
	if m.section == settingTabAccount && (m.focusIndex == 0 || m.focusIndex == 1) {
		return true
	}
	if m.section == settingTabNetwork && m.focusIndex == 0 {
		return true
	}
	return false
}

func (m settingPage) InterceptEscape() bool {
	return true
}

func (m settingPage) Init() tea.Cmd {
	return textinput.Blink
}

func (m settingPage) OnEntering() (tea.Model, tea.Cmd) {
	consts.AppKeyMap.KeyQ.SetEnabled(false)
	consts.AppKeyMap.UpgradeApp.SetEnabled(false)
	g.Session.HideFooter.Store(true)

	return m, commands.Post(
		messages.LoadConfigResult{
			Result: g.Config.Get(),
		},
	)
}

func (m settingPage) OnLeaving() (tea.Model, tea.Cmd) {
	g.Session.HideFooter.Store(false)
	consts.AppKeyMap.UpgradeApp.SetEnabled(true)
	consts.AppKeyMap.KeyQ.SetEnabled(true)
	// Restore saved theme if user previewed an unsaved theme and exited without saving.
	styles.ApplyThemeMode(g.Config.Get().EffectiveThemeMode())
	return m, nil
}

func (m *settingPage) syncInputFocus() tea.Cmd {
	var cmds []tea.Cmd
	for i := range m.inputs {
		shouldFocus := (m.section == settingTabAccount && i == m.focusIndex && (i == 0 || i == 1)) ||
			(m.section == settingTabNetwork && i == 2 && m.focusIndex == 0)
		if shouldFocus {
			cmds = append(cmds, m.inputs[i].Focus())
		} else {
			m.inputs[i].Blur()
		}
	}
	return tea.Batch(cmds...)
}

func (m settingPage) maxFocusForSection() int {
	switch m.section {
	case settingTabAccount:
		return 2 // 0=Token, 1=MyNodes, 2=Save/Verify bar
	case settingTabNodes:
		return 1 // 0=Node grid, 1=Save bar
	case settingTabNetwork:
		return 5 // 0=Proxy, 1=Timeout, 2=Theme, 3=ShowMode, 4=SplitPreview, 5=Save bar
	default:
		return 2
	}
}

func (m *settingPage) switchSection(next int) tea.Cmd {
	if next < 0 {
		next = 2
	} else if next > 2 {
		next = 0
	}
	m.section = next
	m.focusIndex = 0
	return m.syncInputFocus()
}

func (m settingPage) parsedNodes() []string {
	raw := strings.Split(m.inputs[1].Value(), ",")
	var result []string
	seen := make(map[string]bool)
	for _, item := range raw {
		slug := strings.ToLower(strings.TrimSpace(item))
		if slug == "" || seen[slug] {
			continue
		}
		seen[slug] = true
		result = append(result, slug)
	}
	return result
}

func (m *settingPage) togglePresetNode(slug string) {
	slug = strings.ToLower(strings.TrimSpace(slug))
	if slug == "" {
		return
	}
	nodes := m.parsedNodes()
	if idx := slices.Index(nodes, slug); idx >= 0 {
		nodes = slices.Delete(nodes, idx, idx+1)
	} else {
		nodes = append(nodes, slug)
	}
	m.inputs[1].SetValue(strings.Join(nodes, ","))
	m.dirty = true
}

func (m settingPage) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		w := max(min(msg.Width-12, 72), 16)
		for i := range m.inputs {
			m.inputs[i].SetWidth(w)
		}
	case messages.LoadConfigResult:
		m.loaded = true
		m.dirty = false
		conf := msg.Result
		m.inputs[0].SetValue(conf.Token)
		m.inputs[1].SetValue(conf.MyNodes)
		m.inputs[2].SetValue(conf.Proxy)
		m.timeout = conf.EffectiveTimeout()
		m.themeMode = conf.EffectiveThemeMode()
		m.showMode = conf.ShowMode
		m.splitPreview = conf.EnableSplitPreview()
		if me := g.Me.Get(); me.Username != "" && strings.TrimSpace(conf.Token) != "" {
			m.verifyStatus = fmt.Sprintf("✓ 已连接 @%s", me.Username)
			m.verifyErr = false
		}
		return m, m.syncInputFocus()
	case api.TokenVerifyResult:
		m.verifying = false
		if msg.Err != nil {
			m.verifyErr = true
			m.verifyStatus = "✗ " + cleanLine(msg.Err.Error())
			return m, commands.AlertError(msg.Err)
		}
		m.verifyErr = false
		user := msg.Username
		if user == "" {
			user = "有效令牌"
		} else {
			user = "@" + user
		}
		if msg.DaysLeft >= 0 {
			m.verifyStatus = fmt.Sprintf("✓ 已认证 %s · 剩余 %d 天", user, msg.DaysLeft)
		} else {
			m.verifyStatus = fmt.Sprintf("✓ 已认证 %s", user)
		}
		return m, commands.AlertInfo("令牌验证通过 " + user)
	case tea.KeyPressMsg:
		if key.Matches(msg, consts.AppKeyMap.F1) {
			return m, func() tea.Msg {
				return browser.OpenFile(model.ConfigPath())
			}
		}

		switch msg.String() {
		case "esc":
			return m, nav.Back()
		case "ctrl+s":
			return m, m.saveSettings()
		case "f2", "ctrl+right", "alt+right":
			return m, m.switchSection(m.section + 1)
		case "shift+f2", "ctrl+left", "alt+left":
			return m, m.switchSection(m.section - 1)
		case "alt+1":
			return m, m.switchSection(settingTabAccount)
		case "alt+2":
			return m, m.switchSection(settingTabNodes)
		case "alt+3":
			return m, m.switchSection(settingTabNetwork)
		case "ctrl+h":
			m.revealToken = !m.revealToken
			if m.revealToken {
				m.inputs[0].EchoMode = textinput.EchoNormal
			} else {
				m.inputs[0].EchoMode = textinput.EchoPassword
			}
			return m, nil
		case "ctrl+y":
			if !m.verifying {
				m.verifying = true
				m.verifyErr = false
				m.verifyStatus = "正在验证令牌…"
				return m, api.VerifyCredentials(context.Background(), m.inputs[0].Value(), m.inputs[2].Value(), m.timeout)
			}
			return m, nil
		}

		// When not typing inside a text input, allow '1'/'2'/'3' or 'q' quick actions.
		if !m.CapturesInput() {
			switch msg.String() {
			case "1":
				return m, m.switchSection(settingTabAccount)
			case "2":
				return m, m.switchSection(settingTabNodes)
			case "3":
				return m, m.switchSection(settingTabNetwork)
			case "q":
				return m, nav.Back()
			}
		}

		// Section-specific interactive controls before generic Tab focus cycling.
		if m.section == settingTabNodes && m.focusIndex == 0 {
			cols := 3
			w, _ := g.Window.GetSize()
			if w < 64 {
				cols = 2
			}
			switch msg.String() {
			case "left", "h":
				m.nodeCursor = (m.nodeCursor - 1 + len(g.PresetNodes)) % len(g.PresetNodes)
				return m, nil
			case "right", "l":
				m.nodeCursor = (m.nodeCursor + 1) % len(g.PresetNodes)
				return m, nil
			case "up", "k":
				if m.nodeCursor-cols >= 0 {
					m.nodeCursor -= cols
					return m, nil
				}
			case "down", "j":
				if m.nodeCursor+cols < len(g.PresetNodes) {
					m.nodeCursor += cols
					return m, nil
				}
			case "space", "enter":
				if m.nodeCursor >= 0 && m.nodeCursor < len(g.PresetNodes) {
					m.togglePresetNode(g.PresetNodes[m.nodeCursor].Key)
				}
				return m, nil
			}
		}

		if m.section == settingTabNetwork && m.focusIndex >= 1 && m.focusIndex <= 4 {
			switch msg.String() {
			case "left", "h", "right", "l", "space":
				dir := 1
				if msg.String() == "left" || msg.String() == "h" {
					dir = -1
				}
				m.dirty = true
				switch m.focusIndex {
				case 1: // Timeout
					steps := []uint{2, 3, 5, 8, 10, 15, 20, 30, 60}
					idx := slices.Index(steps, m.timeout)
					if idx < 0 {
						idx = 2
					}
					idx = (idx + dir + len(steps)) % len(steps)
					m.timeout = steps[idx]
				case 2: // ThemeMode
					modes := []string{model.ThemeModeAuto, model.ThemeModeDark, model.ThemeModeLight}
					idx := slices.Index(modes, m.themeMode)
					if idx < 0 {
						idx = 0
					}
					idx = (idx + dir + len(modes)) % len(modes)
					m.themeMode = modes[idx]
					styles.ApplyThemeMode(m.themeMode)
				case 3: // ShowMode
					m.showMode = (m.showMode + dir + 3) % 3
				case 4: // SplitPreview
					m.splitPreview = !m.splitPreview
				}
				return m, nil
			}
		}

		// Save bar horizontal tab switch or Enter confirm.
		maxFocus := m.maxFocusForSection()
		if m.focusIndex == maxFocus {
			switch msg.String() {
			case "left", "h":
				return m, m.switchSection(m.section - 1)
			case "right", "l":
				return m, m.switchSection(m.section + 1)
			}
		}

		switch msg.String() {
		case "tab", "shift+tab", "enter", "up", "down":
			s := msg.String()
			if s == "enter" {
				if m.focusIndex == maxFocus {
					return m, m.saveSettings()
				}
			}

			if s == "up" || s == "shift+tab" {
				m.focusIndex--
			} else {
				m.focusIndex++
			}

			if m.focusIndex > maxFocus {
				m.focusIndex = 0
			} else if m.focusIndex < 0 {
				m.focusIndex = maxFocus
			}

			return m, m.syncInputFocus()
		}
	}

	// Track modifications on active text inputs.
	prev0, prev1, prev2 := m.inputs[0].Value(), m.inputs[1].Value(), m.inputs[2].Value()
	cmd := m.updateInputs(msg)
	if m.inputs[0].Value() != prev0 || m.inputs[1].Value() != prev1 || m.inputs[2].Value() != prev2 {
		m.dirty = true
	}

	return m, cmd
}

func (m *settingPage) updateInputs(msg tea.Msg) tea.Cmd {
	cmds := make([]tea.Cmd, len(m.inputs))
	inputStyles := newInputStyles()
	for i := range m.inputs {
		m.inputs[i].SetStyles(inputStyles)
		m.inputs[i], cmds[i] = m.inputs[i].Update(msg)
	}
	return tea.Batch(cmds...)
}

func (m *settingPage) saveSettings() tea.Cmd {
	var (
		token        = strings.TrimSpace(lo.NthOrEmpty(m.inputs, 0).Value())
		myNodes      = strings.TrimSpace(lo.NthOrEmpty(m.inputs, 1).Value())
		proxy        = strings.TrimSpace(lo.NthOrEmpty(m.inputs, 2).Value())
		timeout      = m.timeout
		themeMode    = m.themeMode
		showMode     = m.showMode
		splitPreview = m.splitPreview
	)
	m.dirty = false

	saveCmd := func() tea.Msg {
		err := g.Config.Save(
			func(conf *model.FileConfig) {
				conf.Token = token
				conf.MyNodes = myNodes
				conf.Proxy = proxy
				conf.Timeout = timeout
				conf.ThemeMode = themeMode
				conf.ShowMode = showMode
				conf.SetSplitPreview(splitPreview)
			},
		)
		if err == nil {
			latest := g.Config.Get()
			styles.ApplyThemeMode(latest.EffectiveThemeMode())
			api.SetUpHttpClient(latest)
			pkg.SetUpImageHttpClient(latest)
		}
		return messages.ErrorOrToast(err, "配置已保存并立即生效")
	}

	if token != "" {
		return tea.Sequence(
			saveCmd,
			tea.Batch(
				commands.LoadingGetToken.Run(api.V2ex.GetToken(context.Background())),
				commands.LoadingMe.Run(api.V2ex.Me(context.Background())),
			),
		)
	}
	return saveCmd
}

func (m settingPage) View() tea.View {
	w, h := g.Window.GetSize()
	if !m.loaded {
		return tea.NewView(loadingView("载入配置中..."))
	}

	panelWidth := min(max(w-4, 34), 86)
	innerWidth := max(panelWidth-6, 26)
	compact := h < 28 || w < 58
	inputWidth := max(innerWidth-4, 14)
	for i := range m.inputs {
		m.inputs[i].SetWidth(inputWidth)
	}

	// Header & Section Tabs
	dirtyBadge := ""
	if m.dirty {
		dirtyBadge = lipgloss.NewStyle().Foreground(styles.Theme.Warning).Bold(true).Render("● 未保存")
	} else {
		dirtyBadge = styles.Meta.Render("F2 / Ctrl+←→ 切页签")
	}
	titleLine := joinEdges(styles.Title.Render("◆ 偏好设置"), dirtyBadge, innerWidth)
	tabsLine := m.renderSectionTabs(innerWidth, compact)

	var body string
	switch m.section {
	case settingTabNodes:
		body = m.renderNodesPoolSection(innerWidth, h, compact)
	case settingTabNetwork:
		body = m.renderNetworkSection(innerWidth, compact)
	default:
		body = m.renderAccountSection(innerWidth, compact)
	}

	maxFocus := m.maxFocusForSection()
	footerBar := m.renderActionFooter(innerWidth, m.focusIndex == maxFocus, compact)

	var sections []string
	if compact {
		sections = []string{titleLine, tabsLine, body, footerBar}
	} else {
		pathText := styles.Meta.Render(ansi.TruncateWc("配置文件: "+model.ConfigPath(), innerWidth, "…"))
		sections = []string{titleLine, tabsLine, "", body, "", footerBar, pathText}
	}

	cardContent := lipgloss.JoinVertical(lipgloss.Left, sections...)
	if w < 44 || h < 25 {
		// Ultra-compact terminal fallback without outer border frame so 40x24 fits cleanly.
		plain := lipgloss.NewStyle().Width(min(max(w-2, 1), panelWidth)).Render(cardContent)
		return tea.NewView(fitPage(lipgloss.Place(max(w, 1), max(h, 1), lipgloss.Center, lipgloss.Center, plain), max(w, 1), max(h, 1)))
	}

	card := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.Theme.Subtle).
		Padding(0, 2).
		Width(panelWidth).
		Render(cardContent)
	return tea.NewView(fitPage(lipgloss.Place(max(w, 1), max(h, 1), lipgloss.Center, lipgloss.Center, card), max(w, 1), max(h, 1)))
}

func (m settingPage) renderSectionTabs(width int, compact bool) string {
	labels := []string{"1 连接与订阅", "2 热门节点池", "3 网络与外观"}
	if compact {
		labels = []string{"1 连接", "2 节点池", "3 外观/代理"}
	}
	var rendered []string
	for i, label := range labels {
		if i == m.section {
			rendered = append(rendered, styles.PillActive.Render(label))
		} else {
			rendered = append(rendered, styles.PillMuted.Render(label))
		}
	}
	row := ansi.TruncateWc(strings.Join(rendered, " "), width, "…")
	if compact {
		return row
	}
	return row + "\n" + styles.Divider.Render(strings.Repeat("─", width))
}

func (m settingPage) renderAccountSection(width int, compact bool) string {
	maskHint := "Ctrl+H 显示"
	if m.revealToken {
		maskHint = "Ctrl+H 隐藏"
	}
	statusText := m.verifyStatus
	if statusText == "" {
		if strings.TrimSpace(m.inputs[0].Value()) == "" {
			statusText = "匿名模式（公开浏览）"
		} else {
			statusText = "Ctrl+Y 在线验证"
		}
	}
	statusStyle := styles.Meta
	if m.verifyErr {
		statusStyle = styles.Err
	} else if strings.HasPrefix(statusText, "✓") {
		statusStyle = lipgloss.NewStyle().Foreground(styles.Theme.Success)
	}

	tokenHelp := terminalLink(tokenSettingsURL, "前往 v2ex.com/settings/tokens 创建令牌 ↗") + "  " + styles.Meta.Render("("+maskHint+" · Ctrl+Y 验证)")
	if compact {
		tokenHelp = terminalLink(tokenSettingsURL, "在 v2ex.com/settings/tokens 创建令牌 ↗")
		if width < 44 {
			tokenHelp = terminalLink(tokenSettingsURL, "创建令牌 ↗")
		}
	}
	tokenField := settingFieldWithRight(
		"认证令牌",
		statusStyle.Render(ansi.TruncateWc(statusText, max(width/2, 12), "…")),
		tokenHelp,
		m.inputs[0].View(),
		m.focusIndex == 0,
		width,
	)

	nodes := m.parsedNodes()
	nodeBadge := styles.Meta.Render(fmt.Sprintf("已订 %d 个 · F2 节点池勾选", len(nodes)))
	var nodeDesc string
	if compact {
		nodeLink := terminalLink(nodeDirectoryURL, "前往 v2ex.com/planes 查看全部节点 ↗")
		if width < 44 {
			nodeLink = terminalLink(nodeDirectoryURL, "查看全部节点 ↗")
		}
		nodeDesc = wrap.String("英文逗号分隔，如 programmer,qna", max(width-2, 16)) + "\n" + nodeLink
	} else {
		chips := renderNodeChipsPreview(nodes, width)
		nodeDesc = chips + "\n" + terminalLink(nodeDirectoryURL, "前往 v2ex.com/planes 查看全部节点 ↗")
	}
	nodeField := settingFieldWithRight(
		"我的节点",
		nodeBadge,
		nodeDesc,
		m.inputs[1].View(),
		m.focusIndex == 1,
		width,
	)

	if compact {
		return tokenField + "\n" + nodeField
	}
	return tokenField + "\n\n" + nodeField
}

func renderNodeChipsPreview(nodes []string, width int) string {
	if len(nodes) == 0 {
		return styles.Meta.Render("尚未自定义节点，默认聚合程序员/问与答/分享创造等热门节点")
	}
	var chips []string
	used := 0
	for i, slug := range nodes {
		label := "[" + g.NodeDisplayName(slug) + "]"
		w := lipgloss.Width(label) + 1
		if used+w > width-10 {
			chips = append(chips, styles.Meta.Render(fmt.Sprintf("+%d", len(nodes)-i)))
			break
		}
		chips = append(chips, styles.Key.Render(label))
		used += w
	}
	return strings.Join(chips, " ")
}

func (m settingPage) renderNodesPoolSection(width, totalHeight int, compact bool) string {
	selected := make(map[string]bool)
	for _, s := range m.parsedNodes() {
		selected[s] = true
	}

	cols := 3
	if width < 54 {
		cols = 2
	}
	colWidth := max((width-(cols-1)*2)/cols, 12)
	maxRows := max(min(totalHeight-12, 8), 4)
	totalRows := (len(g.PresetNodes) + cols - 1) / cols
	cursorRow := m.nodeCursor / cols
	startRow, endRow := visibleRange(cursorRow, totalRows, maxRows)

	var gridRows []string
	for r := startRow; r < endRow; r++ {
		var rowCells []string
		for c := 0; c < cols; c++ {
			idx := r*cols + c
			if idx >= len(g.PresetNodes) {
				rowCells = append(rowCells, strings.Repeat(" ", colWidth))
				continue
			}
			opt := g.PresetNodes[idx]
			mark := "○ "
			if selected[opt.Key] {
				mark = "✓ "
			}
			text := ansi.TruncateWc(mark+opt.Title, max(colWidth-2, 6), "…")
			pad := strings.Repeat(" ", max(colWidth-lipgloss.Width(text), 0))
			cell := text + pad
			switch {
			case m.focusIndex == 0 && idx == m.nodeCursor:
				cell = styles.SelectedRow.Render(cell)
			case selected[opt.Key]:
				cell = lipgloss.NewStyle().Foreground(styles.Theme.Success).Bold(true).Render(cell)
			default:
				cell = styles.Meta.Render(cell)
			}
			rowCells = append(rowCells, cell)
		}
		gridRows = append(gridRows, strings.Join(rowCells, "  "))
	}

	summary := joinEdges(
		styles.Title.Render(fmt.Sprintf("热门节点速选 (%d 已选)", len(selected))),
		styles.Meta.Render("方向键移动 · 空格勾选"),
		width,
	)
	currentLine := ansi.TruncateWc("当前: "+m.inputs[1].Value(), width, "…")
	if compact {
		return summary + "\n" + strings.Join(gridRows, "\n")
	}
	return summary + "\n" + styles.Meta.Render(currentLine) + "\n\n" + strings.Join(gridRows, "\n")
}

func (m settingPage) renderNetworkSection(width int, compact bool) string {
	proxyField := settingFieldWithRight(
		"网络代理 (HTTP / SOCKS5)",
		styles.Meta.Render("保存即热生效"),
		"支持 http:// 或 socks5://，留空则自动读取系统环境变量",
		m.inputs[2].View(),
		m.focusIndex == 0,
		width,
	)
	if compact {
		proxyField = settingFieldWithRight("网络代理", "", "留空读取系统代理", m.inputs[2].View(), m.focusIndex == 0, width)
	}

	showModes := map[int]string{
		consts.ShowModeAll:       "完整显示 (状态 + API 配额)",
		consts.ShowModeHideLimit: "标准显示 (隐藏 API 配额)",
		consts.ShowModeHideAll:   "极简沉浸 (隐藏底部状态栏)",
	}
	themeLabels := map[string]string{
		model.ThemeModeAuto:  "跟随终端 (Auto)",
		model.ThemeModeDark:  "深色主题 (Dark)",
		model.ThemeModeLight: "浅色主题 (Light)",
	}
	previewLabel := "开启 (终端宽度 ≥ 120 列时分栏预览)"
	if !m.splitPreview {
		previewLabel = "关闭 (始终保持单栏宽列表)"
	}
	if compact {
		showModes[consts.ShowModeAll] = "完整底栏"
		showModes[consts.ShowModeHideLimit] = "隐藏配额"
		showModes[consts.ShowModeHideAll] = "隐藏底栏"
		previewLabel = lo.If(m.splitPreview, "开启").Else("关闭")
	}

	rows := []string{
		renderStepperRow("请求超时", fmt.Sprintf("%d 秒", m.timeout), m.focusIndex == 1, width),
		renderStepperRow("界面主题", themeLabels[m.themeMode], m.focusIndex == 2, width),
		renderStepperRow("底部状态栏", showModes[m.showMode], m.focusIndex == 3, width),
		renderStepperRow("宽屏摘要预览", previewLabel, m.focusIndex == 4, width),
	}

	if compact {
		return proxyField + "\n" + strings.Join(rows, "\n")
	}
	return proxyField + "\n\n" + strings.Join(rows, "\n")
}

func renderStepperRow(label, value string, active bool, width int) string {
	marker := styles.Meta.Render("○")
	labelStyle := styles.Title
	valRendered := styles.Meta.Render("◀ " + value + " ▶")
	if active {
		marker = styles.Active.Render("●")
		valRendered = styles.PillActive.Render("◀ " + value + " ▶")
	}
	left := marker + "  " + labelStyle.Render(label)
	return joinEdges(left, valRendered, width)
}

func (m settingPage) renderActionFooter(width int, active, compact bool) string {
	btnText := " 保存并应用 (Ctrl+S) "
	if compact {
		btnText = " 保存设置 "
	}
	var button string
	if active {
		button = lipgloss.NewStyle().Foreground(styles.Theme.OnAccent).Background(styles.Theme.Accent).Padding(0, 1).Bold(true).Render(btnText)
	} else {
		button = lipgloss.NewStyle().Foreground(styles.Theme.Text).Background(styles.Theme.SurfaceElevated).Padding(0, 1).Bold(true).Render(btnText)
	}

	if compact {
		hint := styles.Meta.Render("Tab 切换 · F2 切页 · ` 返回")
		if width < 44 {
			return joinEdges(button, styles.Meta.Render("` 返回"), width)
		}
		return joinEdges(button, hint, width)
	}
	hint := styles.Meta.Render("Tab 切换 · ←→ 调节 · F1 文件 · ` 返回")
	return joinEdges(button, hint, width)
}

func settingFieldWithRight(title, rightBadge, description, input string, active bool, width int) string {
	borderColor := styles.Theme.Subtle
	marker := styles.Meta.Render("○")
	if active {
		borderColor = styles.Theme.Accent
		marker = styles.Active.Render("●")
	}
	leftHeading := marker + "  " + styles.Title.Render(title)
	heading := leftHeading
	if rightBadge != "" {
		heading = joinEdges(leftHeading, rightBadge, width)
	}
	inputBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Padding(0, 1).
		Width(max(width, 10)).
		Render(input)
	if description == "" {
		return heading + "\n" + inputBox
	}
	return heading + "\n" + styles.Meta.Render(description) + "\n" + inputBox
}

func terminalLink(url, label string) string {
	return styles.Active.Underline(true).Hyperlink(url).Render(label)
}
