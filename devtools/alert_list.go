package devtools

import (
	"fmt"
	"log/slog"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/agent"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// AlertLevel is an alert's level. The zero value is AlertInfo.
type AlertLevel int

const (
	AlertInfo AlertLevel = iota
	AlertWarning
	AlertCritical
)

// AlertItem is one firing alert; the caller owns it.
type AlertItem struct {
	ID      string
	Title   string
	Level   AlertLevel
	Source  string
	At      time.Time
	Acked   bool
	Silence time.Time // silenced until; zero is not silenced
}

// AlertListOptions configure an AlertList.
type AlertListOptions struct {
	// MaxHeight caps the scrolling list; zero means 360.
	MaxHeight float32
	// OnAck and OnSilence receive the ID of the alert to act on.
	OnAck, OnSilence func(id string)
}

// AlertList shows alerts with acknowledge and silence actions.
func AlertList[V ui.ListValue[AlertItem]](alerts V, opts AlertListOptions) ui.Element {
	if opts.MaxHeight < 0 {
		panic("mujica: AlertList MaxHeight is negative")
	}
	read := core.List[AlertItem](alerts)
	if read == nil {
		panic("mujica: AlertList requires non-nil alerts")
	}
	all := ui.NewMemoFunc(func() []AlertItem {
		v := read()
		seen := map[string]bool{}
		for i, a := range v {
			if a.ID == "" || a.Title == "" || seen[a.ID] || a.Level < AlertInfo || a.Level > AlertCritical {
				panic(fmt.Sprintf("mujica: AlertList alert %d needs a unique ID, a Title and a known Level", i))
			}
			seen[a.ID] = true
		}
		return v
	}, nil)
	ui.Effect(func() { all.Get() })
	maxH := opts.MaxHeight
	if maxH == 0 {
		maxH = 360
	}
	now := devtoolsClock()
	k := core.Tokens()
	id := func(a AlertItem) string { return a.ID }
	return ui.Column().Style(s.NoShrink(true)).Children(func() {
		ui.Show(func() bool { return len(all.Get()) == 0 }, func() {
			agent.AgentCaption(core.Msg("alert_list.empty"))
		}, func() {
			agent.AgentRows(all.Get, id, func(a AlertItem) { alertRow(a, now, opts) }).
				Style(s.Shrink(1), s.MaxHeight(maxH), s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border),
					s.Radius(theme.CardRadius)).Dividers(s.Rule{Width: theme.BorderWidth, Color: k.Border})
		})
	})
}

// alertRow shows an alert with acknowledge and silence buttons.
func alertRow(a AlertItem, now func() time.Time, opts AlertListOptions) {
	k := core.Tokens()
	d := core.Density()
	u := d.Unit()
	sev := [...]core.Severity{core.SeverityInfo, core.SeverityWarning, core.SeverityError}[a.Level]
	word := core.Msg([...]string{"alert_list.info", "alert_list.warning", "alert_list.critical"}[a.Level])
	silenced := ui.NewMemo(func() bool { return a.Silence.After(now()) })
	row := ui.Row().Style(s.Gap(u*3), s.Align(s.Center), s.MinHeight(d.ControlHeight()+u*2), s.Padding(u*2, u*3)).
		Label(word + ", " + a.Title)
	if tone, _ := core.SeverityLook(k, sev); a.Level == AlertCritical && !a.Acked {
		row.DrawOver(func(p *ui.Painter, r ui.Rect) { p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 3, H: r.H}, tone, 0) })
	}
	act := func(fn func(string), ack, silence string) {
		slog.Debug("mujica: alert_list action", "ack", ack, "silence", silence)
		if fn != nil {
			fn(a.ID)
		}
	}
	row.Children(func() {
		ui.Box().Style(s.Width(96), s.NoShrink(true)).Children(func() { devtoolsSeverity(sev, word) })
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.Gap(u/2)).Children(func() {
			ui.Text(a.Title).Style(s.FontWeight(600), s.When(func() bool { return a.Acked || silenced.Get() }, s.TextColor(k.TextMuted)))
			agent.AgentCaption(func() string {
				now()
				line := a.Source
				if !a.At.IsZero() {
					line += " · " + devtoolsAgo(a.At)
				}
				return line
			})
		})
		ui.Show(silenced.Get, func() {
			agent.AgentCaption(fmt.Sprintf(core.Msg("alert_list.silenced"), a.Silence.Format("15:04")))
		}, func() {
			if a.Acked {
				agent.AgentCaption(core.Msg("alert_list.acked"))
			} else {
				input.Button(core.Msg("alert_list.ack"), func() { act(opts.OnAck, a.ID, "") },
					input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
			}
			agent.AgentToggle(core.Msg("alert_list.silence"), "bell", func() { act(opts.OnSilence, "", a.ID) })
		})
	})
}
