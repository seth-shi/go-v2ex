package pages

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/seth-shi/go-v2ex/v3/commands"
	"github.com/seth-shi/go-v2ex/v3/consts"
	"github.com/seth-shi/go-v2ex/v3/g"
	"github.com/seth-shi/go-v2ex/v3/messages"
	"github.com/seth-shi/go-v2ex/v3/model"
	"github.com/seth-shi/go-v2ex/v3/nav"
	"github.com/seth-shi/go-v2ex/v3/styles"
)

var (
	_ nav.PageLife          = historyPage{}
	_ nav.InputCapturer     = historyPage{}
	_ nav.EscapeInterceptor = historyPage{}
	_ nav.TitledPage        = historyPage{}
)

type historyPage struct {
	entries      []model.HistoryEntry
	index        int
	loaded       bool
	loadErr      error
	filtering    bool
	filterInput  textinput.Model
	filterQuery  string
	confirmClear bool
}

func newHistoryPage() historyPage {
	return historyPage{
		filterInput: newFilterTextInput("搜索标题 / 节点 / 作者…"),
	}
}

func (m historyPage) WindowTitle() string { return "Go V2EX · 阅读历史" }
func (m historyPage) CapturesInput() bool { return m.filtering }
func (m historyPage) InterceptEscape() bool {
	return m.filtering || m.filterQuery != "" || m.confirmClear
}

func (m historyPage) Init() tea.Cmd { return nil }

func (m historyPage) OnEntering() (tea.Model, tea.Cmd) {
	if m.filterInput.Width() == 0 {
		m.filterInput = newFilterTextInput("搜索标题 / 节点 / 作者…")
	}
	var selectedID int64
	if items := m.visibleEntries(); len(items) > 0 {
		selectedID = items[min(m.index, len(items)-1)].TopicID
	}
	m.entries = g.History.Entries()
	items := m.visibleEntries()
	m.index = min(m.index, max(len(items)-1, 0))
	for i, entry := range items {
		if entry.TopicID == selectedID {
			m.index = i
			break
		}
	}
	return m, tea.Batch(loadHistory(), commands.Post(messages.ShowStatusBarTextRequest{Page: "historyPage", FirstText: "本地历史"}))
}

func (m historyPage) OnLeaving() (tea.Model, tea.Cmd) { return m, nil }

func (m historyPage) visibleEntries() []model.HistoryEntry {
	q := strings.ToLower(strings.TrimSpace(m.filterQuery))
	if q == "" {
		return m.entries
	}
	var filtered []model.HistoryEntry
	for _, e := range m.entries {
		if strings.Contains(strings.ToLower(e.Title), q) ||
			strings.Contains(strings.ToLower(e.Node), q) ||
			strings.Contains(strings.ToLower(e.Author), q) {
			filtered = append(filtered, e)
		}
	}
	return filtered
}

func (m historyPage) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case historyUpdated:
		m.loaded, m.loadErr = true, msg.Err
		var selectedID int64
		if items := m.visibleEntries(); len(items) > 0 {
			selectedID = items[min(m.index, len(items)-1)].TopicID
		}
		m.entries, m.index = g.History.Entries(), 0
		for i, e := range m.visibleEntries() {
			if e.TopicID == selectedID {
				m.index = i
				break
			}
		}
	case tea.MouseWheelMsg:
		items := m.visibleEntries()
		if len(items) > 0 {
			switch msg.Button {
			case tea.MouseWheelUp:
				m.index = (m.index + len(items) - 1) % len(items)
			case tea.MouseWheelDown:
				m.index = (m.index + 1) % len(items)
			}
		}
	case tea.KeyPressMsg:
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
				items := m.visibleEntries()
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

		if msg.String() == "esc" {
			if m.confirmClear {
				m.confirmClear = false
				return m, nil
			}
			if m.filterQuery != "" {
				m.filterQuery = ""
				m.filterInput.SetValue("")
				m.index = 0
				return m, nil
			}
		}

		if msg.String() != "ctrl+d" {
			m.confirmClear = false
		}

		items := m.visibleEntries()
		switch {
		case msg.String() == "/":
			if m.filterInput.Width() == 0 {
				m.filterInput = newFilterTextInput("搜索标题 / 节点 / 作者…")
			}
			m.filtering = true
			m.filterInput.SetStyles(newInputStyles())
			return m, m.filterInput.Focus()
		case msg.String() == "g" || msg.String() == "home":
			if len(items) > 0 {
				m.index = 0
			}
		case msg.String() == "G" || msg.String() == "end":
			if len(items) > 0 {
				m.index = len(items) - 1
			}
		case msg.String() == "x" || msg.String() == "delete" || msg.String() == "backspace":
			if len(items) > 0 {
				target := items[min(m.index, len(items)-1)]
				if err := g.History.Delete(target.TopicID); err != nil {
					return m, commands.AlertError(err)
				}
				m.entries = g.History.Entries()
				remaining := m.visibleEntries()
				m.index = min(m.index, max(len(remaining)-1, 0))
				return m, commands.AlertInfo("已移除一条历史记录")
			}
		case msg.String() == "ctrl+d":
			if len(m.entries) == 0 {
				return m, nil
			}
			if !m.confirmClear {
				m.confirmClear = true
				return m, commands.AlertWarn("再按一次 Ctrl+D 确认清空全部阅读历史")
			}
			m.confirmClear = false
			if err := g.History.Clear(); err != nil {
				return m, commands.AlertError(err)
			}
			m.entries = nil
			m.index = 0
			return m, commands.AlertInfo("已清空全部本地阅读历史")
		case key.Matches(msg, consts.AppKeyMap.Refresh):
			return m, loadHistory()
		case key.Matches(msg, consts.AppKeyMap.Up):
			if len(items) > 0 {
				m.index = (m.index + len(items) - 1) % len(items)
			}
		case key.Matches(msg, consts.AppKeyMap.Down):
			if len(items) > 0 {
				m.index = (m.index + 1) % len(items)
			}
		case key.Matches(msg, consts.AppKeyMap.KeyE):
			if len(items) > 0 {
				return m, nav.Push(newDetailPage(items[min(m.index, len(items)-1)].TopicID))
			}
		}
	}
	return m, nil
}

