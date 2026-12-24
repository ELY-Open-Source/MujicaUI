package input

import (
	"math"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// qrCodeShows compares every module of a 116 DIP code at the window's corner with the encoding of text.
func qrCodeShows(t *testing.T, tt *ui.Tester, when, text string, level QRLevel) {
	t.Helper()
	m, err := EncodeQR([]byte(text), level)
	if err != nil {
		t.Fatal(err)
	}
	// 21 modules plus 8 of quiet zone in 116 DIPs: 4 DIPs each.
	if m.Size() != 21 {
		t.Fatalf("%q has %d modules a side, want 21", text, m.Size())
	}
	img := tt.Image()
	for y, row := range m.Modules {
		for x, on := range row {
			want := theme.Light().Surface
			if on {
				want = theme.Light().Text
			}
			if got := img.RGBAAt((x+4)*4+2, (y+4)*4+2); got.R != want.R || got.G != want.G || got.B != want.B {
				t.Fatalf("%s: module (%d,%d) is %v, want %v", when, x, y, got, want)
			}
		}
	}
}

func TestQRCodeDrawsModulesAndFollows(t *testing.T) {
	text, level, size := ui.NewSignal("HELLO"), ui.NewSignal(QRLow), ui.NewSignal(float32(116))
	tt := snaptest.Open(t, 300, 300, core.Settings{Mode: core.Dark}, ui.TesterOptions{}, func() {
		ui.Row().Style(s.Align(s.Start)).Children(func() { QRCode(text, QRCodeOptions{Level: level.Get, Size: size.Get}) })
	})
	if got := access(t, tt, "QR code"); got.Bounds.W != 116 || got.Bounds.H != 116 || got.Role != ui.RoleImage {
		t.Fatalf("size %v, role %v", got.Bounds, got.Role)
	}
	qrCodeShows(t, tt, "at first", "HELLO", QRLow)
	text.Set("WORLD")
	tt.Frame()
	qrCodeShows(t, tt, "another text", "WORLD", QRLow)
	level.Set(QRHigh)
	tt.Frame()
	qrCodeShows(t, tt, "another level", "WORLD", QRHigh)
	size.Set(0)
	if tt.Frame(); access(t, tt, "QR code").Bounds.W != 160 {
		t.Fatalf("size 0 is %v, want 160", access(t, tt, "QR code").Bounds)
	}
}

func TestQRCodeTooLong(t *testing.T) {
	text := ui.NewSignal(strings.Repeat("x", 1300))
	tt := open(t, 300, 300, func() { QRCode(text, QRCodeOptions{Level: fixed(QRHigh)}) })
	if !tt.HasText("Text too long for a QR code") {
		t.Fatalf("texts %q", tt.Texts())
	}
	if got := access(t, tt, "QR code").Description; got != "mujica: 1300 bytes do not fit a QR code at level H" {
		t.Fatalf("description %q", got)
	}
	text.Set("short")
	if tt.Frame(); tt.HasText("Text too long for a QR code") || access(t, tt, "QR code").Description != "" {
		t.Fatalf("the error stays: %q", tt.Texts())
	}
}

func TestQRCodeRejectsBadOptions(t *testing.T) {
	const badSize = "mujica: QRCode Size must be finite and >= 0"
	inf := float32(math.Inf(1))
	for name, tc := range map[string]struct {
		o    QRCodeOptions
		want string
	}{
		"level":    {QRCodeOptions{Level: fixed(QRLevel(9))}, "mujica: unknown QRLevel 9"},
		"size":     {QRCodeOptions{Size: fixed(float32(-1))}, badSize},
		"infinite": {QRCodeOptions{Size: fixed(inf)}, badSize},
	} {
		t.Run(name, func(t *testing.T) { panics(t, tc.want, func() { QRCode("x", tc.o) }) })
	}
	panics(t, "mujica: QRCode requires non-nil text", func() { QRCode((func() string)(nil), QRCodeOptions{}) })
	level, size := ui.NewSignal(QRLow), ui.NewSignal(float32(100))
	show := func() *ui.Tester {
		return open(t, 200, 200, func() { QRCode("x", QRCodeOptions{Level: level.Get, Size: size.Get}) })
	}
	panicsLater(t, show(), "mujica: unknown QRLevel 7", func() { level.Set(7) })
	level.Set(QRLow)
	panicsLater(t, show(), badSize, func() { size.Set(-1) })
}

func TestQRCodeSnapshot(t *testing.T) {
	snapshot(t, "qr_code", 420, 200, func() {
		ui.Row().Style(s.Padding(16), s.Gap(16)).Children(func() {
			QRCode("https://example.com/mujica", QRCodeOptions{})
			QRCode("MujicaUI", QRCodeOptions{Level: fixed(QRHigh), Size: fixed(float32(100))})
			QRCode(strings.Repeat("x", 1300), QRCodeOptions{Level: fixed(QRHigh), Size: fixed(float32(100))})
		})
	})
}
