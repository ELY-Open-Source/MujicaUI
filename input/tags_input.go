package input

import (
	"cmp"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// TagsInputOptions configure a TagsInput.
type TagsInputOptions struct {
	// Max caps the number of tags; zero allows any number.
	Max int
	// Separators split typed and pasted text into tags; empty uses ",;，；" and line breaks.
	Separators string
	// Validate checks a tag before it is added and returns an error message, or "".
	Validate    func(tag string) string
	Placeholder string
	// Label names the input when it is not inside a FormField.
	Label string
	// Invalid follows and draws the border in the danger color.
	Invalid func() bool
	// Query optionally holds the current editor text.
	Query *ui.Signal[string]
}

// tagsInput is the state of one TagsInput.
type tagsInput struct {
	tags  *ui.Signal[[]string]
	query *ui.Signal[string]
	err   *ui.Signal[string]
	opts  TagsInputOptions
	// duplicate and full are the messages of a tag refused.
	duplicate, full string
}

// TagsInput edits a list of unique tags shown as chips before a text input; in is that input, for focus and keys.
func TagsInput(tags *ui.Signal[[]string], opts TagsInputOptions) (root, in ui.Element) {
	title := titled("TagsInput", opts.Label)
	if tags == nil {
		panic(title + " requires non-nil value signal")
	}
	if opts.Max < 0 {
		panic("mujica: TagsInput Max must not be negative")
	}
	k, u, seps := core.Tokens(), core.Density().Unit(), cmp.Or(opts.Separators, ",;，；\n\r\t")
	t := &tagsInput{tags: tags, query: opts.Query, err: ui.NewSignal(""), opts: opts,
		duplicate: core.Msg("tags_input.duplicate"), full: core.Msg("tags_input.max")}
	if t.query == nil {
		t.query = ui.NewSignal("")
	}
	invalid, removeName := optional(opts.Invalid), core.Msg("tags_input.remove")
	root = ui.Column().Style(s.Gap(u))
	remove := func(tag string) {
		t.remove(tag)
		root.SetChanged()
	}
	root.Children(func() {
		box := ui.Row().Style(s.Wrap(true), s.Gap(u*1.5), s.MinHeight(core.Density().ControlHeight()), s.Padding(u, u*2),
			s.Radius(theme.ControlRadius), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth))
		box.Children(func() {
			self := func(tag string) string { return tag }
			ui.For(func() []string {
				core.Unique(tags.Get(), self, title)
				return tags.Get()
			}, self, func(tag string) {
				ui.Row().Style(s.Padding(0, 0, 0, u*2), s.Radius(theme.ControlRadius), s.Background(k.Selection), s.NoShrink(true)).Children(func() {
					ui.Text(tag).Style(s.SingleLine(true))
					ui.ButtonBase().Label(fmt.Sprintf(removeName, tag)).OnClick(func() { remove(tag) }).
						Style(s.Size(s.Length(theme.MinHitSize), s.Length(theme.MinHitSize)), s.Radius(theme.ControlRadius), s.TextColor(k.TextMuted),
							s.Hover(s.Background(k.SurfaceHover), s.TextColor(k.Text))).
						Children(func() { ui.Icon(icons.Must("x")).Style(s.Size(14, 14)) })
				})
			})
			edited := func(text string) {
				t.err.Set("")
				if t.split(text, seps) {
					root.SetChanged()
				}
			}
			field := ui.TextInputBase(t.query)
			field.OnPaste(func(text string) bool {
				// MyGo makes line breaks spaces, and with them one tag of many.
				if !strings.ContainsAny(text, "\r\n") || !strings.ContainsAny(seps, "\r\n") {
					return false
				}
				was := []rune(t.query.Peek())
				from, to := field.TextSelection()
				edited(string(was[:from]) + strings.ReplaceAll(text, "\r\n", "\n") + string(was[to:]))
				return true
			})
			in = field.Placeholder(opts.Placeholder).OnChange(func() { edited(t.query.Peek()) }).OnSubmit(func() {
				if tag := t.query.Peek(); t.add(tag) {
					t.query.Set("")
					if strings.TrimSpace(tag) != "" {
						root.SetChanged()
					}
				}
			}).FocusRing(false).Style(textInputRoom(24))
			if opts.Label != "" {
				in.Label(opts.Label)
			}
			in.OnKey(func(ev ui.KeyEvent) bool {
				if ev.Key != ui.KeyBackspace || ev.Mods != 0 || t.query.Peek() != "" {
					return false
				}
				if all := tags.Peek(); len(all) > 0 {
					remove(all[len(all)-1])
				}
				return true
			})
		})
		box.OnClick(func() { in.Focus() }).Style(s.Dynamic(func() s.Attr {
			switch {
			case invalid() || t.err.Get() != "":
				return s.BorderColor(k.Danger)
			case in.Focused():
				return s.BorderColor(k.Focus)
			}
			now := core.Resolved()
			return s.Of(s.BorderColor(k.ControlBorder), s.Hover(s.BorderColor(now.ControlBorder.Mix(now.Text, 0.25))))
		}))
		textInputRing(box, in.Focused)
		ui.Show(func() bool { return t.err.Get() != "" }, func() {
			ui.Text(t.err).Style(s.TextColor(k.Danger), s.FontSize(core.FontSize(theme.CaptionSize))).Role(ui.RoleStatus)
		})
	})
	return root, in
}

// add appends one tag and reports whether its text is done with, as an empty one is.
func (t *tagsInput) add(tag string) bool {
	tag = strings.TrimSpace(tag)
	all := t.tags.Peek()
	switch {
	case tag == "":
		return true
	case slices.Contains(all, tag):
		t.err.Set(fmt.Sprintf(t.duplicate, tag))
		return false
	case t.opts.Max > 0 && len(all) >= t.opts.Max:
		t.err.Set(fmt.Sprintf(t.full, t.opts.Max))
		return false
	}
	if t.opts.Validate != nil {
		if e := t.opts.Validate(tag); e != "" {
			t.err.Set(e)
			return false
		}
	}
	t.tags.Set(append(slices.Clone(all), tag))
	slog.Debug("mujica: tags input added", "count", len(all)+1)
	return true
}

func (t *tagsInput) remove(tag string) {
	left := slices.DeleteFunc(slices.Clone(t.tags.Peek()), func(v string) bool { return v == tag })
	t.tags.Set(left)
	t.err.Set("")
	slog.Debug("mujica: tags input removed", "count", len(left))
}

// split adds the text before each separator, keeps what is refused in the field, and reports whether tags came in.
func (t *tagsInput) split(text, seps string) bool {
	if !strings.ContainsAny(text, seps) {
		return false
	}
	pieces := strings.FieldsFunc(text+"\x00", func(r rune) bool { return strings.ContainsRune(seps, r) })
	last := strings.TrimSuffix(pieces[len(pieces)-1], "\x00")
	before := len(t.tags.Peek())
	var kept []string
	for _, p := range pieces[:len(pieces)-1] {
		if !t.add(p) {
			kept = append(kept, strings.TrimSpace(p))
		}
	}
	t.query.Set(strings.Join(append(kept, last), string([]rune(seps)[0])))
	return len(t.tags.Peek()) > before
}
