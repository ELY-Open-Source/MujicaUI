package chat

import (
	"cmp"
	"encoding/json"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ExportFormat is an export's text form; zero is ExportMarkdown.
type ExportFormat int

const (
	ExportMarkdown ExportFormat = iota
	ExportJSON
	ExportText
)

// ExportRange is which messages an export holds; zero is ExportAll.
type ExportRange int

const (
	ExportAll ExportRange = iota
	// ExportLast holds the last State.Last messages.
	ExportLast
	// ExportSelected holds the messages at Options.Selected.
	ExportSelected
)

var exportRoles = map[SessionRole]string{SessionUser: "user", SessionAssistant: "assistant", SessionSystem: "system"}

// ExportConversation writes messages as Markdown, JSON or plain text.
func ExportConversation(title string, messages []SessionMessage, format ExportFormat) string {
	var b strings.Builder
	switch format {
	case ExportMarkdown:
		fmt.Fprintf(&b, "# %s\n", title)
		for _, m := range messages {
			fmt.Fprintf(&b, "\n**%s**%s\n\n%s\n", exportAuthor(m), exportTime(m, " · "), m.Text)
		}
	case ExportJSON:
		type msgJSON struct {
			Role   string `json:"role"`
			Author string `json:"author,omitempty"`
			Text   string `json:"text"`
			Time   string `json:"time,omitempty"`
		}
		doc := struct {
			Title    string    `json:"title"`
			Messages []msgJSON `json:"messages"`
		}{Title: title, Messages: []msgJSON{}}
		for _, m := range messages {
			doc.Messages = append(doc.Messages, msgJSON{exportRoles[m.Role], m.Author, m.Text, exportTime(m, "")})
		}
		out, err := json.MarshalIndent(doc, "", "  ")
		if err != nil {
			panic(err)
		}
		b.Write(out)
		b.WriteByte('\n')
	case ExportText:
		fmt.Fprintf(&b, "%s\n", title)
		for _, m := range messages {
			fmt.Fprintf(&b, "\n%s%s:\n%s\n", exportAuthor(m), exportTime(m, " "), m.Text)
		}
	default:
		panic("mujica: unknown ExportFormat")
	}
	return b.String()
}

func exportAuthor(m SessionMessage) string {
	if m.Author != "" {
		return m.Author
	}
	r, ok := exportRoles[m.Role]
	if !ok {
		panic("mujica: SessionMessage Role out of range")
	}
	return strings.ToUpper(r[:1]) + r[1:]
}

func exportTime(m SessionMessage, sep string) string {
	if m.Time.IsZero() {
		return ""
	}
	if sep == "" {
		return m.Time.Format(time.RFC3339)
	}
	return sep + "(" + m.Time.Format("2006-01-02 15:04") + ")"
}

// ConversationExportState is the chosen format and range; the zero value is ready, and it must not be copied once used.
type ConversationExportState struct {
	Format ui.Signal[ExportFormat]
	Range  ui.Signal[ExportRange]
	// Last is the count for ExportLast; zero is 10.
	Last ui.Signal[float64]
}

// ConversationExportOptions configure a ConversationExport. Title is required.
type ConversationExportOptions struct {
	Title string
	// Selected are message indices for ExportSelected.
	Selected []int
}

// ConversationExport picks format and range, previews, and hands the text to onExport.
func ConversationExport[V ui.ListValue[SessionMessage]](st *ConversationExportState, messages V, onExport func(content string, format ExportFormat), opts ConversationExportOptions) ui.Element {
	if st == nil || opts.Title == "" {
		panic("mujica: ConversationExport needs a state and a Title")
	}
	if onExport == nil {
		panic(fmt.Sprintf("mujica: ConversationExport %q requires non-nil onExport", opts.Title))
	}
	read := core.List[SessionMessage](messages)
	if _, fixed := any(messages).([]SessionMessage); read == nil && !fixed {
		panic(fmt.Sprintf("mujica: ConversationExport %q requires non-nil messages", opts.Title))
	}
	all := ui.NewMemoFunc(func() []SessionMessage {
		list := read()
		for _, i := range opts.Selected {
			if i < 0 || i >= len(list) {
				panic("mujica: ConversationExport Selected index out of range")
			}
		}
		return list
	}, func(_, _ []SessionMessage) bool { return false })
	// last is the caller's count, with 10 for zero.
	count := func() float64 { return cmp.Or(st.Last.Get(), 10) }
	last := ui.NewSignal(ui.Untrack(count))
	ui.Watch(count, func(v, _ float64) { last.Set(v) })
	content := ui.NewMemo(func() string {
		picked := conversationExportPick(st.Range.Get(), count(), all.Get(), opts.Selected)
		return ExportConversation(opts.Title, picked, st.Format.Get())
	})
	k := core.Tokens()
	d := core.Density()
	col := ui.Column().Style(s.Gap(d.Unit() * 3))
	edited := func() { col.SetChanged() }
	return col.Children(func() {
		input.FormField(core.Msg("conversation_export.format"), input.FormFieldOptions{}, func() ui.Element {
			g := input.RadioGroup(&st.Format, []input.RadioItem[ExportFormat]{
				{Value: ExportMarkdown, Label: "Markdown"}, {Value: ExportJSON, Label: "JSON"},
				{Value: ExportText, Label: core.Msg("conversation_export.text")},
			}, input.RadioGroupOptions{Horizontal: true, Label: core.Msg("conversation_export.format")})
			g.OnChange(edited)
			return g
		})
		input.FormField(core.Msg("conversation_export.range"), input.FormFieldOptions{}, func() ui.Element {
			return ui.Row().Style(s.Gap(d.Unit()*3), s.Align(s.Center)).Children(func() {
				ranges := func() []input.RadioItem[ExportRange] {
					return []input.RadioItem[ExportRange]{
						{Value: ExportAll, Label: fmt.Sprintf(core.Msg("conversation_export.all"), len(all.Get()))},
						{Value: ExportLast, Label: core.Msg("conversation_export.last")},
						{Value: ExportSelected, Label: fmt.Sprintf(core.Msg("conversation_export.selected"), len(opts.Selected)), Disabled: len(opts.Selected) == 0},
					}
				}
				input.RadioGroup(&st.Range, ui.NewMemoFunc(ranges, slices.Equal[[]input.RadioItem[ExportRange]]),
					input.RadioGroupOptions{Horizontal: true, Label: core.Msg("conversation_export.range")}).OnChange(edited)
				ui.Show(func() bool { return st.Range.Get() == ExportLast }, func() {
					n, _ := input.NumberInput(last, input.NumberInputOptions{Min: 1, Max: float64(max(1, len(all.Peek()))), Step: 1,
						Label: core.Msg("conversation_export.last")})
					n.Style(s.Width(120)).OnChange(func() {
						st.Last.Set(last.Peek())
						edited()
					})
				})
			})
		})
		ui.Text(core.Msg("conversation_export.preview")).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
		ui.ScrollView().Style(s.MaxHeight(220), s.Padding(d.Unit()*3), s.Background(k.Background), s.BorderWidth(theme.BorderWidth),
			s.BorderColor(k.Border), s.Radius(theme.ControlRadius)).Focusable().Label(core.Msg("conversation_export.preview")).Children(func() {
			ui.Text(content.Get).Style(s.Font(theme.MonoFont), s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.Text)).Selectable()
		})
		ui.Row().Style(s.Justify(s.End)).Children(func() {
			input.Button(core.Msg("conversation_export.export"), func() {
				text, format := content.Peek(), st.Format.Peek()
				slog.Debug("mujica: conversation_export export", "format", format, "bytes", len(text))
				onExport(text, format)
			}, input.ButtonOptions{Icon: func() *ui.SVG { return icons.Must("upload") }})
		})
	})
}

// conversationExportPick returns the messages the range holds, in order.
func conversationExportPick(rng ExportRange, last float64, messages []SessionMessage, selected []int) []SessionMessage {
	switch rng {
	case ExportLast:
		return messages[max(0, len(messages)-int(last)):]
	case ExportSelected:
		var out []SessionMessage
		for i := range messages {
			for _, j := range selected {
				if i == j {
					out = append(out, messages[i])
					break
				}
			}
		}
		return out
	}
	return messages
}
