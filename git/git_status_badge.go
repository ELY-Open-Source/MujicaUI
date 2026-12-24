package git

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// GitStatus is a file's change state in version control.
type GitStatus int

const (
	GitModified GitStatus = iota
	GitAdded
	GitDeleted
	GitUntracked
	GitRenamed
	GitCopied
)

var gitStatusKeys = [...]string{"modified", "added", "deleted", "untracked", "renamed", "copied"}

// Letter is the git status code, as M.
func (s GitStatus) Letter() string { return string("MADURC"[gitStatusIndex(s)]) }

func gitStatusIndex(s GitStatus) int {
	if s < GitModified || s > GitCopied {
		panic("mujica: unknown GitStatus")
	}
	return int(s)
}

// GitStatusBadgeOptions configure a GitStatusBadge.
type GitStatusBadgeOptions struct {
	// ShowLabel writes the status name beside the letter.
	ShowLabel bool
}

// GitStatusBadge marks a status by letter, outline and color.
func GitStatusBadge(status GitStatus, opts GitStatusBadgeOptions) ui.Element {
	k := core.Tokens()
	name := core.Msg("git_status_badge." + gitStatusKeys[gitStatusIndex(status)])
	col := gitStatusColor(k, status)
	row := ui.Row().Style(s.Align(s.Center), s.Gap(core.Density().Unit()*1.5), s.NoShrink(true)).Label(name).Role(ui.RoleImage)
	if !opts.ShowLabel {
		row.Tooltip(name)
	}
	return row.Children(func() {
		ui.Box().Style(s.Size(18, 18), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(theme.ControlRadius),
			s.BorderWidth(theme.BorderWidth), s.BorderColor(col)).Children(func() {
			ui.Text(status.Letter()).Style(s.Font(theme.MonoFont), s.FontWeight(700), s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(col))
		})
		if opts.ShowLabel {
			ui.Text(name).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.SingleLine(true))
		}
	})
}

func gitStatusColor(k theme.Tokens, st GitStatus) s.Color {
	switch st {
	case GitAdded:
		return k.Success
	case GitDeleted:
		return k.Danger
	case GitUntracked, GitRenamed:
		return k.Info
	case GitCopied:
		return k.AccentText
	}
	return k.Warning
}
