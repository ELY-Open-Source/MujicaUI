package input

import (
	"cmp"
	"fmt"
	"log/slog"
	"math"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ColorPickerOptions configure a ColorPicker.
type ColorPickerOptions struct {
	// Presets are offered as swatches and read once; nil uses the built-in court palette.
	Presets []s.Color
	// Label names the trigger; empty uses the built-in "Color".
	Label string
}

// colorPickerPresets are the default swatches: court tones and neutrals.
var colorPickerPresets = []s.Color{
	s.Hex("#7D2034"), s.Hex("#A12635"), s.Hex("#AD9164"), s.Hex("#805714"),
	s.Hex("#326247"), s.Hex("#355E80"), s.Hex("#4B3A5A"), s.Hex("#211C1D"),
	s.Hex("#6A5B55"), s.Hex("#D2C3AF"), s.Hex("#F2EBDD"), s.Hex("#FFFFFF"),
}

// colorPickerHSVA keeps hue for grays, which RGB loses.
type colorPickerHSVA struct{ h, s, v, a float64 }

// colorPicker is the state of one ColorPicker; hsv outlives the popup.
type colorPicker struct {
	color *ui.Signal[s.Color]
	hsv   *ui.Signal[colorPickerHSVA]
	root  ui.Element
	// off tells that root is disabled: the popup closes only a frame later.
	off func() bool
}

// ColorPicker is a swatch button opening a panel that picks color.
func ColorPicker(color *ui.Signal[s.Color], opts ColorPickerOptions) ui.Element {
	if color == nil {
		panic(titled("ColorPicker", opts.Label) + " requires non-nil value signal")
	}
	presets := opts.Presets
	if presets == nil {
		presets = colorPickerPresets
	}
	for _, c := range presets {
		colorPickerCheck(labeled("ColorPicker", opts.Label), c)
	}
	plain := ui.NewMemo(func() s.Color {
		c := color.Get()
		colorPickerCheck(labeled("ColorPicker", opts.Label), c)
		return c
	})
	k, d := core.Tokens(), core.Density()
	u, label, open := d.Unit(), cmp.Or(opts.Label, core.Msg("color_picker.label")), ui.NewSignal(false)
	root := ui.ButtonBase().Label(label).Description(func() string { return ColorPickerHex(plain.Get()) })
	p := &colorPicker{color: color, hsv: ui.NewSignal(colorPickerToHSVA(color.Peek())), root: root}
	ui.Watch(plain.Get, func(c, _ s.Color) {
		if !colorPickerSame(c, p.hsv.Peek().color()) {
			p.hsv.Set(colorPickerToHSVA(c))
		}
	})
	root.OnClick(func() { open.Set(!open.Peek()) })
	root.Style(s.MinHeight(d.ControlHeight()), s.Padding(0, u*3, 0, u*1.5), s.Gap(u*2), s.Radius(theme.ControlRadius),
		s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.Dynamic(func() s.Attr {
			now := core.Resolved()
			return s.Of(s.BorderColor(k.ControlBorder), s.Hover(s.Background(k.SurfaceHover), s.BorderColor(now.ControlBorder.Mix(now.Text, 0.25))))
		}))
	root.Children(func() {
		chip := ui.Box().Style(s.Size(s.Length(u*6), s.Length(u*6)), s.Radius(theme.ControlRadius), s.BorderWidth(theme.BorderWidth),
			s.BorderColor(k.Border), s.Overflow(s.Clip), s.NoShrink(true)).Draw(func(pt *ui.Painter, r ui.Rect) {
			colorPickerCheckers(pt, r, 4)
			pt.Fill(r, plain.Peek(), 0)
		})
		ui.Effect(func() {
			plain.Get()
			chip.Repaint()
		})
		ui.Text(func() string { return strings.ToUpper(ColorPickerHex(plain.Get())) }).Style(s.Font(theme.MonoFont), s.SingleLine(true))
		ui.Icon(icons.Must("chevron-down")).Style(s.Size(16, 16), s.TextColor(k.TextMuted))
	})
	p.off = core.Disabled(root)
	core.CloseBlocked(root, open, nil, func() {
		ui.PopoverBase(root, open, func(panel ui.Element) {
			panel.Label(label).Style(core.OverlayStyle(), s.Padding(u*3), s.Gap(u*3), s.Width(260))
			p.square()
			p.slider(core.Msg("color_picker.hue"), 360, func(x *colorPickerHSVA) *float64 { return &x.h }, func(pt *ui.Painter, r ui.Rect) {
				hues := []s.Color{s.RGB(255, 0, 0), s.RGB(255, 255, 0), s.RGB(0, 255, 0), s.RGB(0, 255, 255), s.RGB(0, 0, 255), s.RGB(255, 0, 255), s.RGB(255, 0, 0)}
				w := r.W / 6
				for i := range 6 {
					pt.FillGradient(ui.Rect{X: r.X + w*float32(i), Y: r.Y, W: w + 0.5, H: r.H}, ui.LinearGradient{From: hues[i], To: hues[i+1], Angle: 90}, 0)
				}
			})
			p.slider(core.Msg("color_picker.alpha"), 1, func(x *colorPickerHSVA) *float64 { return &x.a }, func(pt *ui.Painter, r ui.Rect) {
				opaque := p.hsv.Peek()
				opaque.a = 1
				colorPickerCheckers(pt, r, 4)
				pt.FillGradient(r, ui.LinearGradient{From: opaque.color().Alpha(0), To: opaque.color(), Angle: 90}, 0)
			})
			p.fields()
			ui.Box().Style(s.Columns(s.Repeat(6, s.Fr(1))), s.Gap(u*1.5)).Children(func() {
				for _, c := range presets {
					p.preset(c)
				}
			})
		}, ui.Placement{Offset: u})
	})
	return root
}

// set takes the user's choice and reports it when the color is another.
func (p *colorPicker) set(x colorPickerHSVA) {
	if p.off() {
		return
	}
	x.s, x.v, x.a = colorPickerClamp(x.s), colorPickerClamp(x.v), colorPickerClamp(x.a)
	p.hsv.Set(x)
	if next := x.color(); !colorPickerSame(next, p.color.Peek()) {
		slog.Debug("mujica: color picker changed", "color", ColorPickerHex(next))
		p.color.Set(next)
		p.root.SetChanged()
	}
}

// preset is one swatch of the panel; the chosen one has a border and a check.
func (p *colorPicker) preset(c s.Color) {
	chosen, mark := func() bool { return colorPickerSame(p.color.Get(), c) }, s.RGB(255, 255, 255)
	if colorPickerLuma(c) > 0.55 {
		mark = s.RGB(0, 0, 0)
	}
	ui.ButtonBase().Label(strings.ToUpper(ColorPickerHex(c))).Checked(chosen).OnClick(func() { p.set(colorPickerToHSVA(c)) }).
		Style(s.Height(theme.MinHitSize), s.Radius(theme.ControlRadius), s.Overflow(s.Clip),
			s.When(chosen, s.BorderWidth(theme.BorderWidth), s.BorderColor(core.Tokens().Border))).
		Draw(func(pt *ui.Painter, r ui.Rect) {
			colorPickerCheckers(pt, r, 4)
			pt.Fill(r, c, 0)
		}).
		Children(func() {
			ui.Show(chosen, func() { ui.Icon(icons.Must("check")).Style(s.Size(14, 14), s.TextColor(mark)) })
		})
}

// square picks saturation across and brightness up.
func (p *colorPicker) square() {
	sv := core.Msg("color_picker.sv")
	sq := ui.Box().Style(s.Height(150), s.Radius(theme.ControlRadius), s.Cursor(s.CursorCrosshair)).Focusable().Role(ui.RoleSlider).
		Label(core.Msg("color_picker.square")).FocusRing(false).AutoFocus()
	sq.Description(func() string {
		x := p.hsv.Get()
		return fmt.Sprintf(sv, x.s*100, x.v*100)
	})
	sq.OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 || ev.Kind != ui.PointerPress && ev.Kind != ui.PointerMove {
			return
		}
		if b := sq.LayoutBounds(); b.W > 0 && b.H > 0 {
			x := p.hsv.Peek()
			x.s, x.v = float64(ev.X/b.W), 1-float64(ev.Y/b.H)
			p.set(x)
		}
	}).OnKey(func(ev ui.KeyEvent) bool {
		x := p.hsv.Peek()
		switch {
		case ev.Mods != 0:
			return false
		case ev.Key == ui.KeyRight:
			x.s += 0.01
		case ev.Key == ui.KeyLeft:
			x.s -= 0.01
		case ev.Key == ui.KeyUp:
			x.v += 0.01
		case ev.Key == ui.KeyDown:
			x.v -= 0.01
		default:
			return false
		}
		p.set(x)
		return true
	})
	sq.Draw(func(pt *ui.Painter, r ui.Rect) {
		x := p.hsv.Peek()
		hue := colorPickerHSVA{x.h, 1, 1, 1}.color()
		pt.FillGradient(r, ui.LinearGradient{From: s.RGB(255, 255, 255), To: hue, Angle: 90}, theme.ControlRadius)
		pt.FillGradient(r, ui.LinearGradient{From: s.RGBA(0, 0, 0, 0), To: s.RGB(0, 0, 0), Angle: 180}, theme.ControlRadius)
		cx, cy := r.X+r.W*float32(x.s), r.Y+r.H*float32(1-x.v)
		x.a = 1
		pt.FillPath(internal.Diamond(cx, cy, 14), s.RGBA(0, 0, 0, 0.5))
		pt.FillPath(internal.Diamond(cx, cy, 11), s.RGB(255, 255, 255))
		pt.FillPath(internal.Diamond(cx, cy, 6), x.color())
		if sq.FocusVisible() {
			pt.FocusRing(r, theme.ControlRadius)
		}
	})
	ui.Effect(func() {
		p.hsv.Get()
		sq.Repaint()
	})
}

