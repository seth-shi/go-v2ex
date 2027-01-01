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

	focusToken     = 0
	focusNodesText = 1
	focusNodesGrid = 2
	focusProxy     = 3
	focusTheme     = 4
	focusSave      = 5
)

// Curated top 15 high-frequency V2EX nodes for one-screen inline toggling.
var quickPickNodes = []g.PresetNodeOption{
	{Key: "programmer", Title: "程序员"},
	{Key: "qna", Title: "问与答"},
	{Key: "create", Title: "分享创造"},
	{Key: "share", Title: "分享发现"},
	{Key: "jobs", Title: "酷工作"},
	{Key: "career", Title: "职场话题"},
	{Key: "go", Title: "Go"},
	{Key: "ai", Title: "人工智能"},
	{Key: "openai", Title: "OpenAI"},
	{Key: "python", Title: "Python"},
	{Key: "linux", Title: "Linux"},
	{Key: "macos", Title: "macOS"},
	{Key: "apple", Title: "Apple"},
	{Key: "ideas", Title: "奇思妙想"},
	{Key: "bb", Title: "宽带症候群"},
}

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
	focusIndex   int
	nodeCursor   int
	inputs       []textinput.Model // [0]=Token, [1]=MyNodes, [2]=Proxy
	revealToken  bool
	themeMode    string
	loaded       bool
	verifying    bool
	verifyStatus string
	verifyErr    bool
}

func newInputStyles() textinput.Styles {
	s := textinput.DefaultStyles(styles.IsDarkBackground())
	s.Focused.Prompt = focusedStyle
	s.Focused.Text = lipgloss.NewStyle().Foreground(styles.Theme.Text)
	s.Focused.Placeholder = blurredStyle
	s.Blurred.Prompt = noStyle
	s.Blurred.Text = lipgloss.NewStyle().Foreground(styles.Theme.Text)
	s.Blurred.Placeholder = blurredStyle
	s.Cursor.Color = styles.Theme.Accent
	return s
}

func newSettingPage() settingPage {
	m := settingPage{
		inputs:    make([]textinput.Model, 3),
		themeMode: model.ThemeModeAuto,
	}

	inputStyles := newInputStyles()
	for i := range m.inputs {
		t := textinput.New()
		t.SetStyles(inputStyles)
		t.CharLimit = 500
		t.Prompt = ""

		switch i {
		case 0:
			t.Placeholder = "可选，不填也能匿名浏览公开主题"
			t.EchoMode = textinput.EchoPassword
			t.EchoCharacter = '•'
			t.Focus()
		case 1:
			t.Placeholder = "例如 programmer,qna,go（也可在下方按空格勾选）"
		case 2:
			t.Placeholder = "可选，例 http://127.0.0.1:7890 或 socks5://127.0.0.1:1080"
		}

		m.inputs[i] = t
	}

	return m
}

func (m settingPage) WindowTitle() string {
	return "Go V2EX · 偏好设置"
}

// CapturesInput always returns true while on settingPage so global single-key
// shortcuts (Space, ?, =, u, v, ,) never hijack controls on the settings form.
func (m settingPage) CapturesInput() bool {
	return true
}

func (m settingPage) InterceptEscape() bool {
	return false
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
	styles.ApplyThemeMode(g.Config.Get().EffectiveThemeMode())
	return m, nil
}

