package reports

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestOf(t *testing.T) {
	n := ui.NewSignal(0)
	list := ui.NewStore([]int{1, 2})
	for want, view := range map[string]func(){
		"":              func() { ui.Text("still") },
		"Untracked":     func() { n.Get() },
		"OwnedWrites":   func() { n.Set(n.Peek() + 1) },
		"StaticEffects": func() { ui.Effect(func() {}) },
		"StoreWrites": func() {
			first := list.Field(func(l *[]int) *int { return &(*l)[0] })
			ui.Text(func() string { return strings.Repeat("x", first.Get()) })
			ui.Button("Go").OnClick(func() {
				list.Peek()[0]++
				list.Update(func(*[]int) {})
			})
		},
	} {
		tt := ui.NewTester(view, 80, 80)
		if want == "StoreWrites" {
			if err := tt.Click("Go"); err != nil {
				t.Fatal(err)
			}
		}
		err := Of(tt)
		if want == "" && err != nil {
			t.Errorf("a clean view: %v", err)
		}
		if want != "" && (err == nil || !strings.HasPrefix(err.Error(), want+": ") || !strings.Contains(err.Error(), "reports_test.go")) {
			t.Errorf("%s: got %v", want, err)
		}
		tt.Close()
	}
}
