package styles

import (
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/compat"
)

var (
	MemberPro = lipgloss.NewStyle().
			Background(compat.AdaptiveColor{Light: lipgloss.Color("#323A45"), Dark: lipgloss.Color("#34404C")}).
			Foreground(compat.AdaptiveColor{Light: lipgloss.Color("#F5F5F6"), Dark: lipgloss.Color("#E6EDF3")}).
			PaddingLeft(1).
			PaddingRight(1).
			Render("PRO")
	MemberMe = lipgloss.NewStyle().
			Background(compat.AdaptiveColor{Light: lipgloss.Color("#FFF0DC"), Dark: lipgloss.Color("#4B2F16")}).
			Foreground(compat.AdaptiveColor{Light: lipgloss.Color("#B45309"), Dark: lipgloss.Color("#FDBA74")}).
			PaddingLeft(1).
			PaddingRight(1).
			Render("YOU")

	MemberOp = lipgloss.NewStyle().
			Background(compat.AdaptiveColor{Light: lipgloss.Color("#E6F8F0"), Dark: lipgloss.Color("#143C30")}).
			Foreground(compat.AdaptiveColor{Light: lipgloss.Color("#13795B"), Dark: lipgloss.Color("#5AD7A0")}).
			PaddingLeft(1).
			PaddingRight(1).
			Render("OP")
)
