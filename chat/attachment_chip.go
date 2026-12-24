package chat

import (
	"fmt"
	"log/slog"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Attachment describes a caller-uploaded file.
type Attachment struct {
	// Name is required.
	Name string
	// Type supplies MIME metadata; empty uses the filename.
	Type string
	Size int64
	// Uploading shows Progress, 0 to 1.
	Uploading bool
	Progress  float64
	// Err shows a failed upload with retry.
	Err error
}

// AttachmentChipOptions configure an AttachmentChip.
type AttachmentChipOptions struct {
	// OnRemove runs on a press of the remove button.
	OnRemove func()
	// OnRetry runs on a press of retry on a failed upload.
	OnRetry func()
}

// AttachmentChip displays upload status, retry and removal controls.
func AttachmentChip(file func() Attachment, opts AttachmentChipOptions) ui.Element {
	if file == nil {
		panic("mujica: AttachmentChip requires non-nil file")
	}
	at := ui.NewMemoFunc(func() Attachment {
		a := file()
		if a.Name == "" || a.Size < 0 {
			panic("mujica: Attachment needs a Name and a non-negative Size")
		}
		if a.Uploading && !(a.Progress >= 0 && a.Progress <= 1) {
			panic("mujica: Attachment Progress must be from 0 to 1")
		}
		return a
	}, func(_, _ Attachment) bool { return false })
	k := core.Tokens()
	u := core.Density().Unit()
	name := func() string { return at.Get().Name }
	failed := func() bool { return at.Get().Err != nil }
	pct := func() string {
		return fmt.Sprintf(core.Msg("attachment_chip.uploading"), int(math.Round(at.Get().Progress*100)))
	}
	root := ui.Row().Style(s.Gap(u*2), s.Align(s.Center), s.Padding(u, u, u, u*2), s.Width(220), s.Radius(theme.ControlRadius),
		s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.When(failed, s.BorderColor(k.Danger))).Role(ui.RoleGroup).Label(name)
	return root.Children(func() {
		icon := func() *ui.SVG {
			if failed() {
				return icons.Must("circle-alert")
			}
			return icons.Must(fileMessageIcon(name(), at.Get().Type))
		}
		ui.Icon(icon).Style(s.Size(20, 20), s.NoShrink(true), s.TextColor(k.AccentText), s.When(failed, s.TextColor(k.Danger)))
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(u/2)).Children(func() {
			small := s.FontSize(core.FontSize(theme.CaptionSize))
			ui.Text(name).Style(s.SingleLine(true), small, s.FontWeight(600))
			state := func() int {
				switch a := at.Get(); {
				case a.Err != nil:
					return 2
				case a.Uploading:
					return 1
				}
				return 0
			}
			ui.DynamicOn(state, func(st int) {
				switch st {
				case 2:
					ui.Text(core.Msg("attachment_chip.failed")).Style(s.SingleLine(true), small, s.TextColor(k.Danger))
				case 1:
					ui.Text(pct).Style(s.SingleLine(true), small, s.TextColor(k.TextMuted), s.FontFeatures("tnum"))
					bar := ui.Box().Style(s.Height(3), s.Radius(1.5), s.Background(k.Border)).Role(ui.RoleProgress).Label(pct)
					bar.Draw(func(p *ui.Painter, b ui.Rect) {
						frac := float32(ui.Untrack(at.Get).Progress)
						p.Fill(ui.Rect{X: b.X, Y: b.Y, W: b.W * frac, H: b.H}, k.AccentText, 1.5)
					})
					ui.Effect(func() {
						at.Get()
						bar.Repaint()
					})
				default:
					ui.Text(func() string { return fileMessageSize(at.Get().Size) }).Style(s.SingleLine(true), small, s.TextColor(k.TextMuted))
				}
			})
		})
		ui.Show(failed, func() {
			core.IconAction(icons.Must("refresh-cw"), func() string { return fmt.Sprintf(core.Msg("attachment_chip.retry"), name()) }, func() {
				slog.Debug("mujica: attachment_chip retry")
				if opts.OnRetry != nil {
					opts.OnRetry()
				}
			})
		})
		core.IconAction(icons.Must("x"), func() string { return fmt.Sprintf(core.Msg("attachment_chip.remove"), name()) }, func() {
			slog.Debug("mujica: attachment_chip remove")
			if opts.OnRemove != nil {
				opts.OnRemove()
			}
		})
	})
}
