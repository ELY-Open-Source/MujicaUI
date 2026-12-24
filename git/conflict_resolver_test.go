package git

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const conflictText = "intro\n<<<<<<< HEAD\nours one\n=======\ntheirs one\n>>>>>>> feature\nmiddle\n<<<<<<< HEAD\nours two\n||||||| base\nold two\n=======\ntheirs two\n>>>>>>> feature\nend"

func TestConflictParse(t *testing.T) {
	parts, bad := conflictParse([]string{"a", "<<<<<<< HEAD", "x", "=======", "y", ">>>>>>> br", "b"})
	if bad != 0 || len(parts) != 3 || !parts[1].conflict || parts[1].oursRef != "HEAD" || parts[1].theirsRef != "br" || parts[1].line != 2 {
		t.Fatalf("parts %+v bad %d", parts, bad)
	}
	parts, bad = conflictParse([]string{"a", "<<<<<<< HEAD", "x", "======="})
	if bad != 2 || len(parts) != 1 || parts[0].conflict {
		t.Fatalf("unclosed: %+v bad %d", parts, bad)
	}
}

func TestConflictResolverAcceptAndCount(t *testing.T) {
	var state ConflictResolverState
	changes := 0
	tt := show(t, 800, 900, func() {
		ui.ScrollView().Style(s.Size(800, 900)).Children(func() {
			ConflictResolver(&state, conflictText).OnChange(func() { changes++ })
		})
	})
	if !tt.HasText("0 of 2 conflicts resolved") || !tt.HasText("Conflict 2 · line 8") {
		t.Fatalf("start: %q", tt.Texts())
	}
	if err := tt.Click("Accept incoming"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("1 of 2 conflicts resolved") || changes != 1 {
		t.Fatalf("after one: %q", tt.Texts())
	}
	if err := tt.Click("Accept both"); err != nil {
		t.Fatal(err)
	}
	if got := state.Result(); got != "intro\nours one\ntheirs one\nmiddle\n<<<<<<< HEAD\nours two\n||||||| base\nold two\n=======\ntheirs two\n>>>>>>> feature\nend" {
		t.Fatalf("result %q", got)
	}
	if err := tt.Click("Undo"); err != nil {
		t.Fatal(err)
	}
	if d, n := state.Resolved(); d != 0 || n != 2 || changes != 3 {
		t.Fatalf("undo: %d/%d changes %d", d, n, changes)
	}
}

func TestConflictResolverBrokenAndDisabled(t *testing.T) {
	var state ConflictResolverState
	tt := show(t, 600, 300, func() {
		ConflictResolver(&state, "a\n<<<<<<< HEAD\nx")
	})
	if !tt.HasText("Conflict markers are not closed after line 2") {
		t.Fatalf("broken: %q", tt.Texts())
	}
	if state.Result() != "a\n<<<<<<< HEAD\nx" {
		t.Fatalf("broken result %q", state.Result())
	}
	var d ConflictResolverState
	tt = show(t, 800, 900, func() {
		ConflictResolver(&d, conflictText).Disabled(true)
	})
	_ = tt.Click("Accept current")
	if done, _ := d.Resolved(); done != 0 {
		t.Fatal("disabled resolver accepted")
	}
}

func TestConflictResolverFollowsText(t *testing.T) {
	var state ConflictResolverState
	text := ui.NewSignal("plain")
	tt := show(t, 800, 900, func() { ConflictResolver(&state, text) })
	text.Set(conflictText)
	tt.Frame()
	if !tt.HasText("0 of 2 conflicts resolved") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestConflictResolverSnapshot(t *testing.T) {
	snapshotAfter(t, "conflict_resolver", 640, 560, func() {
		state := ui.NewSignalFunc(&ConflictResolverState{}, nil)
		ui.Column().Style(s.Padding(16)).Children(func() {
			ConflictResolver(state.Peek(), conflictText)
		})
	}, func(tt *ui.Tester) { _ = tt.Click("Accept incoming") })
}
