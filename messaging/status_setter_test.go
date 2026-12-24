package messaging

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestStatusUntil(t *testing.T) {
	wed := time.Date(2026, 10, 7, 14, 30, 0, 0, time.UTC)
	for d, want := range map[time.Duration]time.Time{
		0:                {},
		time.Hour:        wed.Add(time.Hour),
		-1:               time.Date(2026, 10, 8, 0, 0, 0, 0, time.UTC),
		-2:               time.Date(2026, 10, 12, 0, 0, 0, 0, time.UTC),
		30 * time.Minute: wed.Add(30 * time.Minute),
	} {
		if got := statusUntil(wed, d); !got.Equal(want) {
			t.Errorf("%v: %v, want %v", d, got, want)
		}
	}
}

func TestStatusSetterEditAndClear(t *testing.T) {
	st := ui.NewSignal(CustomStatus{})
	n := 0
	tt := mediaOpen(t, 520, 600, func() {
		ui.Column().Style(s.Padding(20), s.Width(420)).Children(func() {
			StatusSetter(st, StatusSetterOptions{Location: time.UTC}).OnChange(func() { n++ })
		})
	})
	for _, label := range []string{"Choose an emoji", "Activities", "violin", "Status text"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	tt.Type("Rehearsing")
	if err := tt.Click("Don't clear"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("1 hour"); err != nil {
		t.Fatal(err)
	}
	if v := st.Peek(); v.Emoji != "🎻" || v.Text != "Rehearsing" || v.Until.IsZero() || n < 3 {
		t.Fatalf("status %+v changes %d", v, n)
	}
	before := n
	if err := tt.Click("Clear status"); err != nil {
		t.Fatal(err)
	}
	if st.Peek() != (CustomStatus{}) || n != before+1 || tt.HasText("Rehearsing") || !tt.HasText("Don't clear") {
		t.Fatalf("not cleared: %+v %v", st.Peek(), tt.Texts())
	}
	st.Set(CustomStatus{Emoji: "🎭", Text: "On stage"})
	tt.Frame()
	if !tt.HasText("🎭") || !tt.HasText("On stage") || n != before+1 {
		t.Fatalf("outside set not shown: %v", tt.Texts())
	}
	if err := tt.Click("Status text"); err != nil {
		t.Fatal(err)
	}
	tt.Command("selectAll")
	tt.Type("Break")
	if v := st.Peek(); v.Text != "Break" || v.Emoji != "🎭" {
		t.Fatalf("typing after an outside set: %+v", v)
	}
	before = n
	if err := tt.Click("Clear"); err != nil {
		t.Fatal(err)
	}
	if st.Peek().Text != "" || n != before+1 {
		t.Fatalf("field clear: %+v changes %d", st.Peek(), n)
	}
}

func TestStatusSetterSnapshot(t *testing.T) {
	st := ui.NewSignal(CustomStatus{Emoji: "🎻", Text: "Rehearsing the second act"})
	snapshot(t, "status_setter", 460, 140, func() {
		ui.Column().Style(s.Padding(20), s.Width(420)).Children(func() { StatusSetter(st, StatusSetterOptions{Location: time.UTC}) })
	})
}

func TestStatusSetterLoadedExpiryAndDisabledPopup(t *testing.T) {
	st := ui.NewSignal(CustomStatus{Until: time.Date(2026, 10, 6, 15, 0, 0, 0, time.UTC)})
	disabled := ui.NewSignal(false)
	tt := mediaOpen(t, 600, 400, func() {
		ui.Column().Disabled(disabled.Get).Children(func() { StatusSetter(st, StatusSetterOptions{Location: time.UTC}) })
	})
	if tt.HasText("Don't clear") {
		t.Fatal("loaded expiry appears as never")
	}
	if err := tt.Click("Tue 15:00"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Don't clear"); err != nil {
		t.Fatal(err)
	}
	if !st.Peek().Until.IsZero() {
		t.Fatal("loaded expiry was not cleared")
	}
	if err := tt.Click("Don't clear"); err != nil {
		t.Fatal(err)
	}
	disabled.Set(true)
	tt.Frame()
	if tt.HasText("30 minutes") {
		t.Fatal("disabled expiry popup remains visible")
	}
	disabled.Set(false)
	tt.Frame()
	if tt.HasText("30 minutes") {
		t.Fatal("expiry popup reopened after enabling")
	}
}
