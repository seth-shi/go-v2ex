package pkg

import (
	"os"
	"sync"

	"charm.land/glamour/v2"
	"charm.land/glamour/v2/ansi"
	"charm.land/glamour/v2/styles"
	"charm.land/lipgloss/v2/compat"
	"golang.org/x/term"
)

var (
	renderers   = make(map[int]*glamour.TermRenderer)
	renderersMu sync.Mutex
)

func getRenderer(w int) *glamour.TermRenderer {
	w = max(w, 1)
	renderersMu.Lock()
	defer renderersMu.Unlock()
	if renderer, ok := renderers[w]; ok {
		return renderer
	}
	renderer, _ := glamour.NewTermRenderer(
		glamour.WithBaseURL("https://www.v2ex.com"),
		glamour.WithEmoji(),
		glamour.WithWordWrap(w),
		glamour.WithStyles(getDefaultStyle()),
	)
	renderers[w] = renderer
	return renderer
}

func getDefaultStyle() ansi.StyleConfig {
	var conf = ansi.StyleConfig{}
	if !term.IsTerminal(int(os.Stdout.Fd())) {
		conf = styles.NoTTYStyleConfig
	} else {
		if compat.HasDarkBackground {
			conf = styles.DarkStyleConfig
		} else {
			conf = styles.LightStyleConfig
		}
	}

	// 设置为 nil, 不要用设置文字颜色
	conf.Document.Color = nil

	return conf
}

func SafeRenderHtml(input string, w int) string {

	out, err := getRenderer(w).Render(input)
	if err != nil {
		return input
	}

	return out
}
