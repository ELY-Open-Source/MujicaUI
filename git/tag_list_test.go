package git

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func tagSample() []GitTag {
	return []GitTag{
		{Name: "v1.1.0", Target: gitTestHash(42), Annotation: "Five hundred components"},
		{Name: "v1.0.0", Target: gitTestHash(7)},
	}
}

func TestTagListJumpAndSelect(t *testing.T) {
	selected := ui.NewSignal("")
	jump := ""
	changed := 0
	tt := show(t, 600, 240, func() {
		TagList(selected, tagSample(), TagListOptions{OnAction: func(a, item string) {
			if a == "jump" {
				jump = item
			}
		}}).Style(s.Height(200)).OnChange(func() { changed++ })
	})
	if !tt.HasText("Five hundred components") || !tt.HasText(gitShortHash(gitTestHash(42))) {
		t.Fatalf("row: %q", tt.Texts())
	}
	if err := tt.Click("v1.0.0"); err != nil {
		t.Fatal(err)
	}
	if key := selected.Peek(); key != "v1.0.0" || changed != 1 {
		t.Fatalf("selected %q", key)
	}
	if err := tt.Click("Go to commit"); err != nil {
		t.Fatal(err)
	}
	if jump != gitTestHash(42) {
		t.Fatalf("jump %q", jump)
	}
}

func TestTagListInvalid(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("no panic")
		}
	}()
	render(func() {
		TagList(ui.NewSignal(""), []GitTag{{Name: "v1"}}, TagListOptions{}).Style(s.Height(100))
	})
}

func TestTagListSnapshot(t *testing.T) {
	snapshot(t, "tag_list", 600, 140, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			TagList(ui.NewSignal(""), tagSample(), TagListOptions{}).Style(s.Height(100))
		})
	})
}
