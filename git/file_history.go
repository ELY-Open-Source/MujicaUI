package git

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// FileHistoryOptions configure a FileHistory.
type FileHistoryOptions struct {
	// TimeFormat lays out commit times; empty means "2006-01-02 15:04".
	TimeFormat string
	// Status and Error follow and show the load state.
	Status func() data.DataStatus
	Error  func() string
	// OnAction runs on a row action, "diff", with the commit hash.
	OnAction func(action, item string)
	// OnSubmit runs on Enter or a double click on a commit.
	OnSubmit func(Commit)
}

// FileHistory lists commits that changed path; the action "diff" opens one.
func FileHistory[P ui.StringValue, V ui.ListValue[Commit]](selected *ui.Signal[string], path P, commits V, opts FileHistoryOptions) ui.Element {
	gitListCheck("FileHistory", selected, commits, "commits")
	if core.IsNil(path) {
		panic("mujica: FileHistory needs a path")
	}
	read := core.Str(path)
	name := func() string {
		p := read()
		if p == "" {
			panic("mujica: FileHistory needs a path")
		}
		return p
	}
	ui.Untrack(name)
	k := core.Tokens()
	u := core.Density().Unit()
	layout := gitTimeLayout(opts.TimeFormat)
	empty := core.Msg("file_history.empty")
	ornament := func() s.Color { r := core.Resolved(); return r.Ornament.Mix(r.Text, 0.35) }
	col := ui.Column().Style(s.Align(s.Stretch), s.Gap(u*2))
	return col.Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(u*2)).Children(func() {
			ui.Icon(icons.Must("history")).Style(s.Size(16, 16), s.TextColor(ornament))
			ui.Text(name).Style(s.Font(theme.MonoFont), s.FontWeight(600), s.SingleLine(true), s.MinWidth(0))
			ui.Text(core.Msg("file_history.title")).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.NoShrink(true))
		})
		actions := []GitAction{{ID: "diff", Label: core.Msg("file_history.diff"), Icon: "arrow-left-right"}}
		list := data.List(selected, commits, data.ListOptions[Commit, string]{
			Key:    gitCommitHash,
			Label:  func(cm Commit) string { return cm.Subject },
			Status: opts.Status, Error: opts.Error, Empty: func() string { return empty },
			OnSubmit: opts.OnSubmit,
		}, func(cm Commit) {
			commitListRow(cm, layout)
			gitRowActions(actions, cm.Hash, opts.OnAction)
		}).Style(s.Grow(1))
		list.OnChange(func() { col.SetChanged() })
	})
}
