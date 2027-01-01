package pages

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/seth-shi/go-v2ex/v2/g"
	"github.com/seth-shi/go-v2ex/v2/nav"
	"github.com/seth-shi/go-v2ex/v2/styles"
)

var _ nav.TitledPage = helpPage{}

type helpPage struct{}

type shortcut struct {
	key  string
	desc string
}

func newHelpPage() helpPage { return helpPage{} }

func (m helpPage) WindowTitle() string { return "Go V2EX · 快捷键速查" }

func (m helpPage) Init() tea.Cmd { return nil }

func (m helpPage) OnEntering() (tea.Model, tea.Cmd) {
	g.Session.HideFooter.Store(true)
	return m, nil
}

func (m helpPage) OnLeaving() (tea.Model, tea.Cmd) {
	g.Session.HideFooter.Store(false)
	return m, nil
}

func (m helpPage) Update(tea.Msg) (tea.Model, tea.Cmd) { return m, nil }

func (m helpPage) View() tea.View {
	w, h := g.Window.GetSize()
	panelWidth := min(max(w-2, 34), 96)
	innerWidth := max(panelWidth-6, 26)

	navigation := []shortcut{
		{"↑↓ / J K", "列表选择与滚轮滚动"},
		{"←→ / H L", "列表上一页 / 下一页"},
		{"g / G", "跳至顶部 / 底部"},
		{"n / Tab", "节点速选 / 切换分组"},
		{"/", "列表过滤 / 页内搜索"},
		{"Enter", "打开主题 / 更多评论"},
		{"c / f", "跳至评论 / 只看楼主"},
	}
	actions := []shortcut{
		{"Ctrl+R", "刷新内容 / 失败重试"},
		{"v / x", "浏览历史 / 删除记录"},
		{"r", "解码图片与 Base64"},
		{"F1", "浏览器打开当前页"},
		{"u", "检查并安装新版本"},
		{"=", "切换底部状态栏模式"},
	}
	global := []shortcut{
		{"?", "打开或关闭帮助面板"},
		{", / `", "设置令牌/代理/主题"},
		{"Space", "老板键 / Tab切场景"},
		{"Ctrl+S", "保存配置并热生效"},
		{"Q", "返回上页 / 首页退出"},
		{"Esc", "清除搜索 / 退出程序"},
	}

	header := joinEdges(
		styles.Active.Bold(true).Render("◆ ")+styles.Title.Render("快捷键与操作指南"),
		styles.Meta.Render("支持键盘 Vim 流与鼠标滚轮"),
		innerWidth,
	)

	var groups string
	if innerWidth < 68 || h < 25 {
		compactItems := []shortcut{
			{"↑↓/j/k", "选择或滚动"},
			{"←→/h/l", "切换主题页"},
			{"n / Tab", "节点速选 / 切换"},
			{"/", "过滤与页内搜索"},
			{"Enter", "打开 / 加载评论"},
			{"c / f", "跳评论 / 只看楼主"},
			{"Ctrl+R", "刷新 / 失败重试"},
			{"v / x", "本地历史 / 删除"},
			{"r / F1", "解码 / 浏览器打开"},
			{"= / u", "切换底栏 / 更新"},
			{", / `", "设置 (代理/令牌)"},
			{"Space", "老板键"},
			{"? / Q", "帮助 / 返回"},
			{"Esc", "退出"},
		}
		if innerWidth >= 46 {
			half := (len(compactItems) + 1) / 2
			colW := (innerWidth - 2) / 2
			groups = lipgloss.JoinHorizontal(lipgloss.Top,
				helpRows(compactItems[:half], colW),
				"  ",
				helpRows(compactItems[half:], colW),
			)
		} else {
			maxRows := max(h-8, 8)
			if len(compactItems) > maxRows {
				compactItems = compactItems[:maxRows]
			}
			groups = helpRows(compactItems, innerWidth)
		}
	} else {
		gap := 2
		columnWidth := (innerWidth - gap*2) / 3
		groups = lipgloss.JoinHorizontal(lipgloss.Top,
			helpSection("浏览与阅读", navigation, columnWidth),
			strings.Repeat(" ", gap),
			helpSection("页面操作", actions, columnWidth),
			strings.Repeat(" ", gap),
			helpSection("全局控制", global, columnWidth),
		)
	}

	note := styles.Meta.Render(ansi.TruncateWc("按 ? 或 Q 返回 · 网络连接超时请按 , 在「3 网络与外观」中配置代理", innerWidth, "…"))
	var content string
	if h < 25 {
		content = lipgloss.JoinVertical(lipgloss.Left, header, groups, note)
	} else {
		content = lipgloss.JoinVertical(lipgloss.Left, header, styles.Divider.Render(strings.Repeat("─", innerWidth)), groups, styles.Divider.Render(strings.Repeat("─", innerWidth)), note)
	}

	if w < 44 || h < 24 {
		plain := lipgloss.NewStyle().Width(min(max(w-2, 1), panelWidth)).Render(content)
		return tea.NewView(fitPage(lipgloss.Place(max(w, 1), max(h, 1), lipgloss.Center, lipgloss.Center, plain), max(w, 1), max(h, 1)))
	}

	panel := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.Theme.Subtle).
		Padding(0, 2).
		Width(panelWidth).
		Render(content)
	return tea.NewView(fitPage(lipgloss.Place(max(w, 1), max(h, 1), lipgloss.Center, lipgloss.Center, panel), max(w, 1), max(h, 1)))
}

func helpSection(title string, items []shortcut, width int) string {
	return styles.PillMuted.Render(title) + "\n\n" + helpRows(items, width)
}

func helpRows(items []shortcut, width int) string {
	var rows strings.Builder
	for i, item := range items {
		keyWidth := min(max(width/3, 7), 9)
		keyBadge := lipgloss.NewStyle().
			Foreground(styles.Theme.Accent).
			Background(styles.Theme.AccentDim).
			Bold(true).
			Align(lipgloss.Center).
			Width(keyWidth).
			Render(ansi.TruncateWc(item.key, keyWidth, ""))
		desc := ansi.TruncateWc(item.desc, max(width-keyWidth-1, 4), "…")
		rows.WriteString(keyBadge + " " + styles.Meta.Render(desc))
		if i < len(items)-1 {
			rows.WriteString("\n")
		}
	}
	return rows.String()
}
