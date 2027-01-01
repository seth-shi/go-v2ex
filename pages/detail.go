package pages

import (
	"context"
	"errors"
	"fmt"
	"math"
	"path"
	"regexp"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/pkg/browser"
	"github.com/samber/lo"
	"github.com/seth-shi/go-v2ex/v3/api"
	"github.com/seth-shi/go-v2ex/v3/commands"
	"github.com/seth-shi/go-v2ex/v3/consts"
	"github.com/seth-shi/go-v2ex/v3/g"
	"github.com/seth-shi/go-v2ex/v3/messages"
	"github.com/seth-shi/go-v2ex/v3/model"
	"github.com/seth-shi/go-v2ex/v3/nav"
	"github.com/seth-shi/go-v2ex/v3/pkg"
	"github.com/seth-shi/go-v2ex/v3/response"
	"github.com/seth-shi/go-v2ex/v3/styles"
)

var (
	_ nav.PageLife          = detailPage{}
	_ nav.InputCapturer     = detailPage{}
	_ nav.EscapeInterceptor = detailPage{}
	_ nav.TitledPage        = detailPage{}

	replyMentionPattern = regexp.MustCompile(`@[A-Za-z0-9_]+`)
	replyFloorPattern   = regexp.MustCompile(`#\d+\b`)
)

type detailPage struct {
	id                int64
	viewport          viewport.Model
	decodeMap         map[string]string
	requestID         uint64
	replyRequestID    uint64
	loading           bool
	replyLoading      bool
	loadErr           error
	replyErr          error
	pendingReplyPage  int
	replacingReplies  bool
	opOnly            bool
	commentsStartLine int

	searching   bool
	searchInput textinput.Model
	searchQuery string
	matchCount  int

	replyPageInfo response.V2PageResponse
	contentDetail response.V2DetailResult
	contentReply  []response.V2ReplyResult
}

func (m detailPage) WindowTitle() string {
	if t := cleanLine(m.contentDetail.Title); t != "" {
		return "Go V2EX · " + ansi.TruncateWc(t, 36, "…")
	}
	return fmt.Sprintf("Go V2EX · 主题 #%d", m.id)
}

func (m detailPage) CapturesInput() bool {
	return m.searching
}

func (m detailPage) InterceptEscape() bool {
	return m.searching || m.searchQuery != "" || m.opOnly
}

func configureDetailViewportKeyMap(vp *viewport.Model) {
	vp.KeyMap.Up = consts.AppKeyMap.Up
	vp.KeyMap.Down = consts.AppKeyMap.Down
	vp.KeyMap.PageUp = key.NewBinding(key.WithKeys("a", "left", "h", "pgup", "b"))
	vp.KeyMap.PageDown = key.NewBinding(key.WithKeys("d", "right", "l", "pgdown"))
	vp.KeyMap.HalfPageUp = key.NewBinding(key.WithKeys("ctrl+u"))
	vp.KeyMap.HalfPageDown = key.NewBinding(key.WithKeys("ctrl+d"))
	vp.KeyMap.Left.SetEnabled(false)
	vp.KeyMap.Right.SetEnabled(false)
}

func (m detailPage) OnEntering() (tea.Model, tea.Cmd) {
	w, h := pageSize()
	m.viewport.SetWidth(w)
	m.viewport.SetHeight(max(h-lipgloss.Height(m.headerView())-1, 1))
	m.viewport.MouseWheelEnabled = true
	configureDetailViewportKeyMap(&m.viewport)
	if m.contentDetail.Id > 0 {
		m.refreshContent()
	}
	return m, m.statusCommand()
}

func (m detailPage) OnLeaving() (tea.Model, tea.Cmd) {
	return m, nil
}

