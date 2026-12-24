package input

import (
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func tagsInputValues(v ...string) *ui.Signal[[]string] {
	return ui.NewSignalFunc(v, slices.Equal[[]string])
}

func tagsInputTester(t *testing.T, tags *ui.Signal[[]string], off *ui.Signal[bool], opts TagsInputOptions, changes *int) *ui.Tester {
	t.Helper()
	return open(t, 520, 200, func() {
		ui.Column().Style(s.Padding(10)).Children(func() {
			root, _ := TagsInput(tags, opts)
			root.Disabled(off).OnChange(func() { *changes++ })
		})
	})
}

func TestTagsInputEnterSeparatorsAndBackspace(t *testing.T) {
	tags, n := tagsInputValues("rose"), 0
	tt := tagsInputTester(t, tags, ui.NewSignal(false), TagsInputOptions{Label: "Tags"}, &n)
	keys(tt, ui.KeyTab, ui.KeyTab)
	if !tt.Focused("Tags") {
		t.Fatal("input not after the chip's remove button")
	}
	tt.Type("thorn")
	tt.Key(0, ui.KeyEnter)
	tt.Type("lily, ivy；moss")
	if !slices.Equal(tags.Peek(), []string{"rose", "thorn", "lily", "ivy"}) {
		t.Fatalf("tags %q", tags.Peek())
	}
	tt.Key(0, ui.KeyEnter)
	if len(tags.Peek()) != 5 || tags.Peek()[4] != "moss" || n != 3 {
		t.Fatalf("tags %q changes %d", tags.Peek(), n)
	}
	tt.Key(0, ui.KeyBackspace)
	if !slices.Equal(tags.Peek(), []string{"rose", "thorn", "lily", "ivy"}) || n != 4 {
		t.Fatalf("backspace: %q changes %d", tags.Peek(), n)
	}
}

func TestTagsInputPasteDedupeAndMax(t *testing.T) {
	tags, n := tagsInputValues("a"), 0
	tt := tagsInputTester(t, tags, ui.NewSignal(false), TagsInputOptions{Label: "Tags", Max: 3}, &n)
	must(t, tt.Click("Tags"))
	tt.SetClipboard("b,a,c,d,")
	tt.Command("paste")
	if !slices.Equal(tags.Peek(), []string{"a", "b", "c"}) || n != 1 {
		t.Fatalf("tags %q changes %d", tags.Peek(), n)
	}
	if !tt.HasText("“a” is already added") && !tt.HasText("At most 3 tags") {
		t.Fatalf("no error shown: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	if len(tags.Peek()) != 3 {
		t.Fatalf("max exceeded: %q", tags.Peek())
	}
}

func TestTagsInputPastedLinesAreTags(t *testing.T) {
	tags, query, n := tagsInputValues(), ui.NewSignal(""), 0
	tt := tagsInputTester(t, tags, ui.NewSignal(false), TagsInputOptions{Label: "Tags", Query: query}, &n)
	must(t, tt.Click("Tags"))
	tt.Type("dark rose")
	for range 4 {
		tt.Key(ui.Shift, ui.KeyLeft)
	}
	tt.SetClipboard("lily\r\nivy\nmoss")
	tt.Command("paste")
	if !slices.Equal(tags.Peek(), []string{"dark lily", "ivy"}) || query.Peek() != "moss" || n != 1 {
		t.Fatalf("tags %q draft %q changes %d", tags.Peek(), query.Peek(), n)
	}
	tt.Type("y")
	if query.Peek() != "mossy" {
		t.Fatalf("the caret is not after the pasted text: %q", query.Peek())
	}
}

func TestTagsInputValidateKeepsText(t *testing.T) {
	tags, n, seen := tagsInputValues(), 0, ""
	opts := TagsInputOptions{Label: "Tags", Validate: func(tag string) string {
		seen = tag
		if strings.ContainsAny(tag, " ") {
			return "No spaces"
		}
		return ""
	}}
	tt := tagsInputTester(t, tags, ui.NewSignal(false), opts, &n)
	must(t, tt.Click("Tags"))
	tt.Type("two words")
	tt.Key(0, ui.KeyEnter)
	if len(tags.Peek()) != 0 || n != 0 || !tt.HasText("No spaces") {
		t.Fatalf("tags %q changes %d texts %q", tags.Peek(), n, tt.Texts())
	}
	tt.Type("x")
	if tt.HasText("No spaces") {
		t.Fatal("error stays after editing")
	}
	tt.Key(0, ui.KeyEnter)
	if seen != "two wordsx" {
		t.Fatalf("typed text lost: %q", seen)
	}
}

func TestTagsInputRemoveButtonAndDisabled(t *testing.T) {
	tags, n := tagsInputValues("rose", "ivy"), 0
	tt := tagsInputTester(t, tags, ui.NewSignal(false), TagsInputOptions{}, &n)
	must(t, tt.Click("Remove rose"))
	if !slices.Equal(tags.Peek(), []string{"ivy"}) || n != 1 {
		t.Fatalf("tags %q", tags.Peek())
	}
	tags = tagsInputValues("rose")
	tt = tagsInputTester(t, tags, ui.NewSignal(true), TagsInputOptions{}, &n)
	_ = tt.Click("Remove rose")
	keys(tt, ui.KeyTab, ui.KeyBackspace)
	if len(tags.Peek()) != 1 {
		t.Fatal("disabled input removed a tag")
	}
}

func TestTagsInputFollowsTagsAndQuery(t *testing.T) {
	tags, query, n := tagsInputValues("rose"), ui.NewSignal("dra"), 0
	tt := tagsInputTester(t, tags, ui.NewSignal(false), TagsInputOptions{Label: "Tags", Query: query}, &n)
	must(t, tt.Click("Tags"))
	tags.Set([]string{"ivy", "moss"})
	tt.Frame()
	if tt.HasText("rose") || !tt.HasText("ivy") || !tt.Focused("Tags") || n != 0 {
		t.Fatalf("outside tags: %q, focus %v, heard %d", tt.Texts(), tt.Focused("Tags"), n)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Type("ft")
	if query.Peek() != "draft" {
		t.Fatalf("query %q", query.Peek())
	}
	tt.Key(0, ui.KeyEnter)
	if query.Peek() != "" || len(tags.Peek()) != 3 || n != 1 {
		t.Fatalf("Enter: query %q tags %q changes %d", query.Peek(), tags.Peek(), n)
	}
}

func TestTagsInputRejects(t *testing.T) {
	panics(t, `mujica: TagsInput "Tags" requires non-nil value signal`, func() { TagsInput(nil, TagsInputOptions{Label: "Tags"}) })
	n := 0
	tags := tagsInputValues("rose")
	tt := tagsInputTester(t, tags, ui.NewSignal(false), TagsInputOptions{Label: "Tags"}, &n)
	panicsLater(t, tt, `mujica: TagsInput "Tags" duplicate key ivy (keys must be unique)`, func() { tags.Set([]string{"ivy", "ivy"}) })
	panics(t, "mujica: TagsInput Max must not be negative", func() { TagsInput(tagsInputValues(), TagsInputOptions{Max: -1}) })
}

func TestTagsInputSnapshot(t *testing.T) {
	snapshot(t, "tags_input", 520, 190, func() {
		ui.Column().Style(s.Padding(20), s.Gap(16)).Children(func() {
			TagsInput(tagsInputValues("Ave Mujica", "Oblivionis", "Doloris"), TagsInputOptions{Placeholder: "Add a member"})
			TagsInput(tagsInputValues("rose"), TagsInputOptions{Invalid: fixed(true), Placeholder: "Add a flower"})
		})
	})
}

func TestTagsInputRemoveHitArea(t *testing.T) {
	n := 0
	tt := tagsInputTester(t, tagsInputValues("rose"), ui.NewSignal(false), TagsInputOptions{}, &n)
	r, ok := tt.Find("Remove rose")
	if !ok || r.W < 28 || r.H < 28 {
		t.Fatalf("remove button %v", r)
	}
}

func TestTagsInputDisabledAfterFocus(t *testing.T) {
	tags, off, n := tagsInputValues("rose"), ui.NewSignal(false), 0
	tt := tagsInputTester(t, tags, off, TagsInputOptions{Label: "Tags"}, &n)
	must(t, tt.Click("Tags"))
	off.Set(true)
	tt.Key(0, ui.KeyBackspace)
	tt.Type("ivy,")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !slices.Equal(tags.Peek(), []string{"rose"}) || n != 0 {
		t.Fatalf("tags %q changes %d", tags.Peek(), n)
	}
}

// Cut and paste after disabling with a selected draft change neither draft nor clipboard.
func TestTagsInputDisabledEditCommands(t *testing.T) {
	tags, off, n, seen := tagsInputValues(), ui.NewSignal(false), 0, ""
	tt := tagsInputTester(t, tags, off, TagsInputOptions{Label: "Tags", Validate: func(tag string) string { seen = tag; return "" }}, &n)
	must(t, tt.Click("Tags"))
	tt.Type("ivy")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.SetClipboard("clip")
	off.Set(true)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyX)
	tt.Command("cut")
	tt.Command("paste")
	tt.Frame()
	if tt.Clipboard() != "clip" || n != 0 {
		t.Fatalf("clipboard %q changes %d", tt.Clipboard(), n)
	}
	off.Set(false)
	tt.Frame()
	must(t, tt.Click("Tags"))
	tt.Key(0, ui.KeyEnter)
	if seen != "ivy" || tt.Clipboard() != "clip" || len(tags.Peek()) != 1 {
		t.Fatalf("draft %q clipboard %q tags %q", seen, tt.Clipboard(), tags.Peek())
	}
}
