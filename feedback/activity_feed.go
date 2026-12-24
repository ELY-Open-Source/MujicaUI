package feedback

import (
	"cmp"
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Activity is one event of an ActivityFeed: Actor did Action to Object at Time.
type Activity struct {
	ID     string
	Actor  string
	Action string
	Object string
	Time   time.Time
}

// ActivityFeedOptions configure an ActivityFeed.
type ActivityFeedOptions struct {
	// Location decides which day an event falls on; nil is time.Local.
	Location *time.Location
	// Today fixes the day called Today; zero uses the clock.
	Today core.Date
}

// activityRow is a day header or an event, under its key.
type activityRow struct {
	key    string
	header bool
	day    core.Date
	event  Activity
}

// ActivityFeed lists events grouped by day, newest first as given, building only the rows in view.
func ActivityFeed[V ui.ListValue[Activity]](items V, opts ActivityFeedOptions) ui.Element {
	if core.IsNil(items) {
		panic("mujica: ActivityFeed requires non-nil items")
	}
	loc := cmp.Or(opts.Location, time.Local)
	read := core.List[Activity](items)
	rows := ui.NewMemoFunc(func() []activityRow {
		events := read()
		for _, a := range events {
			if a.ID == "" || a.Actor == "" || a.Action == "" || a.Time.IsZero() {
				panic("mujica: ActivityFeed event needs an ID, Actor, Action and Time")
			}
		}
		core.Unique(events, func(a Activity) string { return a.ID }, "mujica: ActivityFeed")
		var out []activityRow
		var prev core.Date
		for i, a := range events {
			if day := core.DateOf(a.Time.In(loc)); day != prev || i == 0 {
				out = append(out, activityRow{key: "day\x00" + a.ID, header: true, day: day})
				prev = day
			}
			out = append(out, activityRow{key: a.ID, event: a})
		}
		slog.Debug("mujica: activity_feed grouped", "events", len(events), "rows", len(out))
		return out
	}, nil)
	d := core.Density()
	label := core.Msg("activity_feed.label")
	title, hint := core.Msg("activity_feed.empty"), core.Msg("activity_feed.empty_hint")
	now, yesterday := core.Msg("activity_feed.today"), core.Msg("activity_feed.yesterday")
	today := core.DatetimeToday(opts.Today)
	rowH := d.ControlHeight() + 2*d.Unit()
	root := ui.Column().Style(s.Align(s.Stretch), s.MinHeight(0))
	return root.Children(func() {
		ui.Show(func() bool { return len(rows.Get()) == 0 }, func() {
			ui.ScrollView().Style(s.Grow(1), s.MinHeight(0)).Role(ui.RoleList).Label(label).Children(func() {
				EmptyState(EmptyStateOptions{Title: title, Description: hint, Icon: icons.Must("clock")})
			})
		}, func() {
			list := ui.List(rows.Get, func(r activityRow) string { return r.key }, func(r activityRow, _ ui.ListRow) {
				if r.header {
					activityFeedHeader(rowH, func() string {
						switch r.day {
						case today():
							return now
						case today().AddDays(-1):
							return yesterday
						}
						return core.DatetimeDayLabel(r.day)
					})
					return
				}
				activityFeedEvent(rowH, r.event, loc)
			})
			list.Style(s.Grow(1), s.MinHeight(0)).Role(ui.RoleList).Label(label)
		})
	})
}

// activityFeedHeader is a day's title: Today, Yesterday or the date, over an ornament rule.
func activityFeedHeader(rowH float32, label func() string) {
	k, u := core.Tokens(), core.Density().Unit()
	box := ui.Row().Style(s.Width(s.Fill), s.Height(s.Length(rowH)), s.Gap(u*3), s.Align(s.End), s.Padding(0, u*3, u, u*3)).Role(ui.RoleText)
	box.Draw(func(p *ui.Painter, r ui.Rect) { p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, k.Ornament, 0) })
	box.Children(func() {
		ui.Text(label).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.CaptionSize+1)), s.FontWeight(600), s.TextColor(k.Text), s.SingleLine(true))
	})
}

// activityFeedEvent is one event: avatar, "Actor action Object", and the time.
func activityFeedEvent(rowH float32, a Activity, loc *time.Location) {
	k, u := core.Tokens(), core.Density().Unit()
	when := a.Time.In(loc).Format("15:04")
	box := ui.Row().Style(s.Width(s.Fill), s.Height(s.Length(rowH)), s.Align(s.Center), s.Gap(u*3), s.PaddingX(u*3)).
		Role(ui.RoleListItem).Label(a.Actor + " " + a.Action + " " + a.Object + ", " + when)
	box.Children(func() {
		display.Avatar(a.Actor, display.AvatarOptions{Size: 28})
		ui.Row().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(4)).Children(func() {
			ui.Text(a.Actor).Style(s.FontWeight(s.Bold), s.TextColor(k.Text), s.SingleLine(true), s.Shrink(0))
			ui.Text(a.Action).Style(s.TextColor(k.TextMuted), s.SingleLine(true), s.Shrink(0))
			if a.Object != "" {
				ui.Text(a.Object).Style(s.TextColor(k.AccentText), s.SingleLine(true), s.Shrink(1), s.Ellipsis("…"))
			}
		})
		ui.Text(when).Style(s.TextColor(k.TextMuted), s.FontSize(core.FontSize(theme.CaptionSize)), s.FontFeatures("tnum"), s.SingleLine(true))
	})
}
