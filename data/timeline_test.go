package data

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var timelineItems = []TimelineItem{
	{ID: "1", Time: "06:00", Title: "Matins sung", Content: "The choir gathered before dawn.", Status: TimelineDone},
	{ID: "2", Time: "09:00", Title: "Relics moved", Status: TimelineActive,
		Content: "The reliquaries travel from the crypt to the high altar, carried in procession by four acolytes in black and wine."},
	{ID: "3", Time: "12:00", Title: "Bell cracked", Status: TimelineError},
	{ID: "4", Time: "18:00", Title: "Vespers"},
}

func TestTimelineOrderAndStatus(t *testing.T) {
	tt := show(t, 300, 600, func() {
		ui.Column().Style(s.Width(260)).Children(func() { Timeline(timelineItems) })
	})
	var ys []float32
	for _, title := range []string{"Matins sung", "Relics moved", "Bell cracked", "Vespers"} {
		r, ok := tt.Find(title)
		if !ok {
			t.Fatalf("missing %q", title)
		}
		ys = append(ys, r.Y)
	}
	for i := 1; i < len(ys); i++ {
		if ys[i] <= ys[i-1] {
			t.Fatalf("not top to bottom: %v", ys)
		}
	}
	for _, w := range []string{"Done", "Current", "Error"} {
		if !tt.HasText(w) {
			t.Fatalf("status word %q missing", w)
		}
	}
	long, _ := tt.Find(timelineItems[1].Content)
	if long.H < 3*14 || long.W > 260 {
		t.Fatalf("long content did not wrap: %v", long)
	}
}

func TestTimelineSnapshot(t *testing.T) {
	snapshot(t, "timeline", 420, 380, func() {
		ui.Column().Style(s.Padding(20)).Children(func() { Timeline(timelineItems) })
	})
}

func TestTimelineFollows(t *testing.T) {
	items := ui.NewSignalFunc(timelineItems[:2], nil)
	tt := show(t, 300, 600, func() { Timeline(items) })
	items.Set(timelineItems[1:])
	tt.Frame()
	if tt.HasText("Matins sung") || !tt.HasText("Vespers") {
		t.Fatalf("not followed: %q", tt.Texts())
	}
	changed := timelineItems[1]
	changed.Status = TimelineWarning
	items.Set([]TimelineItem{changed})
	tt.Frame()
	if tt.HasText("Current") || !tt.HasText("Warning") {
		t.Fatalf("a changed event stays as it was: %q", tt.Texts())
	}
}
