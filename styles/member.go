package styles

import (
	"charm.land/lipgloss/v2"
)

var (
	memberProStyle = lipgloss.NewStyle().
			Background(AdaptiveColor{Light: lipgloss.Color("#323A45"), Dark: lipgloss.Color("#34404C")}).
			Foreground(AdaptiveColor{Light: lipgloss.Color("#F5F5F6"), Dark: lipgloss.Color("#E6EDF3")}).
			PaddingLeft(1).
			PaddingRight(1)
	memberMeStyle = lipgloss.NewStyle().
			Background(AdaptiveColor{Light: lipgloss.Color("#FFF0DC"), Dark: lipgloss.Color("#4B2F16")}).
			Foreground(AdaptiveColor{Light: lipgloss.Color("#B45309"), Dark: lipgloss.Color("#FDBA74")}).
			PaddingLeft(1).
			PaddingRight(1)
	memberOpStyle = lipgloss.NewStyle().
			Background(AdaptiveColor{Light: lipgloss.Color("#E6F8F0"), Dark: lipgloss.Color("#143C30")}).
			Foreground(AdaptiveColor{Light: lipgloss.Color("#13795B"), Dark: lipgloss.Color("#5AD7A0")}).
			PaddingLeft(1).
			PaddingRight(1)
)

func MemberPro() string { return memberProStyle.Render("PRO") }
func MemberMe() string  { return memberMeStyle.Render("YOU") }
func MemberOp() string  { return memberOpStyle.Render("OP") }
