package commands

import (
	tea "charm.land/bubbletea/v2"
	"github.com/seth-shi/go-v2ex/v2/messages"
	"github.com/seth-shi/go-v2ex/v2/pkg"
)

func CheckAppHasNewVersion(currVersion string) tea.Cmd {
	return func() tea.Msg {
		result := pkg.CheckLatestRelease(currVersion)
		if result == nil {
			return nil
		}

		return messages.ProxyShowToastRequest{Text: result.GetTitle()}
	}
}
