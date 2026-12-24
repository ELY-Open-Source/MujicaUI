package code

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type hexProbe struct {
	data     []byte
	s        *ui.Signal[HexViewerState]
	disabled bool
	changed  int
}

func (p *hexProbe) view() {
	if p.s == nil {
		p.s = ui.NewSignal(HexViewerState{})
	}
	HexViewer(p.data, p.s).OnChange(func() { p.changed++ }).Disabled(p.disabled).Style(s.Height(300))
}

func TestHexViewerColumns(t *testing.T) {
	p := &hexProbe{data: []byte("Court seal\x00\x01 ledger of the realm")}
	tt := open(t, 760, 320, p.view)
	for _, s := range []string{"00000000", "00000010", "43 6f 75 72 74 20 73 65 61 6c 00 01 20 6c 65 64", "Court seal.. led"} {
		if !tt.HasText(s) {
			t.Fatalf("missing %q in %q", s, tt.Texts())
		}
	}
}

func TestHexViewerKeysSelectAndCopy(t *testing.T) {
	p := &hexProbe{data: []byte("0123456789abcdefGHIJ")}
	tt := open(t, 760, 320, p.view)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Key(ui.Shift, ui.KeyRight)
	tt.Key(ui.Shift, ui.KeyRight)
	if a, b := p.s.Peek().Selection(); a != 1 || b != 4 {
		t.Fatalf("selection %d..%d", a, b)
	}
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != "31 32 33" {
		t.Fatalf("copied %q", tt.Clipboard())
	}
	tt.Key(0, ui.KeyDown)
	if p.s.Peek().Cursor != 19 || p.s.Peek().Anchor != 19 {
		t.Fatalf("Down clamped to %d", p.s.Peek().Cursor)
	}
	tt.Key(0, ui.KeyHome)
	if p.s.Peek().Cursor != 16 {
		t.Fatalf("Home gave %d", p.s.Peek().Cursor)
	}
}

func TestHexViewerClickSyncsColumns(t *testing.T) {
	p := &hexProbe{data: []byte("0123456789abcdef")}
	tt := open(t, 760, 320, p.view)
	r, _ := tt.Find("0123456789abcdef")
	cw := r.W / 16
	tt.ClickAt(ui.Point{X: r.X + cw*5.5, Y: r.Y + r.H/2})
	if p.s.Peek().Cursor != 5 || p.changed != 1 {
		t.Fatalf("ASCII click chose %d", p.s.Peek().Cursor)
	}
	h, _ := tt.Find("30 31 32 33 34 35 36 37 38 39 61 62 63 64 65 66")
	tt.ClickAt(ui.Point{X: h.X + cw*3*9 + cw, Y: h.Y + h.H/2})
	if p.s.Peek().Cursor != 9 {
		t.Fatalf("hex click chose %d", p.s.Peek().Cursor)
	}
}

func TestHexViewerLargeIsVirtual(t *testing.T) {
	p := &hexProbe{data: make([]byte, 1_600_000)}
	tt := open(t, 760, 320, p.view)
	rows := 0
	for _, s := range tt.Texts() {
		if len(s) == 8 && strings.Trim(s, "0123456789abcdef") == "" {
			rows++
		}
	}
	if rows == 0 || rows > 40 {
		t.Fatalf("built %d of 100000 rows", rows)
	}
}

func TestHexViewerDisabledAndBadCursor(t *testing.T) {
	p := &hexProbe{data: []byte("abc"), disabled: true}
	tt := open(t, 760, 320, p.view)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if p.s.Peek().Cursor != 0 {
		t.Fatal("disabled viewer moved")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("cursor outside data did not panic")
		}
	}()
	open(t, 760, 320, (&hexProbe{data: []byte("a"), s: ui.NewSignal(HexViewerState{Cursor: 4})}).view)
}

func TestHexViewerFollowsOutside(t *testing.T) {
	p := &hexProbe{data: []byte("0123456789abcdef")}
	tt := open(t, 760, 320, p.view)
	p.s.Set(HexViewerState{Cursor: 3, Anchor: 1})
	tt.Frame()
	info, ok := tt.AccessNamed("Hex view")
	if !ok || !strings.Contains(info.Description, "3") || p.changed != 0 {
		t.Fatalf("access %+v changed %d", info, p.changed)
	}
}

func TestHexViewerSnapshot(t *testing.T) {
	snapshot(t, "hex_viewer", 720, 170, func() {
		state := ui.NewSignal(HexViewerState{Cursor: 9, Anchor: 6})
		ui.Column().Style(s.Padding(12)).Children(func() {
			HexViewer([]byte("MUJICA\x00\x01court ledger\nseal: 42\xff\xfe"), state).Style(s.Height(146))
		})
	})
}