// slider sets the channel of picks from 0 to hi, over the track that track paints.
func (p *colorPicker) slider(name string, hi float64, of func(*colorPickerHSVA) *float64, track func(pt *ui.Painter, r ui.Rect)) {
	const knob, look = 10, 18
	k := core.Tokens()
	x := p.hsv.Peek()
	v := ui.NewSignal(*of(&x))
	ui.Watch(func() float64 {
		x := p.hsv.Get()
		return *of(&x)
	}, func(now, _ float64) { v.Set(now) })
	sl := ui.SliderBase(v, 0, hi).Style(s.Height(theme.MinHitSize), s.PaddingX(knob/2)).FocusRing(false).Label(name)
	sl.OnChange(func() {
		x := p.hsv.Peek()
		*of(&x) = v.Peek()
		p.set(x)
	})
	sl.Draw(func(pt *ui.Painter, r ui.Rect) {
		// The hit area is taller than the drawn slider, which sits in its middle.
		r = ui.Rect{X: r.X, Y: r.Y + (r.H-look)/2, W: r.W, H: look}
		bar := ui.Rect{X: r.X, Y: r.Y + 3, W: r.W, H: r.H - 6}
		pt.Clip(bar, theme.ControlRadius, func() { track(pt, bar) })
		pt.Border(bar, k.Border, theme.BorderWidth, theme.ControlRadius)
		x := r.X + knob/2 + (r.W-knob)*float32(v.Peek()/hi)
		thumb := ui.Rect{X: x - knob/2, Y: r.Y, W: knob, H: r.H}
		pt.Fill(thumb, k.Surface, theme.ControlRadius)
		pt.Border(thumb, k.Text, 1.5, theme.ControlRadius)
		if sl.FocusVisible() {
			pt.FocusRing(thumb, theme.ControlRadius)
		}
	})
	ui.Effect(func() {
		p.hsv.Get()
		v.Get()
		sl.Repaint()
	})
}

