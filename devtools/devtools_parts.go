package devtools

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/agent"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// devtoolsAgo formats elapsed time using localized copy.
func devtoolsAgo(t time.Time) string {
	d := max(ui.Current().Now().Sub(t), 0).Truncate(time.Second)
	return fmt.Sprintf(core.Msg("devtools.ago"), agent.AgentDuration(d))
}

// devtoolsSeverity shows severity with an icon and word.
func devtoolsSeverity(v core.Severity, word string) {
	tone, icon := core.SeverityLook(core.Tokens(), v)
	ui.Row().Style(s.Gap(core.Density().Unit()), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		ui.Icon(icon).Style(s.Size(14, 14), s.TextColor(tone))
		ui.Text(word).Style(s.TextColor(tone), s.FontSize(core.FontSize(theme.CaptionSize+1)), s.FontWeight(600), s.SingleLine(true))
	})
}

// devtoolsTitle is a serif panel title.
func devtoolsTitle[V ui.StringValue](v V) ui.Element {
	return ui.Text(v).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H3Size)), s.FontWeight(600))
}

// devtoolsMirror is a signal of one part of a value, following it.
func devtoolsMirror[T comparable](read func() T) *ui.Signal[T] {
	v := ui.NewSignal(ui.Untrack(read))
	ui.Watch(read, func(now, _ T) { v.Set(now) })
	return v
}

// devtoolsClock is the window's time, renewed each second while shown.
func devtoolsClock() func() time.Time {
	c := ui.Current()
	now := ui.NewSignal(c.Now())
	var stop func()
	var tick func()
	tick = func() {
		now.Set(c.Now())
		stop = c.After(time.Second, tick)
	}
	stop = c.After(time.Second, tick)
	ui.OnCleanup(func() { stop() })
	return now.Get
}
