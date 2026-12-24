package media

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func subtitleTester(t *testing.T, cues *ui.Signal[[]SubtitleCue], disabled bool, n *int) *ui.Tester {
	return snaptest.Open(t, 700, 400, core.Settings{}, ui.TesterOptions{}, func() {
		ui.Column().Style(s.Padding(20), s.Width(620)).Disabled(disabled).Children(func() {
			SubtitleEditor(cues, SubtitleEditorOptions{Height: 260}).OnChange(func() { *n++ })
		})
	})
}

func TestCheckSubtitles(t *testing.T) {
	cues := []SubtitleCue{{"1", 0, 2 * time.Second, "a"}, {"2", time.Second, 3 * time.Second, "b"}, {"3", 4 * time.Second, 4 * time.Second, "c"}}
	want := []SubtitleIssue{{1, SubtitleOverlap}, {2, SubtitleEndBeforeStart}}
	if got := CheckSubtitles(cues); !slices.Equal(got, want) {
		t.Fatalf("issues %v", got)
	}
}

func TestSubtitleParse(t *testing.T) {
	for s, want := range map[string]time.Duration{"0:01.5": 1500 * time.Millisecond, "1:05.250": 65250 * time.Millisecond, "1:00:00": time.Hour, "2:03": 123 * time.Second} {
		if got, ok := subtitleParse(s); !ok || got != want {
			t.Errorf("%q: %v %v", s, got, ok)
		}
	}
	for _, s := range []string{"", "5", "1:60", "1:5", "a:00", "1:00.1234", "1:-1", "+1:00"} {
		if _, ok := subtitleParse(s); ok {
			t.Errorf("%q parsed", s)
		}
	}
}

func TestSubtitleEditorEditTimesAndText(t *testing.T) {
	cues := ui.NewSignalFunc([]SubtitleCue{{"1", 0, 2 * time.Second, "Welcome"}, {"2", 3 * time.Second, 5 * time.Second, "to the court"}}, nil)
	n := 0
	tt := subtitleTester(t, cues, false, &n)
	if err := tt.Click("End 1"); err != nil {
		t.Fatal(err)
	}
	tt.Command("selectAll")
	tt.Type("0:04")
	if cues.Peek()[0].End != 4*time.Second || !tt.HasText("Overlaps cue 1") {
		t.Fatalf("end edit %+v, texts %v", cues.Peek()[0], tt.Texts())
	}
	tt.Command("selectAll")
	tt.Type("zz")
	if cues.Peek()[0].End != 4*time.Second || !tt.HasText("Use m:ss.mmm, as 1:05.250") {
		t.Fatalf("bad time kept? %+v focused %v %v", cues.Peek()[0], tt.Focused("End 1"), tt.Texts())
	}
	if err := tt.Click("Text 2"); err != nil {
		t.Fatal(err)
	}
	tt.Type("!")
	if cues.Peek()[1].Text != "to the court!" || n < 2 {
		t.Fatalf("text %q changes %d", cues.Peek()[1].Text, n)
	}
	changes := n
	cues.Set([]SubtitleCue{{"9", 0, 7 * time.Second, "Curtain"}})
	tt.Frame()
	if _, ok := tt.Find("Text 2"); ok || n != changes || !tt.HasText("Curtain") || !tt.HasText("0:07.000") {
		t.Fatalf("the app's cues: changes %d, texts %v", n, tt.Texts())
	}
}

func TestSubtitleEditorAddRemove(t *testing.T) {
	cues := ui.NewSignalFunc([]SubtitleCue{{"1", 0, 2 * time.Second, "a"}}, nil)
	n := 0
	tt := subtitleTester(t, cues, false, &n)
	if err := tt.Click("Add cue"); err != nil {
		t.Fatal(err)
	}
	if v := cues.Peek(); len(v) != 2 || v[1].Start != 2*time.Second || v[1].End != 4*time.Second {
		t.Fatalf("added %+v", v)
	}
	if err := tt.Click("Remove cue 1"); err != nil {
		t.Fatal(err)
	}
	if v := cues.Peek(); len(v) != 1 || v[0].Start != 2*time.Second || n != 2 {
		t.Fatalf("removed %+v, changes %d", v, n)
	}
}

func TestSubtitleEditorAddShowsTheRow(t *testing.T) {
	cues := ui.NewSignalFunc([]SubtitleCue{}, nil)
	n := 0
	tt := subtitleTester(t, cues, false, &n)
	if err := tt.Click("Add cue"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.Find("Text 1"); !ok {
		t.Fatalf("first cue not shown: %v", tt.Texts())
	}
	for range 8 {
		if err := tt.Click("Add cue"); err != nil {
			t.Fatal(err)
		}
	}
	tt.Frame()
	if _, ok := tt.Find("Text 9"); !ok || n != 9 {
		t.Fatalf("added cue not scrolled to, changes %d: %v", n, tt.Texts())
	}
}

func TestSubtitleEditorBuildsOnlyVisible(t *testing.T) {
	list := make([]SubtitleCue, 100000)
	for i := range list {
		list[i] = SubtitleCue{fmt.Sprint(i), time.Duration(i) * time.Second, time.Duration(i)*time.Second + 900*time.Millisecond, "line"}
	}
	cues := ui.NewSignalFunc(list, nil)
	n := 0
	tt := subtitleTester(t, cues, false, &n)
	tt.Frame()
	built := 0
	for _, x := range tt.Texts() {
		if strings.HasPrefix(x, "Remove cue ") {
			built++
		}
	}
	if built == 0 || built > 20 {
		t.Fatalf("built %d rows of 100000", built)
	}
}

func TestSubtitleEditorDisabled(t *testing.T) {
	cues := ui.NewSignalFunc([]SubtitleCue{{"1", 0, 2 * time.Second, "a"}}, nil)
	n := 0
	tt := subtitleTester(t, cues, true, &n)
	_ = tt.Click("Add cue")
	_ = tt.Click("Remove cue 1")
	_ = tt.Click("Text 1")
	tt.Type("x")
	if v := cues.Peek(); len(v) != 1 || v[0].Text != "a" || n != 0 {
		t.Fatalf("disabled editor changed %+v", v)
	}
}

func TestSubtitleEditorSnapshot(t *testing.T) {
	cues := ui.NewSignalFunc([]SubtitleCue{
		{"1", 0, 2500 * time.Millisecond, "The curtain rises."},
		{"2", 2 * time.Second, 5 * time.Second, "Welcome to the masquerade."},
		{"3", 6 * time.Second, 9 * time.Second, "Ave Mujica."},
	}, nil)
	snapshot(t, "subtitle_editor", 640, 300, func() {
		ui.Column().Style(s.Padding(20), s.Width(600)).Children(func() {
			SubtitleEditor(cues, SubtitleEditorOptions{Height: 200})
		})
	})
}
