package project

import (
	"fmt"
	"log/slog"
	"regexp"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

var issueIDPattern = regexp.MustCompile(`^[A-Z][A-Z0-9]*-[1-9][0-9]*$`)

// IssueIdBadgeOptions configure an IssueIdBadge.
type IssueIdBadgeOptions struct {
	// Copyable makes a click or Enter copy the key.
	Copyable bool
	// OnCopy runs after the key is copied.
	OnCopy func()
}

// issueCopiedFor is how long "Copied" shows after a copy.
const issueCopiedFor = 1500 * time.Millisecond

// IssueIdBadge displays a monospace issue key with optional copying.
func IssueIdBadge(id string, opts IssueIdBadgeOptions) ui.Element {
	if !issueIDPattern.MatchString(id) {
		panic(fmt.Sprintf("mujica: IssueIdBadge %q is not a key like ENG-123", id))
	}
	k := core.Tokens()
	d := core.Density()
	mono := s.Of(s.Font(theme.MonoFont), s.FontSize(core.FontSize(theme.CaptionSize)), s.SingleLine(true))
	frame := s.Of(s.Radius(theme.ControlRadius), s.Background(k.Background), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border))
	if !opts.Copyable {
		e := ui.Row().Style(frame, s.Padding(d.Unit()/2, d.Unit()*1.5), s.NoShrink(true)).Label(id)
		return e.Children(func() { ui.Text(id).Style(mono, s.TextColor(k.TextMuted)) })
	}
	c := ui.Current()
	copied := ui.NewSignal(false)
	stop := func() {}
	ui.OnCleanup(func() { stop() })
	b := ui.ButtonBase().OnClick(func() {
		c.WriteClipboard(id)
		c.Announce(fmt.Sprintf(core.Msg("issue_id_badge.copied_label"), id))
		slog.Debug("mujica: issue_id_badge copy", "id", id)
		copied.Set(true)
		stop()
		stop = c.After(issueCopiedFor, func() { copied.Set(false) })
		if opts.OnCopy != nil {
			opts.OnCopy()
		}
	})
	b.Style(frame, s.MinHeight(theme.MinHitSize), s.Gap(d.Unit()), s.PaddingX(d.Unit()*1.5), core.ColorFade,
		s.Hover(s.Background(k.SurfaceHover)), s.Width(s.MaxContent), s.NoShrink(true)).Label(fmt.Sprintf(core.Msg("issue_id_badge.copy"), id))
	return b.Children(func() {
		ui.Text(id).Style(mono, s.TextColor(k.Text))
		ui.Show(copied, func() {
			ui.Icon(icons.Must("check")).Style(s.Size(12, 12), s.TextColor(k.Success))
			projectCaption(core.Msg("issue_id_badge.copied"), k.Success)
		}, func() { ui.Icon(icons.Must("copy")).Style(s.Size(12, 12), s.TextColor(k.TextMuted)) })
	})
}
