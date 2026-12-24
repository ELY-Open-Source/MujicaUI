package devtools

import (
	"fmt"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func kvSignal(rows []KeyValue) *ui.Signal[[]KeyValue] {
	return ui.NewSignalFunc(rows, slices.Equal[[]KeyValue])
}

func kvTester(t *testing.T, rows *ui.Signal[[]KeyValue], off bool, changes *int) *ui.Tester {
	return devtoolsTester(t, func() {
		KeyValueInput(rows, KeyValueInputOptions{}).OnChange(func() { *changes++ }).Disabled(off)
	}, 600, 300)
}

func TestKeyValueInputEditToggleAddRemove(t *testing.T) {
	rows := kvSignal([]KeyValue{{ID: "p", Key: "page", Value: "1", Enabled: true}, {ID: "d", Key: "debug", Value: "true"}})
	n := 0
	tt := kvTester(t, rows, false, &n)
	_ = tt.Click("Row 2") // its enable box
	if !rows.Peek()[1].Enabled || n != 1 {
		t.Fatalf("toggle: %+v", rows.Peek())
	}
	_ = tt.Click("Add row")
	if len(rows.Peek()) != 3 || !rows.Peek()[2].Enabled {
		t.Fatalf("add: %+v", rows.Peek())
	}
	_ = tt.Click("Row 3 Key")
	tt.Type("sort")
	tt.Key(0, ui.KeyTab)
	tt.Type("name")
	if rows.Peek()[2].Key != "sort" || rows.Peek()[2].Value != "name" {
		t.Fatalf("typing: %+v", rows.Peek()[2])
	}
	_ = tt.Click("Remove row 1")
	if len(rows.Peek()) != 2 || rows.Peek()[0].Key != "debug" {
		t.Fatalf("remove: %+v", rows.Peek())
	}
	if got := keyValueEnabled(rows.Peek()); len(got) != 2 {
		t.Fatalf("enabled pairs: %+v", got)
	}
}

func TestKeyValueInputDisabled(t *testing.T) {
	rows := kvSignal([]KeyValue{{ID: "p", Key: "page", Value: "1"}})
	n := 0
	tt := kvTester(t, rows, true, &n)
	_ = tt.Click("Row 1")
	_ = tt.Click("Add row")
	_ = tt.Click("Remove row 1")
	_ = tt.Click("Row 1 Key")
	tt.Type("x")
	if n != 0 || len(rows.Peek()) != 1 || rows.Peek()[0].Enabled || rows.Peek()[0].Key != "page" {
		t.Fatalf("disabled editor changed: %+v", rows.Peek())
	}
}

func TestKeyValueInputSnapshot(t *testing.T) {
	snapshot(t, "key_value_input", 560, 200, func() {
		rows := kvSignal([]KeyValue{{ID: "a", Key: "Accept", Value: "application/json", Enabled: true}, {ID: "x", Key: "X-Trace", Value: "on"}})
		ui.Column().Style(s.Padding(16)).Children(func() { KeyValueInput(rows, KeyValueInputOptions{}) })
	})
}

func TestKeyValueInputManyRows(t *testing.T) {
	rows := make([]KeyValue, 100000)
	for i := range rows {
		rows[i] = KeyValue{ID: fmt.Sprint(i), Key: "item", Value: "value", Enabled: true}
	}
	n := 0
	tt := kvTester(t, kvSignal(rows), false, &n)
	if got := len(tt.Texts()); got > 500 {
		t.Fatalf("built %d texts for 100000 rows", got)
	}
}

func TestKeyValueInputAncestorDisabledAndEmpty(t *testing.T) {
	rows := kvSignal(nil)
	tt := devtoolsTester(t, func() {
		ui.Column().Disabled(true).Children(func() { KeyValueInput(rows, KeyValueInputOptions{}) })
	}, 600, 300)
	_ = tt.Click("Add row")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if len(rows.Peek()) != 0 {
		t.Fatal("disabled empty editor changed")
	}
}

func TestKeyValueInputFollowsSet(t *testing.T) {
	rows := kvSignal([]KeyValue{{ID: "a", Key: "one"}})
	n := 0
	tt := kvTester(t, rows, false, &n)
	rows.Set([]KeyValue{{ID: "a", Key: "two"}})
	tt.Frame()
	if !tt.HasText("two") || n != 0 {
		t.Fatalf("set: %q changes %d", tt.Texts(), n)
	}
}
