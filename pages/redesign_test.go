package pages

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/seth-shi/go-v2ex/v2/g"
	"github.com/seth-shi/go-v2ex/v2/messages"
	"github.com/seth-shi/go-v2ex/v2/model"
	"github.com/seth-shi/go-v2ex/v2/nav"
	"github.com/seth-shi/go-v2ex/v2/response"
	"github.com/stretchr/testify/require"
)

func TestSettingsCenterSectionsNodePoolAndNetworkControls(t *testing.T) {
	useTemporaryHistory(t)
	g.Window.SetSize(tea.WindowSizeMsg{Width: 100, Height: 30})

	page := newSettingPage()
	updated, _ := page.Update(messages.LoadConfigResult{
		Result: &model.FileConfig{
			Token:     "secret-token-value",
			MyNodes:   "programmer",
			Proxy:     "http://127.0.0.1:7890",
			Timeout:   8,
			ThemeMode: model.ThemeModeDark,
		},
	})
	page = updated.(settingPage)

	// 1. Token must be masked by default and toggleable via Ctrl+H
	accountView := ansi.Strip(page.View().Content)
	require.NotContains(t, accountView, "secret-token-value", "token should be masked by default")
	updated, _ = page.Update(tea.KeyPressMsg{Code: 'h', Mod: tea.ModCtrl})
	page = updated.(settingPage)
	require.Contains(t, ansi.Strip(page.View().Content), "secret-token-value", "Ctrl+H should reveal token")

	// 2. Switch to Section 2 (Preset Node Pool) via F2 and toggle 'qna' (index 1)
	updated, _ = page.Update(tea.KeyPressMsg{Code: tea.KeyF2})
	page = updated.(settingPage)
	require.Equal(t, settingTabNodes, page.section)
	require.Contains(t, ansi.Strip(page.View().Content), "热门节点速选")

	updated, _ = page.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	page = updated.(settingPage)
	updated, _ = page.Update(tea.KeyPressMsg{Code: ' ', Text: " "})
	page = updated.(settingPage)
	require.Equal(t, "programmer,qna", page.inputs[1].Value())

	// 3. Switch to Section 3 (Network & Appearance) via F2, verify fits and steppers adjust values
	updated, _ = page.Update(tea.KeyPressMsg{Code: tea.KeyF2})
	page = updated.(settingPage)
	require.Equal(t, settingTabNetwork, page.section)
	netView := page.View().Content
	assertViewFits(t, netView, 100, 30)
	require.Contains(t, ansi.Strip(netView), "127.0.0.1:7890")
	require.Contains(t, ansi.Strip(netView), "8 秒")

	// Move down to Timeout stepper (focusIndex=1) and increment
	updated, _ = page.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	page = updated.(settingPage)
	updated, _ = page.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	page = updated.(settingPage)
	require.Equal(t, uint(10), page.timeout)

	// Verify all 3 sections fit at narrow 40x24 as well
	g.Window.SetSize(tea.WindowSizeMsg{Width: 40, Height: 24})
	for sec := 0; sec <= 2; sec++ {
		page.section = sec
		assertViewFits(t, page.View().Content, 40, 24)
	}
}

func TestInputFocusGuardPreventsGlobalShortcutsDuringTyping(t *testing.T) {
	useTemporaryHistory(t)
	g.Window.SetSize(tea.WindowSizeMsg{Width: 100, Height: 30})

	ui := NewUI("test")
	settings := newSettingPage()
	settings.loaded = true
	settings.focusIndex = 2 // focus on Proxy input in section 2
	settings.section = settingTabNetwork
	settings.syncInputFocus()
	_ = nav.Update(nav.PushNavigationMsg(settings))

	// Typing Space or '?' while focused in an input box must NOT push bossPage or helpPage!
	updatedUI, cmd := ui.Update(tea.KeyPressMsg{Code: ' ', Text: " "})
	ui = updatedUI.(Model)
	if cmd != nil {
		_ = cmd()
	}
	require.True(t, nav.IsActivePage(newSettingPage()), "Space inside text input must not trigger Boss page")

	updatedUI, _ = ui.Update(tea.KeyPressMsg{Code: '?', Text: "?"})
	_ = updatedUI
	require.True(t, nav.IsActivePage(newSettingPage()), "'?' inside text input must not trigger Help page")
}

