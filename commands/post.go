package commands

import (
	tea "charm.land/bubbletea/v2"
)

func Post(msg tea.Msg) tea.Cmd {

	if msg == nil {
		return nil
	}

	return func() tea.Msg {
		return msg
	}
}
