package account

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

var shortcutGroups = []ShortcutGroup{
	{ID: "general", Title: "General", Bindings: []ShortcutBinding{{"palette", "Command palette", Shortcut{ui.Ctrl | ui.Shift, ui.KeyP}}, {"settings", "Settings", Shortcut{ui.Ctrl, ui.KeyComma}}}},
	{ID: "editing", Title: "Editing", Bindings: []ShortcutBinding{{"duplicate", "Duplicate line", Shortcut{ui.Alt | ui.Shift, ui.KeyDown}}, {"comment", "Toggle comment", Shortcut{}}}},
}

func TestKeyboardShortcutsListGroupsAndSearch(t *testing.T) {
	query, edits := ui.NewSignal(""), 0
	tt := accountTester(t, 500, 500, func() {
		KeyboardShortcutsList(query, shortcutGroups, KeyboardShortcutsListOptions{}).OnChange(func() { edits++ })
	})
	for _, want := range []string{"General", "Editing", "Command palette", "Toggle comment", "—"} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q in %q", want, tt.Texts())
		}
	}
	if _, ok := tt.Find("Duplicate line, alt+shift+down"); !ok {
		t.Fatal("row not spoken with its keys")
	}
	_ = tt.Click("Search shortcuts")
	tt.Type("comment")
	if edits == 0 {
		t.Fatal("typing not reported")
	}
	if tt.HasText("General") || !tt.HasText("Toggle comment") {
		t.Fatalf("search: %q", tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("ctrl+,")
	if !tt.HasText("Settings") || tt.HasText("Editing") {
		t.Fatalf("key search: %q", tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("zzz")
	if !tt.HasText("No results") {
		t.Fatalf("empty: %q", tt.Texts())
	}
	before := edits
	query.Set("duplicate")
	tt.Frame()
	if !tt.HasText("Duplicate line") || edits != before {
		t.Fatalf("outside set: %q", tt.Texts())
	}
}

func TestKeyboardShortcutsListSnapshot(t *testing.T) {
	snapshot(t, "keyboard_shortcuts_list", 460, 320, func() {
		q := ui.NewSignal("")
		padded(func() { KeyboardShortcutsList(q, shortcutGroups, KeyboardShortcutsListOptions{}) })
	})
}

func TestKeyboardShortcutsListLargeDataBuildsVisibleRows(t *testing.T) {
	items := make([]ShortcutBinding, 100000)
	for i := range items {
		items[i] = ShortcutBinding{ID: fmt.Sprint(i), Action: fmt.Sprintf("Action %d", i)}
	}
	query := ui.NewSignal("")
	tt := accountTester(t, 500, 500, func() {
		KeyboardShortcutsList(query, []ShortcutGroup{{Title: "General", Bindings: items}}, KeyboardShortcutsListOptions{})
	})
	if n := len(tt.Texts()); n > 100 {
		t.Fatalf("built %d text elements for a bounded viewport", n)
	}
	if err := tt.Click("Search shortcuts"); err != nil {
		t.Fatal(err)
	}
	tt.Type("99999")
	if !tt.HasText("Action 99999") || tt.HasText("Action 99998") {
		t.Fatal("large-list search does not reach last binding")
	}
}

func TestKeyboardShortcutsListDisabledSearchAndInvalidBinding(t *testing.T) {
	q := ui.NewSignal("")
	tt := accountTester(t, 600, 500, func() {
		ui.Column().Disabled(true).Children(func() { KeyboardShortcutsList(q, shortcutGroups, KeyboardShortcutsListOptions{}) })
	})
	if err := tt.Click("Search shortcuts"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	tt.Type("save")
	if q.Peek() != "" {
		t.Fatal("disabled search edits")
	}
	accountPanics(t, func() {
		KeyboardShortcutsList(q, []ShortcutGroup{{Bindings: []ShortcutBinding{{}}}}, KeyboardShortcutsListOptions{})
	})
}

func TestKeyboardShortcutsListFollowsGroups(t *testing.T) {
	groups := ui.NewSignalFunc([]ShortcutGroup{{ID: "general", Title: "General", Bindings: []ShortcutBinding{{ID: "a", Action: "Save"}}}}, nil)
	q := ui.NewSignal("save")
	tt := accountTester(t, 500, 500, func() { KeyboardShortcutsList(q, groups, KeyboardShortcutsListOptions{}) })
	if !tt.HasText("Save") || !tt.HasText("General") {
		t.Fatal("missing header or binding")
	}
	groups.Set([]ShortcutGroup{{ID: "general", Title: "General", Bindings: []ShortcutBinding{{ID: "a", Action: "Open"}}}})
	tt.Frame()
	if tt.HasText("Save") || tt.HasText("General") || !tt.HasText("No results") {
		t.Fatalf("list misses the change: %q", tt.Texts())
	}
}