func (m historyPage) View() tea.View {
	w, h := pageSize()
	width, pad := listGeometry(w)
	items := m.visibleEntries()

	var rightStatus string
	if m.filtering {
		m.filterInput.SetWidth(min(max(width/3, 14), 28))
		rightStatus = styles.Key.Render("🔎 / ") + m.filterInput.View()
	} else if strings.TrimSpace(m.filterQuery) != "" {
		rightStatus = styles.PillActive.Render(fmt.Sprintf("匹配 %d/%d: %s (Esc)", len(items), len(m.entries), ansi.TruncateWc(m.filterQuery, 12, "…")))
	} else {
		rightStatus = styles.Meta.Render(fmt.Sprintf("%d / 200", len(m.entries)))
	}

	heading := joinEdges(styles.Active.Bold(true).Render("◆ ")+styles.Title.Render("阅读历史"), rightStatus, width)
	subtitle := "仅保存在本机 · / 搜索 · x 删除单条 · Ctrl+D 清空"
	if m.confirmClear {
		subtitle = styles.Err.Bold(true).Render("⚠ 再按一次 Ctrl+D 确认清空全部历史（Esc 取消）")
	} else {
		subtitle = styles.Meta.Render(ansi.TruncateWc(subtitle, width, "…"))
	}
	header := indentLines(heading+"\n"+subtitle+"\n"+styles.Divider.Render(strings.Repeat("─", width)), pad)
	available := max(h-lipgloss.Height(header)-1, 1)
	var body string
	switch {
	case !m.loaded && len(m.entries) == 0:
		body = loadingViewWithin("正在读取本地历史", w, available)
	case m.loadErr != nil:
		body = requestErrorView("历史文件读取失败，原文件已保留", m.loadErr, w, available)
	case len(m.entries) == 0:
		body = emptyState("还没有阅读历史", "打开主题后会自动记录 · Q 返回", w, available)
	case len(items) == 0:
		body = emptyState("没有匹配的阅读历史", "按 / 修改搜索词 · 按 Esc 清除过滤", w, available)
	default:
		idx := min(max(m.index, 0), len(items)-1)
		var lines []string
		compact := w >= compactListMinWidth
		rowHeight := 2
		if compact {
			rowHeight = 1
			lines = append(lines, compactHeader([]string{"节点", "标题", "作者", "最近打开"}, historyColumnWidths(width), width))
		}
		remaining := available
		if compact {
			remaining -= 2
		}
		visible := max(remaining/rowHeight, 1)
		start, end := visibleRange(idx, len(items), visible)
		for i := start; i < end; i++ {
			e := items[i]
			nodeLabel := g.NodeDisplayName(e.Node)
			if compact {
				values := []string{nodeLabel, e.Title, e.Author, relativeTime(e.VisitedAt)}
				lines = append(lines, compactRow(values, historyColumnWidths(width), width, i == idx, false))
				continue
			}
			meta := fmt.Sprintf("%s · %s · %s打开", cleanLine(nodeLabel), cleanLine(e.Author), relativeTime(e.VisitedAt))
			lines = append(lines, renderListItem(cleanLine(e.Title), meta, "", width, i == idx, false))
		}
		body = indentLines(strings.Join(lines, "\n"), pad)
	}
	return tea.NewView(fitPage(header+"\n"+body, w, h))
}
