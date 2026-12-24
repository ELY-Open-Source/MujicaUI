package main

import (
	"fmt"
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/navigation"
)

// navigationCheck is a check box that logs its changes.
func navigationCheck(v *ui.Signal[bool], label string, log func(string)) ui.Element {
	return ui.Checkbox(v, label).OnChange(func() { log(fmt.Sprintf("%s: %v", label, v.Peek())) })
}

// navigationSlider is a labeled whole-number slider that logs its changes.
func navigationSlider(v *ui.Signal[float64], label string, lo, hi float64, log func(string)) {
	was := math.Round(v.Peek())
	ui.Watch(v.Get, func(now, _ float64) { was = math.Round(now) })
	ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Text(func() string { return fmt.Sprintf("%s %.0f", label, math.Round(v.Get())) })
		ui.StepSlider(v, lo, hi, 1).Style(s.Width(160)).OnChange(func() {
			if math.Round(v.Peek()) != was {
				log(fmt.Sprintf("%s: %.0f", label, math.Round(v.Peek())))
			}
		})
	})
}

func navigationControls(fn func()) { ui.Row().Style(s.Wrap(true), s.Gap(16)).Children(fn) }

func navigationDemo(controls, body func()) {
	ui.Column().Style(s.Gap(20), s.Align(s.Stretch)).Children(func() {
		navigationControls(controls)
		body()
	})
}

func navigationTabsDemo(log func(string)) {
	tab := ui.NewSignal("General")
	vertical, archive, many := ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(false)
	names := func() []string {
		all := []string{"General", "Fonts", "Archive", "Advanced"}
		if many.Get() {
			all = append(all, "Seals", "Heraldry", "Ledgers", "Envoys", "Banquets", "Chapel")
		}
		return all
	}
	// keep moves the choice off a tab that is gone or disabled.
	keep := func() {
		all := ui.Untrack(names)
		if !slices.Contains(all, tab.Peek()) {
			tab.Set(all[len(all)-1])
		}
		if tab.Peek() == "Archive" && archive.Peek() {
			tab.Set(all[0])
		}
	}
	navigationDemo(func() {
		navigationCheck(vertical, "Vertical", log)
		ui.Checkbox(archive, "Disable Archive").OnChange(func() {
			keep()
			log(fmt.Sprintf("Disable Archive: %v", archive.Peek()))
		})
		ui.Checkbox(many, "Many tabs (overflow)").OnChange(func() {
			keep()
			log(fmt.Sprintf("Many tabs (overflow): %v", many.Peek()))
		})
	}, func() {
		tabs := func() []navigation.Tab {
			var out []navigation.Tab
			for i, n := range names() {
				out = append(out, navigation.Tab{ID: n, Label: n, Disabled: n == "Archive" && archive.Get(), Panel: func() {
					ui.Text(fmt.Sprintf("The %s panel (tab %d).", n, i+1))
				}})
			}
			out[1].Icon = icons.Must("italic")
			return out
		}
		ui.Column().Style(s.Width(420)).Children(func() {
			ui.DynamicOn(vertical.Get, func(v bool) {
				navigation.Tabs(tab, tabs, navigation.TabsOptions{Vertical: v, Label: "Settings"}).OnChange(func() {
					log("Changed: tab " + tab.Peek())
				})
			})
		})
	})
}

func navigationSegmentedDemo(log func(string)) {
	text, icon := ui.NewSignal("day"), ui.NewSignal("list")
	equal, iconOnly, disabled := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	navigationDemo(func() {
		navigationCheck(equal, "Equal widths", log)
		navigationCheck(iconOnly, "Icons only", log)
		navigationCheck(disabled, "Disabled", log)
	}, func() {
		ui.Row().Style(s.Gap(24), s.Align(s.Center)).Children(func() {
			type look struct{ equal, iconOnly bool }
			ui.DynamicOn(func() look { return look{equal.Get(), iconOnly.Get()} }, func(f look) {
				opts := navigation.SegmentedControlOptions{Equal: f.equal, Label: "Range"}
				navigation.SegmentedControl(text, []navigation.Segment{
					{ID: "day", Label: "Day"}, {ID: "week", Label: "Week"}, {ID: "fortnight", Label: "Fortnight"},
				}, opts).Disabled(disabled).OnChange(func() {
					log(fmt.Sprintf("Changed: range %d", slices.Index([]string{"day", "week", "fortnight"}, text.Peek())))
				})
				opts.Label = "View"
				navigation.SegmentedControl(icon, []navigation.Segment{
					{ID: "list", Label: "List", Icon: icons.Must("list"), HideLabel: f.iconOnly},
					{ID: "grid", Label: "Grid", Icon: icons.Must("layout-grid"), HideLabel: f.iconOnly},
				}, opts).Disabled(disabled).OnChange(func() {
					log(fmt.Sprintf("Changed: view %d", slices.Index([]string{"list", "grid"}, icon.Peek())))
				})
			})
		})
	})
}

var navigationBreadcrumbNames = []string{"Home", "Library", "Manuscripts", "Seventeenth century", "Correspondence of the court", "Letters to the Duchess", "Draft of the winter decree"}

