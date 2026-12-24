package layout

import (
	"bytes"
	"image"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

// pixels are those of r in tt's window.
func pixels(tt *ui.Tester, r ui.Rect) []byte {
	img, b := tt.Image(), []byte{}
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		from := img.PixOffset(int(r.X), y)
		b = append(b, img.Pix[from:from+4*int(r.W)]...)
	}
	return b
}

// TestStatusBarRepaintsItems changes the fill of a bar and the tone of a text, and nothing else.
func TestStatusBarRepaintsItems(t *testing.T) {
	sync := StatusItem{ID: "sync", Text: "Syncing", ShowProgress: true, Progress: 0.1}
	lint := StatusItem{ID: "lint", Text: "2 warnings"}
	list := ui.NewSignalFunc([]StatusItem{sync, lint}, nil)
	tt, _ := statusBarTester(t, StatusBarOptions{Left: list.Get}, 500, 100)
	bar, _ := tt.AccessByRole(ui.RoleProgress, "Syncing")
	end := image.Pt(int(bar.Bounds.X+bar.Bounds.W)-4, int(bar.Bounds.Y)+2)
	text, _ := tt.Find("2 warnings")
	empty, plain := tt.Image().RGBAAt(end.X, end.Y), pixels(tt, text)

	sync.Progress = 1
	list.Set([]StatusItem{sync, lint})
	tt.Frame()
	if tt.Image().RGBAAt(end.X, end.Y) == empty {
		t.Errorf("the end of the bar stayed %v as its progress went to 1", empty)
	}
	if !bytes.Equal(pixels(tt, text), plain) {
		t.Error("the text beside it changed")
	}
	lint.Tone = StatusItemDanger
	list.Set([]StatusItem{sync, lint})
	tt.Frame()
	if bytes.Equal(pixels(tt, text), plain) {
		t.Error("the text kept its color as its tone changed")
	}
}

// TestStatusBarListStaysClosed widens a bar whose list of hidden items is open, and narrows it again.
func TestStatusBarListStaysClosed(t *testing.T) {
	tt, _ := statusBarTester(t, statusBarSample(), 330, 300)
	tt.Frame()
	must(t, tt.Click("3 more items"))
	if !tt.HasText("UTF-8") {
		t.Fatal("the button did not open the hidden items")
	}
	tt.Resize(800, 300)
	tt.Frame()
	if tt.HasText("3 more items") {
		t.Fatal("the wide bar still folds")
	}
	tt.Resize(330, 300)
	tt.Frame()
	if !tt.HasText("3 more items") || tt.HasText("UTF-8") {
		t.Fatalf("the list opened by itself: %q", tt.Texts())
	}
}

// TestStatusBarRejectsBadProgress refuses NaN at once, and a bad value later.
func TestStatusBarRejectsBadProgress(t *testing.T) {
	const want = "mujica: StatusItem Progress must be within 0 and 1"
	item := StatusItem{ID: "p", Text: "p", ShowProgress: true, Progress: float32(math.NaN())}
	refuses(t, want, func() { StatusBar(StatusBarOptions{Left: items(item)}) })
	list := ui.NewSignalFunc([]StatusItem{{ID: "p", Text: "p"}}, nil)
	statusBarTester(t, StatusBarOptions{Left: list.Get}, 400, 100)
	panics(t, want, func() { list.Set([]StatusItem{item}) })
}
