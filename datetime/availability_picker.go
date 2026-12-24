package datetime

import (
	"fmt"
	"log/slog"
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// AvailabilityPerson is another person's free slots, [day][slot].
type AvailabilityPerson struct {
	Name string
	Free [][]bool
}

// AvailabilityPickerOptions configure an AvailabilityPicker.
type AvailabilityPickerOptions struct {
	// Days are the grid's columns; required.
	Days []core.Date
	// From and To are hours; zero means 9 to 18.
	From, To int
	// SlotMinutes must divide an hour; zero means 30.
	SlotMinutes int
	// Others follow and are counted as free per slot; nil is nobody.
	Others func() []AvailabilityPerson
	Hour12 bool
	Label  string
}

// availabilityLook is what one slot shows.
type availabilityLook struct {
	mine, cursor bool
	free, others int
}

// AvailabilityPicker paints free slots, [day][slot], and counts others' overlap; the caller makes mine with ui.NewSignalFunc.
func AvailabilityPicker(mine *ui.Signal[[][]bool], opts AvailabilityPickerOptions) ui.Element {
	from, to := opts.From, opts.To
	if from == 0 && to == 0 {
		from, to = 9, 18
	}
	slot := timeGridSlot("AvailabilityPicker", opts.SlotMinutes)
	if len(opts.Days) == 0 || from < 0 || to > 24 || to <= from || slot > 60 {
		panic(fmt.Sprintf("mujica: AvailabilityPicker needs days and hours 0 <= %d < %d <= 24", from, to))
	}
	if mine == nil {
		panic("mujica: AvailabilityPicker requires non-nil value signal")
	}
	days, slots := len(opts.Days), (to-from)*60/slot
	own := ui.NewMemoFunc(func() [][]bool {
		v := mine.Get()
		availabilityCheck("value", v, days, slots)
		return v
	}, nil)
	others := ui.NewMemoFunc(func() []AvailabilityPerson {
		if opts.Others == nil {
			return nil
		}
		all := opts.Others()
		for _, p := range all {
			availabilityCheck(p.Name, p.Free, days, slots)
		}
		return all
	}, nil)
	k, d := core.Tokens(), core.Density()
	label := opts.Label
	if label == "" {
		label = core.Msg("availability_picker.label")
	}
	gutter, headH := d.ControlHeight()*1.8, d.ControlHeight()
	const rowH = float32(theme.MinHitSize)
	grid := ui.Column().Style(s.Radius(theme.ControlRadius)).Focusable().Role(ui.RoleTable).Label(label)
	set := func(at [2]int, v bool) {
		if own.Peek()[at[0]][at[1]] == v {
			return
		}
		next := slices.Clone(own.Peek())
		next[at[0]] = slices.Clone(next[at[0]])
		next[at[0]][at[1]] = v
		slog.Debug("mujica: availability_picker change")
		mine.Set(next)
		grid.SetChanged()
	}
	// painting is a stroke in progress, which hides the cursor; paint is the value it gives.
	cursor, painting, paint := ui.NewSignal([2]int{}), ui.NewSignal(false), false
	grid.OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 {
			return
		}
		if ev.Kind == ui.PointerRelease || ev.Kind == ui.PointerCancel {
			painting.Set(false)
			return
		}
		cw := (grid.LayoutBounds().W - gutter) / float32(days)
		at := [2]int{int((ev.X - gutter) / max(cw, 1)), int((ev.Y - headH) / rowH)}
		if ev.X < gutter || ev.Y < headH || at[0] >= days || at[1] >= slots {
			return
		}
		if !painting.Peek() {
			painting.Set(true)
			cursor.Set(at)
			paint = !own.Peek()[at[0]][at[1]]
		}
		set(at, paint)
	})
	grid.OnKey(func(ev ui.KeyEvent) bool {
		at := cursor.Peek()
		if ev.Mods != 0 {
			return false
		}
		switch ev.Key {
		case ui.KeyLeft:
			at[0] = max(0, at[0]-1)
		case ui.KeyRight:
			at[0] = min(days-1, at[0]+1)
		case ui.KeyUp:
			at[1] = max(0, at[1]-1)
		case ui.KeyDown:
			at[1] = min(slots-1, at[1]+1)
		case ui.KeySpace, ui.KeyEnter:
			set(at, !own.Peek()[at[0]][at[1]])
		default:
			return false
		}
		cursor.Set(at)
		return true
	})
	caption := s.Of(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
	return grid.Children(func() {
		ui.Row().Style(s.Height(headH)).Children(func() {
			ui.Box().Style(s.Width(gutter), s.NoShrink(true))
			for _, day := range opts.Days {
				ui.Text(core.Msg("calendar.weekday_"+strconv.Itoa(int(day.Weekday())))+" "+strconv.Itoa(day.Day)).Role(ui.RoleColumnHeader).
					Style(s.Grow(1), s.Basis(0), s.TextAlign(s.Center), caption)
			}
		})
		for row := range slots {
			m := from*60 + row*slot
			ui.Row().Style(s.Height(rowH)).Role(ui.RoleRow).Children(func() {
				hour := ""
				if m%60 == 0 {
					hour = timeText(TimeOfDay{m / 60, 0, 0}, timeConfig{hour12: opts.Hour12})
				}
				ui.Text(hour).Style(s.Width(gutter), s.NoShrink(true), caption, s.FontFeatures("tnum"))
				for col, day := range opts.Days {
					name := core.DatetimeDayLabel(day) + " " + timeText(TimeOfDay{m / 60, m % 60, 0}, timeConfig{hour12: opts.Hour12})
					availabilityCell(name, ui.NewMemo(func() availabilityLook {
						look := availabilityLook{mine: own.Get()[col][row], others: len(others.Get()),
							cursor: cursor.Get() == [2]int{col, row} && (grid.FocusVisible() || grid.Focused() && !painting.Get())}
						for _, p := range others.Get() {
							if p.Free[col][row] {
								look.free++
							}
						}
						return look
					}))
				}
			})
		}
	})
}