// colorPickerField is a text field: what it shows of a color, and the color with what is typed in it.
type colorPickerField struct {
	name, label string
	show        func(c s.Color) string
	read        func(c s.Color, text string) (s.Color, bool)
	text        *ui.Signal[string]
}

func colorPickerFieldList() []*colorPickerField {
	number := func(text string, hi int) (uint8, bool) {
		n, err := strconv.Atoi(strings.TrimSpace(text))
		return uint8(n), err == nil && n >= 0 && n <= hi
	}
	channel := func(name, key string, of func(c *s.Color) *uint8) *colorPickerField {
		return &colorPickerField{name: name, label: core.Msg(key),
			show: func(c s.Color) string { return strconv.Itoa(int(*of(&c))) },
			read: func(c s.Color, text string) (s.Color, bool) {
				v, ok := number(text, 255)
				*of(&c) = v
				return c, ok
			}}
	}
	return []*colorPickerField{
		{name: "HEX", label: "HEX",
			show: func(c s.Color) string { return strings.TrimPrefix(strings.ToUpper(ColorPickerHex(c)), "#") },
			read: func(_ s.Color, text string) (s.Color, bool) {
				c, err := colorPickerParseHex(text)
				return c, err == nil
			}},
		channel("R", "color_picker.red", func(c *s.Color) *uint8 { return &c.R }),
		channel("G", "color_picker.green", func(c *s.Color) *uint8 { return &c.G }),
		channel("B", "color_picker.blue", func(c *s.Color) *uint8 { return &c.B }),
		{name: "A %", label: core.Msg("color_picker.percent"),
			show: func(c s.Color) string { return strconv.Itoa(int(math.Round(float64(c.A) / 255 * 100))) },
			read: func(c s.Color, text string) (s.Color, bool) {
				v, ok := number(text, 100)
				c.A = uint8(math.Round(float64(v) / 100 * 255))
				return c, ok
			}},
	}
}