func (m detailPage) AcceptsMessage(msg tea.Msg) bool {
	switch msg := msg.(type) {
	case messages.GetDetailResponse:
		return msg.TopicID == m.id && msg.RequestID == m.requestID
	case messages.GetReplyResponse:
		return msg.TopicID == m.id && msg.RequestID == m.replyRequestID
	case messages.DecodeDetailContentResult:
		return msg.TopicID == m.id && msg.RequestID == m.requestID
	case messages.RequestError:
		return msg.TopicID == m.id && ((msg.Kind == messages.RequestDetail && msg.RequestID == m.requestID) || (msg.Kind == messages.RequestReplies && msg.RequestID == m.replyRequestID))
	}
	return false
}

func newDetailPage(id int64) detailPage {
	vp := viewport.New(viewport.WithWidth(40), viewport.WithHeight(40))
	vp.MouseWheelEnabled = true
	configureDetailViewportKeyMap(&vp)
	vp.HighlightStyle = lipgloss.NewStyle().
		Foreground(styles.Theme.OnAccent).
		Background(styles.Theme.Warning)
	vp.SelectedHighlightStyle = lipgloss.NewStyle().
		Foreground(styles.Theme.OnAccent).
		Background(styles.Theme.Accent).
		Bold(true)
	return detailPage{
		id:          id,
		decodeMap:   make(map[string]string),
		viewport:    vp,
		requestID:   nextRequestID(),
		loading:     true,
		searchInput: newFilterTextInput("页内搜索 (Enter 确认 · n/N 跳转)…"),
	}
}

func (m detailPage) Init() tea.Cmd {
	return api.V2ex.GetDetail(context.Background(), m.id, m.requestID)
}

func (m *detailPage) applySearchHighlights(jumpToFirst bool) {
	q := strings.TrimSpace(m.searchQuery)
	if q == "" {
		m.matchCount = 0
		m.viewport.ClearHighlights()
		return
	}
	re, err := regexp.Compile("(?i)" + regexp.QuoteMeta(q))
	if err != nil {
		m.matchCount = 0
		m.viewport.ClearHighlights()
		return
	}
	raw := m.viewport.GetContent()
	// Match only outside ANSI escape sequences so we never highlight inside SGR codes.
	matches := findPlainTextMatches(raw, re)
	m.matchCount = len(matches)
	if len(matches) == 0 {
		m.viewport.ClearHighlights()
		return
	}
	offset := m.viewport.YOffset()
	m.viewport.SetHighlights(matches)
	if !jumpToFirst {
		m.viewport.SetYOffset(offset)
	}
}

var ansiSequencePattern = regexp.MustCompile(`\x1b(?:\[[0-9;:?]*[a-zA-Z]|\][^\x07\x1b]*(?:\x07|\x1b\\))`)

func findPlainTextMatches(raw string, re *regexp.Regexp) [][]int {
	ansiSpans := ansiSequencePattern.FindAllStringIndex(raw, -1)
	var clean strings.Builder
	cleanToRaw := make([]int, 0, len(raw)+1)
	spanIdx := 0
	for i := 0; i < len(raw); {
		if spanIdx < len(ansiSpans) && i == ansiSpans[spanIdx][0] {
			i = ansiSpans[spanIdx][1]
			spanIdx++
			continue
		}
		cleanToRaw = append(cleanToRaw, i)
		clean.WriteByte(raw[i])
		i++
	}
	cleanToRaw = append(cleanToRaw, len(raw))

	plainMatches := re.FindAllStringIndex(clean.String(), -1)
	if len(plainMatches) == 0 {
		return nil
	}
	result := make([][]int, 0, len(plainMatches))
	for _, m := range plainMatches {
		if m[0] < len(cleanToRaw) && m[1] < len(cleanToRaw) && cleanToRaw[m[0]] < cleanToRaw[m[1]] {
			result = append(result, []int{cleanToRaw[m[0]], cleanToRaw[m[1]]})
		}
	}
	return result
}

