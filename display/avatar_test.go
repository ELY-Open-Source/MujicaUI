package display

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestAvatarInitials(t *testing.T) {
	for name, want := range map[string]string{
		"Sakiko Togawa":        "ST",
		"uika":                 "U",
		"Anon Chihaya Mortis":  "AM",
		"  ":                   "",
		"张伟":                   "张",
		"mutsumi (wakaba) 若叶睦": "M若",
	} {
		if got := avatarInitials(name); got != want {
			t.Errorf("%q: %q, want %q", name, got, want)
		}
	}
}

func TestAvatarFallbacks(t *testing.T) {
	var e ui.Element
	tt := open(t, 300, 100, func() {
		ui.Row().Style(s.Align(s.Start)).Children(func() {
			e = Avatar("Sakiko Togawa", AvatarOptions{Size: 48})
			Avatar("", AvatarOptions{})
			Avatar("Photo Person", AvatarOptions{Image: fixed(imageTestBitmap())})
		})
	})
	tt.Frame()
	if size := e.LayoutBounds(); size.W != 48 || size.H != 48 {
		t.Fatalf("size %v", size)
	}
	if !tt.HasText("ST") {
		t.Fatal("initials missing")
	}
	if _, ok := tt.Find("Unnamed"); !ok {
		t.Fatal("unnamed avatar not labeled")
	}
	if _, ok := tt.Find("Photo Person"); !ok {
		t.Fatal("image avatar not labeled")
	}
	if tt.HasText("PP") {
		t.Fatal("initials shown over image")
	}
}

func TestAvatarFollowsSignals(t *testing.T) {
	name, photo := ui.NewSignal("Sakiko Togawa"), ui.NewSignal[*ui.Bitmap](nil)
	tt := open(t, 300, 100, func() { Avatar(name, AvatarOptions{Image: photo.Get}) })
	name.Set("Uika Misumi")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleImage, "Uika Misumi"); !ok || !tt.HasExactText("UM") {
		t.Fatalf("texts %v", tt.Texts())
	}
	two, _ := tt.Find("UM")
	name.Set("Uika")
	tt.Frame()
	if one, ok := tt.Find("U"); !ok || one.H <= two.H {
		t.Fatalf("one letter is not larger than two: %v, then %v", two, one)
	}
	name.Set("Uika Misumi")
	photo.Set(imageTestBitmap())
	tt.Frame()
	if tt.HasExactText("UM") {
		t.Fatal("initials stay over a new image")
	}
	photo.Set(nil)
	name.Set("")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleImage, "Unnamed"); !ok {
		t.Fatal("a name gone is not read as unnamed")
	}
}

func TestAvatarPanics(t *testing.T) {
	panics(t, "mujica: Avatar Size must not be negative", func() { Avatar("x", AvatarOptions{Size: -1}) })
	panics(t, "mujica: Avatar requires non-nil name", func() { Avatar((func() string)(nil), AvatarOptions{}) })
}

func TestAvatarSnapshot(t *testing.T) {
	snapshot(t, "avatar", 320, 90, func() {
		ui.Row().Style(s.Padding(20), s.Gap(12), s.Align(s.Center)).Children(func() {
			Avatar("Sakiko Togawa", AvatarOptions{Size: 48})
			Avatar("Uika", AvatarOptions{})
			Avatar("", AvatarOptions{Size: 40})
			Avatar("Photo", AvatarOptions{Image: fixed(imageTestBitmap()), Size: 40})
			Avatar("Mutsumi Wakaba", AvatarOptions{Size: 24})
		})
	})
}
