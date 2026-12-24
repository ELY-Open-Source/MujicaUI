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
	"github.com/ELY-Open-Source/MujicaUI/layout"
)

// layoutCheck is a check box that logs its changes.
func layoutCheck(v *ui.Signal[bool], label string, log func(string)) ui.Element {
	return ui.Checkbox(v, label).OnChange(func() { log(fmt.Sprintf("%s: %v", label, v.Peek())) })
}

// layoutChoice is a labeled drop-down that logs its changes.
func layoutChoice(v *ui.Signal[string], label string, options []string, log func(string)) ui.Element {
	var sel ui.Element
	ui.Row().Style(s.Gap(8)).Children(func() {
		ui.Text(label)
		sel = ui.Select(v, options).OnChange(func() { log(fmt.Sprintf("%s: %s", label, v.Peek())) })
	})
	return sel
}

// layoutSlider is a labeled slider that logs whole-number changes.
func layoutSlider(v *ui.Signal[float64], label string, lo, hi float64, log func(string)) {
	was := math.Round(v.Peek())
	ui.Watch(v.Get, func(now, _ float64) { was = math.Round(now) })
	ui.Row().Style(s.Gap(8)).Children(func() {
		ui.Text(func() string { return fmt.Sprintf("%s %.0f", label, v.Get()) })
		ui.Slider(v, lo, hi).Style(s.Width(140)).OnChange(func() {
			if math.Round(v.Peek()) != was {
				log(fmt.Sprintf("%s: %.0f", label, v.Peek()))
			}
		})
	})
}

func layoutControls(fn func()) { ui.Row().Style(s.Wrap(true), s.Gap(12)).Children(fn) }

func layoutFrame(h float32, fn func()) ui.Element {
	return ui.Column().Style(s.Height(h), s.BorderWidth(1), s.BorderColor(core.Tokens().Border), s.Radius(4), s.Overflow(s.Clip)).Children(fn)
}

// layoutVariant gives a button its fixed variant.
func layoutVariant(v input.ButtonVariant) func() input.ButtonVariant {
	return func() input.ButtonVariant { return v }
}

var layoutSpaces = []string{"Default", "None", "XS", "S", "M", "L", "XL", "XXL"}

func layoutSpace(name string) layout.Space { return layout.Space(slices.Index(layoutSpaces, name)) }

// layoutNote is a muted line under a demo.
func layoutNote[T ui.StringValue](text T) {
	ui.Text(text).Style(s.TextColor(core.Tokens().TextMuted), s.Margin(8, 0, 0, 0))
}

func layoutAppShellDemo(log func(string)) {
	collapsed, title, status := ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(true)
	width := ui.NewSignal(220.0)
	scroll := ui.NewScrollState()
	layoutControls(func() {
		layoutCheck(title, "Title bar", log)
		layoutCheck(status, "Status bar", log)
		layoutCheck(collapsed, "Collapsed", log)
		layoutSlider(width, "Sidebar width", 160, 320, log)
	})
	opts := layout.AppShellOptions{
		SidebarWidth:  func() float32 { return float32(width.Get()) },
		ContentScroll: scroll,
		Sidebar: func() {
			for _, n := range []string{"Chronicles", "Letters", "Decrees", "Portraits", "Ledgers"} {
				ui.Text(n).Style(s.Padding(6, 12))
			}
		},
		Content: func() {
			layout.Container(layout.ContainerOptions{}, func() {
				for i := range 30 {
					ui.Text(fmt.Sprintf("Entry %d of the court record", i+1)).Style(s.Padding(4, 0))
				}
			})
		},
	}
	ui.Column().Style(s.Margin(16, 0, 0, 0)).Children(func() {
		layoutFrame(360, func() {
			type slots struct{ title, status bool }
			ui.DynamicOn(func() slots { return slots{title.Get(), status.Get()} }, func(f slots) {
				o := opts
				if f.title {
					o.TitleBar = func() { layout.TitleBar("Court Records", layout.TitleBarOptions{}) }
				}
				if f.status {
					o.StatusBar = func() {
						layout.StatusBar(layout.StatusBarOptions{Left: func() []layout.StatusItem {
							return []layout.StatusItem{{ID: "pos", Text: fmt.Sprintf("Scrolled %.0f", scroll.Y())}}
						}})
					}
				}
				layout.AppShell(collapsed, o).OnChange(func() { log(fmt.Sprintf("sidebar collapsed: %v", collapsed.Peek())) })
			})
		})
	})
}

