package pages

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/seth-shi/go-v2ex/v2/api"
	"github.com/seth-shi/go-v2ex/v2/commands"
	"github.com/seth-shi/go-v2ex/v2/consts"
	"github.com/seth-shi/go-v2ex/v2/g"
	"github.com/seth-shi/go-v2ex/v2/messages"
	"github.com/seth-shi/go-v2ex/v2/model"
	"github.com/seth-shi/go-v2ex/v2/nav"
	"github.com/seth-shi/go-v2ex/v2/pkg"
	"github.com/seth-shi/go-v2ex/v2/response"
	"github.com/seth-shi/go-v2ex/v2/styles"
)

const splitPreviewMinWidth = 126

var (
	_ nav.PageLife          = topicPage{}
	_ nav.InputCapturer     = topicPage{}
	_ nav.EscapeInterceptor = topicPage{}
	_ nav.TitledPage        = topicPage{}
)

type topicPage struct {
	topics                             []response.TopicResult
	index, page, totalPages, activeTab int
	node                               g.GroupNode
	loading                            bool
	loadErr                            error
	requestID                          uint64
	pendingPage                        int
	fresh                              bool
	refreshedAt                        time.Time
	firstText                          string
	lastProxy                          string
	lastHasToken                       bool

	filtering   bool
	filterInput textinput.Model
	filterQuery string

	pickingNode bool
	pickerIndex int
}

func newFilterTextInput(placeholder string) textinput.Model {
	ti := textinput.New()
	ti.Prompt = ""
	ti.Placeholder = placeholder
	ti.CharLimit = 80
	ti.SetWidth(28)
	ti.SetStyles(newInputStyles())
	return ti
}

func newTopicPage() topicPage {
	conf := g.Config.Get()
	tab := conf.ActiveTab
	return topicPage{
		page:         1,
		pendingPage:  1,
		totalPages:   1,
		activeTab:    tab,
		pickerIndex:  tab,
		node:         g.GetGroupNode(tab),
		loading:      true,
		requestID:    nextRequestID(),
		lastProxy:    strings.TrimSpace(conf.Proxy),
		lastHasToken: strings.TrimSpace(conf.Token) != "",
		filterInput:  newFilterTextInput("输入关键词过滤当前页…"),
	}
}

func (m topicPage) WindowTitle() string {
	return "Go V2EX · " + m.node.Name
}

func (m topicPage) CapturesInput() bool {
	return m.filtering || m.pickingNode
}

func (m topicPage) InterceptEscape() bool {
	return m.filtering || m.pickingNode || m.filterQuery != ""
}

func (m topicPage) Init() tea.Cmd { return tea.Batch(m.getTopics(1, false), loadHistory()) }

func (m topicPage) OnEntering() (tea.Model, tea.Cmd) {
	conf := g.Config.Get()
	latest := g.GetGroupNode(m.activeTab)
	curProxy := strings.TrimSpace(conf.Proxy)
	curHasToken := strings.TrimSpace(conf.Token) != ""
	nodesChanged := !slices.Equal(m.node.Nodes, latest.Nodes)
	netOrAuthChanged := curProxy != m.lastProxy || curHasToken != m.lastHasToken

	m.lastProxy = curProxy
	m.lastHasToken = curHasToken
	if nodesChanged || netOrAuthChanged {
		m.node = latest
		targetPage := 1
		if !nodesChanged && m.loadErr != nil && m.pendingPage > 0 {
			targetPage = m.pendingPage
		}
		m.topics, m.index, m.page, m.totalPages = nil, 0, 1, 1
		m.refreshedAt = time.Time{}
		return m.request(targetPage, true)
	}
	return m, commands.Post(messages.ShowStatusBarTextRequest{Page: "topicPage", FirstText: m.firstText})
}

func (m topicPage) OnLeaving() (tea.Model, tea.Cmd) { return m, nil }