// fields edits the color as HEX, RGB and opacity text.
func (p *colorPicker) fields() {
	k, u, caption := core.Tokens(), core.Density().Unit(), core.FontSize(theme.CaptionSize)
	all, bad := colorPickerFieldList(), ui.NewSignal("")
	for _, f := range all {
		f.text = ui.NewSignal(f.show(p.color.Peek()))
	}
	// typed keeps its text as typed while the color is the one it gave.
	var typed *colorPickerField
	var gave s.Color
	sync := func(c s.Color) {
		for _, f := range all {
			if f != typed || c != gave {
				f.text.Set(f.show(c))
			}
		}
		bad.Set("")
	}
	ui.Watch(p.color.Get, func(c, _ s.Color) { sync(c) })
	field := func(f *colorPickerField, prefix string) {
		in, _ := InputGroup(f.text, InputGroupOptions{Prefix: prefix, Label: f.label, Invalid: func() bool { return bad.Get() == f.name }})
		in.OnChange(func() {
			c, ok := f.read(p.color.Peek(), f.text.Peek())
			if !ok {
				bad.Set(f.name)
				return
			}
			p.set(colorPickerToHSVA(c))
			typed, gave = f, p.color.Peek()
			sync(gave)
		})
	}
	col := ui.Column().Style(s.Gap(u * 2))
	ui.Watch(col.FocusWithin, func(on, _ bool) {
		if !on {
			typed = nil
			sync(p.color.Peek())
		}
	})
	col.Children(func() {
		field(all[0], "#")
		ui.Box().Style(s.Columns(s.Repeat(4, s.Fr(1))), s.Gap(u*1.5)).Children(func() {
			for _, f := range all[1:] {
				ui.Column().Style(s.Gap(u)).Children(func() {
					ui.Text(f.name).Style(s.FontSize(caption), s.TextColor(k.TextMuted))
					field(f, "")
				})
			}
		})
		invalid := core.Msg("color_picker.invalid")
		ui.Show(func() bool { return bad.Get() != "" }, func() {
			ui.Text(invalid).Style(s.FontSize(caption), s.TextColor(k.Danger)).Role(ui.RoleStatus)
		})
	})
}

