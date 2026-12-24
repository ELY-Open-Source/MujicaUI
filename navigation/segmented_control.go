package navigation

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Segment is one choice of a SegmentedControl; ID is unique in it.
type Segment struct {
	ID string
	// Label is required: it is shown, or with HideLabel names the icon.
	Label     string
	Icon      *ui.SVG
	HideLabel bool
}

// SegmentedControlOptions configure a SegmentedControl.
type SegmentedControlOptions struct {
	// Equal gives every segment the width of the widest.
	Equal bool
	// Label names the group for assistive technology.
	Label string
}

// SegmentedControl chooses the ID of one of segments into selected.
func SegmentedControl[V ui.ListValue[Segment]](selected *ui.Signal[string], segments V, opts SegmentedControlOptions) ui.Element {
	name := titled("SegmentedControl", opts.Label)
	if selected == nil {
		panic(name + " requires non-nil selected signal")
	}
	list := followed[Segment](segments, name, "segments", "mujica: SegmentedControl needs at least one segment")
	id := func(g Segment) string { return g.ID }
	of := byID(list, id, name, func(g Segment) {
		if g.Label == "" {
			panic("mujica: Segment needs a Label")
		}
		if g.HideLabel && g.Icon == nil {
			panic("mujica: Segment with HideLabel needs an Icon")
		}
	})
	ids := idsOf(list, id)
	at := choicePlace(selected, ids, "mujica: SegmentedControl selected index out of range")
	const inset float32 = 2
	k, d := core.Tokens(), core.Density()
	u := d.Unit()
	parts := ui.SegmentedBase(at)
	track := parts.Group.Style(s.Padding(inset), s.Gap(inset), s.Radius(theme.ControlRadius+inset), s.Background(k.Background),
		s.BorderWidth(theme.BorderWidth), s.BorderColor(k.ControlBorder), s.Align(s.Stretch), s.MinHeight(d.ControlHeight()))
	if opts.Equal {
		track.Style(s.Columns(func() s.TrackList {
			tracks := make([]s.Track, len(list()))
			for i := range tracks {
				tracks[i] = s.Fr(1)
			}
			return s.Tracks(tracks...)
		}))
	}
	if opts.Label != "" {
		track.Label(opts.Label)
	}
	track.OnChange(func() {
		prev, to := selected.Peek(), ui.Untrack(ids)[at.Peek()]
		selected.Set(to)
		slog.Debug("mujica: segmented control change", "from", prev, "to", to)
	})
	look := s.Of(s.Padding(0, u*3), s.Gap(u*1.5), s.Radius(theme.ControlRadius), s.MinWidth(theme.MinHitSize), s.Justify(s.Center),
		s.Cursor(s.CursorPointer), s.Disabled(s.Cursor(s.CursorDefault)), s.TextColor(k.TextMuted),
		s.Hover(s.Background(k.SurfaceHover), s.TextColor(k.Text)), s.Pressed(s.Background(k.Selection), s.TextColor(k.Text)))
	on := steady(s.Background(k.Accent), s.FontWeight(s.Semibold), s.TextColor(k.OnAccent))
	return track.Children(func() {
		ui.For(func() []string {
			of.Get()
			return ids()
		}, self, func(id string) {
			it := func() Segment { return of.Get()[id] }
			seg := parts.Segment().Style(look, s.When(func() bool { return selected.Get() == id }, on), core.Ease()).
				Label(func() string { return it().Label })
			seg.Tooltip(func() string {
				if g := it(); g.HideLabel {
					return g.Label
				}
				return ""
			}).Children(func() {
				iconOf(func() *ui.SVG { return it().Icon }, s.Size(16, 16))
				ui.Show(func() bool { return !it().HideLabel }, func() {
					ui.Text(func() string { return it().Label }).Style(s.SingleLine(true))
				})
			})
		})
	})
}