func availabilityCheck(name string, v [][]bool, days, slots int) {
	if len(v) != days {
		panic(fmt.Sprintf("mujica: AvailabilityPicker %s has %d days, want %d", name, len(v), days))
	}
	for _, row := range v {
		if len(row) != slots {
			panic(fmt.Sprintf("mujica: AvailabilityPicker %s has %d slots, want %d", name, len(row), slots))
		}
	}
}

// availabilityCell shows one slot's choice and free count.
func availabilityCell(name string, look *ui.Memo[availabilityLook]) {
	k, mine, others := core.Tokens(), core.Msg("availability_picker.mine"), core.Msg("availability_picker.others")
	cell := ui.Box().Role(ui.RoleCell).Label(func() string {
		l, text := look.Get(), name
		if l.mine {
			text += ", " + mine
		}
		if l.others > 0 {
			text += ", " + fmt.Sprintf(others, l.free, l.others)
		}
		return text
	})
	cell.Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center),
		s.BorderWidth(0, 0, theme.BorderWidth, theme.BorderWidth), s.BorderColor(k.Border), s.When(func() bool { return look.Get().mine }, s.Background(k.Selection)))
	cell.Draw(func(p *ui.Painter, r ui.Rect) {
		l := look.Peek()
		if l.others > 0 && l.free > 0 {
			h := (r.H - 4) * float32(l.free) / float32(l.others)
			p.Fill(ui.Rect{X: r.X + 2, Y: r.Y + r.H - 2 - h, W: 3, H: h}, k.Info, 1)
		}
		if l.mine {
			internal.Mark(p, ui.Rect{X: r.X + r.W - 16, Y: r.Y + 2, W: 12, H: 12}, "check", k.AccentText)
		}
		if l.cursor {
			core.DatetimeSelectedMark(p, r, k.Focus)
		}
	})
	ui.Effect(func() {
		look.Get()
		cell.Repaint()
	})
	cell.Children(func() {
		ui.Show(func() bool { return look.Get().free > 0 }, func() {
			ui.Text(func() string { return strconv.Itoa(look.Get().free) }).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.FontFeatures("tnum"),
				s.When(func() bool { return look.Get().mine && look.Get().free == look.Get().others }, s.FontWeight(s.Bold), s.TextColor(k.AccentText)))
		})
	})
}
