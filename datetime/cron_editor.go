package datetime

import (
	"cmp"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// CronSchedule is a parsed five-field cron expression.
type CronSchedule struct {
	fields [5]uint64
	tokens [5]string
	// domAny and dowAny note a "*" day field.
	domAny, dowAny bool
}

// CronProblem is what is wrong with a cron field.
type CronProblem int

const (
	CronFieldCount CronProblem = iota
	CronEmptyItem
	CronBadStep
	CronNotNumber
	CronOutOfRange
	CronBackwards
)

// CronError locates a problem in a cron expression.
type CronError struct {
	// Field is 0 to 4, or -1 for the count.
	Field   int
	Problem CronProblem
	// Text is the offending part.
	Text string
}

var cronProblemKeys = [...]string{"cron_editor.err_count", "cron_editor.err_empty", "cron_editor.err_step", "cron_editor.err_number",
	"cron_editor.err_range", "cron_editor.err_backwards"}

func (e *CronError) Error() string {
	return fmt.Sprintf("cron field %d: problem %d at %q", e.Field+1, e.Problem, e.Text)
}

var cronBounds = [5][2]int{{0, 59}, {0, 23}, {1, 31}, {1, 12}, {0, 7}}

var cronNames = [5][]string{3: {"JAN", "FEB", "MAR", "APR", "MAY", "JUN", "JUL", "AUG", "SEP", "OCT", "NOV", "DEC"},
	4: {"SUN", "MON", "TUE", "WED", "THU", "FRI", "SAT"}}

// ParseCron parses standard five-field cron with names.
func ParseCron(expr string) (CronSchedule, error) {
	parts := strings.Fields(expr)
	var s CronSchedule
	if len(parts) != 5 {
		return s, &CronError{-1, CronFieldCount, strconv.Itoa(len(parts))}
	}
	for f, part := range parts {
		s.tokens[f] = part
		for _, item := range strings.Split(part, ",") {
			bits, err := cronItem(f, strings.ToUpper(item))
			if err != nil {
				err.Field = f
				return CronSchedule{}, err
			}
			s.fields[f] |= bits
		}
	}
	if s.fields[4]&(1<<7) != 0 {
		s.fields[4] |= 1
	}
	s.domAny, s.dowAny = parts[2] == "*", parts[4] == "*"
	return s, nil
}

// cronItem parses one list item into a bit set.
func cronItem(f int, item string) (uint64, *CronError) {
	lo, hi := cronBounds[f][0], cronBounds[f][1]
	if item == "" {
		return 0, &CronError{Problem: CronEmptyItem}
	}
	rng, step := item, 1
	if i := strings.IndexByte(item, '/'); i >= 0 {
		n, err := strconv.Atoi(item[i+1:])
		if err != nil || n < 1 {
			return 0, &CronError{Problem: CronBadStep, Text: item[i+1:]}
		}
		rng, step = item[:i], n
	}
	a, b := lo, hi
	switch {
	case rng == "*":
	case strings.Contains(rng, "-"):
		x, y, _ := strings.Cut(rng, "-")
		var e *CronError
		if a, e = cronValue(f, x); e != nil {
			return 0, e
		}
		if b, e = cronValue(f, y); e != nil {
			return 0, e
		}
		if a > b {
			return 0, &CronError{Problem: CronBackwards, Text: rng}
		}
	default:
		var e *CronError
		if a, e = cronValue(f, rng); e != nil {
			return 0, e
		}
		if step == 1 {
			b = a
		}
	}
	var bits uint64
	for v := a; v <= b; v += step {
		bits |= 1 << v
	}
	return bits, nil
}

func cronValue(f int, s string) (int, *CronError) {
	for i, n := range cronNames[f] {
		if s == n {
			return i + cronBounds[f][0], nil
		}
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0, &CronError{Problem: CronNotNumber, Text: s}
	}
	if v < cronBounds[f][0] || v > cronBounds[f][1] {
		return 0, &CronError{Problem: CronOutOfRange, Text: s}
	}
	return v, nil
}

// CronRun is one upcoming run; Repeated marks a DST repeat.
type CronRun struct {
	At       time.Time
	Repeated bool
}

// Next returns up to n runs within five years.
func (s CronSchedule) Next(t time.Time, loc *time.Location, n int) []CronRun {
	var out []CronRun
	w := t.In(loc)
	day := core.DateOf(w)
	for i := 0; i < 5*366 && len(out) < n; i, day = i+1, day.AddDays(1) {
		if !s.dayMatches(day) {
			continue
		}
		for h := 0; h < 24 && len(out) < n; h++ {
			if s.fields[1]&(1<<h) == 0 {
				continue
			}
			for m := 0; m < 60 && len(out) < n; m++ {
				if s.fields[0]&(1<<m) == 0 {
					continue
				}
				at, k := dateTimeResolve(day, TimeOfDay{h, m, 0}, loc)
				if k == 0 || !at.After(t) {
					continue
				}
				out = append(out, CronRun{at, k > 1})
			}
		}
	}
	return out
}

// dayMatches applies cron's either-day-field rule.
func (s CronSchedule) dayMatches(d core.Date) bool {
	if s.fields[3]&(1<<int(d.Month)) == 0 {
		return false
	}
	dom := s.fields[2]&(1<<d.Day) != 0
	dow := s.fields[4]&(1<<int(d.Weekday())) != 0
	if !s.domAny && !s.dowAny {
		return dom || dow
	}
	return dom && dow
}

// CronEditorOptions configure a CronEditor.
type CronEditorOptions struct {
	// Location is the zone runs are computed in; required.
	Location *time.Location
	// Now follows and starts the preview; nil is the window's clock.
	Now func() time.Time
	// Runs is how many next runs show; zero means 5.
	Runs   int
	Hour12 bool
	Label  string
}

// CronEditor edits, explains and previews the cron expression in expr.
func CronEditor(expr *ui.Signal[string], opts CronEditorOptions) ui.Element {
	loc := eventLocation("CronEditor", opts.Location)
	if opts.Runs < 0 {
		panic("mujica: CronEditor Runs is negative")
	}
	if expr == nil {
		panic(fmt.Sprintf("mujica: %s requires non-nil value signal", pickerTitle("CronEditor", opts.Label)))
	}
	now := minuteClock(opts.Now)
	parsed := ui.NewMemoFunc(func() cronParsed {
		plan, err := ParseCron(expr.Get())
		if err != nil {
			return cronParsed{err: err.(*CronError)}
		}
		return cronParsed{runs: plan.Next(now(), loc, cmp.Or(opts.Runs, 5))}
	}, nil)
	valid := func() bool { return parsed.Get().err == nil }
	k, d := core.Tokens(), core.Density()
	root := ui.Column().Style(s.Gap(d.Unit() * 3)).Role(ui.RoleGroup).Label(cmp.Or(opts.Label, core.Msg("cron_editor.label")))
	return root.Children(func() {
		field, in := input.TextInput(expr, input.TextInputOptions{Label: core.Msg("cron_editor.expression"), Placeholder: "*/15 9-17 * * MON-FRI",
			Error: func() string {
				if err := parsed.Get().err; err != nil {
					return cronProblem(err)
				}
				return ""
			}})
		in.Style(s.Font(theme.MonoFont))
		field.OnChange(func() {
			slog.Debug("mujica: cron_editor change", "valid", parsed.Peek().err == nil)
			root.SetChanged()
		})
		ui.Row().Style(s.Gap(d.Unit()*2), s.Wrap(true)).Children(func() {
			for f := range cronFieldKeys {
				cronFieldCard(f, func() string {
					if fields := strings.Fields(expr.Get()); f < len(fields) {
						return fields[f]
					}
					return ""
				}, func() bool {
					err := parsed.Get().err
					return err != nil && (err.Field == f || err.Field == -1)
				})
			}
		})
		ui.Show(valid, func() {
			ui.Text(core.Msg("cron_editor.next")).Style(s.Font(theme.SerifFont), s.TextColor(k.Text))
			ui.Column().Style(s.Gap(d.Unit())).Role(ui.RoleList).Children(func() {
				ui.Show(func() bool { return len(parsed.Get().runs) == 0 }, func() {
					ui.Text(core.Msg("cron_editor.never")).Style(s.TextColor(k.TextMuted))
				})
				ui.For(func() []CronRun { return parsed.Get().runs }, func(r CronRun) int64 { return r.At.Unix() }, func(r CronRun) {
					w := r.At.In(loc)
					text := core.Msg("calendar.weekday_"+strconv.Itoa(int(w.Weekday()))) + " " + runText(w, opts.Hour12)
					if r.Repeated {
						text += " · " + core.Msg("cron_editor.repeated")
					}
					ui.Text(text).Style(s.FontFeatures("tnum"), s.TextColor(k.Text)).Role(ui.RoleListItem)
				})
			})
		})
	})
}

// cronParsed is a parse and its next runs.
type cronParsed struct {
	err  *CronError
	runs []CronRun
}

// minuteClock reads fixed, else the window's minute, which each frame renews; it asks for no frames.
func minuteClock(fixed func() time.Time) func() time.Time {
	if fixed != nil {
		return fixed
	}
	c := ui.Current()
	now := ui.NewSignal(c.Now().Truncate(time.Minute))
	ui.AfterFrame(func() { now.Set(c.Now().Truncate(time.Minute)) })
	return now.Get
}

var cronFieldKeys = [5]string{"cron_editor.minute", "cron_editor.hour", "cron_editor.dom", "cron_editor.month", "cron_editor.dow"}

func cronProblem(e *CronError) string {
	reason := core.Msg(cronProblemKeys[e.Problem])
	switch e.Problem {
	case CronFieldCount, CronBadStep, CronNotNumber, CronBackwards:
		reason = fmt.Sprintf(reason, e.Text)
	case CronOutOfRange:
		reason = fmt.Sprintf(reason, e.Text, cronBounds[e.Field][0], cronBounds[e.Field][1])
	}
	if e.Field < 0 {
		return reason
	}
	return fmt.Sprintf(core.Msg("cron_editor.field_error"), core.Msg(cronFieldKeys[e.Field]), reason)
}

// cronFieldCard shows the token of field f and its meaning; both follow.
func cronFieldCard(f int, tok func() string, bad func() bool) {
	k, d := core.Tokens(), core.Density()
	small := s.Of(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
	ui.Column().Style(s.MinWidth(d.ControlHeight()*3), s.Padding(d.Unit()*2), s.Gap(d.Unit()), s.Radius(theme.CardRadius),
		s.BorderWidth(theme.BorderWidth), s.BorderColor(k.Border), s.Background(k.Surface), s.When(bad, s.BorderColor(k.Danger))).Children(func() {
		ui.Text(core.Msg(cronFieldKeys[f])).Style(small)
		ui.Text(tok).Style(s.Font(theme.MonoFont), s.TextColor(k.Text))
		ui.Text(func() string {
			if bad() {
				return core.Msg("cron_editor.invalid")
			}
			return cronDescribe(tok())
		}).Style(small)
	})
}

// cronDescribe words a field token, as "every 15" or "9–17".
func cronDescribe(tok string) string {
	if tok == "*" {
		return core.Msg("cron_editor.any")
	}
	var parts []string
	for _, item := range strings.Split(tok, ",") {
		rng, step, hasStep := strings.Cut(item, "/")
		rng = strings.ReplaceAll(rng, "-", "–")
		switch {
		case hasStep && rng == "*":
			parts = append(parts, fmt.Sprintf(core.Msg("cron_editor.every"), step))
		case hasStep:
			parts = append(parts, fmt.Sprintf(core.Msg("cron_editor.every_in"), step, rng))
		default:
			parts = append(parts, rng)
		}
	}
	return strings.Join(parts, ", ")
}
