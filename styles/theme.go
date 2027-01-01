package styles

import (
	"image/color"
	"strings"
	"sync/atomic"

	"charm.land/lipgloss/v2"
)

var (
	detectedDark atomic.Bool
	themeMode    atomic.Int32 // 0 = auto, 1 = dark, 2 = light
)

func init() {
	// Default to dark palette until Bubble Tea reports tea.BackgroundColorMsg.
	// This avoids lipgloss/v2/compat's blocking stdin/stdout OSC 11 query at init time.
	detectedDark.Store(true)
}

// IsDarkBackground reports the active terminal background mode in a goroutine-safe way.
func IsDarkBackground() bool {
	switch themeMode.Load() {
	case 1:
		return true
	case 2:
		return false
	default:
		return detectedDark.Load()
	}
}

// SetDarkBackground updates the detected terminal background mode when Bubble Tea
// receives tea.BackgroundColorMsg (or during tests).
func SetDarkBackground(isDark bool) {
	detectedDark.Store(isDark)
}

// ApplyThemeMode switches between "auto", "dark", and "light" overrides.
func ApplyThemeMode(mode string) {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "dark":
		themeMode.Store(1)
	case "light":
		themeMode.Store(2)
	default:
		themeMode.Store(0)
	}
}

// AdaptiveColor implements image/color.Color and resolves Light or Dark at render time.
type AdaptiveColor struct {
	Light color.Color
	Dark  color.Color
}

func (c AdaptiveColor) RGBA() (uint32, uint32, uint32, uint32) {
	if IsDarkBackground() {
		return c.Dark.RGBA()
	}
	return c.Light.RGBA()
}

// Theme keeps the application palette in one place. Adaptive colors make the
// UI readable in both dark and light terminals without every page knowing
// which palette is active.
var Theme = struct {
	Accent          AdaptiveColor
	OnAccent        AdaptiveColor
	AccentDim       AdaptiveColor
	Text            AdaptiveColor
	Muted           AdaptiveColor
	Subtle          AdaptiveColor
	Surface         AdaptiveColor
	SurfaceElevated AdaptiveColor
	Selected        AdaptiveColor
	OnSelected      AdaptiveColor
	Success         AdaptiveColor
	Warning         AdaptiveColor
	Danger          AdaptiveColor
}{
	Accent:          AdaptiveColor{Light: lipgloss.Color("#0067C0"), Dark: lipgloss.Color("#64B5F6")},
	OnAccent:        AdaptiveColor{Light: lipgloss.Color("#FFFFFF"), Dark: lipgloss.Color("#0B1722")},
	AccentDim:       AdaptiveColor{Light: lipgloss.Color("#DCEEFF"), Dark: lipgloss.Color("#17324A")},
	Text:            AdaptiveColor{Light: lipgloss.Color("#18212B"), Dark: lipgloss.Color("#E6EDF3")},
	Muted:           AdaptiveColor{Light: lipgloss.Color("#66717E"), Dark: lipgloss.Color("#8B98A5")},
	Subtle:          AdaptiveColor{Light: lipgloss.Color("#D7DEE5"), Dark: lipgloss.Color("#34404C")},
	Surface:         AdaptiveColor{Light: lipgloss.Color("#F5F8FA"), Dark: lipgloss.Color("#17212B")},
	SurfaceElevated: AdaptiveColor{Light: lipgloss.Color("#EAF0F6"), Dark: lipgloss.Color("#1F2C3A")},
	Selected:        AdaptiveColor{Light: lipgloss.Color("#005FB8"), Dark: lipgloss.Color("#275D91")},
	OnSelected:      AdaptiveColor{Light: lipgloss.Color("#FFFFFF"), Dark: lipgloss.Color("#FFFFFF")},
	Success:         AdaptiveColor{Light: lipgloss.Color("#13795B"), Dark: lipgloss.Color("#5AD7A0")},
	Warning:         AdaptiveColor{Light: lipgloss.Color("#A15C00"), Dark: lipgloss.Color("#F5B942")},
	Danger:          AdaptiveColor{Light: lipgloss.Color("#C4384B"), Dark: lipgloss.Color("#FF7B8B")},
}

var (
	Title       = lipgloss.NewStyle().Foreground(Theme.Text).Bold(true)
	Meta        = lipgloss.NewStyle().Foreground(Theme.Muted)
	Divider     = lipgloss.NewStyle().Foreground(Theme.Subtle)
	SelectedRow = lipgloss.NewStyle().Foreground(Theme.OnSelected).Background(Theme.Selected).Bold(true)
	Key         = lipgloss.NewStyle().Foreground(Theme.Accent).Bold(true)
	PillActive  = lipgloss.NewStyle().Foreground(Theme.OnAccent).Background(Theme.Accent).Bold(true).Padding(0, 1)
	PillMuted   = lipgloss.NewStyle().Foreground(Theme.Muted).Background(Theme.SurfaceElevated).Padding(0, 1)
	KeyBadge    = lipgloss.NewStyle().Foreground(Theme.Accent).Background(Theme.AccentDim).Bold(true).Padding(0, 1)
)
