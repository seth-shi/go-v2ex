package pages

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/seth-shi/go-v2ex/v3/g"
	"github.com/seth-shi/go-v2ex/v3/messages"
	"github.com/seth-shi/go-v2ex/v3/model"
	"github.com/seth-shi/go-v2ex/v3/nav"
	"github.com/seth-shi/go-v2ex/v3/response"
	"github.com/stretchr/testify/require"
)

func applyCmds(ui Model, cmd tea.Cmd) Model {
	if cmd == nil {
		return ui
	}
	msg := cmd()
	if msg == nil {
		return ui
	}
	switch batch := msg.(type) {
	case tea.BatchMsg:
		for _, sub := range batch {
			ui = applyCmds(ui, sub)
		}
		return ui
	default:
		updated, next := ui.Update(msg)
		ui = updated.(Model)
		if next != nil {
			// Avoid executing network/tick loops recursively; only apply synchronous navigation messages.
			switch nextMsg := next(); nextMsg.(type) {
			case nav.PushNavigationMsg, nav.PopNavigationMsg, messages.LoadConfigResult:
				updated2, _ := ui.Update(nextMsg)
				ui = updated2.(Model)
			}
		}
		return ui
	}
}

func TestSingleScreenSettingsSpaceCheckboxWorksThroughRootUI(t *testing.T) {
	useTemporaryHistory(t)
	g.Window.SetSize(tea.WindowSizeMsg{Width: 100, Height: 30})

	ui := NewUI("test")
	ui = applyCmds(ui, nav.Push(newTopicPage()))
	ui = applyCmds(ui, nav.Push(newSettingPage()))
	require.True(t, nav.IsActivePage(newSettingPage()))

	// Load initial config into settings via root UI
	updatedUI, _ := ui.Update(messages.LoadConfigResult{
		Result: &model.FileConfig{
			Token:     "secret-token-value",
			MyNodes:   "programmer",
			Proxy:     "http://127.0.0.1:7890",
			ThemeMode: model.ThemeModeAuto,
		},
	})
	ui = updatedUI.(Model)

	// 1. Token is masked by default, Ctrl+H reveals it
	require.NotContains(t, ansi.Strip(nav.View()), "secret-token-value")
	updatedUI, _ = ui.Update(tea.KeyPressMsg{Code: 'h', Mod: tea.ModCtrl})
	ui = updatedUI.(Model)
	require.Contains(t, ansi.Strip(nav.View()), "secret-token-value")

	// 2. Navigate down to focusNodesGrid (0=Token -> 1=NodesText -> 2=NodesGrid)
	for range 2 {
		updatedUI, _ = ui.Update(tea.KeyPressMsg{Code: tea.KeyDown})
		ui = updatedUI.(Model)
	}
	curr := nav.CurrentPage().(settingPage)
	require.Equal(t, focusNodesGrid, curr.focusIndex)

	// Move right to 'qna' (index 1) and press SPACE through root UI!
	// Space MUST toggle 'qna' in MyNodes and MUST NOT open Boss page!
	updatedUI, cmd := ui.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	ui = applyCmds(updatedUI.(Model), cmd)
	updatedUI, cmd = ui.Update(tea.KeyPressMsg{Code: ' ', Text: " "})
	ui = applyCmds(updatedUI.(Model), cmd)

	require.True(t, nav.IsActivePage(newSettingPage()), "Space in Settings node grid must NEVER hijack to Boss page")
	curr = nav.CurrentPage().(settingPage)
	require.Equal(t, "programmer,qna", curr.inputs[1].Value(), "Space must check 'qna' and sync to MyNodes input")

	// Press Space again on 'qna' -> unchecks it!
	updatedUI, cmd = ui.Update(tea.KeyPressMsg{Code: ' ', Text: " "})
	ui = applyCmds(updatedUI.(Model), cmd)
	curr = nav.CurrentPage().(settingPage)
	require.Equal(t, "programmer", curr.inputs[1].Value(), "Second Space must uncheck 'qna'")

	// 3. Test Space on Theme switch row (focusIndex = 4) through root UI
	for curr.focusIndex != focusTheme {
		updatedUI, _ = ui.Update(tea.KeyPressMsg{Code: tea.KeyTab})
		ui = updatedUI.(Model)
		curr = nav.CurrentPage().(settingPage)
	}
	updatedUI, cmd = ui.Update(tea.KeyPressMsg{Code: ' ', Text: " "})
	ui = applyCmds(updatedUI.(Model), cmd)
	require.True(t, nav.IsActivePage(newSettingPage()), "Space on Theme selector must NEVER hijack to Boss page")
	require.Equal(t, model.ThemeModeDark, nav.CurrentPage().(settingPage).themeMode)

	// 4. Verify '?' / '=' / 'u' / 'v' / ',' on non-text controls in Settings never push other pages
	for _, k := range []rune{'?', '=', 'u', 'v', ','} {
		updatedUI, cmd = ui.Update(tea.KeyPressMsg{Code: k, Text: string(k)})
		ui = applyCmds(updatedUI.(Model), cmd)
		require.True(t, nav.IsActivePage(newSettingPage()), "key %q must not hijack focus inside Settings", string(k))
	}

	// 5. Verify layout fits across all common terminal sizes (including 40x24 and 80x24)
	for _, sz := range []tea.WindowSizeMsg{{Width: 40, Height: 24}, {Width: 60, Height: 26}, {Width: 80, Height: 24}, {Width: 100, Height: 30}} {
		g.Window.SetSize(sz)
		assertViewFits(t, nav.CurrentPage().(settingPage).View().Content, sz.Width, sz.Height)
	}

	// 6. Esc inside Settings returns to topicPage instead of quitting app
	updatedUI, cmd = ui.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	ui = applyCmds(updatedUI.(Model), cmd)
	require.True(t, nav.IsActivePage(newTopicPage()), "Esc in Settings should navigate back to previous page")
}

