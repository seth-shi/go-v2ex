package nav

import (
	tea "charm.land/bubbletea/v2"
)

// PageLife  will call every time.
type PageLife interface {
	OnEntering() (tea.Model, tea.Cmd)
	OnLeaving() (tea.Model, tea.Cmd)
}
