package input

import (
	"cmp"
	"log/slog"
	"math"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// SignaturePoint is a point of a stroke, in DIPs from the pad's top left.
type SignaturePoint struct{ X, Y float32 }

// SignaturePadOptions configure a SignaturePad.
type SignaturePadOptions struct {
	// Height is the drawing area's height; zero is 160. The pad fills its parent's width.
	Height float32
	// Label names the pad; empty uses "Signature".
	Label string
}

// SignaturePath writes strokes as SVG path data: "M x y L x y …" per stroke.
func SignaturePath(strokes [][]SignaturePoint) string {
	var b strings.Builder
	num := func(v float32) string { return strconv.FormatFloat(float64(v), 'f', -1, 32) }
	for _, st := range strokes {
		for i, p := range st {
			if b.Len() > 0 {
				b.WriteByte(' ')
			}
			if i == 0 {
				b.WriteString("M ")
			} else {
				b.WriteString("L ")
			}
			b.WriteString(num(p.X) + " " + num(p.Y))
		}
	}
	return b.String()
}

// SignaturePad records pointer strokes into strokes; OnChange hears a finished stroke or a clear.
func SignaturePad(strokes *ui.Signal[[][]SignaturePoint], opts SignaturePadOptions) ui.Element {
	if strokes == nil {
		panic("mujica: SignaturePad needs strokes")
	}
	if !(opts.Height >= 0) || math.IsInf(float64(opts.Height), 1) {
		panic("mujica: SignaturePad Height must be finite and >= 0")
	}
	k, u, size := core.Tokens(), core.Density().Unit(), core.FontSize(theme.CaptionSize)
	hint, blank := core.Msg("signature_pad.hint"), core.Msg("signature_pad.empty")
	empty := func() bool { return len(strokes.Get()) == 0 }
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(u*2))
	return root.Children(func() {
		pad := ui.Box().Focusable().Role(ui.RoleImage).Label(cmp.Or(opts.Label, core.Msg("signature_pad.label"))).Description(hint).
			Style(s.Width(s.Fill), s.Height(cmp.Or(opts.Height, 160)), s.Radius(theme.CardRadius), s.Overflow(s.Clip), s.Background(k.Surface),
				s.BorderWidth(theme.BorderWidth), s.BorderColor(k.ControlBorder), s.Cursor(s.CursorCrosshair))
		active := false
		pad.OnPointer(func(ev ui.PointerEvent) {
			all, pt := strokes.Peek(), SignaturePoint{ev.X, ev.Y}
			switch {
			case ev.Kind == ui.PointerPress && ev.Button == 0:
				active = true
				strokes.Set(append(slices.Clone(all), []SignaturePoint{pt}))
			case ev.Kind == ui.PointerMove && active && len(all) > 0:
				last := all[len(all)-1]
				if q := last[len(last)-1]; math.Hypot(float64(pt.X-q.X), float64(pt.Y-q.Y)) >= 1 {
					all = slices.Clone(all)
					all[len(all)-1] = append(slices.Clone(last), pt)
					strokes.Set(all)
				}
			case (ev.Kind == ui.PointerRelease || ev.Kind == ui.PointerCancel) && active:
				active = false
				slog.Debug("mujica: signature_pad stroke", "strokes", len(all))
				root.SetChanged()
			}
		})
		clear := func() {
			if len(strokes.Peek()) > 0 {
				strokes.Set(nil)
				slog.Debug("mujica: signature_pad clear")
				root.SetChanged()
			}
		}
		pad.OnShortcut(0, ui.KeyDelete, clear).OnShortcut(0, ui.KeyBackspace, clear)
		pad.Draw(func(p *ui.Painter, r ui.Rect) { signaturePadPaint(p, r, strokes.Peek(), blank, size, k) })
		ui.Effect(func() {
			strokes.Get()
			pad.Repaint()
		})
		ui.Row().Children(func() {
			Button(core.Msg("signature_pad.clear"), func() {
				// The button turns off with the last stroke and would drop the focus.
				pad.Focus()
				clear()
			}, ButtonOptions{Variant: func() ButtonVariant { return Ghost }, Icon: func() *ui.SVG { return icons.Must("trash-2") }}).Disabled(empty)
		})
	})
}

// signaturePadPaint draws the signing line and the strokes, or blank while there are none.
func signaturePadPaint(p *ui.Painter, r ui.Rect, strokes [][]SignaturePoint, blank string, size float32, k theme.Tokens) {
	line := r.Y + r.H - 28
	p.Fill(ui.Rect{X: r.X + 16, Y: line, W: r.W - 32, H: 1}, k.Border, 0)
	p.Text(p.ShapeText("×", s.FontSize(size), 0), r.X+16, line+4, k.TextMuted)
	if len(strokes) == 0 {
		text := p.ShapeText(blank, s.FontSize(size), 0)
		p.Text(text, r.X+(r.W-text.Width)/2, r.Y+r.H/2-size, k.TextMuted)
	}
	for _, st := range strokes {
		var path ui.Path
		for i, q := range st {
			if i == 0 {
				path.MoveTo(r.X+q.X, r.Y+q.Y)
			} else {
				path.LineTo(r.X+q.X, r.Y+q.Y)
			}
		}
		if len(st) == 1 {
			path.Circle(r.X+st[0].X, r.Y+st[0].Y, 1)
		}
		p.StrokePath(&path, 2, k.Text)
	}
}
