package data

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// CollapsibleOptions configure a Collapsible.
type CollapsibleOptions struct {
	// Title follows and is the trigger's text; required unless Trigger is set, which it then names.
	Title func() string
	// Trigger builds custom trigger content after the arrow.
	Trigger func()
	// Disabled follows and turns off the trigger, not the content.
	Disabled func() bool
}

// collapsibleMotion turns arrows and opens panels; MyGo drops both under reduced motion.
var collapsibleMotion = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: theme.StateDuration, Ease: ui.EaseOut}})

// collapsiblePanel grows a panel as it opens and shrinks it as it closes.
var collapsiblePanel = s.Of(s.NoShrink(true), collapsibleMotion, s.Enter(s.Collapse(true)), s.Exit(s.Collapse(true)))

// Collapsible shows content below a trigger while open; closed content is not built.
func Collapsible(open *ui.Signal[bool], opts CollapsibleOptions, content func()) ui.Element {
	if opts.Title == nil && opts.Trigger == nil {
		panic("mujica: Collapsible needs Title or Trigger")
	}
	if open == nil {
		panic("mujica: Collapsible requires non-nil value signal")
	}
	need(content, "Collapsible", "content")
	k, d := core.Tokens(), core.Density()
	u := d.Unit()
	root := ui.Column().Style(s.NoShrink(true))
	return root.Children(func() {
		p := ui.CollapsibleBase(open)
		p.Trigger.Disabled(followed(opts.Disabled)).Style(s.AlignSelf(s.Start), s.Gap(u*2), s.MinHeight(d.ControlHeight()),
			s.Padding(0, u*3, 0, u*2), s.Radius(theme.ControlRadius), s.Hover(s.Background(k.SurfaceHover)))
		if opts.Title != nil {
			p.Trigger.Label(opts.Title)
		}
		p.Trigger.OnChange(func() {
			slog.Debug("mujica: collapsible toggle", "open", open.Peek())
			root.SetChanged()
		}).Children(func() {
			ui.Icon(icons.Must("chevron-right")).Style(iconSize(16), s.TextColor(k.TextMuted), collapsibleMotion, s.When(open, s.Rotate(90)))
			if opts.Trigger != nil {
				opts.Trigger()
			} else {
				ui.Text(opts.Title).Style(s.FontWeight(600), s.SingleLine(true))
			}
		})
		p.Panel(func(panel ui.Element) {
			panel.Style(collapsiblePanel, s.Padding(u*2, u*2, u*2, u*8), s.Gap(u*2))
			content()
		})
	})
}
