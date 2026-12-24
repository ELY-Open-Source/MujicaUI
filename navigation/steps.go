package navigation

import (
	"fmt"
	"log/slog"
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// Step is one stage of Steps; ID is unique in them.
type Step struct {
	ID          string
	Title       string
	Description string
	// Error marks the step as failed, whatever its place.
	Error bool
	// Clickable lets the user go to the step.
	Clickable bool
}

// StepsOptions configure Steps.
type StepsOptions struct {
	Vertical bool
	// Label names the steps for assistive technology.
	Label string
}

type stepsState int

const (
	stepsWaiting stepsState = iota
	stepsCurrent
	stepsDone
	stepsFailed
)

// stepsPart is what makes a step's elements anew when it changes.
type stepsPart struct {
	id        string
	clickable bool
}

// stepsPlace is a step and where it stands.
type stepsPlace struct {
	Step
	at, count int
	state     stepsState
	// after and before tell whether the line to the next step and the one from the last are done.
	after, before bool
}

// Steps shows a process whose step number current, from 0, is under way: earlier steps are done, and all are at their count.
func Steps[V ui.ListValue[Step]](current *ui.Signal[int], steps V, opts StepsOptions) ui.Element {
	name := titled("Steps", opts.Label)
	if current == nil {
		panic(name + " requires non-nil current signal")
	}
	list := followed[Step](steps, name, "steps", "mujica: Steps needs at least one step")
	id := func(t Step) string { return t.ID }
	places := ui.NewMemoFunc(func() map[string]stepsPlace {
		all, cur := list(), current.Get()
		if len(all) > 0 && (cur < 0 || cur > len(all)) {
			panic("mujica: Steps current out of range")
		}
		core.Unique(all, id, name)
		of := make(map[string]stepsPlace, len(all))
		for i, t := range all {
			if t.Title == "" {
				panic("mujica: Step needs a Title")
			}
			of[t.ID] = stepsPlace{t, i, len(all), stepsStateOf(t, i, cur), i < cur, i > 0 && i-1 < cur && !all[i-1].Error}
		}
		return of
	}, nil)
	u := core.Density().Unit()
	root := ui.Box().FocusGroup(ui.Horizontal | ui.Vertical).Role(ui.RoleList)
	if opts.Vertical {
		root.Style(s.Align(s.Stretch))
	} else {
		root.Style(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(u*2))
	}
	if opts.Label != "" {
		root.Label(opts.Label)
	}
	return root.Children(func() {
		ui.For(func() []stepsPart {
			places.Get()
			all := list()
			parts := make([]stepsPart, len(all))
			for i, t := range all {
				parts[i] = stepsPart{t.ID, t.Clickable}
			}
			return parts
		}, func(p stepsPart) string { return p.id }, func(p stepsPart) {
			at := func() stepsPlace { return places.Get()[p.id] }
			if !opts.Vertical {
				ui.Show(func() bool { return at().at > 0 }, func() { stepsLine(func() bool { return at().before }) })
			}
			var e ui.Element
			if p.clickable {
				e = ui.ButtonBase().OnClick(func() {
					to := slices.IndexFunc(ui.Untrack(list), func(t Step) bool { return t.ID == p.id })
					if from := current.Peek(); to >= 0 && to != from {
						slog.Debug("mujica: steps choose", "from", from, "to", to)
						current.Set(to)
						root.SetChanged()
					}
				}).Style(s.Cursor(s.CursorPointer), s.TextColor(core.Tokens().Text), s.Hover(s.Background(core.Tokens().SurfaceHover)), core.Ease())
			} else {
				e = ui.Row().Style(s.NoShrink(true)).Role(ui.RoleListItem)
			}
			stepsItem(e, at, opts.Vertical)
		})
	})
}

func stepsStateOf(t Step, i, current int) stepsState {
	switch {
	case t.Error:
		return stepsFailed
	case i < current:
		return stepsDone
	case i == current:
		return stepsCurrent
	}
	return stepsWaiting
}

// stepsItem fills e with one step.
func stepsItem(e ui.Element, at func() stepsPlace, vertical bool) {
	k, u := core.Tokens(), core.Density().Unit()
	is := func(st stepsState) func() bool { return func() bool { return at().state == st } }
	e.Style(s.Align(s.Stretch), s.Justify(s.Start), s.Gap(u*3), s.Padding(u), s.Radius(theme.ControlRadius)).
		Label(func() string {
			p := at()
			return fmt.Sprintf(core.Msg("steps.item"), p.at+1, p.count, p.Title, core.Msg(stepsStateKey[p.state]))
		}).
		Children(func() {
			ui.Column().Style(s.Align(s.Center), s.Gap(u), s.NoShrink(true)).Children(func() {
				stepsMarker(at)
				if vertical {
					ui.Show(func() bool { return at().at < at().count-1 }, func() {
						ui.Box().Style(s.Width(2), s.Grow(1), s.MinHeight(u*4), s.Radius(1), stepsLineColor(func() bool { return at().after }))
					})
				}
			})
			below := float32(0)
			if vertical {
				below = u * 4
			}
			ui.Column().Style(s.Gap(u*0.5), s.MinWidth(0), s.Padding(2, 0, below, 0)).Children(func() {
				ui.Text(func() string { return at().Title }).Style(s.SingleLine(true), s.TextColor(k.TextMuted),
					s.When(is(stepsCurrent), s.FontWeight(s.Semibold), s.TextColor(k.Text)),
					s.When(is(stepsFailed), s.FontWeight(s.Semibold), s.TextColor(k.Danger)),
					s.When(is(stepsDone), s.TextColor(k.Text)))
				ui.Show(func() bool { return at().Description != "" }, func() {
					ui.Text(func() string { return at().Description }).
						Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted), s.MaxWidth(240))
				})
			})
		})
}