func (m *settingPage) syncInputFocus() tea.Cmd {
	var cmds []tea.Cmd
	focusToInput := map[int]int{
		focusToken:     0,
		focusNodesText: 1,
		focusProxy:     2,
	}
	activeInput, isTextInput := focusToInput[m.focusIndex]
	for i := range m.inputs {
		if isTextInput && i == activeInput {
			cmds = append(cmds, m.inputs[i].Focus())
		} else {
			m.inputs[i].Blur()
		}
	}
	return tea.Batch(cmds...)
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

func (m *settingPage) toggleQuickNode(slug string) {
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
}

func (m settingPage) gridColumns() int {
	w, _ := g.Window.GetSize()
	switch {
	case w >= 82:
		return 5
	case w >= 56:
		return 3
	default:
		return 2
	}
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
		conf := msg.Result
		m.inputs[0].SetValue(conf.Token)
		m.inputs[1].SetValue(conf.MyNodes)
		m.inputs[2].SetValue(conf.Proxy)
		m.themeMode = conf.EffectiveThemeMode()
		if me := g.Me.Get(); me.Username != "" && strings.TrimSpace(conf.Token) != "" {
			m.verifyStatus = fmt.Sprintf("✓ @%s", me.Username)
			m.verifyErr = false
		}
		return m, m.syncInputFocus()
	case api.TokenVerifyResult:
		m.verifying = false
		if msg.Err != nil {
			m.verifyErr = true
			m.verifyStatus = "✗ 验证失败"
			return m, commands.AlertError(msg.Err)
		}
		m.verifyErr = false
		user := msg.Username
		if user != "" {
			user = "@" + user
		} else {
			user = "有效令牌"
		}
		if msg.DaysLeft >= 0 {
			m.verifyStatus = fmt.Sprintf("✓ %s (%d天)", user, msg.DaysLeft)
		} else {
			m.verifyStatus = "✓ " + user
		}
		return m, commands.AlertInfo("令牌有效 " + user)
	case tea.KeyPressMsg:
		if key.Matches(msg, consts.AppKeyMap.F1) {
			return m, func() tea.Msg {
				return browser.OpenFile(model.ConfigPath())
			}
		}

		switch msg.String() {
		case "esc", "`":
			return m, nav.Back()
		case "ctrl+s":
			return m, m.saveAndExit()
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
				m.verifyStatus = "验证中…"
				return m, api.VerifyCredentials(context.Background(), m.inputs[0].Value(), m.inputs[2].Value(), g.Config.Get().EffectiveTimeout())
			}
			return m, nil
		}

		// 1. Popular node checkbox grid navigation & Space toggling
		if m.focusIndex == focusNodesGrid {
			cols := m.gridColumns()
			total := len(quickPickNodes)
			switch msg.String() {
			case "left", "h":
				m.nodeCursor = (m.nodeCursor - 1 + total) % total
				return m, nil
			case "right", "l":
				m.nodeCursor = (m.nodeCursor + 1) % total
				return m, nil
			case "up", "k":
				if m.nodeCursor-cols >= 0 {
					m.nodeCursor -= cols
					return m, nil
				}
				// Top edge of grid -> flow naturally up to MyNodes input
				m.focusIndex = focusNodesText
				return m, m.syncInputFocus()
			case "down", "j":
				if m.nodeCursor+cols < total {
					m.nodeCursor += cols
					return m, nil
				}
				// Bottom edge of grid -> flow naturally down to Proxy input
				m.focusIndex = focusProxy
				return m, m.syncInputFocus()
			case "space", "enter":
				if m.nodeCursor >= 0 && m.nodeCursor < total {
					m.toggleQuickNode(quickPickNodes[m.nodeCursor].Key)
				}
				return m, nil
			case "q":
				return m, nav.Back()
			}
		}

		// 2. Theme selector row (Left / Right / Space cycles Auto -> Dark -> Light)
		if m.focusIndex == focusTheme {
			switch msg.String() {
			case "left", "h", "right", "l", "space":
				dir := 1
				if msg.String() == "left" || msg.String() == "h" {
					dir = -1
				}
				modes := []string{model.ThemeModeAuto, model.ThemeModeDark, model.ThemeModeLight}
				idx := slices.Index(modes, m.themeMode)
				if idx < 0 {
					idx = 0
				}
				idx = (idx + dir + len(modes)) % len(modes)
				m.themeMode = modes[idx]
				styles.ApplyThemeMode(m.themeMode)
				return m, nil
			case "q":
				return m, nav.Back()
			}
		}

		// 3. Save button row
		if m.focusIndex == focusSave {
			switch msg.String() {
			case "enter", "space":
				return m, m.saveAndExit()
			case "q":
				return m, nav.Back()
			}
		}

		// 4. Vertical focus movement across the 6 form items
		switch msg.String() {
		case "tab", "shift+tab", "enter", "up", "down":
			s := msg.String()
			if s == "up" || s == "shift+tab" {
				m.focusIndex--
			} else {
				m.focusIndex++
			}
			if m.focusIndex > focusSave {
				m.focusIndex = focusToken
			} else if m.focusIndex < focusToken {
				m.focusIndex = focusSave
			}
			return m, m.syncInputFocus()
		}
	}

	return m, m.updateInputs(msg)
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

