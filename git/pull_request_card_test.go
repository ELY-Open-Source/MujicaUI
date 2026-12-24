package git

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func pullRequestSample() PullRequest {
	return PullRequest{Number: 318, Title: "Git components 301–320", Author: "Sakiko", State: PullRequestOpen,
		Head: "feature/git", Base: "main", ChecksPassed: 12, ChecksFailed: 1, ChecksPending: 2,
		Reviewers: []Reviewer{{Name: "Uika", State: ReviewApproved}, {Name: "Mutsumi", State: ReviewChangesRequested}, {Name: "Umiri"}},
		Added:     2412, Deleted: 310, Files: 46}
}

func TestPullRequestCardShowsAndOpens(t *testing.T) {
	opens := 0
	disabled := ui.NewSignal(false)
	tt := show(t, 700, 240, func() {
		PullRequestCard(pullRequestSample, PullRequestCardOptions{OnOpen: func() { opens++ }}).Disabled(disabled.Get)
	})
	for _, name := range []string{"Open", "#318", "feature/git → main", "12 checks passed", "1 checks failed", "2 checks pending",
		"Uika: approved", "Mutsumi: changes requested", "Umiri: review pending", "46 files", "2412 additions, 310 deletions"} {
		if _, ok := tt.Find(name); !ok {
			t.Errorf("missing %q", name)
		}
	}
	if err := tt.Click("Git components 301–320"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if opens != 2 {
		t.Fatalf("opens %d", opens)
	}
	disabled.Set(true)
	tt.Frame()
	_ = tt.Click("Git components 301–320")
	if opens != 2 {
		t.Fatal("disabled card opened")
	}
}

func TestPullRequestCardStatesAndInvalid(t *testing.T) {
	for st, word := range map[PullRequestState]string{PullRequestDraft: "Draft", PullRequestMerged: "Merged", PullRequestClosed: "Closed"} {
		pr := pullRequestSample()
		pr.State = st
		tt := show(t, 700, 240, func() {
			PullRequestCard(func() PullRequest { return pr }, PullRequestCardOptions{})
		})
		if !tt.HasText(word) {
			t.Errorf("state %d: %q", st, tt.Texts())
		}
	}
	for _, pr := range []PullRequest{{Title: "x"}, {Number: 1}, {Number: 1, Title: "x", Files: -1}, {Number: 1, Title: "x", State: 9}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%+v did not panic", pr)
				}
			}()
			render(func() {
				PullRequestCard(func() PullRequest { return pr }, PullRequestCardOptions{})
			})
		}()
	}
}

func TestPullRequestCardSnapshot(t *testing.T) {
	snapshot(t, "pull_request_card", 640, 300, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
			PullRequestCard(pullRequestSample, PullRequestCardOptions{})
			pr := pullRequestSample()
			pr.Number, pr.State, pr.Title, pr.Reviewers, pr.ChecksFailed, pr.ChecksPending = 301, PullRequestMerged, "Diff viewer", nil, 0, 0
			PullRequestCard(func() PullRequest { return pr }, PullRequestCardOptions{})
		})
	})
}
