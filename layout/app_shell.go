package layout

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// AppShellOptions are the slots of an AppShell. Content is required; the others are optional.
type AppShellOptions struct {
	// TitleBar goes across the top, as a TitleBar.
	TitleBar func()
	// Sidebar scrolls on its own beside the content and collapses to a rail.
	Sidebar func()
	// Content scrolls on its own.
	Content func()
	// StatusBar goes across the bottom, as a StatusBar.
	StatusBar func()
	// SidebarWidth follows: the open sidebar's width in DIPs; nil or zero is 240.
	SidebarWidth func() float32
	// ContentScroll keeps the content's offset; nil keeps it as long as the shell lasts.
	ContentScroll *ui.ScrollState
}

// AppShell lays out title bar, sidebar, content and status bar; collapsed folds the sidebar.
func AppShell(collapsed *ui.Signal[bool], opts AppShellOptions) ui.Element {
	if collapsed == nil {
		panic("mujica: AppShell needs a collapsed state")
	}
	if opts.Content == nil {
		panic("mujica: AppShell needs Content")
	}
	e := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch), s.Background(s.Palette.Background))
	toggle := func() {
		collapsed.Set(!collapsed.Peek())
		slog.Debug("mujica: app_shell toggled", "collapsed", collapsed.Peek())
		e.SetChanged()
	}
	width := func() float32 {
		var w float32
		if opts.SidebarWidth != nil {
			w = opts.SidebarWidth()
		}
		if !(w >= 0) {
			panic("mujica: AppShell SidebarWidth must not be negative")
		}
		if w == 0 {
			return 240
		}
		return w
	}
	if opts.Sidebar != nil {
		ui.Shortcut(ui.Cmd, ui.KeyB, toggle)
	} else if opts.SidebarWidth != nil {
		// Nothing shows the width; it is only checked.
		e.Style(s.Dynamic(func() s.Attr {
			width()
			return s.Of()
		}))
	}
	return e.Children(func() {
		if opts.TitleBar != nil {
			opts.TitleBar()
		}
		ui.Row().Style(s.Grow(1), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
			if opts.Sidebar != nil {
				appShellSidebar(collapsed, width, opts.Sidebar, toggle)
			}
			ScrollArea(opts.ContentScroll, ScrollAreaOptions{}, opts.Content).Style(s.Grow(1), s.MinWidth(0))
		})
		if opts.StatusBar != nil {
			opts.StatusBar()
		}
	})
}

// appShellSidebar builds the sidebar, which shrinks to a rail.
func appShellSidebar(collapsed *ui.Signal[bool], width func() float32, sidebar, toggle func()) {
	u := core.Density().Unit()
	side := ui.Column().Style(
		s.NoShrink(true), s.Overflow(s.Clip), s.Align(s.Stretch), s.Background(s.Palette.Surface),
		s.BorderWidth(0, theme.BorderWidth, 0, 0), s.BorderColor(core.Tokens().Border),
		s.Width(func() float32 {
			if w := width(); !collapsed.Get() {
				return w
			}
			return theme.MinHitSize + 4*u
		}),
		ui.Animate(&ui.Transition{Width: true, Animation: ui.Animation{Duration: theme.StateDuration, Ease: ui.EaseOut}}))
	side.Children(func() {
		ui.Row().Style(s.NoShrink(true), s.Padding(u*2), s.Justify(s.End), s.When(collapsed, s.Justify(s.Center))).Children(func() {
			expand, collapse := core.Msg("app_shell.expand"), core.Msg("app_shell.collapse")
			label := func() string {
				if collapsed.Get() {
					return expand
				}
				return collapse
			}
			core.IconAction(icons.Must("panel-left"), label, toggle).Tooltip(label)
		})
		ui.Show(func() bool { return !collapsed.Get() }, func() {
			ScrollArea(nil, ScrollAreaOptions{}, sidebar).Style(s.Grow(1), s.MinHeight(0))
		})
	})
}
