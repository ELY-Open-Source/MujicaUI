package git

import (
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Commit is one commit of a history, newest first.
type Commit struct {
	Hash    string
	Parents []string
	Author  string
	When    time.Time
	Subject string
	// Refs are branch and tag names pointing at the commit.
	Refs []string
}

// CommitListOptions configure a CommitList.
type CommitListOptions struct {
	// TimeFormat lays out commit times; empty means "2006-01-02 15:04".
	TimeFormat string
	// Status and Error follow and show the load state.
	Status func() data.DataStatus
	Error  func() string
	// OnSubmit runs on Enter or a double click on a commit.
	OnSubmit func(Commit)
}

// CommitList shows commits to choose from; give it a height.
func CommitList[V ui.ListValue[Commit]](selected *ui.Signal[string], commits V, opts CommitListOptions) ui.Element {
	gitListCheck("CommitList", selected, commits, "commits")
	layout := gitTimeLayout(opts.TimeFormat)
	empty := core.Msg("commit_list.empty")
	e := data.List(selected, commits, data.ListOptions[Commit, string]{
		Key:    gitCommitHash,
		Label:  func(cm Commit) string { return cm.Subject },
		Status: opts.Status, Error: opts.Error, Empty: func() string { return empty },
		OnSubmit: func(cm Commit) {
			slog.Debug("mujica: commit list choose", "hash", cm.Hash, "open", true)
			if opts.OnSubmit != nil {
				opts.OnSubmit(cm)
			}
		},
	}, func(cm Commit) { commitListRow(cm, layout) })
	return e.OnChange(func() { slog.Debug("mujica: commit list choose", "hash", selected.Peek(), "open", false) })
}

// gitListCheck panics on a nil selection or items.
func gitListCheck(name string, selected *ui.Signal[string], items any, what string) {
	if selected == nil {
		panic("mujica: " + name + " requires non-nil selected")
	}
	if core.IsNil(items) {
		panic("mujica: " + name + " requires non-nil " + what)
	}
}

func commitListRow(cm Commit, layout string) {
	k := core.Tokens()
	gitRefs(cm.Refs)
	ui.Text(cm.Subject).Style(s.SingleLine(true), s.Grow(1), s.MinWidth(0))
	small := core.FontSize(theme.CaptionSize)
	ui.Text(cm.Author).Style(s.FontSize(small), s.TextColor(k.TextMuted), s.SingleLine(true), s.MaxWidth(140), s.NoShrink(true))
	ui.Text(gitShortHash(cm.Hash)).Style(s.Font(theme.MonoFont), s.FontSize(small), s.TextColor(k.AccentText), s.NoShrink(true))
	ui.Text(cm.When.Format(layout)).Style(s.FontSize(small), s.FontFeatures("tnum"), s.TextColor(k.TextMuted), s.NoShrink(true))
}

// gitRefs shows branch and tag names as small outlined pills.
func gitRefs(refs []string) {
	k := core.Tokens()
	u := core.Density().Unit()
	for _, ref := range refs {
		ui.Text(ref).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.FontWeight(600), s.TextColor(k.AccentText), s.SingleLine(true),
			s.Padding(0, u*1.5), s.Radius(theme.ControlRadius), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.AccentText),
			s.NoShrink(true), s.MaxWidth(160))
	}
}

func gitCommitHash(cm Commit) string {
	if cm.Hash == "" {
		panic("mujica: Commit needs a Hash")
	}
	return cm.Hash
}

// gitShortHash is the first seven characters of a hash.
func gitShortHash(h string) string {
	if len(h) > 7 {
		return h[:7]
	}
	return h
}

func gitTimeLayout(f string) string {
	if f == "" {
		return "2006-01-02 15:04"
	}
	return f
}
