package git

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// GitTag is a tag and the commit it names.
type GitTag struct {
	Name   string
	Target string
	// Annotation is the tag message; empty for a lightweight tag.
	Annotation string
}

// TagListOptions configure a TagList.
type TagListOptions struct {
	// Status and Error follow and show the load state.
	Status func() data.DataStatus
	Error  func() string
	// OnAction runs on "jump" with the target hash.
	OnAction func(action, item string)
	// OnSubmit runs on Enter or a double click on a tag.
	OnSubmit func(GitTag)
}

// TagList shows tags; the action "jump" carries the target hash.
func TagList[V ui.ListValue[GitTag]](selected *ui.Signal[string], tags V, opts TagListOptions) ui.Element {
	gitListCheck("TagList", selected, tags, "tags")
	k := core.Tokens()
	empty := core.Msg("tag_list.empty")
	actions := []GitAction{{ID: "jump", Label: core.Msg("tag_list.jump"), Icon: "git-commit-horizontal"}}
	return data.List(selected, tags, data.ListOptions[GitTag, string]{
		Key:    tagListKey,
		Label:  func(t GitTag) string { return t.Name },
		Status: opts.Status, Error: opts.Error, Empty: func() string { return empty },
		OnSubmit: opts.OnSubmit,
	}, func(t GitTag) {
		small := core.FontSize(theme.CaptionSize)
		ui.Icon(icons.Must("tag")).Style(s.Size(14, 14), s.NoShrink(true), s.TextColor(k.TextMuted))
		ui.Text(t.Name).Style(s.FontWeight(600), s.SingleLine(true), s.NoShrink(true), s.MaxWidth(200))
		ui.Text(t.Annotation).Style(s.FontSize(small), s.TextColor(k.TextMuted), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
		ui.Text(gitShortHash(t.Target)).Style(s.Font(theme.MonoFont), s.FontSize(small), s.TextColor(k.AccentText), s.NoShrink(true))
		gitRowActions(actions, t.Target, opts.OnAction)
	})
}

func tagListKey(t GitTag) string {
	if t.Name == "" || t.Target == "" {
		panic("mujica: GitTag needs a Name and a Target")
	}
	return t.Name
}