func (m topicPage) AcceptsMessage(msg tea.Msg) bool {
	switch msg := msg.(type) {
	case messages.GetTopicResponse:
		return msg.RequestID == m.requestID && msg.NodeKey == m.node.Key
	case messages.RequestError:
		return msg.Kind == messages.RequestTopics && msg.RequestID == m.requestID && msg.NodeKey == m.node.Key
	}
	return false
}

func (m topicPage) getTopics(page int, fresh bool) tea.Cmd {
	return api.V2ex.GetTopicsForNode(context.Background(), m.node, page, m.requestID, fresh)
}

func (m topicPage) request(page int, fresh bool) (tea.Model, tea.Cmd) {
	m.requestID = nextRequestID()
	m.pendingPage = page
	m.loading, m.fresh, m.loadErr = true, fresh, nil
	return m, m.getTopics(page, fresh)
}

func (m topicPage) visibleTopics() []response.TopicResult {
	q := strings.ToLower(strings.TrimSpace(m.filterQuery))
	if q == "" {
		return m.topics
	}
	var filtered []response.TopicResult
	for _, t := range m.topics {
		nodeName := strings.ToLower(topicNodeTitle(t))
		title := strings.ToLower(t.GetTitle())
		author := strings.ToLower(t.Member.Username + " " + t.LastReplyBy)
		if strings.Contains(title, q) || strings.Contains(nodeName, q) || strings.Contains(author, q) {
			filtered = append(filtered, t)
		}
	}
	return filtered
}

func (m topicPage) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case messages.GetTopicResponse:
		if msg.RequestID != m.requestID || msg.NodeKey != m.node.Key {
			return m, nil
		}
		return m.onTopicResult(msg)
	case messages.RequestError:
		if msg.Kind != messages.RequestTopics || msg.RequestID != m.requestID || msg.NodeKey != m.node.Key {
			return m, nil
		}
		m.loading, m.loadErr = false, msg.Err
	case tea.MouseWheelMsg:
		if m.pickingNode {
			return m, nil
		}
		items := m.visibleTopics()
		if len(items) > 0 {
			switch msg.Button {
			case tea.MouseWheelUp:
				m.index = (m.index + len(items) - 1) % len(items)
			case tea.MouseWheelDown:
				m.index = (m.index + 1) % len(items)
			}
		}
	case tea.KeyPressMsg:
		// 1. Node quick-picker modal interaction
		if m.pickingNode {
			return m.updateNodePicker(msg)
		}

		// 2. Inline filter input interaction
		if m.filtering {
			switch msg.String() {
			case "esc":
				m.filtering = false
				m.filterQuery = ""
				m.filterInput.SetValue("")
				m.filterInput.Blur()
				m.index = 0
				return m, nil
			case "enter":
				m.filtering = false
				m.filterInput.Blur()
				items := m.visibleTopics()
				m.index = min(m.index, max(len(items)-1, 0))
				return m, nil
			}
			var cmd tea.Cmd
			m.filterInput.SetStyles(newInputStyles())
			m.filterInput, cmd = m.filterInput.Update(msg)
			m.filterQuery = m.filterInput.Value()
			m.index = 0
			return m, cmd
		}

		// 3. Clear locked filter on Esc
		if msg.String() == "esc" && m.filterQuery != "" {
			m.filterQuery = ""
			m.filterInput.SetValue("")
			m.index = 0
			return m, nil
		}

		items := m.visibleTopics()
		switch {
		case msg.String() == "/":
			m.filtering = true
			m.filterInput.SetStyles(newInputStyles())
			return m, m.filterInput.Focus()
		case msg.String() == "n":
			m.pickingNode = true
			m.pickerIndex = m.activeTab
			return m, nil
		case msg.String() == "g" || msg.String() == "home":
			if len(items) > 0 {
				m.index = 0
			}
			return m, nil
		case msg.String() == "G" || msg.String() == "end":
			if len(items) > 0 {
				m.index = len(items) - 1
			}
			return m, nil
		case key.Matches(msg, consts.AppKeyMap.Refresh):
			if m.loading {
				return m, nil
			}
			page := m.page
			if m.loadErr != nil {
				page = m.pendingPage
			}
			return m.request(page, true)
		case key.Matches(msg, consts.AppKeyMap.Tab):
			return m.moveTabs(1)
		case key.Matches(msg, consts.AppKeyMap.ShiftTab):
			return m.moveTabs(-1)
		case key.Matches(msg, consts.AppKeyMap.KeyE):
			if len(items) == 0 {
				return m, nil
			}
			idx := min(m.index, len(items)-1)
			return m, nav.Push(newDetailPage(items[idx].Id))
		case key.Matches(msg, consts.AppKeyMap.Up):
			if len(items) > 0 {
				m.index = (m.index + len(items) - 1) % len(items)
			}
		case key.Matches(msg, consts.AppKeyMap.Down):
			if len(items) > 0 {
				m.index = (m.index + 1) % len(items)
			}
		case key.Matches(msg, consts.AppKeyMap.Left):
			if !m.loading && m.page > 1 {
				return m.request(m.page-1, false)
			}
		case key.Matches(msg, consts.AppKeyMap.Right):
			if !m.loading && m.page < m.totalPages {
				return m.request(m.page+1, false)
			}
		}
	}
	return m, nil
}

