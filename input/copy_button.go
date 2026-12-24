package input

import (
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// copyButtonShown is how long the button says Copied.
const copyButtonShown = 2 * time.Second

// CopyButtonOptions configure a CopyButton.
type CopyButtonOptions struct {
	// Label shows beside the icon; empty makes a square icon button.
	Label string
	// OnCopy runs after the text went to the clipboard.
	OnCopy func()
}

// CopyButton puts text, which follows, on the clipboard, then shows and announces Copied for two seconds.
func CopyButton[V ui.StringValue](text V, opts CopyButtonOptions) ui.Element {
	if core.IsNil(text) {
		panic("mujica: CopyButton requires non-nil text")
	}
	c, read, done, stop := ui.Current(), core.Str(text), ui.NewSignal(false), func() {}
	ui.OnCleanup(func() { stop() })
	copied, idle, check, sheets := core.Msg("copy_button.copied"), core.Msg("copy_button.copy"), icons.Must("check"), icons.Must("copy")
	if opts.Label != "" {
		idle = opts.Label
	}
	name := func() string {
		if done.Get() {
			return copied
		}
		return idle
	}
	icon := func() *ui.SVG {
		if done.Get() {
			return check
		}
		return sheets
	}
	write := func() {
		now := read()
		c.WriteClipboard(now)
		done.Set(true)
		stop()
		stop = c.After(copyButtonShown, func() { done.Set(false) })
		c.Announce(copied)
		slog.Debug("mujica: copy_button copied", "bytes", len(now))
		if opts.OnCopy != nil {
			opts.OnCopy()
		}
	}
	variant := func() ButtonVariant { return Secondary }
	if opts.Label == "" {
		return IconButton(icon, name, write, IconButtonOptions{Variant: variant})
	}
	// Room for the longer word, so the width holds.
	wide := max(c.ShapeText(copied, s.Of(), 0).Width, c.ShapeText(opts.Label, s.Of(), 0).Width)
	return Button(name, write, ButtonOptions{Variant: variant, Icon: icon}).
		Style(s.MinWidth(wide + buttonSpinnerSize + core.Density().Unit()*10 + 2*theme.BorderWidth))
}
