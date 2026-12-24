package agent

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// FileChange is a proposed edit; empty Old adds a file.
type FileChange struct {
	Path     string
	Old, New string
}

// FileDecision is a review state; zero is FilePending.
type FileDecision int

const (
	FilePending FileDecision = iota
	FileAccepted
	FileRejected
)

// agentDiff is a change's line diff.
type agentDiff struct {
	lines               []internal.DiffLine
	add, del, firstEdit int
}

// agentDiffOf follows the diff of change, computed anew only as its text changes.
func agentDiffOf(change func() FileChange) *ui.Memo[*agentDiff] {
	text := ui.NewMemo(func() [2]string {
		ch := change()
		return [2]string{ch.Old, ch.New}
	})
	return ui.NewMemo(func() *agentDiff {
		v := text.Get()
		d := &agentDiff{lines: internal.LineDiff(internal.SplitLines(v[0]), internal.SplitLines(v[1]))}
		d.add, d.del = internal.DiffStats(d.lines)
		for i, l := range d.lines {
			if l.Op != internal.DiffEqual {
				d.firstEdit = i
				break
			}
		}
		return d
	})
}

// agentDiffStats shows signed added and removed counts.
func agentDiffStats(diff *ui.Memo[*agentDiff]) {
	k := core.Tokens()
	size := core.FontSize(theme.CaptionSize + 1)
	format := core.Msg("file_change_card.stats")
	ui.Row().Style(s.Gap(core.Density().Unit()*1.5), s.NoShrink(true)).
		Label(func() string { return fmt.Sprintf(format, diff.Get().add, diff.Get().del) }).Children(func() {
		ui.Text(func() string { return fmt.Sprintf("+%d", diff.Get().add) }).Style(s.TextColor(k.Success), s.FontSize(size), s.Font(theme.MonoFont))
		ui.Text(func() string { return fmt.Sprintf("−%d", diff.Get().del) }).Style(s.TextColor(k.Danger), s.FontSize(size), s.Font(theme.MonoFont))
	})
}

// agentDiffRow draws one numbered, signed, tinted diff line.
func agentDiffRow(l internal.DiffLine) {
	k := core.Tokens()
	u := core.Density().Unit()
	sign, bg, fg := " ", s.Transparent, k.TextMuted
	switch l.Op {
	case internal.DiffInsert:
		sign, bg, fg = "+", k.Success.Alpha(0.14), k.Success
	case internal.DiffDelete:
		sign, bg, fg = "−", k.Danger.Alpha(0.14), k.Danger
	}
	num := func(n int) {
		text := ""
		if n != 0 {
			text = fmt.Sprint(n)
		}
		ui.Text(text).Style(s.Width(36), s.TextAlign(s.End), s.TextColor(k.TextMuted), s.NoShrink(true))
	}
	ui.Row().Style(s.Gap(u*2), s.Background(bg), s.Padding(0, u)).Children(func() {
		num(l.Old)
		num(l.New)
		ui.Text(sign).Style(s.TextColor(fg), s.Width(10), s.NoShrink(true))
		text := l.Text
		if text == "" {
			text = " "
		}
		ui.Text(text).Style(s.Grow(1), s.Shrink(1))
	})
}

// agentDiffView shows lines in a capped well, only those in view.
func agentDiffView(lines func() []internal.DiffLine, maxHeight float32) ui.Element {
	rows := func() []agentNumbered[internal.DiffLine] { return agentNumber(lines()) }
	w := AgentWellRows(rows, agentPlace[internal.DiffLine], func(l agentNumbered[internal.DiffLine]) { agentDiffRow(l.v) }, maxHeight)
	return w.Style(s.Padding(core.Density().Unit(), 0))
}

// agentDecisionMark shows a decision by icon and word.
func agentDecisionMark(d func() FileDecision) {
	ui.Row().Style(s.Gap(core.Density().Unit()), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		AgentCaption(agentDecisionIcon(d))
	})
}

// agentDecisionIcon draws the icon of a decision, returning its word, both followed.
func agentDecisionIcon(d func() FileDecision) func() string {
	k := core.Tokens()
	words := [...]string{core.Msg("file_change_card.pending"), core.Msg("file_change_card.accepted"), core.Msg("file_change_card.rejected")}
	checked := ui.NewMemo(func() FileDecision {
		v := d()
		if v < FilePending || v > FileRejected {
			panic(fmt.Sprintf("mujica: unknown FileDecision %d", int(v)))
		}
		return v
	})
	ui.Box().Style(s.NoShrink(true)).Children(func() {
		ui.DynamicOn(checked.Get, func(v FileDecision) {
			tone, icon := k.TextMuted, "circle"
			switch v {
			case FileAccepted:
				tone, icon = k.Success, "circle-check"
			case FileRejected:
				tone, icon = k.Danger, "circle-x"
			}
			ui.Icon(icons.Must(icon)).Style(s.Size(14, 14), s.TextColor(tone), s.NoShrink(true)).Label(words[v])
		})
	})
	return func() string { return words[checked.Get()] }
}
