package data

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// TimelineStatus marks an event's state with a shape and a word, not only color.
type TimelineStatus int

const (
	TimelineDefault TimelineStatus = iota
	TimelineDone
	TimelineActive
	TimelineWarning
	TimelineError
)

// TimelineItem is one event of a Timeline.
type TimelineItem struct {
	// ID identifies the event; required, unique.
	ID      string
	Time    string
	Title   string
	Content string
	Status  TimelineStatus
}

// Timeline lists events top to bottom with markers joined by a line; long text wraps.
func Timeline[V ui.ListValue[TimelineItem]](items V) ui.Element {
	id := func(it TimelineItem) string { return it.ID }
	all := itemsOf[TimelineItem](items, id, "Timeline")
	return ui.Column().Role(ui.RoleList).Children(func() {
		ui.For(all, id, func(it TimelineItem) {
			timelineRow(it, func() bool {
				now := all.Get()
				return len(now) == 0 || now[len(now)-1].ID == it.ID
			})
		})
	})
}

func timelineRow(it TimelineItem, last func() bool) {
	k, u := core.Tokens(), core.Density().Unit()
	caption := s.FontSize(core.FontSize(theme.CaptionSize))
	ui.Row().Style(s.Gap(u*3), s.Align(s.Stretch)).Role(ui.RoleListItem).Children(func() {
		ui.Column().Style(s.Width(20), s.NoShrink(true), s.Align(s.Center)).Children(func() {
			timelineMarker(k, it.Status)
			ui.Box().Style(s.Width(1), s.Grow(1), s.MinHeight(u*3), s.Background(k.Border)).Hidden(last)
		})
		ui.Column().Style(s.Grow(1), s.Width(0), s.MinWidth(0), s.Gap(u), s.Padding(0, 0, u*5, 0)).Children(func() {
			ui.Row().Style(s.Gap(u*2), s.Wrap(true)).Children(func() {
				if it.Time != "" {
					ui.Text(it.Time).Style(caption, s.TextColor(k.TextMuted))
				}
				if w := timelineWord(it.Status); w != "" {
					ui.Text(w).Style(caption, s.TextColor(timelineColor(k, it.Status)), s.FontWeight(600))
				}
			})
			if it.Title != "" {
				ui.Text(it.Title).Style(s.FontWeight(600))
			}
			if it.Content != "" {
				ui.Text(it.Content).Style(s.TextColor(k.TextMuted))
			}
		})
	})
}

func timelineColor(k theme.Tokens, st TimelineStatus) s.Color {
	switch st {
	case TimelineDone:
		return k.Success
	case TimelineActive:
		return k.AccentText
	case TimelineWarning:
		return k.Warning
	case TimelineError:
		return k.Danger
	}
	return k.TextMuted
}

func timelineWord(st TimelineStatus) string {
	switch st {
	case TimelineDone:
		return core.Msg("timeline.done")
	case TimelineActive:
		return core.Msg("timeline.active")
	case TimelineWarning:
		return core.Msg("timeline.warning")
	case TimelineError:
		return core.Msg("timeline.error")
	}
	return ""
}

// timelineMarker draws a hollow diamond, or a status icon.
func timelineMarker(k theme.Tokens, st TimelineStatus) {
	col := timelineColor(k, st)
	box := ui.Box().Style(s.Size(20, 20), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.TextColor(col))
	icon := map[TimelineStatus]string{TimelineDone: "circle-check", TimelineWarning: "triangle-alert", TimelineError: "circle-x"}[st]
	if icon != "" {
		box.Children(func() { ui.Icon(icons.Must(icon)).Style(iconSize(18)) })
		return
	}
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		if st == TimelineActive {
			p.FillPath(internal.Diamond(cx, cy, 12), col)
		} else {
			p.StrokePath(internal.Diamond(cx, cy, 11), 1.5, col)
		}
	})
}