func (m detailPage) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		cmd  tea.Cmd
		cmds []tea.Cmd
	)

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.viewport.SetWidth(max(msg.Width, 1))
		_, height := pageSize()
		m.viewport.SetHeight(max(height-lipgloss.Height(m.headerView())-1, 1))
		if m.contentDetail.Id > 0 {
			m.refreshContent()
		}
	case messages.GetDetailResponse:
		if msg.TopicID != m.id || msg.RequestID != m.requestID {
			return m, nil
		}
		m.loading = false
		if msg.Data.Id != m.id {
			m.loadErr = errors.New("接口未返回主题内容")
			return m, nil
		}
		m.loadErr = nil
		m.contentDetail = msg.Data
		m.decodeMap = make(map[string]string)
		m.replyErr = nil
		if m.contentDetail.Replies > 0 {
			m.replacingReplies = true
			cmds = append(cmds, m.startReply(1))
		} else {
			m.contentReply = nil
			m.replyPageInfo = response.V2PageResponse{}
			m.replyLoading = false
		}
		m.refreshContent()
		detail := m.contentDetail
		cmds = append(cmds, func() tea.Msg {
			err := g.History.Record(model.HistoryEntry{TopicID: detail.Id, Title: cleanLine(detail.Title), Node: cleanLine(g.NodeDisplayName(firstNonEmpty(detail.Node.Title, detail.Node.Name))), Author: cleanLine(detail.Member.Username), URL: detail.Url})
			return historyUpdated{Err: err}
		}, m.statusCommand())
	case messages.GetReplyResponse:
		if msg.TopicID != m.id || msg.RequestID != m.replyRequestID {
			return m, nil
		}
		m.replyLoading, m.replyErr = false, nil
		if m.replacingReplies {
			m.contentReply = nil
			m.replacingReplies = false
		}
		m.replyPageInfo = msg.Data.Pagination
		m.contentReply = appendUniqueReplies(m.contentReply, msg.Data.Result)
		m.refreshContent()
		cmds = append(cmds, m.statusCommand())
	case messages.RequestError:
		if msg.TopicID != m.id {
			return m, nil
		}
		switch {
		case msg.Kind == messages.RequestDetail && msg.RequestID == m.requestID:
			m.loading, m.loadErr = false, msg.Err
		case msg.Kind == messages.RequestReplies && msg.RequestID == m.replyRequestID:
			m.replyLoading, m.replyErr = false, msg.Err
		default:
			return m, nil
		}
		if m.contentDetail.Id > 0 {
			m.refreshContent()
		}
	case messages.DecodeDetailContentResult:
		if msg.TopicID != m.id || msg.RequestID != m.requestID {
			return m, nil
		}
		m.decodeMap = lo.Assign(m.decodeMap, msg.Result)
		m.refreshContent()
	case tea.KeyPressMsg:
		if m.searching {
			switch msg.String() {
			case "esc":
				m.searching = false
				m.searchQuery = ""
				m.searchInput.SetValue("")
				m.searchInput.Blur()
				m.applySearchHighlights(false)
				return m, nil
			case "enter":
				m.searching = false
				m.searchInput.Blur()
				m.applySearchHighlights(true)
				return m, nil
			}
			var tiCmd tea.Cmd
			m.searchInput.SetStyles(newInputStyles())
			m.searchInput, tiCmd = m.searchInput.Update(msg)
			m.searchQuery = m.searchInput.Value()
			m.applySearchHighlights(true)
			return m, tiCmd
		}

		if msg.String() == "esc" {
			if m.searchQuery != "" {
				m.searchQuery = ""
				m.searchInput.SetValue("")
				m.applySearchHighlights(false)
				return m, nil
			}
			if m.opOnly {
				m.opOnly = false
				m.refreshContent()
				return m, nil
			}
		}

		switch {
		case msg.String() == "/":
			if m.contentDetail.Id == 0 {
				return m, nil
			}
			m.searching = true
			m.searchInput.SetStyles(newInputStyles())
			return m, m.searchInput.Focus()
		case msg.String() == "n" && m.searchQuery != "":
			m.viewport.HighlightNext()
			return m, nil
		case msg.String() == "N" && m.searchQuery != "":
			m.viewport.HighlightPrevious()
			return m, nil
		case msg.String() == "c":
			if m.contentDetail.Id > 0 && m.commentsStartLine > 0 {
				target := max(m.commentsStartLine-1, 0)
				if m.viewport.YOffset() < target && !m.viewport.AtBottom() {
					m.viewport.SetYOffset(target)
				} else {
					m.viewport.GotoTop()
				}
			}
			return m, nil
		case msg.String() == "g" || msg.String() == "home":
			m.viewport.GotoTop()
			return m, nil
		case msg.String() == "G" || msg.String() == "end":
			m.viewport.GotoBottom()
			return m, nil
		case msg.String() == "o" && m.contentDetail.Id > 0 && !key.Matches(msg, consts.AppKeyMap.KeyE):
			// Note: 'o' is bound in AppKeyMap.KeyE ("e", "enter", "o"), so we use 'f' or 'O' for OP-only filter!
		case msg.String() == "O" || msg.String() == "f":
			if m.contentDetail.Id > 0 {
				m.opOnly = !m.opOnly
				m.refreshContent()
				modeMsg := "已开启：只看楼主回复"
				if !m.opOnly {
					modeMsg = "已恢复：显示全部评论"
				}
				return m, commands.AlertInfo(modeMsg)
			}
		case key.Matches(msg, consts.AppKeyMap.Refresh):
			if m.loading {
				return m, nil
			}
			if m.replyErr != nil && m.loadErr == nil {
				cmd := m.startReply(m.pendingReplyPage)
				m.refreshContent()
				return m, cmd
			}
			m.loading, m.loadErr = true, nil
			m.requestID = nextRequestID()
			m.replyRequestID = nextRequestID()
			m.replyLoading = false
			return m, api.V2ex.GetDetail(context.Background(), m.id, m.requestID)
		case key.Matches(msg, consts.AppKeyMap.KeyE):
			if m.contentDetail.Id == 0 || m.loading || m.replyLoading {
				return m, nil
			}
			if m.replyErr != nil {
				cmd := m.startReply(m.pendingReplyPage)
				m.refreshContent()
				return m, cmd
			}
			if m.contentDetail.Replies == 0 || (m.replyPageInfo.TotalPages > 0 && m.replyPageInfo.CurrPage >= m.replyPageInfo.TotalPages) {
				return m, commands.Post(errors.New("已无更多评论"))
			}
			if m.replyPageInfo.CurrPage == 0 {
				return m, commands.Post(errors.New("评论正在加载中"))
			}
			cmd := m.startReply(m.replyPageInfo.CurrPage + 1)
			m.refreshContent()
			return m, cmd
		case key.Matches(msg, consts.AppKeyMap.KeyR):
			if m.contentDetail.Id == 0 || m.loading {
				return m, nil
			}
			return m.decodeContent()
		case key.Matches(msg, consts.AppKeyMap.F1):
			if m.contentDetail.Url == "" {
				return m, nil
			}
			return m, func() tea.Msg {
				return browser.OpenURL(m.contentDetail.Url)
			}
		}
	}

	m.viewport, cmd = m.viewport.Update(msg)
	cmds = append(cmds, cmd)
	return m, tea.Batch(cmds...)
}

