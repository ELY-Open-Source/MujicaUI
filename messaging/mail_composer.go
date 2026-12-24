package messaging

import (
	"fmt"
	"log/slog"
	"net/mail"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// MailDraft is a mail being written.
type MailDraft struct {
	To, Cc, Bcc   []string
	Subject, Body string
	Attachments   []MailAttachment
}

// MailComposerOptions configure a MailComposer.
type MailComposerOptions struct {
	// Contacts follows; nil is none.
	Contacts func() []Contact
	// OnSaveDraft saves rested edits or manual requests; required.
	OnSaveDraft func(MailDraft)
	// OnAttach asks the caller to pick files; nil hides Attach.
	OnAttach func()
	// OnSend requests sending; OnDiscard requests discarding the draft.
	OnSend, OnDiscard func()
}

const mailSaveDelay = 2 * time.Second

type composer struct {
	draft *ui.Signal[MailDraft]
	opts  MailComposerOptions
	root  ui.Element
	off   func() bool
}

// edit changes the draft as the user does.
func (m *composer) edit(change func(*MailDraft)) {
	d := composerCopy(m.draft.Peek())
	change(&d)
	m.draft.Set(d)
	m.root.SetChanged()
}

func (m *composer) send() {
	if m.off() || !composerReady(m.draft.Peek()) {
		return
	}
	slog.Debug("mujica: mail_composer done", "sent", true)
	if m.opts.OnSend != nil {
		m.opts.OnSend()
	}
}

// MailComposer edits mail fields and reports draft save requests.
func MailComposer(draft *ui.Signal[MailDraft], opts MailComposerOptions) ui.Element {
	if draft == nil {
		panic("mujica: MailComposer requires non-nil draft")
	}
	if opts.OnSaveDraft == nil {
		panic("mujica: MailComposer needs OnSaveDraft")
	}
	k := core.Tokens()
	u := core.Density().Unit()
	col := ui.Column().Style(s.Gap(u * 3)).Role(ui.RoleGroup).Label(core.Msg("mail_composer.label"))
	m := &composer{draft: draft, opts: opts, root: col, off: core.Disabled(col)}
	status, saveNow := m.autosave()
	col.OnShortcut(ui.Cmd, ui.KeyEnter, m.send).OnShortcut(ui.Cmd, ui.KeyS, func() {
		if !m.off() {
			saveNow()
		}
	})
	return col.Children(func() {
		showCc := m.recipientShown(func(d MailDraft) []string { return d.Cc })
		showBcc := m.recipientShown(func(d MailDraft) []string { return d.Bcc })
		ghost := func() input.ButtonVariant { return input.Ghost }
		m.field("mail_composer.to", func(d *MailDraft) *[]string { return &d.To }, func() {
			for _, more := range []struct {
				key   string
				shown *ui.Signal[bool]
			}{{"mail_composer.cc", showCc}, {"mail_composer.bcc", showBcc}} {
				ui.Show(func() bool { return !more.shown.Get() }, func() {
					input.Button(core.Msg(more.key), func() { more.shown.Set(true) }, input.ButtonOptions{Variant: ghost})
				})
			}
		})
		ui.Show(showCc, func() { m.field("mail_composer.cc", func(d *MailDraft) *[]string { return &d.Cc }, nil) })
		ui.Show(showBcc, func() { m.field("mail_composer.bcc", func(d *MailDraft) *[]string { return &d.Bcc }, nil) })
		m.texts()
		m.attachments()
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
			input.Button(core.Msg("mail_composer.send"), m.send, input.ButtonOptions{Icon: func() *ui.SVG { return msgSend }}).
				Disabled(func() bool { return !composerReady(draft.Get()) })
			if opts.OnAttach != nil {
				input.Button(core.Msg("mail_composer.attach"), func() {
					slog.Debug("mujica: mail_composer attach")
					opts.OnAttach()
				}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary },
					Icon: func() *ui.SVG { return msgPaperclip }})
			}
			ui.Box().Style(s.Grow(1))
			ui.Show(func() bool { return status() != "" }, func() {
				ui.Text(status).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted)).Role(ui.RoleStatus)
			})
			input.Button(core.Msg("mail_composer.discard"), func() {
				slog.Debug("mujica: mail_composer done", "sent", false)
				if opts.OnDiscard != nil {
					opts.OnDiscard()
				}
			}, input.ButtonOptions{Variant: ghost, Icon: func() *ui.SVG { return icons.Must("trash-2") }})
		})
	})
}

// recipientShown opens a Cc or Bcc field once it is asked for or filled.
func (m *composer) recipientShown(list func(MailDraft) []string) *ui.Signal[bool] {
	filled := func() bool { return len(list(m.draft.Get())) > 0 }
	shown := ui.NewSignal(ui.Untrack(filled))
	ui.Watch(filled, func(on, _ bool) {
		if on {
			shown.Set(true)
		}
	})
	return shown
}