func (m topicPage) updateNodePicker(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	total := len(g.OfficialNodes)
	cols := 3
	switch msg.String() {
	case "esc", "n", "q":
		m.pickingNode = false
		return m, nil
	case "left", "h", "a":
		m.pickerIndex = (m.pickerIndex - 1 + total) % total
	case "right", "l", "d":
		m.pickerIndex = (m.pickerIndex + 1) % total
	case "up", "k", "w":
		if m.pickerIndex-cols >= 0 {
			m.pickerIndex -= cols
		}
	case "down", "j", "s":
		if m.pickerIndex+cols < total {
			m.pickerIndex += cols
		}
	case "1", "2", "3", "4", "5", "6", "7", "8", "9":
		idx := int(msg.String()[0] - '1')
		if idx < total {
			m.pickingNode = false
			return m.selectTab(idx)
		}
	case "0":
		if 9 < total {
			m.pickingNode = false
			return m.selectTab(9)
		}
	case "enter", "space", "e", "o":
		m.pickingNode = false
		return m.selectTab(m.pickerIndex)
	}
	return m, nil
}

func (m topicPage) selectTab(target int) (tea.Model, tea.Cmd) {
	if target == m.activeTab {
		return m, nil
	}
	m.activeTab = target
	m.node = g.GetGroupNode(m.activeTab)
	m.topics, m.index, m.page, m.totalPages = nil, 0, 1, 1
	m.filterQuery = ""
	m.filterInput.SetValue("")
	m.refreshedAt = time.Time{}
	tab := m.activeTab
	updated, request := m.request(1, false)
	return updated, tea.Batch(request, func() tea.Msg { return g.Config.Save(func(conf *model.FileConfig) { conf.ActiveTab = tab }) })
}

func (m topicPage) moveTabs(add int) (tea.Model, tea.Cmd) {
	return m.selectTab(g.TabNodeIndex(m.activeTab, add))
}