func TestTopicsWorkspaceFilterNodePickerAndWideSplitPreview(t *testing.T) {
	useTemporaryHistory(t)
	page := compactTopicFixture(10)
	page.topics[0].Title = "Go BubbleTea v2 发布"
	page.topics[0].Content = "这是一段用于测试宽屏右侧摘要预览窗格的正文内容。"
	page.topics[0].Node = response.NodeInfoResult{Name: "qna"} // slug without Title -> resolves to 问与答

	// 1. Wide terminal (136x30) renders split preview pane without overflowing
	g.Window.SetSize(tea.WindowSizeMsg{Width: 136, Height: 30})
	wideView := page.View().Content
	assertViewFits(t, wideView, 136, 29)
	strippedWide := ansi.Strip(wideView)
	require.Contains(t, strippedWide, "问与答", "English slug 'qna' should resolve to Chinese display name")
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

	// 3. Node quick-picker ('n') opens modal and fits screen
	updated, _ = page.Update(tea.KeyPressMsg{Code: 'n', Text: "n"})
	page = updated.(topicPage)
	require.True(t, page.pickingNode)
	pickerView := page.View().Content
	assertViewFits(t, pickerView, 136, 29)
	require.Contains(t, ansi.Strip(pickerView), "快速切换节点分组")
}

func TestDetailReaderJumpCommentsOpOnlyAndSearchHighlight(t *testing.T) {
	useTemporaryHistory(t)
	g.Window.SetSize(tea.WindowSizeMsg{Width: 100, Height: 26})

	page := newDetailPage(1)
	entered, _ := page.OnEntering()
	page = entered.(detailPage)
	page.loading = false
	page.contentDetail = response.V2DetailResult{
		Id:      1,
		Title:   "阅读器增强测试",
		Content: strings.Repeat("正文段落内容用于撑开视口高度。\n\n", 20),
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

	// 1. 'c' jumps directly from top (0) to commentsStartLine, and second 'c' returns to top
	require.Equal(t, 0, page.viewport.YOffset())
	updated, _ := page.Update(tea.KeyPressMsg{Code: 'c', Text: "c"})
	page = updated.(detailPage)
	require.Greater(t, page.viewport.YOffset(), 5, "'c' must jump down to comments section")
	updated, _ = page.Update(tea.KeyPressMsg{Code: 'c', Text: "c"})
	page = updated.(detailPage)
	require.Equal(t, 0, page.viewport.YOffset(), "second 'c' must jump back to top")

	// 2. 'f' toggles OP-only replies
	updated, _ = page.Update(tea.KeyPressMsg{Code: 'f', Text: "f"})
	page = updated.(detailPage)
	require.True(t, page.opOnly)
	builtOP := ansi.Strip(page.buildContent())
	require.NotContains(t, builtOP, "路人回复")
	require.Contains(t, builtOP, "楼主亲自补充")

	// 3. '/' search highlights plain-text matches and updates matchCount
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

	// Delete top item ('x') -> removes TopicID 22
	updated, _ := page.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
	page = updated.(historyPage)
	require.Len(t, g.History.Entries(), 1)
	require.Equal(t, int64(11), g.History.Entries()[0].TopicID)

	// Two-step Ctrl+D clears remaining history
	updated, _ = page.Update(tea.KeyPressMsg{Code: 'd', Mod: tea.ModCtrl})
	page = updated.(historyPage)
	require.True(t, page.confirmClear)
	require.Len(t, g.History.Entries(), 1)

	updated, _ = page.Update(tea.KeyPressMsg{Code: 'd', Mod: tea.ModCtrl})
	page = updated.(historyPage)
	require.Empty(t, g.History.Entries())
}

func TestBossPageRendersSinglePercentageAndSwitchesScene(t *testing.T) {
	useTemporaryHistory(t)
	g.Window.SetSize(tea.WindowSizeMsg{Width: 100, Height: 30})
	boss := newBossPage()
	view := ansi.Strip(boss.View().Content)
	require.Equal(t, 1, strings.Count(view, "%"), "boss progress bar must render percentage once, not twice")

	updated, _ := boss.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	boss = updated.(bossPage)
	require.Contains(t, ansi.Strip(boss.View().Content), "CI Runner")
}
