package git

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// PullRequestState is where a pull request stands.
type PullRequestState int

const (
	PullRequestOpen PullRequestState = iota
	PullRequestDraft
	PullRequestMerged
	PullRequestClosed
)

// ReviewState is a reviewer's verdict.
type ReviewState int

const (
	ReviewPending ReviewState = iota
	ReviewApproved
	ReviewChangesRequested
)

// Reviewer is a person asked to review.
type Reviewer struct {
	Name  string
	State ReviewState
}

// PullRequest is what a PullRequestCard shows; the caller fetches it.
type PullRequest struct {
	Number     int
	Title      string
	Author     string
	State      PullRequestState
	Head, Base string
	// Checks counts CI results.
	ChecksPassed, ChecksFailed, ChecksPending int
	Reviewers                                 []Reviewer
	Added, Deleted, Files                     int
}

// PullRequestCardOptions configure a PullRequestCard.
type PullRequestCardOptions struct {
	// OnOpen runs on a click on the title.
	OnOpen func()
}

// PullRequestCard summarizes a pull request.
func PullRequestCard(pr func() PullRequest, opts PullRequestCardOptions) ui.Element {
	if pr == nil {
		panic("mujica: PullRequestCard requires non-nil pr")
	}
	get := func() PullRequest {
		p := pr()
		if p.Number <= 0 || p.Title == "" {
			panic("mujica: PullRequest needs a positive Number and a Title")
		}
		if p.ChecksPassed < 0 || p.ChecksFailed < 0 || p.ChecksPending < 0 || p.Files < 0 {
			panic("mujica: PullRequest counts must not be negative")
		}
		return p
	}
	ui.Untrack(get)
	k := core.Tokens()
	u := core.Density().Unit()
	small := core.FontSize(theme.CaptionSize)
	card := ui.Column().Style(s.Align(s.Stretch), s.Gap(u*2), s.Padding(u*4), s.Background(k.Surface),
		s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.Radius(theme.CardRadius))
	return card.Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(u*2)).Children(func() {
			ui.DynamicOn(func() PullRequestState { return get().State }, pullRequestStateBadge)
			ui.ButtonBase().OnClick(func() {
				slog.Debug("mujica: pull request card open", "number", get().Number)
				if opts.OnOpen != nil {
					opts.OnOpen()
				}
			}).Role(ui.RoleLink).Label(func() string { p := get(); return fmt.Sprintf("#%d %s", p.Number, p.Title) }).
				Style(s.Justify(s.Start), s.Gap(u*2), s.Padding(u, u), s.Radius(theme.ControlRadius), s.Shrink(1), s.MinWidth(0),
					s.Cursor(s.CursorPointer), s.Hover(s.Background(k.SurfaceHover)), core.ColorFade).Children(func() {
				ui.Text(func() string { return get().Title }).Style(s.FontWeight(600), s.SingleLine(true), s.MinWidth(0))
				ui.Text(func() string { return fmt.Sprintf("#%d", get().Number) }).Style(s.TextColor(k.TextMuted), s.FontFeatures("tnum"), s.NoShrink(true))
			})
		})
		ui.Dynamic(func() {
			p := get()
			ui.Row().Style(s.Align(s.Center), s.Gap(u*2), s.FontSize(small), s.TextColor(k.TextMuted), s.Wrap(true)).Children(func() {
				ui.Text(p.Author).Style(s.FontWeight(600), s.TextColor(k.Text))
				if p.Head != "" && p.Base != "" {
					ui.Icon(icons.Must("git-pull-request")).Style(s.Size(12, 12))
					ui.Text(p.Head+" → "+p.Base).Style(s.Font(theme.MonoFont), s.SingleLine(true), s.MaxWidth(320))
				}
			})
			ui.Row().Style(s.Align(s.Center), s.Gap(u*4), s.Wrap(true), s.FontSize(small)).Children(func() {
				pullRequestChecks(p)
				if len(p.Reviewers) > 0 {
					ui.Row().Style(s.Align(s.Center), s.Gap(u*2)).Children(func() {
						for _, r := range p.Reviewers {
							pullRequestReviewer(r)
						}
					})
				}
				ui.Spacer()
				ui.Text(fmt.Sprintf(core.Msg("pull_request_card.files"), p.Files)).Style(s.TextColor(k.TextMuted), s.FontFeatures("tnum"))
				DiffStat(func() int { return p.Added }, func() int { return p.Deleted }, DiffStatOptions{})
			})
		})
	})
}