func (m detailPage) View() tea.View {
	w, h := pageSize()
	if m.contentDetail.Id == 0 {
		if m.loadErr != nil {
			return tea.NewView(requestErrorView("主题加载失败", m.loadErr, w, h))
		}
		return tea.NewView(loadingViewWithin(fmt.Sprintf("正在加载主题 #%d", m.id), w, h))
	}
	return tea.NewView(fitPage(fmt.Sprintf("%s\n%s", m.headerView(), m.viewport.View()), w, h))
}

func (m detailPage) headerView() string {
	terminalWidth := max(m.viewport.Width(), 1)
	w := readingWidth(terminalWidth)
	var p float64
	if m.contentDetail.Id > 0 {
		p = m.viewport.ScrollPercent() * 100
	}
	labelText := fmt.Sprintf("%3.f%%", p)
	if m.loading {
		labelText = "刷新中"
	}
	if m.loadErr != nil {
		labelText = "Ctrl+R 重试"
	}

	var rightLabel string
	switch {
	case m.searching:
		m.searchInput.SetWidth(min(max(w/3, 12), 24))
		rightLabel = styles.Key.Render("🔎 ") + m.searchInput.View()
	case m.searchQuery != "":
		rightLabel = styles.PillActive.Render(fmt.Sprintf("🔎 %d处 (n/N·Esc)", m.matchCount)) + " " + styles.Meta.Render(labelText)
	case m.opOnly:
		rightLabel = styles.PillActive.Render("只看楼主") + " " + styles.Meta.Render(labelText)
	default:
		rightLabel = styles.Meta.Render(labelText)
	}

	nodeTitle := g.NodeDisplayName(firstNonEmpty(m.contentDetail.Node.Title, m.contentDetail.Node.Name))
	crumb := cleanLine(nodeTitle)
	if m.contentDetail.Title != "" {
		crumb += "  /  " + cleanLine(m.contentDetail.Title)
	}
	top := joinEdges(styles.Title.Render(crumb), rightLabel, w)
	trackWidth := w
	filled := min(trackWidth, max(0, int(math.Round(float64(trackWidth)*p/100))))
	track := styles.Active.Render(strings.Repeat("━", filled)) + styles.Divider.Render(strings.Repeat("─", trackWidth-filled))
	header := top + "\n" + track
	return lipgloss.PlaceHorizontal(terminalWidth, lipgloss.Center, header)
}

