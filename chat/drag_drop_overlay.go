package chat

import (
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// DragDropOverlayOptions configure a DragDropOverlay.
type DragDropOverlayOptions struct {
	// Hint replaces the built-in "Drop files to attach".
	Hint string
	// Accept checks each dropped path; nil accepts all.
	Accept func(path string) bool
}

// DragDropOverlay covers content during external file dragging; onDrop takes the accepted and refused paths.
func DragDropOverlay(onDrop func(accepted, rejected []string), opts DragDropOverlayOptions, content func()) ui.Element {
	if onDrop == nil {
		panic("mujica: DragDropOverlay requires non-nil onDrop")
	}
	if content == nil {
		panic("mujica: DragDropOverlay needs content")
	}
	k := core.Tokens()
	u := core.Density().Unit()
	root := ui.Box().Style(s.MinHeight(0), s.MinWidth(0))
	disabled := core.Disabled(root)
	rejected := ui.NewSignalFunc([]string(nil), nil)
	over := ui.NewSignal(false)
	root.OnFileDrop(func(files []string) {
		if disabled() {
			return
		}
		accepted, refused := dragDropSplit(files, opts.Accept)
		rejected.Set(refused)
		slog.Debug("mujica: drag_drop_overlay drop", "accepted", len(accepted), "rejected", len(refused))
		onDrop(accepted, refused)
	})
	root.OnFileDragOver(func(on bool) {
		over.Set(on && !disabled())
		if over.Peek() {
			rejected.Set(nil)
		}
	})
	hint := opts.Hint
	if hint == "" {
		hint = core.Msg("drag_drop_overlay.hint")
	}
	return root.Children(func() {
		content()
		ui.Show(func() bool { return len(rejected.Get()) > 0 && !over.Get() }, func() {
			ui.Text(func() string {
				names := make([]string, len(rejected.Get()))
				for i, p := range rejected.Get() {
					names[i] = filepath.Base(p)
				}
				return fmt.Sprintf(core.Msg("drag_drop_overlay.rejected"), strings.Join(names, ", "))
			}).Style(s.TextColor(k.Danger), s.FontSize(core.FontSize(theme.CaptionSize)), s.Padding(u, u*2)).Role(ui.RoleStatus)
		})
		ui.Show(over, func() { dragDropMask(hint) })
	})
}

// dragDropMask covers its parent with the drop hint.
func dragDropMask(hint string) {
	k := core.Tokens()
	u := core.Density().Unit()
	mask := ui.Column().Style(s.Position(s.Absolute), s.Insets(0), s.Align(s.Center), s.Justify(s.Center), s.Gap(u*2),
		s.Background(k.Background.Alpha(0.92)), s.Radius(theme.CardRadius), s.Enter(s.Opacity(0)),
		core.Motion(&ui.Transition{Opacity: true, Animation: ui.Animation{Duration: theme.PopupDuration, Ease: ui.EaseOut}})).
		PassThrough(true).Role(ui.RoleStatus).Label(hint)
	mask.Draw(func(p *ui.Painter, b ui.Rect) { internal.Frame(p, b, u*2, 5, k.Ornament) })
	mask.Children(func() {
		ui.Icon(icons.Must("upload")).Style(s.Size(24, 24), s.TextColor(k.AccentText))
		ui.Text(hint).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H3Size)), s.TextColor(k.Text))
	})
}

// dragDropSplit sorts dropped paths by accept, nil accepting all.
func dragDropSplit(files []string, accept func(string) bool) (ok, no []string) {
	for _, f := range files {
		if accept == nil || accept(f) {
			ok = append(ok, f)
		} else {
			no = append(no, f)
		}
	}
	return ok, no
}
