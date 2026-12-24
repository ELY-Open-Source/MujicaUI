package files

import (
	"log/slog"
	"path"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// RenameInlineOptions configure a RenameInline.
type RenameInlineOptions struct {
	// Validate returns an error message, or empty for acceptance.
	Validate func(name string) string
	// Folder selects the whole name: folders have no extension.
	Folder bool
	// OnCancel runs as an edit is abandoned.
	OnCancel func()
}

// renameStem is the part of name before its extension.
func renameStem(name string, folder bool) string {
	ext := path.Ext(name)
	if folder || ext == name || ext == "" {
		return name
	}
	return strings.TrimSuffix(name, ext)
}

// RenameInline edits name while editing is true, its stem selected. Enter validates; Escape cancels; blur confirms valid names.
func RenameInline(name *ui.Signal[string], editing *ui.Signal[bool], opts RenameInlineOptions) ui.Element {
	if name == nil || editing == nil {
		panic("mujica: RenameInline needs a name and editing")
	}
	root := ui.Row().Style(s.MinWidth(0), s.MinHeight(theme.MinHitSize), s.Align(s.Center))
	off := core.Disabled(root)
	cancel := func() {
		editing.Set(false)
		slog.Debug("mujica: rename_inline end", "renamed", false)
		if opts.OnCancel != nil {
			opts.OnCancel()
		}
	}
	// No signal tells that root turned off.
	ui.AfterFrame(func() {
		if editing.Peek() && off() {
			cancel()
		}
	})
	return root.Children(func() {
		ui.Show(editing.Get, func() { renameEditor(root, off, name, editing, cancel, opts) }, func() {
			ui.Text(name.Get).Style(s.SingleLine(true), s.MinWidth(0)).OnPointer(func(ev ui.PointerEvent) {
				if ev.Kind == ui.PointerPress && ev.Button == 0 && ev.Clicks == 2 {
					editing.Set(true)
				}
			})
		})
	})
}

// renameEditor is the field of one editing session.
func renameEditor(root ui.Element, off func() bool, name *ui.Signal[string], editing *ui.Signal[bool], cancel func(), opts RenameInlineOptions) {
	c, k, d := ui.Current(), core.Tokens(), core.Density()
	start := name.Peek()
	draft, why := ui.NewSignal(start), ui.NewSignal("")
	empty := core.Msg("rename_inline.empty")
	slog.Debug("mujica: rename_inline start")
	done := false
	confirm := func() {
		next := draft.Peek()
		done = true
		changed := next != name.Peek()
		editing.Set(false)
		slog.Debug("mujica: rename_inline end", "renamed", changed)
		if changed {
			name.Set(next)
			root.SetChanged()
		}
	}
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(d.Unit())).Children(func() {
		in := ui.TextInput(draft)
		in.Label(core.Msg("rename_inline.label")).Error(why.Get).AutoFocus()
		in.Style(s.Width(s.Fill), s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*3), s.Radius(theme.ControlRadius),
			s.BorderWidth(theme.BorderWidth), s.Background(k.Surface),
			s.Dynamic(func() s.Attr {
				if why.Get() != "" {
					return s.BorderColor(k.Danger)
				}
				if in.Focused() {
					return s.BorderColor(k.Focus)
				}
				return s.BorderColor(k.ControlBorder)
			}))
		in.SetTextSelection(0, utf8.RuneCountInString(renameStem(start, opts.Folder)))
		in.OnChange(func() { why.Set("") })
		in.OnSubmit(func() {
			if problem := renameCheck(empty, draft.Peek(), opts.Validate); problem != "" {
				why.Set(problem)
				return
			}
			confirm()
		})
		in.OnKey(func(ev ui.KeyEvent) bool {
			if ev.Key != ui.KeyEscape || ev.Mods != 0 {
				return false
			}
			done = true
			cancel()
			return true
		})
		in.OnFocus(func(on bool) {
			if on {
				return
			}
			// Turning a field off takes its focus too, so ask one post later.
			c.Post(func() {
				switch {
				case done || !editing.Peek() || off():
				case renameCheck(empty, draft.Peek(), opts.Validate) == "":
					// Confirm valid names when focus leaves.
					confirm()
				default:
					done = true
					cancel()
				}
			})
		})
		ui.Show(func() bool { return why.Get() != "" }, func() {
			ui.Text(why.Get).Style(s.TextColor(k.Danger), s.FontSize(core.FontSize(theme.CaptionSize)))
		})
	})
}

func renameCheck(empty, name string, validate func(string) string) string {
	if strings.TrimSpace(name) == "" {
		return empty
	}
	if validate != nil {
		return validate(name)
	}
	return ""
}
