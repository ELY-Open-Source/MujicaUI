package project

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

func issueCardTester(task Task, opts IssueCardOptions, n *int, disabled ...bool) *ui.Tester {
	opts.Statuses, opts.Members, opts.Labels = projStatuses, projMembers, projLabels
	return ui.NewTester(func() {
		core.Use(func() core.Settings { return core.Settings{} }, func() {
			ui.Column().Style(s.Padding(16), s.Width(300)).Children(func() {
				o := opts
				o.OnOpen = func() { *n++ }
				IssueCard(func() Task { return task }, o).Disabled(len(disabled) > 0)
			})
		})
	}, 360, 260)
}

func TestIssueCardShowsFieldsAndActivates(t *testing.T) {
	n := 0
	tt := issueCardTester(projTasks()[1], IssueCardOptions{}, &n)
	for _, s := range []string{"AVE-2", "Tune the organ", "Bug", "Urgent", "Mutsumi Wakaba", "Uika Misumi"} {
		if !tt.HasText(s) {
			t.Fatalf("missing %q in %v", s, tt.Texts())
		}
	}
	_ = tt.Click("AVE-2 Tune the organ")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if n != 2 {
		t.Fatalf("activations %d", n)
	}
}

func TestIssueCardDisabledAndInvalid(t *testing.T) {
	n := 0
	tt := issueCardTester(projTasks()[0], IssueCardOptions{}, &n, true)
	_ = tt.Click("AVE-1 Write the overture")
	if n != 0 {
		t.Fatal("disabled card clicked")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic for an unknown status")
		}
	}()
	bad := projTasks()[0]
	bad.Status = "lost"
	issueCardTester(bad, IssueCardOptions{}, &n)
}

func TestIssueCardSnapshot(t *testing.T) {
	tasks := projTasks()
	snapshot(t, "issue_card", 640, 200, func() {
		ui.Row().Style(s.Padding(16), s.Gap(12), s.Align(s.Start)).Children(func() {
			for i, task := range tasks[:3] {
				ui.Box().Style(s.Width(190)).Children(func() {
					IssueCard(func() Task { return task }, IssueCardOptions{Statuses: projStatuses, Members: projMembers, Labels: projLabels, Selected: func() bool { return i == 1 }})
				})
			}
		})
	})
}

func TestIssueCardFocusRing(t *testing.T) {
	n := 0
	tt := issueCardTester(projTasks()[0], IssueCardOptions{}, &n)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Key(0, ui.KeyTab)
	r, ok := tt.Find("AVE-1 Write the overture")
	if !ok {
		t.Fatal("card missing")
	}
	img, found := tt.Image(), false
	for x := int(r.X) - 5; x < int(r.X)-1; x++ {
		for y := int(r.Y) + 8; y < int(r.Y+r.H)-8; y++ {
			if datetimeNear(img.RGBAAt(x, y), theme.Light().Focus) {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("card keyboard focus has no outer ring")
	}
}