func (m *settingPage) saveAndExit() tea.Cmd {
	var (
		token     = strings.TrimSpace(lo.NthOrEmpty(m.inputs, 0).Value())
		myNodes   = strings.TrimSpace(lo.NthOrEmpty(m.inputs, 1).Value())
		proxy     = strings.TrimSpace(lo.NthOrEmpty(m.inputs, 2).Value())
		themeMode = m.themeMode
	)

	saveCmd := func() tea.Msg {
		err := g.Config.Save(
			func(conf *model.FileConfig) {
				conf.Token = token
				conf.MyNodes = myNodes
				conf.Proxy = proxy
				conf.ThemeMode = themeMode
			},
		)
		if err == nil {
			latest := g.Config.Get()
			styles.ApplyThemeMode(latest.EffectiveThemeMode())
			api.SetUpHttpClient(latest)
			pkg.SetUpImageHttpClient(latest)
		}
		return messages.ErrorOrToast(err, "设置已保存")
	}

	cmds := []tea.Cmd{saveCmd, nav.Back()}
	if token != "" {
		cmds = append(cmds, tea.Batch(
			commands.LoadingGetToken.Run(api.V2ex.GetToken(context.Background())),
			commands.LoadingMe.Run(api.V2ex.Me(context.Background())),
		))
	}
	return tea.Sequence(cmds...)
}

func (m settingPage) View() tea.View {
	w, h := g.Window.GetSize()
	if !m.loaded {
		return tea.NewView(loadingView("载入配置中..."))
	}

	panelWidth := min(max(w-4, 34), 84)
	innerWidth := max(panelWidth-6, 26)
	compact := h < 26 || w < 56
	inputWidth := max(innerWidth-4, 14)
	for i := range m.inputs {
		m.inputs[i].SetWidth(inputWidth)
	}

	// Title row
	headerRight := styles.Meta.Render("Ctrl+S 保存 · Esc 返回")
	if compact {
		headerRight = styles.Meta.Render("Esc 返回")
	}
	header := joinEdges(styles.Active.Bold(true).Render("◆ ")+styles.Title.Render("偏好设置"), headerRight, innerWidth)
	divider := styles.Divider.Render(strings.Repeat("─", innerWidth))

	// 1. Token field
	maskLabel := "Ctrl+H 显示"
	if m.revealToken {
		maskLabel = "Ctrl+H 隐藏"
	}
	tokenRight := terminalLink(tokenSettingsURL, "创建令牌 ↗")
	if m.verifyStatus != "" {
		stStyle := lipgloss.NewStyle().Foreground(styles.Theme.Success)
		if m.verifyErr {
			stStyle = styles.Err
		}
		tokenRight = stStyle.Render(m.verifyStatus) + " · " + tokenRight
	} else if !compact {
		tokenRight = styles.Meta.Render(maskLabel+" · Ctrl+Y 验证 · ") + tokenRight
	}
	tokenRow := renderCompactInputField("认证令牌", tokenRight, m.inputs[0].View(), m.focusIndex == focusToken, innerWidth)

	// 2. MyNodes text input + inline checkbox grid
	nodesCount := len(m.parsedNodes())
	nodeLinkLabel := "查看全部节点 ↗"
	nodeRight := styles.Meta.Render(fmt.Sprintf("已选 %d · ", nodesCount)) + terminalLink(nodeDirectoryURL, nodeLinkLabel)
	if compact && innerWidth < 38 {
		nodeRight = terminalLink(nodeDirectoryURL, nodeLinkLabel)
	}
	nodesInputRow := renderCompactInputField("我的节点", nodeRight, m.inputs[1].View(), m.focusIndex == focusNodesText, innerWidth)
	nodesGrid := m.renderQuickNodeGrid(innerWidth, h)

	// 3. Proxy field
	proxyRight := styles.Meta.Render("可选 · http / socks5")
	if compact {
		proxyRight = ""
	}
	proxyRow := renderCompactInputField("网络代理", proxyRight, m.inputs[2].View(), m.focusIndex == focusProxy, innerWidth)

	// 4. Theme row
	themeLabels := map[string]string{
		model.ThemeModeAuto:  "跟随终端",
		model.ThemeModeDark:  "深色主题",
		model.ThemeModeLight: "浅色主题",
	}
	themeRow := renderInlineSwitchRow("界面主题", themeLabels[m.themeMode], m.focusIndex == focusTheme, innerWidth)

	// 5. Save button & footer
	btnStyle := lipgloss.NewStyle().Foreground(styles.Theme.Text).Background(styles.Theme.SurfaceElevated).Padding(0, 2).Bold(true)
	if m.focusIndex == focusSave {
		btnStyle = lipgloss.NewStyle().Foreground(styles.Theme.OnAccent).Background(styles.Theme.Accent).Padding(0, 2).Bold(true)
	}
	saveBtn := btnStyle.Render("保存并返回")
	footerHint := styles.Meta.Render("↑↓/Tab 切换 · 空格勾选 · F1 配置文件")
	if compact {
		footerHint = styles.Meta.Render("空格勾选 · ` 返回")
	}
	footer := joinEdges(saveBtn, footerHint, innerWidth)

	var body string
	if compact {
		body = lipgloss.JoinVertical(lipgloss.Left,
			header,
			tokenRow,
			nodesInputRow,
			nodesGrid,
			proxyRow,
			themeRow,
			footer,
		)
	} else {
		body = lipgloss.JoinVertical(lipgloss.Left,
			header,
			divider,
			tokenRow,
			"",
			nodesInputRow,
			nodesGrid,
			"",
			proxyRow,
			"",
			themeRow,
			divider,
			footer,
		)
	}

	if w < 44 || h < 24 {
		plain := lipgloss.NewStyle().Width(min(max(w-2, 1), panelWidth)).Render(body)
		return tea.NewView(fitPage(lipgloss.Place(max(w, 1), max(h, 1), lipgloss.Center, lipgloss.Center, plain), max(w, 1), max(h, 1)))
	}

	vPad := 1
	if h < 27 {
		vPad = 0
	}
	card := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.Theme.Subtle).
		Padding(vPad, 2).
		Width(panelWidth).
		Render(body)
	return tea.NewView(fitPage(lipgloss.Place(max(w, 1), max(h, 1), lipgloss.Center, lipgloss.Center, card), max(w, 1), max(h, 1)))
}

