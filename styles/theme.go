package styles

import (
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/compat"
)

// Theme keeps the application palette in one place. Adaptive colors make the
// UI readable in both dark and light terminals without every page knowing
// which palette is active.
var Theme = struct {
	Accent     compat.AdaptiveColor
	OnAccent   compat.AdaptiveColor
	AccentDim  compat.AdaptiveColor
	Text       compat.AdaptiveColor
	Muted      compat.AdaptiveColor
	Subtle     compat.AdaptiveColor
	Surface    compat.AdaptiveColor
	Selected   compat.AdaptiveColor
	OnSelected compat.AdaptiveColor
	Success    compat.AdaptiveColor
	Warning    compat.AdaptiveColor
	Danger     compat.AdaptiveColor
}{
	Accent:     compat.AdaptiveColor{Light: lipgloss.Color("#0067C0"), Dark: lipgloss.Color("#64B5F6")},
	OnAccent:   compat.AdaptiveColor{Light: lipgloss.Color("#FFFFFF"), Dark: lipgloss.Color("#0B1722")},
	AccentDim:  compat.AdaptiveColor{Light: lipgloss.Color("#DCEEFF"), Dark: lipgloss.Color("#17324A")},
	Text:       compat.AdaptiveColor{Light: lipgloss.Color("#18212B"), Dark: lipgloss.Color("#E6EDF3")},
	Muted:      compat.AdaptiveColor{Light: lipgloss.Color("#66717E"), Dark: lipgloss.Color("#8B98A5")},
	Subtle:     compat.AdaptiveColor{Light: lipgloss.Color("#D7DEE5"), Dark: lipgloss.Color("#34404C")},
	Surface:    compat.AdaptiveColor{Light: lipgloss.Color("#F5F8FA"), Dark: lipgloss.Color("#17212B")},
	Selected:   compat.AdaptiveColor{Light: lipgloss.Color("#005FB8"), Dark: lipgloss.Color("#275D91")},
	OnSelected: compat.AdaptiveColor{Light: lipgloss.Color("#FFFFFF"), Dark: lipgloss.Color("#FFFFFF")},
	Success:    compat.AdaptiveColor{Light: lipgloss.Color("#13795B"), Dark: lipgloss.Color("#5AD7A0")},
	Warning:    compat.AdaptiveColor{Light: lipgloss.Color("#A15C00"), Dark: lipgloss.Color("#F5B942")},
	Danger:     compat.AdaptiveColor{Light: lipgloss.Color("#C4384B"), Dark: lipgloss.Color("#FF7B8B")},
}

var (
	Title       = lipgloss.NewStyle().Foreground(Theme.Text).Bold(true)
	Meta        = lipgloss.NewStyle().Foreground(Theme.Muted)
	Divider     = lipgloss.NewStyle().Foreground(Theme.Subtle)
	SelectedRow = lipgloss.NewStyle().Foreground(Theme.OnSelected).Background(Theme.Selected).Bold(true)
	Key         = lipgloss.NewStyle().Foreground(Theme.Accent).Bold(true)
)
