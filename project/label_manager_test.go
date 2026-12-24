package project

import (
	"fmt"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
)

func labelTester(labels *ui.Signal[[]TaskLabel], sel *ui.Signal[[]string], n *int, disabled ...bool) *ui.Tester {
	return ui.NewTester(func() {
		core.Use(nil, func() {
			ui.Column().Style(s.Padding(16)).Children(func() {
				LabelManager(labels, sel, LabelManagerOptions{}).Disabled(len(disabled) > 0).OnChange(func() { *n++ })
			})
		})
	}, 480, 480)
}

func TestLabelManagerSelectCreateDelete(t *testing.T) {
	labels, sel, n := sig(slices.Clone(projLabels)), sig([]string{}), 0
	tt := labelTester(labels, sel, &n)
	_ = tt.Click("UI")
	if !slices.Equal(sel.Peek(), []string{"ui"}) {
		t.Fatalf("select %v", sel.Peek())
	}
	_ = tt.Click("New label")
	tt.Type("Docs")
	tt.Key(0, ui.KeyEnter)
	if len(labels.Peek()) != 3 || !tt.HasText(`A label named "Docs" exists.`) {
		t.Fatalf("duplicate accepted: %v", labels.Peek())
	}
	tt.Command("selectAll")
	tt.Type("Performance")
	tt.Key(0, ui.KeyEnter)
	if len(labels.Peek()) != 4 || labels.Peek()[3].Name != "Performance" || labels.Peek()[3].ID != "label-4" {
		t.Fatalf("create %+v", labels.Peek())
	}
	_ = tt.Click("Delete UI")
	if len(labels.Peek()) != 3 || len(sel.Peek()) != 0 || n != 3 {
		t.Fatalf("delete left %+v sel %v (%d)", labels.Peek(), sel.Peek(), n)
	}
}

func TestLabelManagerRenameAndColor(t *testing.T) {
	labels, sel, n := sig(slices.Clone(projLabels)), sig([]string{}), 0
	tt := labelTester(labels, sel, &n)
	_ = tt.Click("Edit Bug")
	_ = tt.Click("Green")
	_ = tt.Click("Label name")
	tt.Command("selectAll")
	tt.Type("UI")
	tt.Key(0, ui.KeyEnter)
	if labels.Peek()[0].Color != datetime.EventSuccess || labels.Peek()[0].Name != "Bug" || !tt.HasText(`A label named "UI" exists.`) {
		t.Fatalf("color/duplicate %+v", labels.Peek()[0])
	}
	tt.Command("selectAll")
	tt.Type("Defect")
	tt.Key(0, ui.KeyEnter)
	if labels.Peek()[0].Name != "Defect" || tt.HasText("Label name") {
		t.Fatalf("rename %+v", labels.Peek()[0])
	}
}

func TestLabelManagerDisabledAndInvalid(t *testing.T) {
	labels, sel, n := sig(slices.Clone(projLabels)), sig([]string{}), 0
	tt := labelTester(labels, sel, &n, true)
	_ = tt.Click("UI")
	_ = tt.Click("Delete Bug")
	_ = tt.Click("Edit Bug")
	if n != 0 || len(labels.Peek()) != 3 || len(sel.Peek()) != 0 || tt.HasText("Label name") {
		t.Fatal("disabled manager changed")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic for an unknown selected label")
		}
	}()
	labelTester(labels, sig([]string{"ghost"}), &n)
}

func TestLabelManagerSnapshot(t *testing.T) {
	labels, sel := sig(slices.Clone(projLabels)), sig([]string{"bug"})
	snapshot(t, "label_manager", 400, 220, func() {
		ui.Column().Style(s.Padding(16)).Children(func() { LabelManager(labels, sel, LabelManagerOptions{}) })
	})
}

func TestLabelManagerLargeData(t *testing.T) {
	labels := make([]TaskLabel, 100000)
	for i := range labels {
		labels[i] = TaskLabel{ID: fmt.Sprint(i), Name: "Tag"}
	}
	n := 0
	tt := labelTester(sig(labels), sig([]string{}), &n)
	if built := len(tt.Texts()); built > 200 {
		t.Fatalf("built %d labels", built)
	}
}
