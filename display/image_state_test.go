package display

import (
	"errors"
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func TestImageErrorTextNeedsRoom(t *testing.T) {
	for _, tc := range []struct {
		w    float32
		text bool
	}{{200, true}, {80, false}} {
		tt := open(t, 300, 200, func() {
			Image(noImage, ImageOptions{Width: tc.w, Height: 60, Err: fixed(errors.New("404"))})
		})
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleGroup, "Image failed to load"); !ok {
			t.Errorf("width %v: the box is not named", tc.w)
		}
		// Texts lists a name that shows as text once, so look for the text itself.
		if _, got := tt.AccessByRole(ui.RoleText, "Image failed to load"); got != tc.text {
			t.Errorf("width %v: error text shown %v, want %v (%v)", tc.w, got, tc.text, tt.Texts())
		}
	}
}

// TestImageFollowsState goes through every state of one Image.
func TestImageFollowsState(t *testing.T) {
	src, loading, failure := ui.NewSignal[ui.ImageSource](nil), ui.NewSignal(false), ui.NewSignal[error](nil)
	var e ui.Element
	tt := open(t, 300, 200, func() {
		e = Image(src, ImageOptions{Alt: "Hall", Loading: loading.Get, Err: failure.Get})
	})
	states := []struct {
		role ui.AccessRole
		name string
	}{{ui.RoleImage, "No image"}, {ui.RoleImage, "Loading image"}, {ui.RoleGroup, "Image failed to load"}, {ui.RoleImage, "Hall"}}
	only := func(want string) {
		t.Helper()
		tt.Frame()
		var got []string
		for _, st := range states {
			if info, ok := tt.AccessByRole(st.role, st.name); ok {
				got = append(got, st.name)
				if st.name != "Hall" && !strings.Contains(info.Description, "Hall") {
					t.Errorf("%s does not tell of what: %q", st.name, info.Description)
				}
			}
		}
		if !slices.Equal(got, []string{want}) {
			t.Errorf("reads %q, want %q", got, want)
		}
	}
	only("No image")
	loading.Set(true)
	only("Loading image")
	failure.Set(errors.New("404"))
	only("Image failed to load")
	failure.Set(errors.New("timeout"))
	tt.Frame()
	if info, _ := tt.AccessByRole(ui.RoleButton, "Retry"); info.Description != "timeout" {
		t.Errorf("the retry button reads %q, want the new error", info.Description)
	}
	if info, _ := tt.AccessByRole(ui.RoleGroup, "Image failed to load"); !strings.Contains(info.Description, "timeout") {
		t.Errorf("a new error is not read: %q", info.Description)
	}
	failure.Set(nil)
	loading.Set(false)
	src.Set(imageTestBitmap())
	only("Hall")
	if box := e.LayoutBounds(); box.W != 2*box.H {
		t.Errorf("box %v of a new picture twice as wide as high", box)
	}
	src.Set((*ui.Bitmap)(nil))
	only("No image")
}

// imageStateBoxes returns the box of loaded, loading and error states.
func imageStateBoxes(t *testing.T, opts ImageOptions, parent func(fn func())) []ui.Rect {
	t.Helper()
	bmp := imageTestBitmap()
	var got []ui.Rect
	for _, state := range []ImageOptions{{}, {Loading: fixed(true)}, {Err: fixed(errors.New("x"))}} {
		o := opts
		o.Loading, o.Err = state.Loading, state.Err
		var e ui.Element
		tt := open(t, 400, 400, func() { parent(func() { e = Image(bmp, o) }) })
		tt.Frame()
		got = append(got, e.LayoutBounds())
	}
	return got
}

func TestImageStatesShareBoxInColumn(t *testing.T) {
	got := imageStateBoxes(t, ImageOptions{}, func(fn func()) { ui.Column().Style(s.Width(200)).Children(fn) })
	if got[0].W != 200 || got[0].H != 100 || got[1] != got[0] || got[2] != got[0] {
		t.Fatalf("loaded, loading, error boxes %v", got)
	}
}

func TestImageStatesShareBoxInSizedParent(t *testing.T) {
	got := imageStateBoxes(t, ImageOptions{}, func(fn func()) { ui.Column().Style(s.Size(120, 60)).Children(fn) })
	if got[0].W != 120 || got[1] != got[0] || got[2] != got[0] {
		t.Fatalf("loaded, loading, error boxes %v", got)
	}
}

func TestImageStatesShareExplicitSize(t *testing.T) {
	got := imageStateBoxes(t, ImageOptions{Width: 120, Height: 60}, func(fn func()) { ui.Column().Style(s.Width(300)).Children(fn) })
	if got[0].W != 120 || got[0].H != 60 || got[1] != got[0] || got[2] != got[0] {
		t.Fatalf("loaded, loading, error boxes %v", got)
	}
}

// TestImageStatesShareBoxInNarrowRow shrinks the picture below its own size.
func TestImageStatesShareBoxInNarrowRow(t *testing.T) {
	got := imageStateBoxes(t, ImageOptions{}, func(fn func()) { ui.Row().Style(s.Width(40), s.Align(s.Start)).Children(fn) })
	if got[0].W != 40 || got[0].H != 20 || got[1] != got[0] || got[2] != got[0] {
		t.Fatalf("loaded, loading, error boxes %v", got)
	}
}

