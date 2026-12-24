package files

import (
	"log/slog"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/overlay"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// PathBarOptions configure a PathBar.
type PathBarOptions struct {
	// Separator splits the path; empty is "/".
	Separator string
	// RootLabel defaults to the absolute path separator.
	RootLabel string
}

// pathSegment is a crumb and the path up to it.
type pathSegment struct{ label, path string }

// pathSegments splits p into crumbs with cumulative paths.
func pathSegments(p, sep, root string) []pathSegment {
	var out []pathSegment
	acc := ""
	if strings.HasPrefix(p, sep) {
		label := root
		if label == "" {
			label = sep
		}
		out = append(out, pathSegment{label, sep})
		acc = sep
	}
	for _, part := range strings.Split(strings.Trim(p, sep), sep) {
		if part == "" {
			continue
		}
		if acc != "" && !strings.HasSuffix(acc, sep) {
			acc += sep
		}
		acc += part
		out = append(out, pathSegment{part, acc})
	}
	return out
}

// pathPart is a place in the bar: a segment, or the button of the folded ones.
type pathPart struct {
	seg                  pathSegment
	more, current, arrow bool
}

// PathBar displays the path, which follows, as clickable segments and collapses overflowing middle ones; onNavigate gets the chosen ancestor path.
func PathBar[P ui.StringValue](p P, onNavigate func(path string), opts PathBarOptions) ui.Element {
	if core.IsNil(p) {
		panic("mujica: PathBar requires non-nil path")
	}
	if onNavigate == nil {
		panic("mujica: PathBar requires non-nil onNavigate")
	}
	sep := opts.Separator
	if sep == "" {
		sep = "/"
	}
	read := core.Str(p)
	segs := ui.NewMemoFunc(func() []pathSegment {
		out := pathSegments(read(), sep, opts.RootLabel)
		if len(out) == 0 {
			panic("mujica: PathBar needs a path")
		}
		return out
	}, nil)
	ui.Effect(func() { segs.Get() })
	u := core.Density().Unit()
	root := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(u), s.Align(s.Center)).Role(ui.RoleToolbar).Label(core.Msg("path_bar.label")).
		FocusGroup(ui.Horizontal)
	size := root.Size()
	hidden := ui.NewMemo(func() int { return pathBarFold(segs.Get(), size.Get().Width) })
	open := ui.NewSignal(false)
	ui.Watch(func() bool { return hidden.Get() == 0 }, func(none, _ bool) {
		if none {
			open.Set(false)
		}
	})
	goTo := func(path string) {
		open.Set(false)
		slog.Debug("mujica: path_bar navigate", "depth", strings.Count(path, sep))
		onNavigate(path)
	}
	parts := func() []pathPart {
		all, n := segs.Get(), hidden.Get()
		var out []pathPart
		for i, seg := range all {
			arrow := i > 0 && (i <= 1 || i > n)
			switch {
			case i == 1 && n > 0:
				out = append(out, pathPart{more: true, arrow: arrow})
			case i > 1 && i <= n:
			default:
				out = append(out, pathPart{seg: seg, current: i == len(all)-1, arrow: arrow})
			}
		}
		return out
	}
	return root.Children(func() {
		ui.For(parts, func(p pathPart) pathPart { return p }, func(part pathPart) {
			if part.arrow {
				ui.Icon(icons.Must("chevron-right")).Style(s.Size(12, 12), s.NoShrink(true), s.TextColor(core.Tokens().TextMuted))
			}
			if !part.more {
				pathBarCrumb(part.seg.label, part.current).OnClick(func() { goTo(part.seg.path) })
				return
			}
			more := pathBarCrumb("…", false).Label(core.Msg("path_bar.more")).OnClick(func() { open.Set(!open.Peek()) })
			core.CloseBlocked(more, open, nil, func() {
				overlay.Popover(more, open, overlay.PopoverOptions{Label: core.Msg("path_bar.more")}, func() {
					ui.For(func() []pathSegment {
						all := segs.Get()
						return all[min(1, len(all)):min(hidden.Get()+1, len(all))]
					}, func(h pathSegment) string { return h.path }, func(h pathSegment) {
						pathBarCrumb(h.label, false).OnClick(func() { goTo(h.path) })
					})
				})
			})
		})
	})
}

// pathBarFold counts middle segments to collapse into the available width.
func pathBarFold(segs []pathSegment, room float32) int {
	if room <= 0 {
		return 0
	}
	u := core.Density().Unit()
	look := s.FontSize(core.FontSize(theme.BodySize))
	width := func(text string) float32 {
		return max(ui.ShapeText(text, look, 0).Width+4*u, theme.MinHitSize) + 12 + 2*u
	}
	total := float32(0)
	for _, seg := range segs {
		total += width(seg.label)
	}
	hidden := 0
	for total > room && hidden < len(segs)-2 {
		hidden++
		total -= width(segs[hidden].label)
		if hidden == 1 {
			total += width("…")
		}
	}
	return hidden
}

// pathBarCrumb builds a button, emphasizing the current segment.
func pathBarCrumb(label string, current bool) ui.Element {
	k := core.Tokens()
	b := ui.ButtonBase().Style(s.MinHeight(theme.MinHitSize), s.MinWidth(theme.MinHitSize), s.Padding(0, core.Density().Unit()*2),
		s.Radius(theme.ControlRadius), s.NoShrink(true), s.TextColor(k.TextMuted),
		s.Hover(s.Background(k.SurfaceHover), s.TextColor(k.Text)), s.Pressed(s.Background(k.Selection), s.TextColor(k.Text)))
	if current {
		b.Style(s.TextColor(k.Text), s.FontWeight(600)).Description(core.Msg("path_bar.current"))
	}
	return b.Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
}
