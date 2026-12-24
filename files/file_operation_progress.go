package files

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/code"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/feedback"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// FileOperationKind is what a file operation does.
type FileOperationKind int

const (
	FileCopy FileOperationKind = iota
	FileMove
	FileDelete
)

// FileOperation is the caller's running operation; counts are of items.
type FileOperation struct {
	Kind        FileOperationKind
	Done, Total int
	// BytesDone and BytesTotal show the amount when BytesTotal is set.
	BytesDone, BytesTotal int64
	// Current is the item in progress.
	Current string
	// Conflict names an existing target awaiting a decision.
	Conflict string
}

// ConflictChoice answers a name conflict.
type ConflictChoice int

const (
	ConflictNone ConflictChoice = iota
	ConflictReplace
	ConflictKeepBoth
	ConflictSkip
)

// FileOperationOptions configure a FileOperationProgress.
type FileOperationOptions struct {
	// OnCancel asks to stop the operation.
	OnCancel func()
	// OnResolve answers a conflict; applyAll extends that decision.
	OnResolve func(choice ConflictChoice, applyAll bool)
}

// FileOperationProgress displays progress, which follows, cancellation and conflict choices.
func FileOperationProgress(op func() FileOperation, opts FileOperationOptions) ui.Element {
	if op == nil {
		panic("mujica: FileOperationProgress requires non-nil op")
	}
	now := ui.NewMemo(func() FileOperation {
		v := op()
		if v.Total < 0 || v.Done < 0 || v.Done > v.Total || v.BytesTotal < 0 || v.BytesDone < 0 || v.BytesTotal > 0 && v.BytesDone > v.BytesTotal {
			panic("mujica: FileOperation counts out of range")
		}
		if v.Kind < FileCopy || v.Kind > FileDelete {
			panic("mujica: FileOperation kind out of range")
		}
		return v
	})
	ui.Effect(func() { now.Get() })
	k := core.Tokens()
	u := core.Density().Unit()
	verbs := [...]string{core.Msg("file_operation_progress.copying"), core.Msg("file_operation_progress.moving"), core.Msg("file_operation_progress.deleting")}
	title := func() string {
		v := now.Get()
		return fmt.Sprintf(verbs[v.Kind], v.Done, v.Total)
	}
	frac := func() float64 {
		v := now.Get()
		switch {
		case v.BytesTotal > 0:
			return float64(v.BytesDone) / float64(v.BytesTotal)
		case v.Total > 0:
			return float64(v.Done) / float64(v.Total)
		}
		return 0
	}
	all := ui.NewSignal(false)
	caption := s.Of(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
	root := code.CodePanel().Style(s.Padding(u*4), s.Gap(u*3)).Role(ui.RoleGroup).Label(title)
	return root.Children(func() {
		// Progress takes its label once, so a new title makes a new bar.
		ui.DynamicOn(title, func(label string) {
			feedback.Progress(frac, feedback.ProgressOptions{Label: label, ShowValue: true})
		})
		ui.Row().Style(s.Gap(u*3), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Show(func() bool { return now.Get().Current != "" }, func() {
					ui.Text(func() string { return now.Get().Current }).Style(caption, s.SingleLine(true))
				})
				bytes := core.Msg("file_operation_progress.bytes")
				ui.Show(func() bool { return now.Get().BytesTotal > 0 }, func() {
					ui.Text(func() string {
						v := now.Get()
						return fmt.Sprintf(bytes, code.ProcessListBytes(uint64(v.BytesDone)), code.ProcessListBytes(uint64(v.BytesTotal)))
					}).Style(caption)
				})
			})
			input.Button(core.Msg("file_operation_progress.cancel"), func() {
				slog.Debug("mujica: file_operation_progress answer", "canceled", true, "choice", ConflictNone, "all", all.Peek())
				all.Set(false)
				if opts.OnCancel != nil {
					opts.OnCancel()
				}
			}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
		})
		ui.Show(func() bool { return now.Get().Conflict != "" }, func() {
			fileConflict(func() string { return now.Get().Conflict }, all, opts.OnResolve)
		})
	})
}

// fileConflict asks what to do about an existing target.
func fileConflict(target func() string, all *ui.Signal[bool], resolve func(ConflictChoice, bool)) {
	k := core.Tokens()
	u := core.Density().Unit()
	conflict := core.Msg("file_operation_progress.conflict")
	ui.Column().Style(s.Gap(u*2), s.Padding(u*3), s.Radius(theme.ControlRadius), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Warning)).Children(func() {
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center), s.TextColor(k.Warning)).Children(func() {
			ui.Icon(icons.Must("triangle-alert")).Style(s.Size(16, 16))
			ui.Text(func() string { return fmt.Sprintf(conflict, target()) }).Style(s.TextColor(k.Text)).Role(ui.RoleStatus)
		})
		input.Checkbox(all, core.Msg("file_operation_progress.all"), input.CheckboxOptions{})
		ui.Row().Style(s.Gap(u*2), s.Justify(s.End)).Children(func() {
			for _, b := range []struct {
				key string
				v   input.ButtonVariant
				cho ConflictChoice
			}{{"file_operation_progress.skip", input.Ghost, ConflictSkip}, {"file_operation_progress.keepBoth", input.Secondary, ConflictKeepBoth}, {"file_operation_progress.replace", input.Danger, ConflictReplace}} {
				input.Button(core.Msg(b.key), func() {
					every := all.Peek()
					slog.Debug("mujica: file_operation_progress answer", "canceled", false, "choice", b.cho, "all", every)
					all.Set(false)
					if resolve != nil {
						resolve(b.cho, every)
					}
				}, input.ButtonOptions{Variant: func() input.ButtonVariant { return b.v }})
			}
		})
	})
}