// field is one recipient row, kept in step with its list of the draft.
func (m *composer) field(key string, of func(*MailDraft) *[]string, extra func()) {
	k := core.Tokens()
	u := core.Density().Unit()
	read := func() []string {
		d := m.draft.Get()
		return *of(&d)
	}
	list := ui.NewSignalFunc(slices.Clone(ui.Untrack(read)), slices.Equal[[]string])
	ui.Watch(func() string { return strings.Join(read(), "\x00") }, func(string, string) {
		list.Set(slices.Clone(ui.Untrack(read)))
	})
	ui.Row().Style(s.Gap(u*2), s.Align(s.Start)).Children(func() {
		var in ui.Element
		ui.Text(core.Msg(key)).Style(s.Width(56), s.TextColor(k.TextMuted), s.Margin(u*2, 0, 0, 0), s.SingleLine(true)).
			OnClick(func() {
				if !m.off() {
					in.Focus()
				}
			})
		root, field := RecipientInput(list, RecipientInputOptions{Contacts: m.opts.Contacts, Label: core.Msg(key)})
		in = field
		root.Style(s.Grow(1), s.MinWidth(0)).OnChange(func() {
			m.edit(func(d *MailDraft) { *of(d) = slices.Clone(list.Peek()) })
		})
		if extra != nil {
			extra()
		}
	})
}

// texts builds the subject and body fields.
func (m *composer) texts() {
	mirror := func(of func(*MailDraft) *string) (*ui.Signal[string], func()) {
		read := func() string {
			d := m.draft.Get()
			return *of(&d)
		}
		value := ui.NewSignal(ui.Untrack(read))
		ui.Watch(read, func(v, _ string) { value.Set(v) })
		return value, func() { m.edit(func(d *MailDraft) { *of(d) = value.Peek() }) }
	}
	subject, subjectEdited := mirror(func(d *MailDraft) *string { return &d.Subject })
	text := core.Msg("mail_composer.subject")
	root, _ := input.TextInput(subject, input.TextInputOptions{Placeholder: text, Label: text})
	root.OnChange(subjectEdited)
	body, bodyEdited := mirror(func(d *MailDraft) *string { return &d.Body })
	area, _ := input.TextArea(body, input.TextAreaOptions{Label: core.Msg("mail_composer.body"), MinHeight: 160, OnSubmit: m.send})
	area.OnChange(bodyEdited)
}

// autosave saves the draft once it rests; it returns the status line and a save at once.
func (m *composer) autosave() (status func() string, saveNow func()) {
	c := ui.Current()
	dirty, saved := ui.NewSignal(false), ui.NewSignal(time.Time{})
	// edits counts the drafts that differ from the one before.
	last, count := composerCopy(m.draft.Peek()), 0
	edits := ui.NewMemo(func() int {
		if d := m.draft.Get(); !composerSame(last, d) {
			last, count = composerCopy(d), count+1
		}
		return count
	})
	cancel := func() {}
	var due func()
	saveNow = func() {
		cancel()
		dirty.Set(false)
		saved.Set(c.Now())
		slog.Debug("mujica: mail_composer save draft")
		m.opts.OnSaveDraft(composerCopy(m.draft.Peek()))
	}
	due = func() {
		if m.off() {
			cancel = c.After(mailSaveDelay, due)
			return
		}
		saveNow()
	}
	ui.Watch(edits.Get, func(n, was int) {
		if n == was {
			return
		}
		dirty.Set(true)
		cancel()
		cancel = c.After(mailSaveDelay, due)
	})
	ui.OnCleanup(func() { cancel() })
	unsaved, format := core.Msg("mail_composer.unsaved"), core.Msg("mail_composer.saved")
	return func() string {
		switch {
		case dirty.Get():
			return unsaved
		case !saved.Get().IsZero():
			return fmt.Sprintf(format, saved.Get().Format("15:04"))
		}
		return ""
	}, saveNow
}

type composerFile struct {
	file MailAttachment
	n    int
}

// attachments lists attached files with remove buttons.
func (m *composer) attachments() {
	files := ui.NewMemoFunc(func() []composerFile {
		seen := map[MailAttachment]int{}
		var out []composerFile
		for _, a := range m.draft.Get().Attachments {
			out = append(out, composerFile{a, seen[a]})
			seen[a]++
		}
		return out
	}, slices.Equal[[]composerFile])
	ui.Show(func() bool { return len(files.Get()) > 0 }, func() {
		ui.Row().Style(s.Gap(core.Density().Unit()*2), s.Wrap(true)).Children(func() {
			ui.For(files, func(f composerFile) composerFile { return f }, func(f composerFile) {
				display.Tag(f.file.Name, display.TagOptions{Icon: "file", OnClose: func() {
					i := slices.Index(ui.Untrack(files.Get), f)
					if i < 0 {
						return
					}
					m.edit(func(d *MailDraft) { d.Attachments = slices.Delete(d.Attachments, i, i+1) })
				}})
			})
		})
	})
}

// composerReady reports at least one recipient and only valid addresses.
func composerReady(d MailDraft) bool {
	if len(d.To)+len(d.Cc)+len(d.Bcc) == 0 {
		return false
	}
	for _, list := range [][]string{d.To, d.Cc, d.Bcc} {
		for _, a := range list {
			if _, err := mail.ParseAddress(a); err != nil {
				return false
			}
		}
	}
	return true
}

func composerCopy(d MailDraft) MailDraft {
	d.To, d.Cc, d.Bcc = slices.Clone(d.To), slices.Clone(d.Cc), slices.Clone(d.Bcc)
	d.Attachments = slices.Clone(d.Attachments)
	return d
}

func composerSame(a, b MailDraft) bool {
	return a.Subject == b.Subject && a.Body == b.Body && slices.Equal(a.To, b.To) && slices.Equal(a.Cc, b.Cc) &&
		slices.Equal(a.Bcc, b.Bcc) && slices.Equal(a.Attachments, b.Attachments)
}
