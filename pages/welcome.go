package pages

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/seth-shi/go-v2ex/v2/g"
	"github.com/seth-shi/go-v2ex/v2/styles"
)

func welcomeView() string {
	w, h := g.Window.GetSize()
	compact := w < 52 || h < 26
	cardWidth := min(max(w-4, 32), 62)
	// Lip Gloss v2 Width includes border (2) + horizontal padding (4) = 6 cells.
	innerWidth := max(cardWidth-6, 24)
	rowBlockWidth := min(innerWidth, 38)

	rows := []string{
		welcomeAction("Enter", "直接浏览，无需令牌", rowBlockWidth),
		welcomeAction(",", "配置令牌与网络代理", rowBlockWidth),
		welcomeAction("↑↓ / 滚轮", "浏览和选择主题", rowBlockWidth),
		welcomeAction("n / Tab", "快速切换主题节点", rowBlockWidth),
		welcomeAction("?", "查看全部快捷键", rowBlockWidth),
	}
	if compact {
		rows = []string{
			welcomeAction("Enter", "直接浏览", rowBlockWidth),
			welcomeAction(",", "配置令牌/代理", rowBlockWidth),
			welcomeAction("?", "查看帮助", rowBlockWidth),
		}
	}

	centerLine := func(s string) string {
		return lipgloss.PlaceHorizontal(innerWidth, lipgloss.Center, ansi.TruncateWc(s, innerWidth, "…"))
	}

	brand := centerLine(styles.Active.Bold(true).Render("◆  GO V2EX"))
	title := centerLine(styles.Title.Render("欢迎使用终端版 V2EX"))
	subtitle := centerLine(styles.Meta.Render("令牌是可选项，不配置也能浏览主题和评论"))
	rowsBlock := lipgloss.PlaceHorizontal(innerWidth, lipgloss.Center, strings.Join(rows, "\n"))

	primaryBtn := lipgloss.NewStyle().
		Foreground(styles.Theme.OnAccent).
		Background(styles.Theme.Accent).
		Bold(true).
		Padding(0, 2).
		Render("Enter 直接浏览")
	secondaryBtn := lipgloss.NewStyle().
		Foreground(styles.Theme.Text).
		Background(styles.Theme.SurfaceElevated).
		Padding(0, 2).
		Render(", 偏好设置")
	actions := primaryBtn
	if innerWidth >= 34 && !compact {
		actions = primaryBtn + "  " + secondaryBtn
	}
	buttonLine := centerLine(actions)

	vPad := 1
	if h < 25 {
		vPad = 0
	}
	body := lipgloss.JoinVertical(
		lipgloss.Left,
		brand,
		title,
		subtitle,
		"",
		rowsBlock,
		"",
		buttonLine,
	)
	card := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.Theme.Subtle).
		Padding(vPad, 2).
		Width(cardWidth).
		Render(body)
	return fitPage(lipgloss.Place(max(w, 1), max(h, 1), lipgloss.Center, lipgloss.Center, card), max(w, 1), max(h, 1))
}

func welcomeAction(keyText, description string, width int) string {
	keyWidth := min(max(width/3, 7), 11)
	keyBadge := lipgloss.NewStyle().
		Foreground(styles.Theme.Accent).
		Background(styles.Theme.AccentDim).
		Bold(true).
		Align(lipgloss.Center).
		Width(keyWidth).
		Render(keyText)
	desc := ansi.TruncateWc(description, max(width-keyWidth-2, 6), "…")
	line := keyBadge + "  " + styles.Meta.Render(desc)
	return lipgloss.NewStyle().Width(width).Render(line)
}