func renderCompactInputField(title, rightInfo, inputView string, active bool, width int) string {
	marker := styles.Meta.Render("○")
	barChar := styles.Divider.Render("▎")
	if active {
		marker = styles.Active.Render("●")
		barChar = styles.Active.Bold(true).Render("▎")
	}
	left := marker + " " + styles.Title.Render(title)
	heading := left
	if rightInfo != "" {
		heading = joinEdges(left, rightInfo, width)
	}
	inputBar := lipgloss.NewStyle().
		Background(styles.Theme.SurfaceElevated).
		Width(max(width, 10)).
		Render(barChar + " " + inputView)
	return heading + "\n" + inputBar
}

func (m settingPage) renderQuickNodeGrid(width, totalHeight int) string {
	selected := make(map[string]bool)
	for _, s := range m.parsedNodes() {
		selected[s] = true
	}

	cols := m.gridColumns()
	colWidth := max((width-(cols-1)*2)/cols, 10)
	totalRows := (len(quickPickNodes) + cols - 1) / cols
	maxVisibleRows := 3
	if totalHeight < 25 {
		maxVisibleRows = 2
	}
	cursorRow := m.nodeCursor / cols
	startRow, endRow := visibleRange(cursorRow, totalRows, maxVisibleRows)

	var rows []string
	for r := startRow; r < endRow; r++ {
		var cells []string
		for c := 0; c < cols; c++ {
			idx := r*cols + c
			if idx >= len(quickPickNodes) {
				cells = append(cells, strings.Repeat(" ", colWidth))
				continue
			}
			opt := quickPickNodes[idx]
			mark := "○ "
			if selected[opt.Key] {
				mark = "✓ "
			}
			text := ansi.TruncateWc(mark+opt.Title, max(colWidth-1, 5), "…")
			pad := strings.Repeat(" ", max(colWidth-lipgloss.Width(text), 0))
			cell := text + pad
			switch {
			case m.focusIndex == focusNodesGrid && idx == m.nodeCursor:
				cell = styles.SelectedRow.Render(cell)
			case selected[opt.Key]:
				cell = lipgloss.NewStyle().Foreground(styles.Theme.Success).Bold(true).Render(cell)
			default:
				cell = styles.Meta.Render(cell)
			}
			cells = append(cells, cell)
		}
		rows = append(rows, "  "+ansi.TruncateWc(strings.Join(cells, "  "), max(width-2, 1), ""))
	}

	hint := styles.Meta.Render("  常用节点（↓ 进入面板 · 空格勾选/取消）：")
	if m.focusIndex == focusNodesGrid {
		hint = styles.Active.Render("● 常用节点（方向键移动 · 空格勾选/取消）：")
	}
	return hint + "\n" + strings.Join(rows, "\n")
}

func renderInlineSwitchRow(title, value string, active bool, width int) string {
	marker := styles.Meta.Render("○")
	valRendered := styles.Meta.Render("◀ " + value + " ▶")
	if active {
		marker = styles.Active.Render("●")
		valRendered = styles.PillActive.Render("◀ " + value + " ▶")
	}
	return joinEdges(marker+" "+styles.Title.Render(title), valRendered, width)
}

func terminalLink(url, label string) string {
	return styles.Active.Underline(true).Hyperlink(url).Render(label)
}
