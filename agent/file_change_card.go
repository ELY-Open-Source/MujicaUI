package agent

import (
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// FileChangeCardOptions configure a FileChangeCard.
type FileChangeCardOptions struct {
	// Preview is the diff lines shown; zero means 8.
	Preview int
	// OnOpenDiff asks the caller to show the full diff.
	OnOpenDiff func()
}

// FileChangeCard previews a file change to accept or reject.
func FileChangeCard(decision *ui.Signal[FileDecision], change func() FileChange, opts FileChangeCardOptions) ui.Element {
	const need = "mujica: FileChangeCard needs a decision and a Path"
	if decision == nil || change == nil {
		panic(need)
	}
	if opts.Preview < 0 {
		panic("mujica: FileChangeCard Preview is negative")
	}
	preview := opts.Preview
	if preview == 0 {
		preview = 8
	}
	checked := ui.NewMemo(func() FileChange {
		v := change()
		if v.Path == "" {
			panic(need)
		}
		return v
	})
	diff := agentDiffOf(checked.Get)
	shown := func() []internal.DiffLine {
		d := diff.Get()
		from := max(0, d.firstEdit-2)
		return d.lines[from:min(len(d.lines), from+preview)]
	}
	u := core.Density().Unit()
	path := func() string { return checked.Get().Path }
	root := AgentCard().Label(path)
	return root.Children(func() {
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center), s.MinHeight(theme.MinHitSize)).Children(func() {
			ui.Icon(icons.Must("file-text")).Style(s.Size(16, 16), s.TextColor(core.Tokens().TextMuted), s.NoShrink(true))
			ui.Text(path).Style(s.Font(theme.MonoFont), s.FontWeight(600), s.SingleLine(true), s.Grow(1), s.Shrink(1))
			ui.Show(func() bool { return checked.Get().Old == "" && checked.Get().New != "" }, func() {
				AgentCaption(core.Msg("file_change_card.new"))
			})
			ui.Show(func() bool { return checked.Get().New == "" && checked.Get().Old != "" }, func() {
				AgentCaption(core.Msg("file_change_card.deleted"))
			})
			agentDiffStats(diff)
			agentDecisionMark(decision.Get)
		})
		ui.Show(func() bool { return len(shown()) > 0 }, func() {
			agentDiffView(shown, 320).Style(s.Font(theme.MonoFont))
		})
		ui.Row().Style(s.Gap(u*2), s.Justify(s.End), s.Wrap(true)).Children(func() {
			input.Button(core.Msg("file_change_card.open"), func() {
				slog.Debug("mujica: file_change_card event", "path", checked.Peek().Path, "open", true)
				if opts.OnOpenDiff != nil {
					opts.OnOpenDiff()
				}
			}, input.ButtonOptions{Variant: agentVariant(input.Ghost)})
			fileDecideButtons(decision.Get, func(d FileDecision) {
				decision.Set(d)
				slog.Debug("mujica: file_change_card event", "path", checked.Peek().Path, "decision", int(d))
				root.SetChanged()
			})
		})
	})
}

// fileDecideButtons shows Undo for a decided file, else Reject and Accept.
func fileDecideButtons(decision func() FileDecision, set func(FileDecision)) {
	ui.Row().Style(s.Gap(core.Density().Unit() * 2)).Children(func() {
		ui.Show(func() bool { return decision() != FilePending }, func() {
			input.Button(core.Msg("file_change_card.undo"), func() { set(FilePending) },
				input.ButtonOptions{Variant: agentVariant(input.Secondary)})
		}, func() {
			input.Button(core.Msg("file_change_card.reject"), func() { set(FileRejected) },
				input.ButtonOptions{Variant: agentVariant(input.Secondary)})
			input.Button(core.Msg("file_change_card.accept"), func() { set(FileAccepted) }, input.ButtonOptions{})
		})
	})
}