func pullRequestStateBadge(st PullRequestState) {
	k := core.Tokens()
	u := core.Density().Unit()
	icon, col, key := "git-pull-request", k.Success, "open"
	switch st {
	case PullRequestOpen:
	case PullRequestDraft:
		icon, col, key = "git-pull-request", k.TextMuted, "draft"
	case PullRequestMerged:
		icon, col, key = "git-merge", k.AccentText, "merged"
	case PullRequestClosed:
		icon, col, key = "circle-x", k.Danger, "closed"
	default:
		panic("mujica: unknown PullRequestState")
	}
	ui.Row().Style(s.Align(s.Center), s.Gap(u), s.Padding(2, u*2), s.Radius(theme.ControlRadius), s.BorderWidth(theme.BorderWidth),
		s.BorderColor(col), s.TextColor(col), s.NoShrink(true)).Children(func() {
		ui.Icon(icons.Must(icon)).Style(s.Size(14, 14))
		ui.Text(core.Msg("pull_request_card."+key)).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.FontWeight(600), s.SingleLine(true))
	})
}

func pullRequestChecks(pr PullRequest) {
	k := core.Tokens()
	u := core.Density().Unit()
	ui.Row().Style(s.Align(s.Center), s.Gap(u*3)).Children(func() {
		for _, ch := range []struct {
			n         int
			icon, key string
			col       s.Color
		}{
			{pr.ChecksPassed, "circle-check", "pull_request_card.passed", k.Success},
			{pr.ChecksFailed, "circle-x", "pull_request_card.failed", k.Danger},
			{pr.ChecksPending, "clock", "pull_request_card.pending", k.Warning},
		} {
			if ch.n == 0 {
				continue
			}
			name := fmt.Sprintf(core.Msg(ch.key), ch.n)
			ui.Row().Style(s.Align(s.Center), s.Gap(u), s.TextColor(ch.col)).Label(name).Tooltip(name).Children(func() {
				ui.Icon(icons.Must(ch.icon)).Style(s.Size(14, 14))
				ui.Text(fmt.Sprint(ch.n)).Style(s.FontFeatures("tnum"))
			})
		}
	})
}

func pullRequestReviewer(r Reviewer) {
	k := core.Tokens()
	key, icon, col := "pull_request_card.review_pending", "clock", k.TextMuted
	switch r.State {
	case ReviewPending:
	case ReviewApproved:
		key, icon, col = "pull_request_card.approved", "check", k.Success
	case ReviewChangesRequested:
		key, icon, col = "pull_request_card.changes", "circle-alert", k.Danger
	default:
		panic("mujica: unknown ReviewState")
	}
	name := r.Name + ": " + core.Msg(key)
	ui.Box().Style(s.Size(28, 28), s.NoShrink(true)).Label(name).Tooltip(name).Children(func() {
		display.Avatar(r.Name, display.AvatarOptions{Size: 24}).Style(s.Position(s.Absolute), s.Left(0), s.Top(0))
		ui.Box().Style(s.Size(14, 14), s.Radius(7), s.Background(k.Surface), s.Align(s.Center), s.Justify(s.Center), s.Position(s.Absolute),
			s.Right(0), s.Bottom(0), s.TextColor(col)).Children(func() { ui.Icon(icons.Must(icon)).Style(s.Size(10, 10)) })
	})
}
