package devtools

import (
	"fmt"
	"log/slog"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// DashboardFilters holds filters; zero uses caller defaults.
type DashboardFilters struct {
	// Range is the look-back; zero uses the caller's default.
	Range time.Duration
	Env   string
	Tags  []string
}

// DashboardFilterBarOptions configure a DashboardFilterBar.
type DashboardFilterBarOptions struct {
	// Ranges defaults to 15m, 1h, 24h and 7d.
	Ranges []time.Duration
	// Envs and Tags are the offered environments and tags.
	Envs, Tags []string
}

var dashboardRanges = []time.Duration{15 * time.Minute, time.Hour, 24 * time.Hour, 7 * 24 * time.Hour}

// DashboardFilterBar edits time, environment and tags with clear.
func DashboardFilterBar(f *ui.Signal[DashboardFilters], opts DashboardFilterBarOptions) ui.Element {
	if f == nil {
		panic("mujica: DashboardFilterBar needs filters")
	}
	ranges := opts.Ranges
	if ranges == nil {
		ranges = dashboardRanges
	}
	ui.Effect(func() {
		v := f.Get()
		if v.Env != "" && !slices.Contains(opts.Envs, v.Env) {
			panic("mujica: DashboardFilterBar Env is not offered")
		}
		for _, tag := range v.Tags {
			if !slices.Contains(opts.Tags, tag) {
				panic("mujica: DashboardFilterBar tag is not offered")
			}
		}
		if v.Range != 0 && !slices.Contains(ranges, v.Range) {
			panic("mujica: DashboardFilterBar Range is not offered")
		}
	})
	u := core.Density().Unit()
	root := ui.Row().Style(s.NoShrink(true), s.Wrap(true), s.Gap(u*3), s.Align(s.Center)).Label(core.Msg("dashboard_filter_bar.label"))
	store := func(v DashboardFilters) {
		f.Set(v)
		root.SetChanged()
		slog.Debug("mujica: dashboard_filter_bar change", "range", v.Range, "env", v.Env, "tags", len(v.Tags))
	}
	return root.Children(func() {
		rs := []input.SelectOption[time.Duration]{{Value: 0, Label: core.Msg("dashboard_filter_bar.default_range")}}
		for _, d := range ranges {
			rs = append(rs, input.SelectOption[time.Duration]{Value: d, Label: fmt.Sprintf(core.Msg("dashboard_filter_bar.last"), dashboardRangeLabel(d))})
		}
		rng := devtoolsMirror(func() time.Duration { return f.Get().Range })
		input.Select(rng, rs, input.SelectOptions{Label: core.Msg("dashboard_filter_bar.range")}).OnChange(func() {
			v := f.Peek()
			v.Range = rng.Peek()
			store(v)
		})
		envs := []input.SelectOption[string]{{Value: "", Label: core.Msg("dashboard_filter_bar.all_envs")}}
		for _, e := range opts.Envs {
			envs = append(envs, input.SelectOption[string]{Value: e, Label: e})
		}
		env := devtoolsMirror(func() string { return f.Get().Env })
		input.Select(env, envs, input.SelectOptions{Label: core.Msg("dashboard_filter_bar.env")}).OnChange(func() {
			v := f.Peek()
			v.Env = env.Peek()
			store(v)
		})
		if len(opts.Tags) > 0 {
			options := make([]input.SelectOption[string], len(opts.Tags))
			for i, t := range opts.Tags {
				options[i] = input.SelectOption[string]{Value: t, Label: t}
			}
			tags := ui.NewSignalFunc(slices.Clone(f.Peek().Tags), slices.Equal[[]string])
			ui.WatchFunc(func() []string { return f.Get().Tags }, func(now, _ []string) { tags.Set(slices.Clone(now)) }, slices.Equal[[]string])
			input.MultiSelect(tags, options, input.MultiSelectOptions{Placeholder: core.Msg("dashboard_filter_bar.tags"),
				Label: core.Msg("dashboard_filter_bar.tags")}).OnChange(func() {
				v := f.Peek()
				v.Tags = slices.Clone(tags.Peek())
				store(v)
			})
		}
		input.Button(core.Msg("dashboard_filter_bar.clear"), func() { store(DashboardFilters{}) }, input.ButtonOptions{
			Variant: func() input.ButtonVariant { return input.Ghost },
			Icon:    func() *ui.SVG { return icons.Must("x") },
		}).Disabled(func() bool {
			v := f.Get()
			return v.Range == 0 && v.Env == "" && len(v.Tags) == 0
		})
	})
}

// dashboardRangeLabel names a look-back, as "15 min" or "7 d".
func dashboardRangeLabel(d time.Duration) string {
	switch {
	case d <= 0:
	case d%(24*time.Hour) == 0:
		return fmt.Sprintf(core.Msg("dashboard_filter_bar.days"), int(d/(24*time.Hour)))
	case d%time.Hour == 0:
		return fmt.Sprintf(core.Msg("dashboard_filter_bar.hours"), int(d/time.Hour))
	case d%time.Minute == 0:
		return fmt.Sprintf(core.Msg("dashboard_filter_bar.minutes"), int(d/time.Minute))
	}
	panic("mujica: DashboardFilterBar ranges must be positive whole minutes")
}