// colorPickerCheck refuses a color the theme decides, whose channels are not set.
func colorPickerCheck(title string, c s.Color) {
	if c.Themed() {
		panic("mujica: " + title + " requires a fixed color (not theme-dependent)")
	}
}

// colorPickerSame compares what shows: a color made from channels drops a wide gamut.
func colorPickerSame(a, b s.Color) bool { return ColorPickerHex(a) == ColorPickerHex(b) }

// ColorPickerHex returns col as #rrggbb, or #rrggbbaa when translucent.
func ColorPickerHex(col s.Color) string {
	colorPickerCheck("ColorPickerHex", col)
	if col.A == 255 {
		return fmt.Sprintf("#%02x%02x%02x", col.R, col.G, col.B)
	}
	return fmt.Sprintf("#%02x%02x%02x%02x", col.R, col.G, col.B, col.A)
}

// colorPickerParseHex parses rgb, rrggbb or rrggbbaa, with or without "#".
func colorPickerParseHex(text string) (s.Color, error) {
	h := strings.TrimPrefix(strings.TrimSpace(text), "#")
	if n := len(h); n != 3 && n != 6 && n != 8 {
		return s.Color{}, fmt.Errorf("mujica: color %q is not hex", text)
	}
	if _, err := strconv.ParseUint(h, 16, 32); err != nil {
		return s.Color{}, fmt.Errorf("mujica: color %q: %w", text, err)
	}
	return s.ParseHex(h)
}

func colorPickerToHSVA(col s.Color) colorPickerHSVA {
	r, g, b := float64(col.R)/255, float64(col.G)/255, float64(col.B)/255
	hi, lo := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
	d := hi - lo
	var h float64
	switch {
	case d == 0:
	case hi == r:
		h = 60 * math.Mod((g-b)/d, 6)
	case hi == g:
		h = 60 * ((b-r)/d + 2)
	default:
		h = 60 * ((r-g)/d + 4)
	}
	if h < 0 {
		h += 360
	}
	sat := 0.0
	if hi > 0 {
		sat = d / hi
	}
	return colorPickerHSVA{h, sat, hi, float64(col.A) / 255}
}

func (x colorPickerHSVA) color() s.Color {
	ch := x.v * x.s
	h := math.Mod(x.h, 360) / 60
	y := ch * (1 - math.Abs(math.Mod(h, 2)-1))
	var r, g, b float64
	switch {
	case h < 1:
		r, g = ch, y
	case h < 2:
		r, g = y, ch
	case h < 3:
		g, b = ch, y
	case h < 4:
		g, b = y, ch
	case h < 5:
		r, b = y, ch
	default:
		r, b = ch, y
	}
	m := x.v - ch
	byte8 := func(v float64) uint8 { return uint8(math.Round(colorPickerClamp(v) * 255)) }
	return s.RGBA(byte8(r+m), byte8(g+m), byte8(b+m), float32(colorPickerClamp(x.a)))
}

func colorPickerClamp(v float64) float64 { return math.Max(0, math.Min(1, v)) }

// colorPickerLuma is the relative brightness of col, 0 to 1.
func colorPickerLuma(col s.Color) float64 {
	return (0.2126*float64(col.R) + 0.7152*float64(col.G) + 0.0722*float64(col.B)) / 255
}

// colorPickerCheckers paints the grid that shows transparency.
func colorPickerCheckers(p *ui.Painter, r ui.Rect, size float32) {
	p.Fill(r, s.RGB(255, 255, 255), 0)
	for y, row := r.Y, 0; y < r.Y+r.H; y, row = y+size, row+1 {
		for x, col := r.X, 0; x < r.X+r.W; x, col = x+size, col+1 {
			if (row+col)%2 == 0 {
				p.Fill(ui.Rect{X: x, Y: y, W: min(size, r.X+r.W-x), H: min(size, r.Y+r.H-y)}, s.RGB(204, 204, 204), 0)
			}
		}
	}
}