func (m *detailPage) startReply(page int) tea.Cmd {
	m.pendingReplyPage = max(page, 1)
	m.replyLoading, m.replyErr = true, nil
	m.replyRequestID = nextRequestID()
	return api.V2ex.GetReply(context.Background(), m.id, m.pendingReplyPage, m.replyRequestID)
}

func (m *detailPage) refreshContent() {
	offset := m.viewport.YOffset()
	built, commentsLine := m.buildContentWithMetrics()
	m.commentsStartLine = commentsLine
	m.viewport.SetContent(built)
	m.viewport.SetYOffset(offset)
	if m.searchQuery != "" {
		m.applySearchHighlights(false)
	}
}

func (m detailPage) statusCommand() tea.Cmd {
	return commands.Post(messages.ShowStatusBarTextRequest{Page: "detailPage", FirstText: m.replyPageInfo.ToString("0 评论")})
}

func readingWidth(width int) int { return min(max(width-4, 1), 88) }

func appendUniqueReplies(existing, incoming []response.V2ReplyResult) []response.V2ReplyResult {
	seen := make(map[int]bool)
	for _, r := range existing {
		if r.Id > 0 {
			seen[r.Id] = true
		}
	}
	for _, r := range incoming {
		if r.Id > 0 && seen[r.Id] {
			continue
		}
		existing = append(existing, r)
		if r.Id > 0 {
			seen[r.Id] = true
		}
	}
	return existing
}

func (m detailPage) buildContent() string {
	text, _ := m.buildContentWithMetrics()
	return text
}

func (m detailPage) rawSources() []string {
	sources := make([]string, 0, 1+len(m.contentDetail.Supplements)+len(m.contentReply))
	if m.contentDetail.Content != "" {
		sources = append(sources, m.contentDetail.Content)
	}
	for _, s := range m.contentDetail.Supplements {
		if s.Content != "" {
			sources = append(sources, s.Content)
		}
	}
	for _, r := range m.contentReply {
		if r.Content != "" {
			sources = append(sources, r.Content)
		}
	}
	return sources
}

