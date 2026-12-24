package messaging

import (
	"fmt"
	"log/slog"
	"net/mail"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Contact is a person RecipientInput can suggest.
type Contact struct {
	Name, Email string
}

// RecipientInputOptions configure a RecipientInput.
type RecipientInputOptions struct {
	// Contacts follows and supplies suggestions matched by name or address; nil is none.
	Contacts    func() []Contact
	Placeholder string
	// Label names the field, as "To".
	Label string
}

// recipientMax is how many suggestions show.
const recipientMax = 6

// recipients is the field of one RecipientInput and its suggestions.
type recipients struct {
	list             *ui.Signal[[]string]
	query, dismissed *ui.Signal[string]
	hi               *ui.Signal[int]
	matches          *ui.Memo[[]Contact]
	root, in         ui.Element
}

// RecipientInput validates addresses and offers contact suggestions; in is the field inside root.
func RecipientInput(list *ui.Signal[[]string], opts RecipientInputOptions) (root, in ui.Element) {
	if list == nil {
		panic("mujica: RecipientInput requires non-nil recipients")
	}
	if opts.Label == "" {
		opts.Label = core.Msg("recipient_input.label")
	}
	r := &recipients{list: list, query: ui.NewSignal(""), dismissed: ui.NewSignal(""), hi: ui.NewSignal(-1)}
	invalid := core.Msg("recipient_input.invalid")
	r.root, r.in = input.TagsInput(list, input.TagsInputOptions{
		Placeholder: opts.Placeholder, Label: opts.Label, Query: r.query,
		Validate: func(tag string) string {
			if _, err := mail.ParseAddress(tag); err != nil {
				return fmt.Sprintf(invalid, tag)
			}
			return ""
		},
	})
	r.matches = ui.NewMemoFunc(func() []Contact {
		var contacts []Contact
		if opts.Contacts != nil {
			contacts = opts.Contacts()
		}
		found := recipientFind(contacts, list.Get(), strings.ToLower(strings.TrimSpace(r.query.Get())))
		core.Unique(found, func(ct Contact) string { return ct.Email }, fmt.Sprintf("mujica: RecipientInput %q", opts.Label))
		return found
	}, slices.Equal)
	// New suggestions have none highlighted.
	ui.WatchFunc(r.matches.Get, func(_, _ []Contact) { r.hi.Set(-1) }, slices.Equal)
	r.in.OnKey(r.key)
	ui.Show(r.showing, func() {
		ui.AttachTo(r.root, ui.Placement{Offset: 4}, r.popup)
	})
	return r.root, r.in
}

// showing reports whether there are suggestions the user has not dismissed, and follows.
func (r *recipients) showing() bool {
	q := r.query.Get()
	return len(r.matches.Get()) > 0 && r.dismissed.Get() != q && q != ""
}

// key moves through, picks and dismisses the suggestions that show.
func (r *recipients) key(ev ui.KeyEvent) bool {
	if ev.Mods != 0 || !ui.Untrack(r.showing) {
		return false
	}
	found, hi := ui.Untrack(r.matches.Get), r.hi.Peek()
	switch ev.Key {
	case ui.KeyDown:
		r.hi.Set(min(len(found)-1, hi+1))
	case ui.KeyUp:
		r.hi.Set(max(-1, hi-1))
	case ui.KeyEscape:
		r.dismissed.Set(r.query.Peek())
		r.hi.Set(-1)
	case ui.KeyEnter:
		if hi < 0 || hi >= len(found) {
			return false
		}
		r.pick(found[hi])
	default:
		return false
	}
	return true
}

// pick adds ct's address in place of what was typed.
func (r *recipients) pick(ct Contact) {
	addr, all := recipientFormat(ct), r.list.Peek()
	added := !slices.Contains(all, addr)
	if added {
		r.list.Set(append(slices.Clone(all), addr))
	}
	r.query.Set("")
	r.hi.Set(-1)
	r.in.Focus()
	slog.Debug("mujica: recipient_input pick", "count", len(r.list.Peek()))
	if added {
		r.root.SetChanged()
	}
}

// popup lists the suggestions under the field while it or one of them has the focus.
func (r *recipients) popup(panel ui.Element) {
	d, window := core.Density(), ui.Current().Size()
	away := func() bool { return !r.in.Focused() && !panel.FocusWithin() }
	panel.Style(core.OverlayStyle(), s.Padding(4), s.Invisible(away),
		s.Width(func() float32 { return min(max(240, r.root.Bounds().W), max(0, window.Get().Width-8)) }),
		s.MaxHeight(func() float32 {
			return min(float32(len(r.matches.Get()))*d.ControlHeight()+16, max(0, window.Get().Height-8))
		})).Role(ui.RoleList).Label(core.Msg("recipient_input.suggestions"))
	ui.ScrollView().Style(s.Shrink(1), s.Padding(4)).Children(func() {
		ui.For(r.matches, func(ct Contact) string { return ct.Email }, r.row)
	})
}

// row is one suggestion.
func (r *recipients) row(ct Contact) {
	k, d := core.Tokens(), core.Density()
	on := ui.NewMemo(func() bool {
		found, hi := r.matches.Get(), r.hi.Get()
		return hi >= 0 && hi < len(found) && found[hi] == ct
	})
	row := ui.ButtonBase().Style(s.Direction(s.Horizontal), s.MinHeight(d.ControlHeight()), s.Align(s.Center), s.Justify(s.Start),
		s.Gap(8), s.Padding(0, 8), s.Radius(theme.ControlRadius), s.Hover(s.Background(k.Selection)), s.When(on, s.Background(k.Selection))).
		Role(ui.RoleListItem).Label(recipientFormat(ct)).FocusRing(false)
	row.OnClick(func() { r.pick(ct) })
	row.DrawOver(func(p *ui.Painter, b ui.Rect) {
		if on.Peek() || row.FocusVisible() {
			p.FocusRing(b, theme.ControlRadius)
		}
	})
	ui.Effect(func() {
		on.Get()
		row.FocusVisible()
		row.Repaint()
	})
	row.Children(func() {
		display.Avatar(ct.Name, display.AvatarOptions{Size: 22})
		ui.Text(ct.Name).Style(s.SingleLine(true))
		ui.Text(ct.Email).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.SingleLine(true))
	})
}

func recipientFind(contacts []Contact, added []string, q string) []Contact {
	if q == "" {
		return nil
	}
	var out []Contact
	for _, ct := range contacts {
		if len(out) == recipientMax {
			break
		}
		if (strings.Contains(strings.ToLower(ct.Name), q) || strings.Contains(strings.ToLower(ct.Email), q)) &&
			!slices.Contains(added, recipientFormat(ct)) {
			out = append(out, ct)
		}
	}
	return out
}

func recipientFormat(ct Contact) string {
	if ct.Name == "" {
		return ct.Email
	}
	plain := ct.Name + " <" + ct.Email + ">"
	if _, err := mail.ParseAddress(plain); err == nil {
		return plain
	}
	address := mail.Address{Name: ct.Name, Address: ct.Email}
	return address.String()
}
