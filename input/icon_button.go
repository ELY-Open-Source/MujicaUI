package input

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// IconButtonOptions configure an IconButton.
type IconButtonOptions struct {
	// Variant follows; nil is Primary, as for Button.
	Variant func() ButtonVariant
	// Tooltip shows on hover; empty uses the button's name.
	Tooltip string
	// Loading follows: it shows a spinner and blocks clicks.
	Loading func() bool
}

// IconButton is a square button showing only icon; label names its action, which onClick runs. Icon and label follow.
func IconButton[I ui.SVGValue, L ui.StringValue](icon I, label L, onClick func(), opts IconButtonOptions) ui.Element {
	const bare, unnamed = "mujica: IconButton needs an icon", "mujica: IconButton needs an action name"
	if core.IsNil(icon) {
		panic(bare)
	}
	if core.IsNil(label) {
		panic(unnamed)
	}
	text := core.Str(label)
	name := func() string {
		now := text()
		if now == "" {
			panic(unnamed)
		}
		return now
	}
	first := ui.Untrack(name)
	if onClick == nil {
		panic(fmt.Sprintf("mujica: IconButton %q requires non-nil onClick", first))
	}
	var svg func() *ui.SVG
	switch x := any(icon).(type) {
	case *ui.SVG:
		svg = func() *ui.SVG { return x }
	case func() *ui.SVG:
		svg = x
	case interface{ Get() *ui.SVG }:
		svg = x.Get
	}
	shown := func() *ui.SVG {
		now := svg()
		if now == nil {
			panic(bare)
		}
		return now
	}
	h := core.Density().ControlHeight()
	b := Button("", onClick, ButtonOptions{Variant: opts.Variant, Icon: shown, Loading: opts.Loading, Label: first}).
		Label(name).Style(s.Padding(0), s.Size(s.Length(h), s.Length(h)), s.NoShrink(true))
	if opts.Tooltip != "" {
		return b.Tooltip(opts.Tooltip)
	}
	return b.Tooltip(name)
}
