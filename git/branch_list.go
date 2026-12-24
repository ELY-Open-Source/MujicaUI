package git

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Branch is a local or remote branch.
type Branch struct {
	// Name is unique; remote names carry the remote, as origin/main.
	Name   string
	Remote bool
	// Current marks the checked-out branch.
	Current bool
	// Upstream is the tracked remote branch, if any.
	Upstream      string
	Ahead, Behind int
}

// GitAction is a row action of a version-control list.
type GitAction struct {
	ID    string
	Label string
	// Icon names an icon from icons/.
	Icon string
}

// BranchListOptions configure a BranchList.
type BranchListOptions struct {
	// Actions show on every row; OnAction gets their IDs.
	Actions []GitAction
	// Status and Error follow and show the load state.
	Status func() data.DataStatus
	Error  func() string
	// OnAction runs on a row action with its ID and the branch name.
	OnAction func(action, item string)
	// OnSubmit runs on Enter or a double click on a branch.
	OnSubmit func(Branch)
}

// BranchList shows branches with upstream and ahead/behind counts.
func BranchList[V ui.ListValue[Branch]](selected *ui.Signal[string], branches V, opts BranchListOptions) ui.Element {
	gitListCheck("BranchList", selected, branches, "branches")
	gitActionsCheck(opts.Actions)
	empty := core.Msg("branch_list.empty")
	return data.List(selected, branches, data.ListOptions[Branch, string]{
		Key:    branchKey,
		Label:  func(b Branch) string { return b.Name },
		Status: opts.Status, Error: opts.Error, Empty: func() string { return empty },
		OnSubmit: opts.OnSubmit,
	}, func(b Branch) {
		branchListRow(b)
		gitRowActions(opts.Actions, b.Name, opts.OnAction)
	})
}

func branchKey(b Branch) string {
	if b.Name == "" {
		panic("mujica: Branch needs a Name")
	}
	if b.Ahead < 0 || b.Behind < 0 {
		panic("mujica: Branch Ahead and Behind must not be negative")
	}
	return b.Name
}

func branchListRow(b Branch) {
	k := core.Tokens()
	u := core.Density().Unit()
	small := core.FontSize(theme.CaptionSize)
	ui.Box().Style(s.Size(16, 16), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.TextColor(k.AccentText)).Role(ui.RoleNone).Children(func() {
		if b.Current {
			ui.Icon(icons.Must("check")).Style(s.Size(14, 14))
		}
	})
	ui.Icon(icons.Must("git-branch")).Style(s.Size(14, 14), s.NoShrink(true), s.TextColor(k.TextMuted))
	name := ui.Text(b.Name).Style(s.SingleLine(true), s.MinWidth(0), s.Shrink(1))
	if b.Current {
		name.Style(s.FontWeight(600))
		ui.Text(core.Msg("branch_list.current")).Style(s.FontSize(small), s.TextColor(k.AccentText), s.NoShrink(true))
	}
	ui.Spacer()
	if b.Upstream != "" {
		ui.Row().Style(s.Gap(u), s.Align(s.Center), s.NoShrink(true), s.TextColor(k.TextMuted)).Children(func() {
			ui.Text(b.Upstream).Style(s.FontSize(small), s.SingleLine(true), s.MaxWidth(160))
			if b.Ahead > 0 {
				ui.Text(fmt.Sprintf("↑%d", b.Ahead)).Style(s.FontSize(small), s.FontFeatures("tnum")).Label(fmt.Sprintf(core.Msg("branch_list.ahead"), b.Ahead))
			}
			if b.Behind > 0 {
				ui.Text(fmt.Sprintf("↓%d", b.Behind)).Style(s.FontSize(small), s.FontFeatures("tnum")).Label(fmt.Sprintf(core.Msg("branch_list.behind"), b.Behind))
			}
		})
	}
}

// gitActionsCheck panics on incomplete or duplicate actions.
func gitActionsCheck(actions []GitAction) {
	seen := map[string]bool{}
	for _, a := range actions {
		if a.ID == "" || a.Label == "" || a.Icon == "" {
			panic("mujica: GitAction needs an ID, Label and Icon")
		}
		if seen[a.ID] {
			panic("mujica: duplicate GitAction " + a.ID)
		}
		seen[a.ID] = true
		icons.Must(a.Icon)
	}
}

// gitRowActions shows row actions and reports the one used.
func gitRowActions(actions []GitAction, item string, onAction func(action, item string)) {
	for _, a := range actions {
		core.IconAction(icons.Must(a.Icon), a.Label, func() {
			slog.Debug("mujica: git list action", "action", a.ID, "item", item)
			if onAction != nil {
				onAction(a.ID, item)
			}
		}).Tooltip(a.Label).Style(s.NoShrink(true))
	}
}
