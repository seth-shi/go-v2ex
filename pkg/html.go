package pkg

import (
	"os"
	"sync"

	"charm.land/glamour/v2"
	"charm.land/glamour/v2/ansi"
	glamourstyles "charm.land/glamour/v2/styles"
	"github.com/seth-shi/go-v2ex/v2/styles"
	"golang.org/x/term"
)

type rendererKey struct {
	width  int
	isDark bool
}

var (
	renderers   = make(map[rendererKey]*glamour.TermRenderer)
	renderersMu sync.Mutex
)

func getRenderer(w int) *glamour.TermRenderer {
	w = max(w, 1)
	isDark := styles.IsDarkBackground()
	key := rendererKey{width: w, isDark: isDark}
	renderersMu.Lock()
	defer renderersMu.Unlock()
	if renderer, ok := renderers[key]; ok {
		return renderer
	}
	renderer, _ := glamour.NewTermRenderer(
		glamour.WithBaseURL("https://www.v2ex.com"),
		glamour.WithEmoji(),
		glamour.WithWordWrap(w),
		glamour.WithStyles(getDefaultStyle(isDark)),
	)
	renderers[key] = renderer
	return renderer
}

func getDefaultStyle(isDark bool) ansi.StyleConfig {
	var conf ansi.StyleConfig
	if !term.IsTerminal(int(os.Stdout.Fd())) {
		conf = glamourstyles.NoTTYStyleConfig
	} else if isDark {
		conf = glamourstyles.DarkStyleConfig
	} else {
		conf = glamourstyles.LightStyleConfig
	}

	// Remove default 2-column document margin so rendered Markdown aligns flush
	// with the post header, metadata, and horizontal dividers.
	zero := uint(0)
	conf.Document.Margin = &zero
	conf.Document.Color = nil

	// Replace raw "# " / "## " heading prefixes with clean editorial bars.
	if term.IsTerminal(int(os.Stdout.Fd())) {
		conf.H1.Prefix = "▌ "
		conf.H1.Suffix = ""
		conf.H1.BackgroundColor = nil
		conf.H2.Prefix = "▍ "
		conf.H3.Prefix = "▪ "
		conf.H4.Prefix = "• "
	}

	return conf
}

func SafeRenderHtml(input string, w int) string {

	out, err := getRenderer(w).Render(input)
	if err != nil {
		return input
	}

	return out
}