var stepsStateKey = map[stepsState]string{
	stepsWaiting: "steps.waiting", stepsCurrent: "steps.current", stepsDone: "steps.done", stepsFailed: "steps.error",
}

func stepsMarker(at func() stepsPlace) {
	k := core.Tokens()
	is := func(st stepsState) func() bool { return func() bool { return at().state == st } }
	check, cross := icons.Must("check"), icons.Must("x")
	ui.Box().Style(s.Size(24, 24), s.Radius(12), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		s.Background(k.Surface), s.BorderWidth(theme.BorderWidth), s.BorderColor(k.ControlBorder), s.TextColor(k.TextMuted),
		s.When(is(stepsDone), s.Background(k.Accent), s.BorderWidth(0), s.TextColor(k.OnAccent)),
		s.When(is(stepsCurrent), s.BorderWidth(2), s.BorderColor(k.AccentText), s.TextColor(k.AccentText), s.FontWeight(s.Bold)),
		s.When(is(stepsFailed), s.BorderWidth(2), s.BorderColor(k.Danger), s.TextColor(k.Danger))).
		Role(ui.RoleNone).Children(func() {
		ui.Show(func() bool { st := at().state; return st == stepsDone || st == stepsFailed }, func() {
			ui.Icon(func() *ui.SVG {
				if at().state == stepsFailed {
					return cross
				}
				return check
			}).Style(s.Size(14, 14))
		}, func() {
			ui.Text(func() string { return strconv.Itoa(at().at + 1) }).Style(s.FontSize(core.FontSize(theme.CaptionSize)), s.SingleLine(true))
		})
	})
}

// stepsLine joins a step to the one before in the horizontal layout.
func stepsLine(done func() bool) {
	ui.Box().Style(s.Height(2), s.Grow(1), s.MinWidth(24), s.Margin(core.Density().Unit()+11, 0, 0, 0), s.Radius(1), stepsLineColor(done)).Role(ui.RoleNone)
}

func stepsLineColor(done func() bool) s.Attr {
	k := core.Tokens()
	return s.Of(s.Background(k.Border), s.When(done, s.Background(k.AccentText)))
}