func renderMarkdownWithDecoded(raw string, width int, decodeMap map[string]string) string {
	if len(decodeMap) == 0 {
		return pkg.SafeRenderHtml(dedupeRepeatedImgURLs(raw), width)
	}

	prepared := dedupeRepeatedImgURLs(raw)
	type tokenEntry struct {
		token       string
		replacement string
	}
	// Deterministic key order so longer keys (e.g. URL with query) replace before shorter prefixes.
	keys := lo.Keys(decodeMap)
	for i := 0; i < len(keys); i++ {
		for j := i + 1; j < len(keys); j++ {
			if len(keys[j]) > len(keys[i]) {
				keys[i], keys[j] = keys[j], keys[i]
			}
		}
	}

	var entries []tokenEntry
	idx := 0
	for _, k := range keys {
		if !strings.Contains(prepared, k) {
			continue
		}
		tok := fmt.Sprintf("V2EXDECODEBLOCK%04dEND", idx)
		idx++
		// Also collapse Markdown image syntax ![alt](url) around decoded image URLs so Glamour
		// doesn't emit a broken "Image: alt →" wrapper around the placeholder token.
		mdImgRe := regexp.MustCompile(`!\[[^\]]*\]\(\s*` + regexp.QuoteMeta(k) + `\s*\)`)
		if strings.HasPrefix(k, "http://") || strings.HasPrefix(k, "https://") {
			prepared = mdImgRe.ReplaceAllString(prepared, "\n\n"+tok+"\n\n")
			prepared = strings.ReplaceAll(prepared, k, "\n\n"+tok+"\n\n")
		} else {
			prepared = strings.ReplaceAll(prepared, k, tok)
		}
		entries = append(entries, tokenEntry{token: tok, replacement: decodeMap[k]})
	}

	rendered := pkg.SafeRenderHtml(prepared, width)
	for _, e := range entries {
		rendered = strings.ReplaceAll(rendered, e.token, e.replacement)
	}
	return rendered
}

func dedupeRepeatedImgURLs(content string) string {
	list := pkg.ExtractImgURLsNoUnique(content)
	for k, v := range lo.CountValues(list) {
		if v > 1 {
			content = strings.Replace(content, k, "", v-1)
		}
	}
	return content
}

