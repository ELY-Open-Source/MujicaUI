package input

import (
	"cmp"
	"log/slog"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// QRCodeOptions configure a QRCode.
type QRCodeOptions struct {
	// Level follows; nil is QRMedium.
	Level func() QRLevel
	// Size follows: the side in DIPs with the quiet zone; nil or zero is 160.
	Size func() float32
	// Label names the code for assistive technology; empty uses "QR code".
	Label string
}

// qrCodeInput is what an encoding depends on.
type qrCodeInput struct {
	text  string
	level QRLevel
}

type qrCodeResult struct {
	level QRLevel
	m     QRMatrix
	err   error
}

// QRCode draws text as a QR code, encoded offline; too long a text shows an error.
func QRCode[T ui.StringValue](text T, opts QRCodeOptions) ui.Element {
	if core.IsNil(text) {
		panic("mujica: QRCode requires non-nil text")
	}
	read, level, side := core.Str(text), optional(opts.Level), optional(opts.Size)
	size := ui.NewMemo(func() float32 {
		v := side()
		if !(v >= 0) || math.IsInf(float64(v), 1) {
			panic("mujica: QRCode Size must be finite and >= 0")
		}
		return cmp.Or(v, 160)
	})
	in := ui.NewMemo(func() qrCodeInput { return qrCodeInput{read(), level()} })
	code := ui.NewMemoFunc(func() qrCodeResult {
		v := in.Get()
		m, err := EncodeQR([]byte(v.text), v.level)
		return qrCodeResult{v.level, m, err}
	}, nil)
	ui.WatchFunc(code.Get, func(v, _ qrCodeResult) {
		slog.Debug("mujica: qr_code encoded", "version", v.m.Version, "level", v.level, "err", v.err)
	}, nil)
	failed := func() bool { return code.Get().err != nil }
	k := core.Tokens()
	e := ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true),
		s.When(failed, s.Align(s.Center), s.Justify(s.Center), s.Padding(core.Density().Unit()*2), s.Background(k.Surface),
			s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Danger), s.Radius(theme.CardRadius))).
		Role(ui.RoleImage).Label(cmp.Or(opts.Label, core.Msg("qr_code.label"))).
		Description(func() string {
			if err := code.Get().err; err != nil {
				return err.Error()
			}
			return ""
		})
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		if v := code.Peek(); v.err == nil {
			qrCodePaint(p, r, v.m)
		}
	})
	ui.Effect(func() {
		code.Get()
		e.Repaint()
	})
	return e.Children(func() {
		ui.Show(failed, func() {
			ui.Text(core.Msg("qr_code.too_long")).Style(s.TextColor(k.Danger), s.FontSize(core.FontSize(theme.CaptionSize)), s.TextAlign(s.Center))
		})
	})
}

// qrCodePaint fills r with the symbol and its quiet zone, on whole device pixels.
func qrCodePaint(p *ui.Painter, r ui.Rect, m QRMatrix) {
	// Scanners need dark modules on a light field, in either theme.
	light, dark := theme.Light().Surface, theme.Light().Text
	n := m.Size() + 8
	scale := p.Scale()
	mod := float32(math.Floor(float64(r.W*scale)/float64(n))) / scale
	if mod <= 0 {
		return
	}
	ox := float32(math.Round(float64((r.X+(r.W-mod*float32(n))/2)*scale))) / scale
	oy := float32(math.Round(float64((r.Y+(r.H-mod*float32(n))/2)*scale))) / scale
	p.Fill(r, light, theme.ControlRadius)
	for y, row := range m.Modules {
		for x, on := range row {
			if on {
				p.Fill(ui.Rect{X: ox + float32(x+4)*mod, Y: oy + float32(y+4)*mod, W: mod, H: mod}, dark, 0)
			}
		}
	}
}