func navigationBreadcrumbDemo(log func(string)) {
	depth, most := ui.NewSignal(6.0), ui.NewSignal(4.0)
	navigationDemo(func() {
		navigationSlider(depth, "Depth", 1, 7, log)
		navigationSlider(most, "MaxItems", 3, 7, log)
	}, func() {
		path := func() []navigation.BreadcrumbItem {
			var out []navigation.BreadcrumbItem
			for i, n := range navigationBreadcrumbNames[:int(depth.Get())] {
				it := navigation.BreadcrumbItem{ID: n, Label: n}
				if i == 0 {
					it.Icon = icons.Must("house")
				}
				out = append(out, it)
			}
			return out
		}
		ui.DynamicOn(func() int { return int(most.Get()) }, func(n int) {
			navigation.Breadcrumb(path, func(id string) {
				log("Chosen: " + id)
				depth.Set(float64(slices.Index(navigationBreadcrumbNames, id) + 1))
			}, navigation.BreadcrumbOptions{MaxItems: n})
		})
	})
}

func navigationPaginationDemo(log func(string)) {
	current, size := ui.NewSignal(1), ui.NewSignal(20)
	total := ui.NewSignal(420.0)
	sizes, jump, disabled := ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(false)
	navigationDemo(func() {
		navigationSlider(total, "Total", 0, 1000, log)
		ui.Checkbox(sizes, "Page sizes").OnChange(func() {
			if !sizes.Peek() {
				size.Set(20)
			}
			log(fmt.Sprintf("Page sizes: %v", sizes.Peek()))
		})
		navigationCheck(jump, "Jump", log)
		navigationCheck(disabled, "Disabled", log)
	}, func() {
		type look struct{ sizes, jump bool }
		ui.DynamicOn(func() look { return look{sizes.Get(), jump.Get()} }, func(f look) {
			opts := navigation.PaginationOptions{Total: func() int { return int(total.Get()) }, Jump: f.jump}
			if f.sizes {
				opts.PageSizes = []int{10, 20, 50}
			}
			navigation.Pagination(current, size, opts).Disabled(disabled).OnChange(func() {
				log(fmt.Sprintf("Changed: page %d, size %d", current.Peek(), size.Peek()))
			})
		})
	})
}

func navigationStepsDemo(log func(string)) {
	current := ui.NewSignal(1)
	vertical, failed, clickOK := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(true)
	steps := []navigation.Step{
		{ID: "account", Title: "Account", Description: "Name and seal"},
		{ID: "profile", Title: "Profile", Description: "Titles and house"},
		{ID: "payment", Title: "Payment", Description: "Treasury"},
		{ID: "confirm", Title: "Confirm"},
	}
	navigationDemo(func() {
		navigationCheck(vertical, "Vertical", log)
		navigationCheck(failed, "Payment failed", log)
		navigationCheck(clickOK, "Done steps clickable", log)
		input.Button("Back", func() {
			current.Set(current.Peek() - 1)
			log(fmt.Sprintf("Back: step %d", current.Peek()+1))
		}, input.ButtonOptions{Variant: layoutVariant(input.Secondary)}).Disabled(func() bool { return current.Get() == 0 })
		input.Button("Next", func() {
			current.Set(current.Peek() + 1)
			log(fmt.Sprintf("Next: step %d", current.Peek()+1))
		}, input.ButtonOptions{}).Disabled(func() bool { return current.Get() == len(steps) })
	}, func() {
		list := func() []navigation.Step {
			out := slices.Clone(steps)
			for i := range out {
				out[i].Clickable = clickOK.Get() && i < current.Get()
			}
			out[2].Error = failed.Get()
			return out
		}
		ui.DynamicOn(vertical.Get, func(v bool) {
			navigation.Steps(current, list, navigation.StepsOptions{Vertical: v, Label: "Sign-up"}).OnChange(func() {
				log("Changed: step " + steps[current.Peek()].Title)
			})
		})
	})
}

func navigationSidebarDemo(log func(string)) {
	selected, compact, unread := ui.NewSignal("inbox"), ui.NewSignal(false), ui.NewSignal(12.0)
	navigationDemo(func() {
		navigationCheck(compact, "Compact", log)
		navigationSlider(unread, "Unread", 0, 1200, log)
	}, func() {
		sections := func() []navigation.SidebarSection {
			return []navigation.SidebarSection{
				{ID: "library", Title: "Library", Items: []navigation.SidebarItem{
					{ID: "inbox", Label: "Inbox", Icon: icons.Must("inbox"), Count: int(unread.Get())},
					{ID: "starred", Label: "Starred", Icon: icons.Must("star")},
					{ID: "projects", Label: "Projects", Items: []navigation.SidebarItem{
						{ID: "opera", Label: "Opera", Icon: icons.Must("folder")},
						{ID: "ballet", Label: "Ballet", Icon: icons.Must("folder")},
					}},
				}},
				{ID: "system", Title: "System", Items: []navigation.SidebarItem{
					{ID: "settings", Label: "Settings", Icon: icons.Must("settings")},
					{ID: "trash", Label: "Trash", Icon: icons.Must("trash-2")},
				}},
			}
		}
		ui.Row().Style(s.Height(360), s.BorderWidth(1), s.BorderColor(core.Tokens().Border), s.Radius(4), s.Overflow(s.Clip)).Children(func() {
			ui.DynamicOn(compact.Get, func(small bool) {
				navigation.Sidebar(selected, sections, navigation.SidebarOptions{Compact: small}).OnChange(func() {
					log("Changed: " + selected.Peek())
				})
			})
			ui.Text(func() string { return "Showing " + selected.Get() }).Style(s.Padding(24))
		})
	})
}