func TestTopicsWorkspaceFilterNodePickerAndWideSplitPreview(t *testing.T) {
	useTemporaryHistory(t)
	page := compactTopicFixture(10)
	page.topics[0].Title = "Go BubbleTea v2 发布"
	page.topics[0].Content = "这是一段用于测试宽屏右侧摘要预览窗格的正文内容。"
	page.topics[0].Node = response.NodeInfoResult{Name: "qna"}

	// 1. Wide terminal (136x30) renders split preview pane when Content is available
	g.Window.SetSize(tea.WindowSizeMsg{Width: 136, Height: 30})
	wideView := page.View().Content
	assertViewFits(t, wideView, 136, 29)
	strippedWide := ansi.Strip(wideView)
	require.Contains(t, strippedWide, "问与答")
	require.Contains(t, strippedWide, "宽屏右侧摘要预览窗格")

	// 2. Inline '/' filter narrows visible topics and Esc clears it
	updated, _ := page.Update(tea.KeyPressMsg{Code: '/', Text: "/"})
	page = updated.(topicPage)
	require.True(t, page.CapturesInput())
	for _, r := range "BubbleTea" {
		updated, _ = page.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
		page = updated.(topicPage)
	}
	updated, _ = page.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	page = updated.(topicPage)
	require.Len(t, page.visibleTopics(), 1)
	require.NotContains(t, ansi.Strip(page.View().Content), "topic005")

	updated, _ = page.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	page = updated.(topicPage)
	require.Len(t, page.visibleTopics(), 10)

	// 3. Node quick-picker ('n') opens modal and Space selects a node without triggering Boss page
	ui := NewUI("test")
	ui = applyCmds(ui, nav.Push(page))
	updatedUI, _ := ui.Update(tea.KeyPressMsg{Code: 'n', Text: "n"})
	ui = updatedUI.(Model)
	require.True(t, nav.CurrentPage().(topicPage).pickingNode)

	updatedUI, _ = ui.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	ui = updatedUI.(Model)
	updatedUI, _ = ui.Update(tea.KeyPressMsg{Code: ' ', Text: " "})
	ui = updatedUI.(Model)
	require.True(t, nav.IsActivePage(newTopicPage()), "Space in node picker must select node, not open Boss page")
	require.False(t, nav.CurrentPage().(topicPage).pickingNode)
}