func (m topicPage) onTopicResult(msg messages.GetTopicResponse) (tea.Model, tea.Cmd) {
	if msg.PageInfo == nil {
		return m, nil
	}
	// A refresh can reduce the number of pages; follow the final valid page.
	if msg.PageInfo.CurrPage > max(msg.PageInfo.TotalPage(), 1) {
		if m.fresh {
			m.refreshedAt = time.Now()
		}
		return m.request(max(msg.PageInfo.TotalPage(), 1), false)
	}
	var selectedID int64
	if items := m.visibleTopics(); len(items) > 0 && m.page == msg.PageInfo.CurrPage {
		selectedID = items[min(m.index, len(items)-1)].Id
	}
	m.topics, m.index = msg.Data, 0
	for i, t := range m.visibleTopics() {
		if t.Id == selectedID {
			m.index = i
			break
		}
	}
	m.page, m.totalPages = msg.PageInfo.CurrPage, max(msg.PageInfo.TotalPage(), 1)
	m.loading, m.loadErr = false, nil
	if m.fresh {
		m.refreshedAt = time.Now()
	}
	m.firstText = fmt.Sprintf("第 %d/%d 页 · %d 个主题", m.page, m.totalPages, msg.PageInfo.TotalCount)
	if !m.refreshedAt.IsZero() {
		m.firstText += " · 刷新于 " + m.refreshedAt.Format("15:04")
	}
	return m, commands.Post(messages.ShowStatusBarTextRequest{Page: "topicPage", FirstText: m.firstText})
}

func (m topicPage) View() tea.View {
	w, h := pageSize()
	if m.pickingNode {
		return tea.NewView(m.renderNodePickerModal(w, h))
	}
	header := m.renderTabs()
	available := max(h-lipgloss.Height(header)-1, 1)
	var body string
	switch {
	case m.loading && len(m.topics) == 0:
		body = loadingViewWithin("正在获取主题", w, available)
	case m.loadErr != nil && len(m.topics) == 0:
		body = requestErrorView("主题加载失败", m.loadErr, w, available)
	default:
		body = m.renderTopics(available)
	}
	return tea.NewView(fitPage(header+"\n"+body, w, h))
}

func (m topicPage) renderTabs() string {
	w, _ := pageSize()
	width, pad := listGeometry(w)
	status := fmt.Sprintf("第 %d / %d 页", m.page, m.totalPages)
	if m.loading {
		status = "正在加载…"
		if len(m.topics) > 0 {
			status = "正在刷新…"
		}
	}
	if m.loadErr != nil {
		status = "Ctrl+R 重试"
	}

	var rightInfo string
	if m.filtering {
		m.filterInput.SetWidth(min(max(width/3, 14), 28))
		rightInfo = styles.Key.Render("🔎 / ") + m.filterInput.View()
	} else if strings.TrimSpace(m.filterQuery) != "" {
		rightInfo = styles.PillActive.Render("过滤: "+ansi.TruncateWc(m.filterQuery, 16, "…")+" (Esc)") + "  " + styles.Meta.Render(status)
	} else {
		rightInfo = styles.Meta.Render(status)
	}

	brand := styles.Active.Bold(true).Render("◆") + " " + styles.Title.Render("GO V2EX") + styles.Meta.Render(" / "+m.node.Name)
	heading := joinEdges(brand, rightInfo, width)

	var tabs []string
	start := max(0, m.activeTab-3)
	used := 0
	if start > 0 {
		tabs = append(tabs, styles.Meta.Render("‹ "))
		used = 2
	}
	for i := start; i < len(g.OfficialNodes); i++ {
		label := " " + g.OfficialNodes[i].Name + " "
		if used+lipgloss.Width(label) > width-2 {
			break
		}
		style := styles.Meta
		if i == m.activeTab {
			style = styles.SelectedRow
		}
		tabs = append(tabs, style.Render(label))
		used += lipgloss.Width(label)
		if i == len(g.OfficialNodes)-1 {
			used = -1
		}
	}
	if used >= 0 {
		tabs = append(tabs, styles.Meta.Render(" ›"))
	}
	return indentLines(heading+"\n"+ansi.Truncate(strings.Join(tabs, ""), width, "")+"\n"+styles.Divider.Render(strings.Repeat("─", width)), pad)
}

