package display

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestBadgeText(t *testing.T) {
	for _, tc := range []struct {
		text        string
		count, max  int
		shown, full string
	}{
		{"", 7, 0, "7", "7"},
		{"", 99, 0, "99", "99"},
		{"", 100, 0, "99+", "100"},
		{"", 12, 9, "9+", "12"},
		{"", 0, 0, "", ""},
		{"New", 5, 0, "New", "New"},
	} {
		if got := badgeText(tc.text, tc.count, tc.max); got != (badgeValue{tc.shown, tc.full}) {
			t.Errorf("%+v: %+v", tc, got)
		}
	}
}

func TestBadgeReadsFullValue(t *testing.T) {
	tt := open(t, 300, 100, func() { Badge(BadgeOptions{Count: fixed(1204), Label: "Unread"}, nil) })
	tt.Frame()
	if !tt.HasText("99+") {
		t.Fatalf("texts %v", tt.Texts())
	}
	if _, ok := tt.Find("Unread 1204"); !ok {
		t.Fatal("full value not read")
	}
}

func TestBadgeFollowsCount(t *testing.T) {
	n := ui.NewSignal(3)
	var e ui.Element
	tt := open(t, 300, 100, func() {
		ui.Row().Style(s.Align(s.Start)).Children(func() { e = Badge(BadgeOptions{Count: n.Get, Label: "Unread"}, nil) })
	})
	n.Set(4)
	tt.Frame()
	if _, ok := tt.Find("Unread 4"); !ok || !tt.HasExactText("4") {
		t.Fatalf("texts %v", tt.Texts())
	}
	n.Set(0)
	tt.Frame()
	if r := e.LayoutBounds(); r.W != 0 || r.H != 0 {
		t.Fatalf("an empty badge takes %v", r)
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, "Unread "); ok {
		t.Fatal("an empty badge is read")
	}
}

func TestBadgeFollowsText(t *testing.T) {
	text := ui.NewSignal("Draft")
	tt := open(t, 300, 100, func() { Badge(BadgeOptions{Text: text.Get, Count: fixed(5)}, nil) })
	for _, step := range [][2]string{{"Live", "Live"}, {"", "5"}} {
		text.Set(step[0])
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleStatus, step[1]); !ok || !tt.HasExactText(step[1]) || tt.HasText("Draft") {
			t.Fatalf("text %q: %v", step[0], tt.Texts())
		}
	}
}

func TestBadgeCornerPosition(t *testing.T) {
	for _, tc := range []struct {
		pos         BadgePosition
		right, down bool
	}{{BadgeTopRight, true, false}, {BadgeTopLeft, false, false}, {BadgeBottomRight, true, true}, {BadgeBottomLeft, false, true}} {
		var box ui.Element
		tt := open(t, 300, 300, func() {
			ui.Column().Style(s.Padding(40)).Children(func() {
				Badge(BadgeOptions{Count: fixed(3), Position: tc.pos}, func() { box = ui.Box().Style(s.Size(60, 60)) })
			})
		})
		tt.Frame()
		r, ok := tt.Find("3")
		if !ok {
			t.Fatalf("%v: badge missing", tc.pos)
		}
		host := box.LayoutBounds()
		if host.W != 60 || host.H != 60 {
			t.Fatalf("%v: content %v", tc.pos, host)
		}
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		wantX, wantY := host.X, host.Y
		if tc.right {
			wantX += host.W
		}
		if tc.down {
			wantY += host.H
		}
		if d := cx - wantX; d < -2 || d > 2 {
			t.Errorf("%v: x %v, want %v", tc.pos, cx, wantX)
		}
		if d := cy - wantY; d < -2 || d > 2 {
			t.Errorf("%v: y %v, want %v", tc.pos, cy, wantY)
		}
	}
}

func TestBadgeBadOptionsPanic(t *testing.T) {
	const negative, content = "mujica: Badge Count and Max must not be negative", "mujica: Badge needs content exactly when Position is not BadgeInline"
	panics(t, negative, func() { Badge(BadgeOptions{Count: fixed(-1)}, nil) })
	panics(t, negative, func() { Badge(BadgeOptions{Count: fixed(1), Max: -1}, nil) })
	panics(t, content, func() { Badge(BadgeOptions{Count: fixed(1), Position: BadgeTopRight}, nil) })
	panics(t, content, func() { Badge(BadgeOptions{Count: fixed(1)}, func() {}) })
	panics(t, "mujica: unknown BadgeTone 42", func() { Badge(BadgeOptions{Count: fixed(1), Tone: BadgeTone(42)}, nil) })
}

func TestBadgeLaterBadCountPanics(t *testing.T) {
	n := ui.NewSignal(3)
	tt := open(t, 300, 100, func() { Badge(BadgeOptions{Count: n.Get}, nil) })
	panicsLater(t, tt, "mujica: Badge Count and Max must not be negative", func() { n.Set(-1) })
	n.Set(4)
	tt.Frame()
	if !tt.HasExactText("4") {
		t.Fatalf("a good count after the bad one: %v", tt.Texts())
	}
}

func TestBadgeSnapshot(t *testing.T) {
	snapshot(t, "badge", 460, 100, func() {
		ui.Row().Style(s.Padding(24), s.Gap(14), s.Align(s.Center)).Children(func() {
			Badge(BadgeOptions{Count: fixed(7)}, nil)
			Badge(BadgeOptions{Count: fixed(250)}, nil)
			Badge(BadgeOptions{Text: fixed("Draft"), Tone: BadgeNeutral}, nil)
			Badge(BadgeOptions{Text: fixed("Live"), Tone: BadgeSuccess}, nil)
			Badge(BadgeOptions{Text: fixed("Late"), Tone: BadgeWarning}, nil)
			Badge(BadgeOptions{Text: fixed("Info"), Tone: BadgeInfo}, nil)
			Badge(BadgeOptions{Count: fixed(3), Tone: BadgeDanger, Position: BadgeTopRight}, func() {
				Avatar("Sakiko Togawa", AvatarOptions{})
			})
		})
	})
}

func TestBadgeTextScale(t *testing.T) {
	var w [2]float32
	for i, scale := range []float32{1, 2} {
		var e ui.Element
		tt := open(t, 400, 200, func() {
			ui.Row().Style(s.Align(s.Start)).Children(func() { e = Badge(BadgeOptions{Text: fixed("Draft")}, nil) })
		})
		tt.SetPreferences(ui.Preferences{TextScale: scale})
		tt.Frame()
		w[i] = e.LayoutBounds().W
	}
	if w[0] <= 0 || w[1] < w[0]*1.5 {
		t.Fatalf("width %v at 2x, %v at 1x", w[1], w[0])
	}
}