func (m detailPage) buildContentWithMetrics() (string, int) {
	var (
		terminalWidth, _ = g.Window.GetSize()
		w                = readingWidth(terminalWidth)
		content          strings.Builder
		me               = g.Me.Get()
	)

	nodeTitle := g.NodeDisplayName(firstNonEmpty(m.contentDetail.Node.Title, m.contentDetail.Node.Name))
	content.WriteString(styles.PillActive.Render(nodeTitle))
	content.WriteString("\n\n")
	content.WriteString(styles.Title.Width(w).Render(m.contentDetail.Title))
	content.WriteString("\n")
	meta := fmt.Sprintf("%s  ·  %s  ·  %d 回复", m.contentDetail.Member.GetUserNameLabel(me.Id), relativeTime(m.contentDetail.Created), m.contentDetail.Replies)
	meta = ansi.TruncateWc(meta, w, "…")
	content.WriteString(styles.Meta.Render(meta))
	content.WriteString("\n\n")
	content.WriteString(styles.Divider.Render(strings.Repeat("─", w)))
	content.WriteString("\n\n")
	bodyText := strings.TrimSpace(renderMarkdownWithDecoded(m.contentDetail.Content, w, m.decodeMap))
	if bodyText == "" {
		bodyText = styles.Meta.Render("（本主题无正文内容）")
	}
	content.WriteString(bodyText)
	content.WriteString("\n\n")

	// Supplements are visually separated from the original post.
	for i, c := range m.contentDetail.Supplements {
		heading := styles.Active.Bold(true).Render(fmt.Sprintf("附言 #%d", i+1)) + styles.Meta.Render("  ·  "+relativeTime(c.Created))
		body := heading + "\n" + strings.TrimSpace(renderMarkdownWithDecoded(c.Content, max(w-3, 12), m.decodeMap))
		box := lipgloss.NewStyle().
			Border(lipgloss.Border{Left: "┃"}, false, false, false, true).
			BorderForeground(styles.Theme.Accent).
			Background(styles.Theme.Surface).
			Padding(0, 1).
			Width(max(w-3, 12)).
			Render(body)
		content.WriteString(box)
		content.WriteString("\n\n")
	}

	content.WriteString(styles.Divider.Render(strings.Repeat("─", w)))
	content.WriteString("\n\n")

	commentsLine := strings.Count(content.String(), "\n")

	loadedText := ""
	if len(m.contentReply) > 0 {
		loadedText = fmt.Sprintf("  已加载 %d", len(m.contentReply))
	}
	filterHint := styles.Meta.Render("c 顶部/评论 · f 只看楼主 · / 搜索")
	if m.opOnly {
		filterHint = styles.PillActive.Render("只看楼主 (f 恢复)")
	}
	commentHeading := joinEdges(
		styles.Title.Render(fmt.Sprintf("%d 条回复", m.contentDetail.Replies))+styles.Meta.Render(loadedText),
		filterHint,
		w,
	)
	content.WriteString(commentHeading)
	content.WriteString("\n\n")

	type numberedReply struct {
		floor int
		reply response.V2ReplyResult
	}
	var visibleReplies []numberedReply
	for i, r := range m.contentReply {
		isOP := (m.contentDetail.Member.Id > 0 && r.Member.Id == m.contentDetail.Member.Id) ||
			(m.contentDetail.Member.Username != "" && r.Member.Username == m.contentDetail.Member.Username)
		if m.opOnly && !isOP {
			continue
		}
		visibleReplies = append(visibleReplies, numberedReply{floor: i + 1, reply: r})
	}

	var replyContent strings.Builder
	if m.opOnly && len(m.contentReply) > 0 && len(visibleReplies) == 0 {
		replyContent.WriteString(styles.Meta.Render("已加载的评论中暂无楼主回复（按 f 显示全部评论，或按 Enter 加载下一页）"))
	}
	for idx, item := range visibleReplies {
		r := item.reply
		isOP := (m.contentDetail.Member.Id > 0 && r.Member.Id == m.contentDetail.Member.Id) ||
			(m.contentDetail.Member.Username != "" && r.Member.Username == m.contentDetail.Member.Username)
		opText := lo.If(isOP, " "+styles.MemberOp()).Else("")
		left := styles.Active.Bold(true).Render(fmt.Sprintf("#%d", item.floor)) + "  " + styles.Title.Render(r.Member.GetUserNameLabel(me.Id)) + opText
		timeText := relativeTime(r.Created)
		left = ansi.TruncateWc(left, max(w-lipgloss.Width(timeText)-2, 8), "…")
		gap := max(w-lipgloss.Width(left)-lipgloss.Width(timeText), 1)
		replyContent.WriteString(left + strings.Repeat(" ", gap) + styles.Meta.Render(timeText))
		replyContent.WriteString("\n")
		renderedReply := strings.TrimSpace(renderMarkdownWithDecoded(r.Content, w, m.decodeMap))
		renderedReply = highlightReplyReferences(renderedReply)
		replyContent.WriteString(renderedReply)
		if idx < len(visibleReplies)-1 {
			replyContent.WriteString("\n\n")
			replyContent.WriteString(styles.Divider.Render(strings.Repeat("─", w)))
			replyContent.WriteString("\n\n")
		}
	}
	content.WriteString(replyContent.String())
	content.WriteString("\n\n")
	content.WriteString(m.replyStatus(w))

	column := lipgloss.NewStyle().Width(w).Render(content.String())
	return lipgloss.PlaceHorizontal(max(terminalWidth, 1), lipgloss.Center, column), commentsLine
}

