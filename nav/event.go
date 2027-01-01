package nav

import (
	tea "charm.land/bubbletea/v2"
)

// PageLife will call every time.
type PageLife interface {
	OnEntering() (tea.Model, tea.Cmd)
	OnLeaving() (tea.Model, tea.Cmd)
}

// InputCapturer indicates a page is actively editing text (e.g., search input
// or settings text box), so single-key global shortcuts must not intercept typing.
type InputCapturer interface {
	CapturesInput() bool
}

// EscapeInterceptor allows a page with an open overlay/search bar to consume Esc
// without quitting the entire application.
type EscapeInterceptor interface {
	InterceptEscape() bool
}

// TitledPage optionally provides a dynamic terminal window title for the active page.
type TitledPage interface {
	WindowTitle() string
}
