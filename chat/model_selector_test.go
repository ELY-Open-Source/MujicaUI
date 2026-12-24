package chat

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var modelsSample = []ModelOption{
	{ID: "herald", Name: "Herald 2", Capabilities: []string{"Vision", "Tools"}, ContextTokens: 200000},
	{ID: "page", Name: "Page Mini", Capabilities: []string{"Fast"}, ContextTokens: 32000},
	{ID: "oracle", Name: "Oracle", ContextTokens: 1000000, Unavailable: "Needs the Court plan"},
}

func modelTester(t *testing.T, v *ui.Signal[string], changes *int, off bool) *ui.Tester {
	return open(t, 500, 500, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			ModelSelector(v, modelsSample, ModelSelectorOptions{}).Disabled(func() bool { return off }).OnChange(func() { *changes++ })
		})
	})
}

func TestModelSelectorShowsDetailsAndChooses(t *testing.T) {
	v, n := ui.NewSignal("herald"), 0
	tt := modelTester(t, v, &n, false)
	_ = tt.Click("Model")
	for _, s := range []string{"200K context", "Vision", "1M context", "Needs the Court plan", "32K context"} {
		if !tt.HasText(s) {
			t.Errorf("missing %q in %q", s, tt.Texts())
		}
	}
	_ = tt.Click("Oracle")
	if v.Peek() != "herald" || n != 0 {
		t.Fatalf("unavailable model chosen: %q", v.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if v.Peek() != "page" || n != 1 {
		t.Fatalf("keyboard choice %q changes %d (Down stops before the unavailable model)", v.Peek(), n)
	}
	v.Set("herald")
	tt.Frame()
	if !tt.HasText("Herald 2") || n != 1 {
		t.Fatalf("set from outside: %q changes %d", tt.Texts(), n)
	}
}

func TestModelSelectorDisabled(t *testing.T) {
	v, n := ui.NewSignal("herald"), 0
	tt := modelTester(t, v, &n, true)
	_ = tt.Click("Model")
	if tt.HasText("Page Mini") {
		t.Fatal("disabled selector opened")
	}
}

func TestModelSelectorTokens(t *testing.T) {
	for n, want := range map[int]string{512: "512", 8000: "8K", 200000: "200K", 1000000: "1M", 1500000: "1.5M"} {
		if got := modelSelectorTokens(n); got != want {
			t.Errorf("%d: %q, want %q", n, got, want)
		}
	}
}

func TestModelSelectorSnapshot(t *testing.T) {
	v := ui.NewSignal("herald")
	snapshotAfter(t, "model_selector", 440, 330, func() {
		ui.Column().Style(s.Padding(16)).Children(func() { ModelSelector(v, modelsSample, ModelSelectorOptions{}) })
	}, func(tt *ui.Tester) { _ = tt.Click("Model") })
}

func TestModelSelectorAncestorDisabledCloses(t *testing.T) {
	v, off, changes := ui.NewSignal("herald"), ui.NewSignal(false), 0
	tt := open(t, 400, 400, func() {
		ui.Column().Disabled(off.Get).Children(func() {
			ModelSelector(v, modelsSample, ModelSelectorOptions{}).OnChange(func() { changes++ })
		})
	})
	_ = tt.Click("Model")
	off.Set(true)
	tt.Advance(time.Second)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if tt.HasText("Page Mini") || v.Peek() != "herald" || changes != 0 {
		t.Fatalf("disabled popup: value %q changes %d texts %q", v.Peek(), changes, tt.Texts())
	}
}

func TestModelSelectorLargeDataAndEnd(t *testing.T) {
	models := make([]ModelOption, 100000)
	for i := range models {
		models[i] = ModelOption{ID: fmt.Sprint(i), Name: fmt.Sprintf("Model %d", i)}
	}
	v := ui.NewSignal("0")
	tt := open(t, 400, 300, func() { ModelSelector(v, models, ModelSelectorOptions{}) })
	_ = tt.Click("Model")
	if n := len(tt.Texts()); n > 200 {
		t.Errorf("built %d labels, want <= 200", n)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if v.Peek() != "99999" {
		t.Errorf("End choice %q, want 99999", v.Peek())
	}
}

func TestModelSelectorPopupFitsWindow(t *testing.T) {
	value := ui.NewSignal("0")
	models := make([]ModelOption, 100)
	for i := range models {
		models[i] = ModelOption{ID: fmt.Sprint(i), Name: fmt.Sprintf("Model %d", i)}
	}
	tt := open(t, 440, 330, func() {
		ui.Column().Style(s.Padding(16)).Children(func() { ModelSelector(value, models, ModelSelectorOptions{}) })
	})
	_ = tt.Click("Model")
	tt.Key(0, ui.KeyEnd)
	b, ok := tt.Find("Model 99")
	if !ok || b.H == 0 || b.Y < 0 || b.Y+b.H > 330 {
		t.Fatalf("last available model outside window %v found %v", b, ok)
	}
}
