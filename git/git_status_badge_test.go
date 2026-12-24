package git

import (
	"testing"

	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func TestGitStatusBadgeLettersAndNames(t *testing.T) {
	tt := show(t, 400, 80, func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			for s := GitModified; s <= GitCopied; s++ {
				GitStatusBadge(s, GitStatusBadgeOptions{})
			}
		})
	})
	for i, name := range []string{"Modified", "Added", "Deleted", "Untracked", "Renamed", "Copied"} {
		if _, ok := tt.Find(name); !ok {
			t.Errorf("no badge named %q", name)
		}
		if got := GitStatus(i).Letter(); got != string("MADURC"[i]) {
			t.Errorf("letter %d = %q", i, got)
		}
	}
	if !tt.HasText("R") || !tt.HasText("U") {
		t.Fatalf("letters not shown: %q", tt.Texts())
	}
}

func TestGitStatusBadgeLabelAndInvalid(t *testing.T) {
	tt := snaptest.Open(t, 300, 80, core.Settings{Locale: core.ZhCN}, ui.TesterOptions{}, func() {
		GitStatusBadge(GitDeleted, GitStatusBadgeOptions{ShowLabel: true})
	})
	if !tt.HasText("已删除") {
		t.Fatalf("label missing: %q", tt.Texts())
	}
	defer func() {
		if recover() == nil {
			t.Fatal("unknown status did not panic")
		}
	}()
	render(func() {
		GitStatusBadge(GitStatus(9), GitStatusBadgeOptions{})
	})
}

func TestGitStatusBadgeSnapshot(t *testing.T) {
	snapshot(t, "git_status_badge", 520, 90, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
			ui.Row().Style(s.Gap(10)).Children(func() {
				for s := GitModified; s <= GitCopied; s++ {
					GitStatusBadge(s, GitStatusBadgeOptions{})
				}
			})
			ui.Row().Style(s.Gap(14)).Children(func() {
				for _, s := range []GitStatus{GitModified, GitAdded, GitDeleted} {
					GitStatusBadge(s, GitStatusBadgeOptions{ShowLabel: true})
				}
			})
		})
	})
}
