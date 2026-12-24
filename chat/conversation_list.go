package chat

import (
	"cmp"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ChatConversation is one saved conversation, as the caller stores it.
type ChatConversation struct {
	ID, Title string
	Updated   time.Time
	Pinned    bool
}

// ConversationListOptions configure a ConversationList.
type ConversationListOptions struct {
	// Now dates the groups; zero uses the window clock.
	Now time.Time
	// Label names the list for assistive technology.
	Label string
	// OnSubmit runs on Enter or a double click on a conversation.
	OnSubmit func(id string)
}

// conversationListRow is a header (header true) or a conversation.
type conversationListRow struct {
	group  int
	header bool
	conv   ChatConversation
}

func (r conversationListRow) key() string {
	if r.header {
		return "\x00" + strconv.Itoa(r.group)
	}
	return r.conv.ID
}

func (r conversationListRow) title() string {
	if r.header {
		return core.Msg(conversationListGroups[r.group])
	}
	return cmp.Or(r.conv.Title, core.Msg("conversation_list.untitled"))
}

// ConversationList groups conversations by recency, building only visible rows; selected is the chosen conversation's ID, empty for none.
func ConversationList[V ui.ListValue[ChatConversation]](selected *ui.Signal[string], items V, opts ConversationListOptions, row func(conv ChatConversation)) ui.Element {
	name := "mujica: ConversationList"
	if opts.Label != "" {
		name = fmt.Sprintf("%s %q", name, opts.Label)
	}
	if selected == nil {
		panic(name + " requires non-nil selected")
	}
	read := core.List[ChatConversation](items)
	if _, fixed := any(items).([]ChatConversation); read == nil && !fixed {
		panic(name + " requires non-nil items")
	}
	var fixed core.Date
	if !opts.Now.IsZero() {
		fixed = core.DateOf(opts.Now)
	}
	today := core.DatetimeToday(fixed)
	rows := ui.NewMemoFunc(func() []conversationListRow {
		list := read()
		core.Unique(list, func(c ChatConversation) string { return c.ID }, name)
		return conversationListPlanRows(list, today())
	}, func(_, _ []conversationListRow) bool { return false })
	k := core.Tokens()
	d := core.Density()
	wrap := ui.Column().Style(s.MinHeight(0))
	return wrap.Children(func() {
		list := ui.List(rows, conversationListRow.key, func(r conversationListRow, _ ui.ListRow) {
			if r.header {
				conversationListHeader(r.title())
				return
			}
			ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*2), s.Gap(d.Unit()*2), s.Align(s.Center)).Children(func() {
				mark := ui.Box().Style(s.Size(8, 8), s.NoShrink(true))
				mark.Draw(func(p *ui.Painter, b ui.Rect) {
					if r.conv.ID == selected.Peek() {
						p.FillPath(internal.Diamond(b.X+b.W/2, b.Y+b.H/2, 8), k.AccentText)
					}
				})
				ui.Effect(func() {
					selected.Get()
					mark.Repaint()
				})
				if row != nil {
					ui.Row().Style(s.Grow(1), s.MinWidth(0)).Children(func() { row(r.conv) })
					return
				}
				ui.Text(r.title()).Style(s.SingleLine(true), s.Grow(1), s.MinWidth(0))
			})
		})
		list.Header(func(r conversationListRow) bool { return r.header }).RowLabel(conversationListRow.title).
			Select(selected).SelectionColor(k.Selection)
		list.Style(s.Grow(1), s.MinHeight(0), s.Padding(d.Unit()), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth),
			s.BorderColor(k.Border), s.Radius(theme.ControlRadius)).Label(opts.Label)
		list.OnChange(func() {
			slog.Debug("mujica: conversation_list select", "id", selected.Peek())
			wrap.SetChanged()
		})
		list.OnActivate(func(r conversationListRow) {
			if opts.OnSubmit != nil {
				opts.OnSubmit(r.conv.ID)
			}
		})
	})
}

func conversationListHeader(title string) {
	k := core.Tokens()
	d := core.Density()
	ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Padding(0, d.Unit()*2), s.Align(s.Center), s.Background(k.Surface)).Children(func() {
		ui.Text(title).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(conversationHeaderColor), s.SingleLine(true))
	})
}

// conversationHeaderColor is the ornament color leaned toward the text.
var conversationHeaderColor = s.LightDark(theme.Light().Ornament.Mix(theme.Light().Text, 0.35), theme.Dark().Ornament.Mix(theme.Dark().Text, 0.35))

// conversationListPlanRows groups items by recency, newest first.
func conversationListPlanRows(items []ChatConversation, today core.Date) []conversationListRow {
	sorted := slices.Clone(items)
	slices.SortStableFunc(sorted, func(a, b ChatConversation) int { return b.Updated.Compare(a.Updated) })
	groups := [5][]ChatConversation{}
	for _, conv := range sorted {
		g := conversationListGroup(conv, today)
		groups[g] = append(groups[g], conv)
	}
	var rows []conversationListRow
	for g, list := range groups {
		if len(list) == 0 {
			continue
		}
		rows = append(rows, conversationListRow{group: g, header: true})
		for _, conv := range list {
			rows = append(rows, conversationListRow{group: g, conv: conv})
		}
	}
	slog.Debug("mujica: conversation_list regroup", "count", len(items))
	return rows
}

var conversationListGroups = [5]string{
	"conversation_list.pinned", "conversation_list.today", "conversation_list.yesterday",
	"conversation_list.week", "conversation_list.older",
}

// conversationListGroup returns the recency group index of conv.
func conversationListGroup(conv ChatConversation, today core.Date) int {
	day := core.DateOf(conv.Updated)
	switch {
	case conv.Pinned:
		return 0
	case day.Compare(today) >= 0:
		return 1
	case day == today.AddDays(-1):
		return 2
	case day.Compare(today.AddDays(-7)) >= 0:
		return 3
	}
	return 4
}