func TestDetailReaderViewportNoHorizontalDriftAndTools(t *testing.T) {
	useTemporaryHistory(t)
	g.Window.SetSize(tea.WindowSizeMsg{Width: 100, Height: 26})

	page := newDetailPage(1)
	entered, _ := page.OnEntering()
	page = entered.(detailPage)
	page.loading = false
	page.contentDetail = response.V2DetailResult{
		Id:      1,
		Title:   "阅读器增强测试",
		Content: strings.Repeat("正文段落内容用于撑开视口高度。\n\n", 25),
		Replies: 2,
		Member:  response.MemberResult{Id: 10, Username: "op_author"},
		Node:    response.NodeInfoResult{Name: "go"},
	}
	page.contentReply = []response.V2ReplyResult{
		{Id: 1, Content: "路人回复 @op_author 看看 #1", Member: response.MemberResult{Id: 20, Username: "visitor"}},
		{Id: 2, Content: "楼主亲自补充一条关键信息 keyword_xyz", Member: response.MemberResult{Id: 10, Username: "op_author"}},
	}
	page.replyPageInfo = response.V2PageResponse{CurrPage: 1, TotalPages: 1, TotalCount: 2}
	page.refreshContent()

	// 1. Pressing Right ('d' / Right arrow) pages down vertically and NEVER drifts XOffset horizontally!
	updated, _ := page.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	page = updated.(detailPage)
	require.Equal(t, 0, page.viewport.XOffset(), "Right arrow must never pan centered article horizontally")
	require.Greater(t, page.viewport.YOffset(), 0, "Right arrow should page down smoothly")

	updated, _ = page.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
	page = updated.(detailPage)
	require.Equal(t, 0, page.viewport.XOffset())
	require.Equal(t, 0, page.viewport.YOffset())

	// 2. 'c' jumps from top to comments and second 'c' jumps back to top
	updated, _ = page.Update(tea.KeyPressMsg{Code: 'c', Text: "c"})
	page = updated.(detailPage)
	require.Greater(t, page.viewport.YOffset(), 5)
	updated, _ = page.Update(tea.KeyPressMsg{Code: 'c', Text: "c"})
	page = updated.(detailPage)
	require.Equal(t, 0, page.viewport.YOffset())

	// 3. 'f' toggles OP-only replies
	updated, _ = page.Update(tea.KeyPressMsg{Code: 'f', Text: "f"})
	page = updated.(detailPage)
	require.True(t, page.opOnly)
	builtOP := ansi.Strip(page.buildContent())
	require.NotContains(t, builtOP, "路人回复")
	require.Contains(t, builtOP, "楼主亲自补充")

	// 4. '/' search highlights matches
	updated, _ = page.Update(tea.KeyPressMsg{Code: '/', Text: "/"})
	page = updated.(detailPage)
	for _, r := range "keyword_xyz" {
		updated, _ = page.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
		page = updated.(detailPage)
	}
	updated, _ = page.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	page = updated.(detailPage)
	require.Equal(t, 1, page.matchCount)
}

func TestHistorySearchDeleteAndClear(t *testing.T) {
	useTemporaryHistory(t)
	g.Window.SetSize(tea.WindowSizeMsg{Width: 100, Height: 26})
	require.NoError(t, g.History.Record(model.HistoryEntry{TopicID: 11, Title: "第一条 Go 历史", Node: "go", Author: "alice"}))
	require.NoError(t, g.History.Record(model.HistoryEntry{TopicID: 22, Title: "第二条 Rust 历史", Node: "rust", Author: "bob"}))

	page := newHistoryPage()
	entered, _ := page.OnEntering()
	page = entered.(historyPage)
	page.loaded = true

	updated, _ := page.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
	page = updated.(historyPage)
	require.Len(t, g.History.Entries(), 1)
	require.Equal(t, int64(11), g.History.Entries()[0].TopicID)

	updated, _ = page.Update(tea.KeyPressMsg{Code: 'd', Mod: tea.ModCtrl})
	page = updated.(historyPage)
	require.True(t, page.confirmClear)

	updated, _ = page.Update(tea.KeyPressMsg{Code: 'd', Mod: tea.ModCtrl})
	page = updated.(historyPage)
	require.Empty(t, g.History.Entries())
}

func TestBossPageRendersSinglePercentageAndSwitchesScene(t *testing.T) {
	useTemporaryHistory(t)
	g.Window.SetSize(tea.WindowSizeMsg{Width: 100, Height: 30})
	boss := newBossPage()
	view := ansi.Strip(boss.View().Content)
	require.Equal(t, 1, strings.Count(view, "%"))

	updated, _ := boss.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	boss = updated.(bossPage)
	require.Contains(t, ansi.Strip(boss.View().Content), "CI Runner")
}

func TestImageAndBase64DecodingSurvivesGlamourV2OSC8(t *testing.T) {
	useTemporaryHistory(t)
	g.Window.SetSize(tea.WindowSizeMsg{Width: 100, Height: 30})

	raw := "看看截图 ![screenshot](https://s2.ax1x.com/2019/05/01/EJV1sO.png) 以及微信 aHR0cHM6Ly93d3cudjJleC5jb20="
	decodeMap := map[string]string{
		"https://s2.ax1x.com/2019/05/01/EJV1sO.png": "\n│ 图片解码 #EJV1sO.png ↗\n│ ▄▄▄▄▄▄\n",
		"aHR0cHM6Ly93d3cudjJleC5jb20=":              "aHR0cHM6Ly93d3cudjJleC5jb20= [Base64#1: https://www.v2ex.com]",
	}
	rendered := renderMarkdownWithDecoded(raw, 80, decodeMap)
	// Ensure no decoded block was injected inside an OSC 8 escape header (\x1b]8;...\a)
	require.NotContains(t, rendered, "V2EXDECODEBLOCK")
	stripped := ansi.Strip(rendered)
	require.Contains(t, stripped, "图片解码 #EJV1sO.png")
	require.Contains(t, stripped, "▄▄▄▄▄▄")
	require.Contains(t, stripped, "[Base64#1: https://www.v2ex.com]")
}
