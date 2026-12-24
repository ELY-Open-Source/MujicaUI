package files

import (
	"testing"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

type reactionsProbe struct {
	items          *ui.Signal[[]Reaction]
	off            *ui.Signal[bool]
	toggled, added []string
}

var reactionChoices = []string{"👍", "❤️", "🎉", "👀", "🙏", "😂", "🔥"}

func (p *reactionsProbe) view() {
	ui.Column().Style(st.Padding(12)).Children(func() {
		Reactions(p.items, func(e string) { p.toggled = append(p.toggled, e) }, func(e string) { p.added = append(p.added, e) },
			ReactionsOptions{Choices: reactionChoices}).Disabled(p.off.Get)
	})
}

func newReactionsProbe() *reactionsProbe {
	return &reactionsProbe{off: ui.NewSignal(false), items: ui.NewSignalFunc([]Reaction{
		{Emoji: "👍", Count: 3, Mine: true, People: []string{"Ada", "Blaise", "you"}}, {Emoji: "🎉", Count: 1}}, nil)}
}

func TestReactionsToggleAndAdd(t *testing.T) {
	p := newReactionsProbe()
	tt := show(t, 400, 300, p.view)
	if err := tt.Click("👍 3, including you"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("🎉 1"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Add reaction"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("🔥"); err != nil {
		t.Fatal(err)
	}
	if len(p.toggled) != 2 || p.toggled[0] != "👍" || len(p.added) != 1 || p.added[0] != "🔥" {
		t.Fatalf("toggled %v added %v", p.toggled, p.added)
	}
	if _, ok := tt.Find("❤️"); ok {
		t.Fatal("picker stayed open")
	}
}

func TestReactionsKeyboard(t *testing.T) {
	p := newReactionsProbe()
	tt := show(t, 400, 300, p.view)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeySpace)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("❤️") {
		t.Fatal("Enter on add did not open the picker")
	}
	if len(p.toggled) != 1 {
		t.Fatalf("Space toggled %v", p.toggled)
	}
}

func TestReactionsDisabledAndInvalid(t *testing.T) {
	p := newReactionsProbe()
	p.off.Set(true)
	tt := show(t, 400, 300, p.view)
	_ = tt.Click("🎉 1")
	_ = tt.Click("Add reaction")
	if len(p.toggled) != 0 || tt.HasText("❤️") {
		t.Fatal("disabled reactions acted")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("zero count did not panic")
		}
	}()
	bad := newReactionsProbe()
	bad.items.Set([]Reaction{{Emoji: "x"}})
	ui.NewTester(func() { core.Use(nil, bad.view) }, 400, 300)
}

func TestReactionsSnapshot(t *testing.T) {
	snapshot(t, "reactions", 300, 70, func() { newReactionsProbe().view() })
}

func TestReactionsFollowsItemsAndKeepsFocus(t *testing.T) {
	p := newReactionsProbe()
	tt := show(t, 400, 300, p.view)
	tt.Key(0, ui.KeyTab)
	p.items.Set([]Reaction{{Emoji: "👍", Count: 4, Mine: true}})
	tt.Frame()
	if !tt.HasText("4") || tt.HasText("🎉") {
		t.Fatalf("texts %q", tt.Texts())
	}
	tt.Key(0, ui.KeySpace)
	if len(p.toggled) != 1 {
		t.Fatalf("focus lost: %v", p.toggled)
	}
}
