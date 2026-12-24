package display

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// TextOptions configure a Text; both are read once. The zero value wraps every line.
type TextOptions struct {
	// MaxLines cuts with an ellipsis after n lines; zero never.
	MaxLines int
	// Selectable lets the user select and copy the text.
	Selectable bool
}

// Text shows body text wrapping at its width.
func Text[S ui.StringValue](text S, opts TextOptions) ui.Element {
	if core.IsNil(text) {
		panic("mujica: Text requires non-nil text")
	}
	if opts.MaxLines < 0 {
		panic("mujica: Text MaxLines must not be negative")
	}
	e := ui.Text(text).Style(s.LineHeight(theme.LineHeight))
	switch {
	case opts.MaxLines == 1:
		e.Style(s.SingleLine(true))
	case opts.MaxLines > 1:
		e.Style(s.MaxLines(opts.MaxLines))
	}
	if opts.Selectable {
		e.Selectable().Focusable().Style(s.Radius(theme.ControlRadius))
	}
	return e
}