func (m topicPage) renderTopics(height int) string {
	w, _ := pageSize()
	width, pad := listGeometry(w)
	if len(m.topics) == 0 {
		return emptyState("这里还没有主题", "n / Tab 切换节点 · Ctrl+R 刷新", w, height)
	}
	items := m.visibleTopics()
	if len(items) == 0 {
		return emptyState("没有匹配当前过滤词的主题", "按 / 修改关键词 · 按 Esc 清除过滤", w, height)
	}

	idx := min(max(m.index, 0), len(items)-1)
	useSplit := w >= splitPreviewMinWidth && height >= 10 && g.Config.Get().EnableSplitPreview() && strings.TrimSpace(items[idx].Content) != ""
	listWidth := width
	previewWidth := 0
	if useSplit {
		previewWidth = min(max(width*34/100, 36), 50)
		listWidth = max(width-previewWidth-3, 64)
	}

	leftTable := m.renderTopicRows(items, idx, listWidth, height, w >= compactListMinWidth)
	if !useSplit {
		return indentLines(leftTable, pad)
	}

	rightPane := m.renderTopicPreviewCard(items[idx], previewWidth, height)
	joined := lipgloss.JoinHorizontal(lipgloss.Top,
		lipgloss.NewStyle().Width(listWidth).MaxHeight(height).Render(leftTable),
		"   ",
		rightPane,
	)
	return indentLines(joined, pad)
}

func (m topicPage) renderTopicRows(items []response.TopicResult, selectedIdx, width, height int, compact bool) string {
	var lines []string
	if m.loadErr != nil {
		lines = append(lines, styles.Err.Render(ansi.Truncate("刷新失败，保留当前列表 · Ctrl+R 重试", width, "…")), "")
	}
	rowHeight := 2
	if compact {
		rowHeight = 1
		lines = append(lines, compactHeader([]string{"节点", "标题", "作者", "回复", "活跃"}, topicColumnWidths(width), width))
	}
	used := 0
	if len(lines) > 0 {
		used = lipgloss.Height(strings.Join(lines, "\n"))
	}
	visible := max((height-used)/rowHeight, 1)
	start, end := visibleRange(selectedIdx, len(items), visible)
	me := g.Me.Get()
	for i := start; i < end; i++ {
		t := items[i]
		read := g.History.Contains(t.Id)
		nodeTitle := topicNodeTitle(t)
		if compact {
			values := []string{nodeTitle, t.GetTitle(), topicUser(t, me.Id), formatMetric(t.Replies), relativeTime(t.LastTouched)}
			lines = append(lines, compactRowWithHeat(values, topicColumnWidths(width), width, i == selectedIdx, read, t.Replies))
			continue
		}
		meta := fmt.Sprintf("%s · %s · %s", cleanLine(nodeTitle), topicUser(t, me.Id), relativeTime(t.LastTouched))
		if read {
			meta += " · 已读"
		}
		lines = append(lines, renderListItem(cleanLine(t.GetTitle()), meta, formatMetric(t.Replies), width, i == selectedIdx, read))
	}
	return strings.Join(lines, "\n")
}

func (m topicPage) renderTopicPreviewCard(t response.TopicResult, width, height int) string {
	innerW := max(width-4, 16)
	me := g.Me.Get()
	nodeBadge := styles.PillActive.Render(topicNodeTitle(t))
	readBadge := ""
	if g.History.Contains(t.Id) {
		readBadge = styles.PillMuted.Render("已读")
	} else {
		readBadge = styles.KeyBadge.Render("未读")
	}
	topBar := joinEdges(nodeBadge, readBadge, innerW)

	title := styles.Title.Width(innerW).Render(cleanLine(t.GetTitle()))
	meta := styles.Meta.Render(ansi.TruncateWc(
		fmt.Sprintf("%s · %d 回复 · %s", topicUser(t, me.Id), t.Replies, relativeTime(t.LastTouched)),
		innerW, "…",
	))
	divider := styles.Divider.Render(strings.Repeat("─", innerW))

	var excerpt string
	if strings.TrimSpace(t.Content) != "" {
		rendered := strings.TrimSpace(pkg.SafeRenderHtml(t.Content, innerW))
		excerpt = rendered
	} else {
		groupDesc := ansi.Hardwrap(m.node.Title(), innerW, true)
		excerpt = styles.Meta.Render("按 Enter 阅读完整正文与评论\n\n当前分组包含节点：\n" + groupDesc)
	}

	body := lipgloss.JoinVertical(lipgloss.Left, topBar, "", title, meta, divider, excerpt)
	innerH := max(height-2, 4)
	clipped := lipgloss.NewStyle().Width(innerW).Height(innerH).MaxHeight(innerH).Render(body)
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.Theme.Subtle).
		Padding(0, 1).
		Width(width).
		Render(clipped)
}