func highlightReplyReferences(text string) string {
	mentionStyle := lipgloss.NewStyle().Foreground(styles.Theme.Accent).Bold(true)
	floorStyle := lipgloss.NewStyle().Foreground(styles.Theme.Warning).Bold(true)
	text = replyMentionPattern.ReplaceAllStringFunc(text, func(m string) string {
		return mentionStyle.Render(m)
	})
	text = replyFloorPattern.ReplaceAllStringFunc(text, func(f string) string {
		return floorStyle.Render(f)
	})
	return text
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func (m detailPage) replyStatus(width int) string {
	var text string
	switch {
	case m.replyErr != nil:
		text = "评论加载失败 · Enter 或 Ctrl+R 重试"
	case m.replyLoading:
		text = fmt.Sprintf("正在加载评论… · 已保留 %d 条", len(m.contentReply))
	case m.contentDetail.Replies == 0:
		text = "暂无回复"
	case m.replyPageInfo.CurrPage == 0:
		text = "正在加载评论…"
	case m.replyPageInfo.CurrPage < m.replyPageInfo.TotalPages:
		text = fmt.Sprintf("Enter  加载下一页评论   ·   %d / %d", len(m.contentReply), m.contentDetail.Replies)
	default:
		text = fmt.Sprintf("已加载全部评论   ·   %d / %d", len(m.contentReply), m.contentDetail.Replies)
	}
	return lipgloss.NewStyle().
		Foreground(styles.Theme.Muted).
		Background(styles.Theme.Surface).
		Align(lipgloss.Center).
		Width(max(width, 1)).
		Padding(0, 1).
		Render(text)
}

func (m detailPage) decodeContent() (tea.Model, tea.Cmd) {

	cmd := commands.
		LoadingDecodeContent.
		Run(
			func() tea.Msg {

				var (
					rawJoined  = strings.Join(m.rawSources(), "\n")
					w, _       = g.Window.GetSize()
					keys       = lo.Keys(m.decodeMap)
					urls       = pkg.ExtractImgURLs(rawJoined)
					diffUrl    = lo.Without(urls, keys...)
					width      = readingWidth(w)
					replaceMap = make(map[string]string)
					imageStyle = styles.
							Border.
							BorderLeft(true).
							BorderRight(false).
							BorderTop(false).
							BorderBottom(false).
							PaddingLeft(1)
					tagStyle = styles.Active.Bold(true).Underline(true)
				)

				for k, v := range pkg.DownloadImageURL(diffUrl, max(width-4, 20)) {
					index := path.Base(strings.Split(k, "?")[0])
					var imageData strings.Builder
					imageData.WriteString(tagStyle.Hyperlink(k).Render(fmt.Sprintf("图片解码 #%s ↗", index)))
					imageData.WriteString("\n")
					imageData.WriteString(strings.TrimRight(v, "\n"))
					replaceMap[k] = fmt.Sprintf("\n%s\n", imageStyle.Render(imageData.String()))
				}

				// Strip URLs before scanning for Base64 so URL path segments aren't misdetected as Base64.
				textWithoutURLs := regexp.MustCompile(`https?://\S+`).ReplaceAllString(rawJoined, " ")
				index := 0
				for k, v := range pkg.DetectBase64(textWithoutURLs) {
					if _, exists := m.decodeMap[k]; exists {
						continue
					}
					index++
					replaceMap[k] = k + " " + tagStyle.Render(fmt.Sprintf("[Base64#%d: %s]", index, cleanLine(v)))
				}

				if len(replaceMap) == 0 {
					return errors.New("无数据需要解码")
				}

				return messages.DecodeDetailContentResult{
					TopicID:   m.id,
					RequestID: m.requestID,
					Result:    replaceMap,
				}
			},
		)
	return m, cmd
}
