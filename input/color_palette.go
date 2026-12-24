package input

import (
	"fmt"
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ColorSwatch is one preset of a ColorPalette; Color is unique in it, Name is read out.
type ColorSwatch struct {
	Color s.Color
	Name  string
}

// ColorPaletteOptions configure a ColorPalette.
type ColorPaletteOptions struct {
	// Columns is the grid width in swatches; zero is 8.
	Columns int
	// Custom adds a ColorPicker after the swatches for any other color.
	Custom bool
	// Label names the palette for assistive technology.
	Label string
}

// ColorPalette picks value from preset swatches in a grid; arrows move in two dimensions.
func ColorPalette[V ui.ListValue[ColorSwatch]](value *ui.Signal[s.Color], swatches V, opts ColorPaletteOptions) ui.Element {
	list := core.List[ColorSwatch](swatches)
	if value == nil || list == nil || len(ui.Untrack(list)) == 0 {
		panic("mujica: ColorPalette needs a value and swatches")
	}
	if opts.Columns < 0 {
		panic(fmt.Sprintf("mujica: ColorPalette Columns %d is negative", opts.Columns))
	}
	cols := opts.Columns
	if cols == 0 {
		cols = 8
	}
	title := titled("ColorPalette", opts.Label)
	named := ui.NewMemoFunc(func() map[s.Color]string {
		all, of := list(), map[s.Color]string{}
		core.Unique(all, func(sw ColorSwatch) s.Color { return sw.Color }, title)
		for _, sw := range all {
			if sw.Name == "" {
				panic("mujica: ColorPalette swatch needs a Name")
			}
			colorPickerCheck(labeled("ColorPalette", opts.Label), sw.Color)
			of[sw.Color] = sw.Name
		}
		return of
	}, nil)
	colors := func() []s.Color {
		named.Get()
		all := list()
		out := make([]s.Color, len(all))
		for i, sw := range all {
			out[i] = sw.Color
		}
		return out
	}
	u := core.Density().Unit()
	root := ui.Column().Style(s.Gap(u * 2)).Role(ui.RoleRadioGroup).Label(opts.Label)
	report := func() {
		slog.Debug("mujica: color_palette changed", "color", ColorPickerHex(value.Peek()))
		root.SetChanged()
	}
	return root.Children(func() {
		cells := map[s.Color]ui.Element{}
		// Up and Down move a whole row; FocusGroup moves by one.
		row := func(from s.Color, by int) {
			all := ui.Untrack(colors)
			if to := slices.Index(all, from) + by; to >= 0 && to < len(all) {
				cells[all[to]].Focus()
			}
		}
		ui.Box().Style(s.Columns(s.Repeat(cols, s.Fr(1))), s.Gap(u*1.5)).FocusGroup(ui.Horizontal).Children(func() {
			ui.For(colors, func(c s.Color) s.Color { return c }, func(c s.Color) {
				cells[c] = colorPaletteSwatch(c, func() string { return named.Get()[c] }, func() bool { return value.Get() == c }).
					OnClick(func() {
						if value.Peek() != c {
							value.Set(c)
							report()
						}
					}).OnShortcut(0, ui.KeyDown, func() { row(c, cols) }).OnShortcut(0, ui.KeyUp, func() { row(c, -cols) })
			})
		})
		if opts.Custom {
			ui.Row().Children(func() {
				ColorPicker(value, ColorPickerOptions{Label: core.Msg("color_palette.custom")}).OnChange(report)
			})
		}
	})
}

// colorPaletteSwatch is one square swatch; the chosen one has an inset frame and a check.
func colorPaletteSwatch(c s.Color, name func() string, on func() bool) ui.Element {
	mark := theme.Light().Text
	if solid := s.RGB(c.R, c.G, c.B); theme.Contrast(solid, mark) < theme.Contrast(solid, theme.Light().OnAccent) {
		mark = theme.Light().OnAccent
	}
	chosen := ui.NewMemo(on)
	b := ui.ButtonBase().Role(ui.RoleRadio).Label(name).Tooltip(name).Checked(chosen).
		Style(s.Size(s.Length(theme.MinHitSize), s.Length(theme.MinHitSize)), s.Radius(theme.ControlRadius), s.Background(c),
			s.BorderWidth(theme.BorderWidth), s.BorderColor(s.Palette.Border), s.Hover(s.BorderColor(s.Palette.Text)))
	b.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !chosen.Peek() {
			return
		}
		p.Border(ui.Rect{X: r.X + 3, Y: r.Y + 3, W: r.W - 6, H: r.H - 6}, mark, 1.5, 1)
		internal.Mark(p, ui.Rect{X: r.X + 7, Y: r.Y + 7, W: r.W - 14, H: r.H - 14}, "check", mark)
	})
	ui.Effect(func() {
		chosen.Get()
		b.Repaint()
	})
	return b
}
