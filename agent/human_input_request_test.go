package agent

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type humanEvent struct{ Submitted, TimedOut bool }

func humanTester(answer *ui.Signal[string], opts HumanInputRequestOptions, got *[]humanEvent, disabled bool) (*ui.Tester, *int) {
	changes := new(int)
	opts.OnTimeout = func() { *got = append(*got, humanEvent{TimedOut: true}) }
	return ui.NewTester(view(func() {
		HumanInputRequest(answer, func() { *got = append(*got, humanEvent{Submitted: true}) }, opts).Disabled(disabled).
			OnChange(func() { *changes++ })
	}), 560, 400), changes
}

func TestHumanInputRequestOptionAndFree(t *testing.T) {
	sig := ui.NewSignal("")
	answer := sig.Peek
	opts := HumanInputRequestOptions{Question: "Which hall for the ball?", Options: []string{"East wing", "Great hall"}, AllowFree: true}
	var got []humanEvent
	tt, changes := humanTester(sig, opts, &got, false)
	_ = tt.Click("Send answer") // disabled while blank
	if len(got) != 0 {
		t.Fatal("blank answer sent")
	}
	_ = tt.Click("Great hall")
	if answer() != "Great hall" {
		t.Fatalf("option: %q", answer())
	}
	if *changes != 1 {
		t.Fatalf("changes %d", *changes)
	}
	_ = tt.Click("Or write your own answer")
	tt.Type("The garden")
	if answer() != "The garden" {
		t.Fatalf("free: %q", answer())
	}
	tt.Key(0, ui.KeyEnter)
	if len(got) != 1 || !got[0].Submitted {
		t.Fatalf("Enter: %+v", got)
	}
}

func TestHumanInputRequestDeadline(t *testing.T) {
	sig := ui.NewSignal("East wing")
	var got []humanEvent
	var deadline time.Time
	tt := ui.NewTester(view(func() {
		deadline = ui.Current().Now().Add(75 * time.Second)
		opts := HumanInputRequestOptions{Question: "Which hall?", Options: []string{"East wing"}, Deadline: deadline,
			OnTimeout: func() { got = append(got, humanEvent{TimedOut: true}) }}
		HumanInputRequest(sig, func() { got = append(got, humanEvent{Submitted: true}) }, opts)
	}), 560, 400)
	found := false
	for _, s := range tt.Texts() {
		found = found || strings.HasPrefix(s, "Answer within 1 m 1")
	}
	if !found {
		t.Fatalf("countdown missing: %q", tt.Texts())
	}
	tt.Advance(76 * time.Second)
	tt.Frame()
	if len(got) != 1 || !got[0].TimedOut || !tt.HasText("The agent stopped waiting") {
		t.Fatalf("timeout: %+v %q", got, tt.Texts())
	}
	_ = tt.Click("Send answer")
	if len(got) != 1 {
		t.Fatal("answer sent after the deadline")
	}
}

func TestHumanInputRequestDisabledAndRules(t *testing.T) {
	sig := ui.NewSignal("")
	answer := sig.Peek
	opts := HumanInputRequestOptions{Question: "Which hall?", Options: []string{"East wing"}}
	var got []humanEvent
	tt, _ := humanTester(sig, opts, &got, true)
	_ = tt.Click("East wing")
	if answer() != "" {
		t.Fatal("disabled request changed the answer")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("no options and no free answer did not panic")
		}
	}()
	humanTester(sig, HumanInputRequestOptions{Question: "x"}, &got, false)
}

func TestHumanInputRequestSnapshot(t *testing.T) {
	snapshot(t, "human_input_request", 520, 300, func() {
		answer := ui.NewSignal("Great hall")
		ui.Column().Style(s.Padding(16)).Children(func() {
			HumanInputRequest(answer, func() {}, HumanInputRequestOptions{Question: "Which hall should host the masquerade?",
				Options: []string{"East wing", "Great hall"}, AllowFree: true})
		})
	})
}

func TestHumanInputRequestFollowsAnswer(t *testing.T) {
	sig := ui.NewSignal("")
	var got []humanEvent
	tt, changes := humanTester(sig, HumanInputRequestOptions{Question: "Which hall?", Options: []string{"East wing"}}, &got, false)
	sig.Set("East wing")
	tt.Frame()
	if a, ok := tt.AccessNamed("East wing"); !ok || !a.Checked || *changes != 0 {
		t.Fatalf("outside set: %+v changes %d", a, *changes)
	}
}