func layoutTitleBarDemo(log func(string)) {
	leading, trailing := ui.NewSignal(false), ui.NewSignal(true)
	title := ui.NewSignal("Court Records")
	layoutControls(func() {
		layoutCheck(leading, "Leading tool", log)
		layoutCheck(trailing, "Trailing tool", log)
		layoutChoice(title, "Title", []string{"Court Records", "宫廷档案", "A very long title of the royal chronicle of the court"}, log)
	})
	ui.Column().Style(s.Margin(16, 0, 0, 0), s.Width(520)).Children(func() {
		layoutFrame(90, func() {
			type tools struct{ leading, trailing bool }
			ui.DynamicOn(func() tools { return tools{leading.Get(), trailing.Get()} }, func(f tools) {
				var opts layout.TitleBarOptions
				if f.leading {
					opts.Leading = func() {
						input.Button("", func() { log("leading tool clicked") }, input.ButtonOptions{Variant: layoutVariant(input.Ghost),
							Icon: func() *ui.SVG { return icons.Must("panel-left") }, Label: "Sidebar"})
					}
				}
				if f.trailing {
					opts.Trailing = func() {
						input.Button("Share", func() { log("Share clicked") }, input.ButtonOptions{Variant: layoutVariant(input.Ghost)})
					}
				}
				layout.TitleBar(title, opts)
			})
		})
	})
	bar := ui.Current().TitleBar()
	layoutNote(func() string {
		b := bar.Get()
		return fmt.Sprintf("Window controls reserve: left %.0f, right %.0f, height %.0f DIP", b.Left, b.Right, b.Height)
	})
}

func layoutStatusBarDemo(log func(string)) {
	width, progress := ui.NewSignal(640.0), ui.NewSignal(40.0)
	showProgress, tone := ui.NewSignal(true), ui.NewSignal("Warning")
	layoutControls(func() {
		layoutSlider(width, "Width", 240, 720, log)
		layoutCheck(showProgress, "Progress", log)
		layoutSlider(progress, "Percent", 0, 100, log)
		layoutChoice(tone, "Tone", []string{"Neutral", "Success", "Warning", "Danger", "Info"}, log)
	})
	tones := map[string]layout.StatusItemTone{"Neutral": layout.StatusItemNeutral, "Success": layout.StatusItemSuccess,
		"Warning": layout.StatusItemWarning, "Danger": layout.StatusItemDanger, "Info": layout.StatusItemInfo}
	opts := layout.StatusBarOptions{
		Left: func() []layout.StatusItem {
			return []layout.StatusItem{
				{ID: "branch", Text: "main", Icon: icons.Must("folder")},
				{ID: "sync", Text: "Syncing", ShowProgress: showProgress.Get(), Progress: float32(progress.Get() / 100)},
				{ID: "lint", Text: "2 warnings", Tone: tones[tone.Get()], Secondary: true, Action: true},
			}
		},
		Right: func() []layout.StatusItem {
			return []layout.StatusItem{
				{ID: "enc", Text: "UTF-8", Secondary: true},
				{ID: "pos", Text: "Ln 12, Col 4", Secondary: true},
				{ID: "bell", Label: "Notifications", Icon: icons.Must("bell"), Action: true},
			}
		},
		OnAction: func(id string) { log("clicked " + id) },
	}
	ui.Column().Style(s.Margin(16, 0, 0, 0), s.Width(func() float32 { return float32(width.Get()) })).Children(func() {
		layout.StatusBar(opts)
	})
	layoutNote("Narrow the width: secondary items fold into a count, last first.")
}
