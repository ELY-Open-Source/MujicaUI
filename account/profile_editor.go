package account

import (
	"fmt"
	"log/slog"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Profile is what a ProfileEditor edits.
type Profile struct {
	Name, Bio string
}

// ProfileEditorOptions configure a ProfileEditor.
type ProfileEditorOptions struct {
	// Saved follows: the baseline for detecting unsaved edits.
	Saved func() Profile
	// Avatar follows: the current picture; nil shows initials.
	Avatar func() *ui.Bitmap
	// BioLimit bounds the saved biography; zero means 160.
	BioLimit int
	// Saving follows: it shows the save in progress and blocks edits.
	Saving func() bool
	// OnSave runs as the user asks to store the edited profile.
	OnSave func()
	// OnChangeAvatar runs as the user asks to pick a new picture.
	OnChangeAvatar func()
	// OnDiscard runs after the edits went back to Saved.
	OnDiscard func()
}

// ProfileEditor edits name and biography, marking unsaved changes.
func ProfileEditor(p *ui.Signal[Profile], opts ProfileEditorOptions) ui.Element {
	if p == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil %s", "ProfileEditor", "profile signal"))
	}
	if opts.BioLimit < 0 {
		panic("mujica: ProfileEditor BioLimit cannot be negative")
	}
	limit := opts.BioLimit
	if limit == 0 {
		limit = 160
	}
	saved := func() Profile {
		if opts.Saved == nil {
			return Profile{}
		}
		return opts.Saved()
	}
	saving := func() bool { return opts.Saving != nil && opts.Saving() }
	dirty := func() bool { return p.Get() != saved() }
	valid := func() bool {
		return strings.TrimSpace(p.Get().Name) != "" && utf8.RuneCountInString(p.Get().Bio) <= limit
	}
	name, bio := ui.NewSignal(p.Peek().Name), ui.NewSignal(p.Peek().Bio)
	follow := func(v Profile) {
		name.Set(v.Name)
		bio.Set(v.Bio)
	}
	ui.Watch(p.Get, func(v, _ Profile) { follow(v) })
	k, d := core.Tokens(), core.Density()
	root := ui.Column().Style(s.Gap(d.Unit()*4), s.Width(420), s.Align(s.Stretch))
	edited := func() {
		p.Set(Profile{Name: name.Peek(), Bio: bio.Peek()})
		root.SetChanged()
		// The Watch misses an OnChange that restores the profile.
		follow(p.Peek())
	}
	run := func(action string, fn func()) {
		slog.Debug("mujica: profile_editor action", "action", action)
		if fn != nil {
			fn()
		}
	}
	secondary := func(v input.ButtonVariant) func() input.ButtonVariant { return func() input.ButtonVariant { return v } }
	required := core.Msg("form.required")
	return root.Children(func() {
		ui.Row().Style(s.Gap(d.Unit()*4), s.Align(s.Center)).Children(func() {
			display.Avatar(func() string { return p.Get().Name }, display.AvatarOptions{Image: opts.Avatar, Size: 64})
			input.Button(core.Msg("profile_editor.avatar"), func() {
				if !saving() {
					run("avatar", opts.OnChangeAvatar)
				}
			}, input.ButtonOptions{Variant: secondary(input.Secondary)}).AccessDisabled(saving)
		})
		var nameIn ui.Element
		input.FormField(core.Msg("profile_editor.name"), input.FormFieldOptions{Required: true}, func() ui.Element {
			_, nameIn = input.TextInput(name, input.TextInputOptions{ReadOnly: saving, Error: func() string {
				if strings.TrimSpace(name.Get()) == "" {
					return required
				}
				return ""
			}})
			nameIn.OnChange(edited)
			return nameIn
		})
		input.FormField(core.Msg("profile_editor.bio"), input.FormFieldOptions{}, func() ui.Element {
			_, in := input.TextArea(bio, input.TextAreaOptions{MaxLength: func() int { return limit }, ReadOnly: saving})
			in.OnChange(edited)
			return in
		})
		ui.Row().Style(s.Gap(d.Unit()*3), s.Align(s.Center)).Children(func() {
			ui.Show(dirty, func() {
				ui.Row().Style(s.Gap(d.Unit()), s.Align(s.Center), s.Grow(1)).Role(ui.RoleStatus).Children(func() {
					ui.Box().Style(s.Size(10, 10)).Draw(func(pt *ui.Painter, rect ui.Rect) {
						pt.FillPath(internal.Diamond(rect.X+5, rect.Y+5, 10), k.Warning)
					})
					ui.Text(core.Msg("profile_editor.unsaved")).Style(s.TextColor(k.Warning), s.FontSize(core.FontSize(theme.CaptionSize)), s.FontWeight(600))
				})
			}, func() { ui.Box().Style(s.Grow(1)) })
			input.Button(core.Msg("profile_editor.discard"), func() {
				if saving() {
					return
				}
				// Discard turns itself off, so the focus goes to the name.
				nameIn.Focus()
				p.Set(saved())
				root.SetChanged()
				run("discard", opts.OnDiscard)
			}, input.ButtonOptions{Variant: secondary(input.Ghost)}).Disabled(func() bool { return !dirty() }).AccessDisabled(saving)
			input.Button(core.Msg("profile_editor.save"), func() {
				if !saving() && dirty() && valid() {
					run("save", opts.OnSave)
				}
			}, input.ButtonOptions{Loading: saving}).Disabled(func() bool { return !dirty() || !valid() })
		})
	})
}
