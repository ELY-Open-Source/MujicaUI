package git

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func branchSample() []Branch {
	return []Branch{
		{Name: "main", Current: true, Upstream: "origin/main", Ahead: 2, Behind: 1},
		{Name: "feature/graph", Upstream: "origin/feature/graph"},
		{Name: "fix/blame"},
		{Name: "origin/main", Remote: true},
		{Name: "origin/release", Remote: true},
	}
}

func TestBranchListRowsAndActions(t *testing.T) {
	selected := ui.NewSignal("")
	changed := 0
	var acted [][2]string
	actions := []GitAction{{ID: "checkout", Label: "Check out", Icon: "git-branch"}, {ID: "delete", Label: "Delete", Icon: "trash-2"}}
	tt := show(t, 700, 340, func() {
		BranchList(selected, branchSample(), BranchListOptions{Actions: actions, OnAction: func(a, item string) {
			acted = append(acted, [2]string{a, item})
		}}).Style(s.Height(300)).OnChange(func() { changed++ })
	})
	if !tt.HasText("current") || !tt.HasText("origin/feature/graph") {
		t.Fatalf("current, ahead, behind: %q", tt.Texts())
	}
	for _, name := range []string{"2 ahead of upstream", "1 behind upstream"} {
		if _, ok := tt.Find(name); !ok {
			t.Fatalf("%q not shown", name)
		}
	}
	r, _ := tt.Find("fix/blame")
	if err := tt.Click("fix/blame"); err != nil {
		t.Fatal(err)
	}
	if key := selected.Peek(); key != "fix/blame" || changed != 1 {
		t.Fatalf("selected %q changed %d", key, changed)
	}
	// The third row's Delete button sits at the row's right end.
	tt.ClickAt(ui.Point{X: 700 - 60, Y: r.Y + r.H/2})
	if len(acted) != 1 || acted[0] != [2]string{"delete", "fix/blame"} {
		t.Fatalf("actions %q", acted)
	}
}

func TestBranchListFollowsSelection(t *testing.T) {
	selected := ui.NewSignal("main")
	tt := show(t, 700, 340, func() { BranchList(selected, branchSample(), BranchListOptions{}).Style(s.Height(300)) })
	before := slices.Clone(tt.Image().Pix)
	selected.Set("fix/blame")
	tt.Frame()
	if slices.Equal(before, tt.Image().Pix) {
		t.Fatal("look did not follow the selection")
	}
}

func TestBranchListInvalid(t *testing.T) {
	for name, tc := range map[string]struct {
		b []Branch
		a []GitAction
	}{
		"name":   {[]Branch{{}}, nil},
		"ahead":  {[]Branch{{Name: "x", Ahead: -1}}, nil},
		"action": {nil, []GitAction{{ID: "x"}}},
		"dup":    {nil, []GitAction{{ID: "x", Label: "X", Icon: "x"}, {ID: "x", Label: "Y", Icon: "x"}}},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("no panic")
				}
			}()
			render(func() {
				BranchList(ui.NewSignal(""), tc.b, BranchListOptions{Actions: tc.a}).Style(s.Height(100))
			})
		})
	}
}

func TestBranchListSnapshot(t *testing.T) {
	snapshot(t, "branch_list", 600, 260, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			BranchList(ui.NewSignal(""), branchSample(), BranchListOptions{Actions: []GitAction{{ID: "checkout", Label: "Check out", Icon: "git-branch"}}}).Style(s.Height(220))
		})
	})
}