func (m topicPage) renderNodePickerModal(w, h int) string {
	panelWidth := min(max(w-6, 36), 82)
	innerWidth := max(panelWidth-6, 26)
	cols := 3
	if innerWidth < 54 {
		cols = 2
	}
	colW := max((innerWidth-(cols-1)*2)/cols, 12)

	var gridRows []string
	total := len(g.OfficialNodes)
	rows := (total + cols - 1) / cols
	for r := 0; r < rows; r++ {
		var cells []string
		for c := 0; c < cols; c++ {
			idx := r*cols + c
			if idx >= total {
				cells = append(cells, strings.Repeat(" ", colW))
				continue
			}
			node := g.OfficialNodes[idx]
			numPrefix := "   "
			if idx < 9 {
				numPrefix = fmt.Sprintf("%d. ", idx+1)
			} else if idx == 9 {
				numPrefix = "0. "
			}
			label := ansi.TruncateWc(numPrefix+node.Name, max(colW-2, 6), "…")
			pad := strings.Repeat(" ", max(colW-lipgloss.Width(label), 0))
			cell := " " + label + pad
			cell = ansi.TruncateWc(cell, colW, "")
			cell += strings.Repeat(" ", max(colW-lipgloss.Width(cell), 0))
			switch {
			case idx == m.pickerIndex:
				cell = styles.SelectedRow.Render(cell)
			case idx == m.activeTab:
				cell = styles.Key.Render(cell)
			default:
				cell = styles.Meta.Render(cell)
			}
			cells = append(cells, cell)
		}
		gridRows = append(gridRows, strings.Join(cells, "  "))
	}

	selectedNode := g.GetGroupNode(m.pickerIndex)
	desc := styles.Meta.Render(ansi.TruncateWc("包含: "+selectedNode.Title(), innerWidth, "…"))
	header := joinEdges(styles.Title.Render("◆ 快速切换节点分组"), styles.Meta.Render("1-9/0 直达 · Esc 关闭"), innerWidth)
	content := lipgloss.JoinVertical(lipgloss.Left,
		header,
		styles.Divider.Render(strings.Repeat("─", innerWidth)),
		strings.Join(gridRows, "\n"),
		styles.Divider.Render(strings.Repeat("─", innerWidth)),
		desc,
	)
	card := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.Theme.Accent).
		Padding(1, 2).
		Width(panelWidth).
		Render(content)
	return fitPage(lipgloss.Place(max(w, 1), max(h, 1), lipgloss.Center, lipgloss.Center, card), max(w, 1), max(h, 1))
}

func topicNodeTitle(topic response.TopicResult) string {
	if strings.TrimSpace(topic.Node.Title) != "" {
		return g.NodeDisplayName(topic.Node.Title)
	}
	return g.NodeDisplayName(topic.Node.Name)
}

func topicUser(topic response.TopicResult, meID int) string {
	if topic.Member.Username != "" {
		return cleanLine(topic.Member.GetUserNameLabel(meID))
	}
	if topic.LastReplyBy != "" {
		return "↩ " + cleanLine(topic.LastReplyBy)
	}
	return "—"
}

func formatMetric(value int) string {
	switch {
	case value >= 1_000_000:
		return fmt.Sprintf("%.1fm", float64(value)/1_000_000)
	case value >= 1_000:
		return fmt.Sprintf("%.1fk", float64(value)/1_000)
	default:
		return fmt.Sprintf("%d", value)
	}
}