// TestImageBoxes holds the sizes v0.8.3 gave an 80×40 picture and no picture.
func TestImageBoxes(t *testing.T) {
	start := s.Align(s.Start)
	for _, tc := range []struct {
		name          string
		row           bool
		parent        s.Attr
		width, height float32
		pic, none     ui.Size
	}{
		{"column", false, s.Width(200), 0, 0, ui.Size{Width: 200, Height: 100}, ui.Size{Width: 200, Height: 150}},
		{"column, height", false, s.Width(200), 0, 60, ui.Size{Width: 200, Height: 60}, ui.Size{Width: 200, Height: 60}},
		{"column, width", false, s.Width(200), 100, 0, ui.Size{Width: 100, Height: 50}, ui.Size{Width: 100, Height: 75}},
		{"start", false, s.Of(s.Width(200), start), 0, 0, ui.Size{Width: 80, Height: 40}, ui.Size{Width: 160, Height: 120}},
		{"start, height", false, s.Of(s.Width(200), start), 0, 60, ui.Size{Width: 80, Height: 60}, ui.Size{Width: 160, Height: 60}},
		{"narrow", false, s.Of(s.Width(40), start), 0, 0, ui.Size{Width: 40, Height: 20}, ui.Size{Width: 40, Height: 30}},
		{"narrow, height", false, s.Of(s.Width(40), start), 0, 60, ui.Size{Width: 40, Height: 60}, ui.Size{Width: 40, Height: 60}},
		{"narrow, width", false, s.Of(s.Width(40), start), 100, 0, ui.Size{Width: 100, Height: 50}, ui.Size{Width: 100, Height: 75}},
		{"sized", false, s.Size(120, 60), 0, 0, ui.Size{Width: 120, Height: 60}, ui.Size{Width: 120, Height: 90}},
		{"row", true, s.Size(200, 90), 0, 0, ui.Size{Width: 80, Height: 40}, ui.Size{Width: 160, Height: 120}},
		{"row, height", true, s.Of(s.Width(200), start), 0, 60, ui.Size{Width: 80, Height: 60}, ui.Size{Width: 160, Height: 60}},
		{"narrow row", true, s.Of(s.Width(40), start), 0, 0, ui.Size{Width: 40, Height: 20}, ui.Size{Width: 40, Height: 30}},
		{"narrow row, height", true, s.Of(s.Width(40), start), 0, 60, ui.Size{Width: 40, Height: 60}, ui.Size{Width: 40, Height: 60}},
		{"narrow row, width", true, s.Of(s.Width(40), start), 100, 0, ui.Size{Width: 100, Height: 50}, ui.Size{Width: 100, Height: 75}},
		{"narrow row, both", true, s.Of(s.Width(40), start), 100, 30, ui.Size{Width: 100, Height: 30}, ui.Size{Width: 100, Height: 30}},
	} {
		for src, want := range map[*ui.Bitmap]ui.Size{imageTestBitmap(): tc.pic, noImage: tc.none} {
			var e ui.Element
			tt := open(t, 400, 400, func() {
				parent := ui.Column()
				if tc.row {
					parent = ui.Row()
				}
				parent.Style(tc.parent).Children(func() { e = Image(src, ImageOptions{Width: tc.width, Height: tc.height}) })
			})
			tt.Frame()
			if r := e.LayoutBounds(); r.W != want.Width || r.H != want.Height {
				t.Errorf("%s, picture %v: %vx%v, want %vx%v", tc.name, src != nil, r.W, r.H, want.Width, want.Height)
			}
		}
	}
}

func TestImageRetryUnclippedInSmallBox(t *testing.T) {
	retries := 0
	var e ui.Element
	tt := snaptest.Open(t, 300, 200, core.Settings{Mode: core.Light}, ui.TesterOptions{ReduceMotion: true}, func() {
		ui.Row().Style(s.Padding(40), s.Align(s.Start)).Children(func() {
			ui.Row().Style(s.Width(40), s.Align(s.Start)).Children(func() {
				e = Image(imageTestBitmap(), ImageOptions{Err: fixed(errors.New("timeout")), OnRetry: func() { retries++ }})
			})
		})
	})
	tt.Frame()
	box := e.LayoutBounds()
	if box.W != 40 || box.H != 20 {
		t.Fatalf("box %v", box)
	}
	r, ok := tt.Find("Retry")
	if !ok || r.W != 28 || r.H != 28 {
		t.Fatalf("retry bounds %v", r)
	}
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if retries != 1 {
		t.Fatalf("retries %d, want 1", retries)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Retry") {
		t.Fatal("retry not focused")
	}
	img, want := tt.Image(), theme.Light().Focus
	x := int(r.X + r.W/2)
	for _, y := range []float32{r.Y - theme.FocusGap - theme.FocusWidth/2, r.Y + r.H + theme.FocusGap + theme.FocusWidth/2} {
		if c := img.RGBAAt(x, int(y)); c.R != want.R || c.G != want.G || c.B != want.B || c.A != want.A {
			t.Errorf("ring at %v is %v, want %v", y, c, want)
		}
	}
	if r.Y-theme.FocusGap >= box.Y || r.Y+r.H+theme.FocusGap <= box.Y+box.H {
		t.Fatalf("ring rows not outside box %v (retry %v)", box, r)
	}
}
