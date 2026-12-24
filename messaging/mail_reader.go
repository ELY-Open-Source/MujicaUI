package messaging

import (
	"log/slog"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/chat"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// MailFormat selects plain text or safe Markdown.
type MailFormat int

const (
	MailPlain MailFormat = iota
	// MailMarkdown uses MarkdownView’s safe subset.
	MailMarkdown
)

// MailAttachment is a file sent with a mail.
type MailAttachment struct {
	Name string
	Size int64
	Type string
}

// Mail supplies headers, body and attachments.
type Mail struct {
	From        string
	To, Cc      []string
	Subject     string
	Date        time.Time
	Body        string
	Format      MailFormat
	Attachments []MailAttachment
}

// MailReaderOptions are the reader's callbacks.
type MailReaderOptions struct {
	// OnLink runs with the URL of an activated link.
	OnLink func(url string)
	// OnOpen and OnDownload run with an attachment's index.
	OnOpen, OnDownload func(i int)
}

// MailReader displays headers, body, folded quotes and attachments.
func MailReader(mail func() Mail, opts MailReaderOptions) ui.Element {
	if mail == nil {
		panic("mujica: MailReader requires non-nil mail")
	}
	u := core.Density().Unit()
	// Fold state is kept per quote text.
	quotes := map[string]*ui.Signal[bool]{}
	col := ui.Column().Style(s.Gap(u*4), s.MinWidth(0)).Role(ui.RoleGroup).Label(func() string { return mail().Subject })
	return col.Children(func() {
		ui.Dynamic(func() { mailContent(mail(), quotes, opts) })
	})
}

func mailContent(m Mail, quotes map[string]*ui.Signal[bool], opts MailReaderOptions) {
	if m.From == "" || m.Subject == "" {
		panic("mujica: MailReader needs From and Subject")
	}
	if m.Format != MailPlain && m.Format != MailMarkdown {
		panic("mujica: unknown MailFormat")
	}
	k := core.Tokens()
	u := core.Density().Unit()
	small := s.Of(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
	ui.Text(m.Subject).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H2Size)), s.FontWeight(600))
	ui.Row().Style(s.Gap(u*3), s.Align(s.Start)).Children(func() {
		display.Avatar(m.From, display.AvatarOptions{Size: 36})
		ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(m.From).Selectable().FocusRing(false).Style(s.FontWeight(600))
			for _, line := range [][2]string{{"mail_reader.to", strings.Join(m.To, ", ")}, {"mail_reader.cc", strings.Join(m.Cc, ", ")}} {
				if line[1] != "" {
					ui.Text(core.Msg(line[0]) + " " + line[1]).Selectable().FocusRing(false).Style(small)
				}
			}
		})
		if !m.Date.IsZero() {
			ui.Text(core.MessagingDate(m.Date, "mail_reader.date")).Style(small, s.FontFeatures("tnum"), s.SingleLine(true))
		}
	})
	ui.Box().Style(s.Height(1), s.Background(k.Border))
	if m.Format == MailMarkdown {
		chat.MarkdownView(m.Body, chat.MarkdownViewOptions{OnLink: func(url string) {
			slog.Debug("mujica: mail_reader action", "opened", -1, "downloaded", -1)
			if opts.OnLink != nil {
				opts.OnLink(url)
			}
		}})
	} else {
		mailPlainBody(quotes, m.Body)
	}
	if len(m.Attachments) == 0 {
		return
	}
	ui.Text(core.Msg("mail_reader.attachments")).Style(small, s.FontWeight(600))
	ui.Row().Style(s.Gap(u*2), s.Wrap(true)).Children(func() {
		for i, a := range m.Attachments {
			chat.FileMessage(chat.FileMessageOptions{Name: a.Name, Size: a.Size, Type: a.Type,
				OnOpen: func() {
					slog.Debug("mujica: mail_reader action", "opened", i, "downloaded", -1)
					if opts.OnOpen != nil {
						opts.OnOpen(i)
					}
				},
				OnDownload: func() {
					slog.Debug("mujica: mail_reader action", "opened", -1, "downloaded", i)
					if opts.OnDownload != nil {
						opts.OnDownload(i)
					}
				}})
		}
	})
}

// mailPlainBody shows plain text, folding each run of quoted lines.
func mailPlainBody(quotes map[string]*ui.Signal[bool], body string) {
	lines := strings.Split(body, "\n")
	ui.Column().Style(s.Gap(core.Density().Unit()*2), s.MinWidth(0)).Children(func() {
		for i := 0; i < len(lines); {
			j := i
			quoted := strings.HasPrefix(lines[i], ">")
			for j < len(lines) && strings.HasPrefix(lines[j], ">") == quoted {
				j++
			}
			chunk := strings.Join(lines[i:j], "\n")
			ui.Box().Children(func() {
				if quoted {
					if quotes[chunk] == nil {
						quotes[chunk] = ui.NewSignal(false)
					}
					QuotedText(chunk, quotes[chunk])
				} else if strings.TrimSpace(chunk) != "" {
					ui.Text(strings.Trim(chunk, "\n")).Selectable().FocusRing(false).Style(s.LineHeight(theme.LineHeight))
				}
			})
			i = j
		}
	})
}
