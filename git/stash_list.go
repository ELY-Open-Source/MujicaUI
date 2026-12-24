package git

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Stash is one stash entry.
type Stash struct {
	// Ref names the entry, as stash@{0}.
	Ref     string
	Message string
	Branch  string
}

// StashListOptions configure a StashList.
type StashListOptions struct {
	// Status and Error follow and show the load state.
	Status func() data.DataStatus
	Error  func() string
	// OnAction runs on "apply", "pop" or "drop" with the stash ref.
	OnAction func(action, item string)
	// OnSubmit runs on Enter or a double click on a stash.
	OnSubmit func(Stash)
}

// StashList shows stashes with apply, pop and drop actions.
func StashList[V ui.ListValue[Stash]](selected *ui.Signal[string], stashes V, opts StashListOptions) ui.Element {
	gitListCheck("StashList", selected, stashes, "stashes")
	k := core.Tokens()
	actions := []GitAction{
		{ID: "apply", Label: core.Msg("stash_list.apply"), Icon: "check"},
		{ID: "pop", Label: core.Msg("stash_list.pop"), Icon: "upload"},
		{ID: "drop", Label: core.Msg("stash_list.drop"), Icon: "trash-2"},
	}
	empty := core.Msg("stash_list.empty")
	return data.List(selected, stashes, data.ListOptions[Stash, string]{
		Key:    stashListKey,
		Label:  func(st Stash) string { return st.Message },
		Status: opts.Status, Error: opts.Error, Empty: func() string { return empty },
		OnSubmit: opts.OnSubmit,
	}, func(st Stash) {
		small := core.FontSize(theme.CaptionSize)
		ui.Icon(icons.Must("archive")).Style(s.Size(14, 14), s.NoShrink(true), s.TextColor(k.TextMuted))
		ui.Text(st.Ref).Style(s.Font(theme.MonoFont), s.FontSize(small), s.TextColor(k.AccentText), s.NoShrink(true))
		ui.Text(st.Message).Style(s.SingleLine(true), s.Grow(1), s.MinWidth(0))
		if st.Branch != "" {
			ui.Text(st.Branch).Style(s.FontSize(small), s.TextColor(k.TextMuted), s.SingleLine(true), s.MaxWidth(140), s.NoShrink(true))
		}
		gitRowActions(actions, st.Ref, opts.OnAction)
	})
}

func stashListKey(st Stash) string {
	if st.Ref == "" {
		panic("mujica: Stash needs a Ref")
	}
	return st.Ref
}
