package main

import (
	"fmt"
	"math"
	"math/rand"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/feedback"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/navigation"
)

// motionDemo is a row of controls above what they drive.
func motionDemo(controls, body func()) {
	ui.Column().Style(s.Gap(20), s.Align(s.Stretch)).Children(func() {
		ui.Row().Style(s.Wrap(true), s.Gap(16)).Children(controls)
		body()
	})
}

// motionCheck is a parameter checkbox that logs its changes.
func motionCheck(v *ui.Signal[bool], label string, log func(string)) {
	ui.Checkbox(v, label).OnChange(func() { log(fmt.Sprintf("%s: %v", label, v.Peek())) })
}

// motionSlider is a labeled whole-number slider that logs its changes.
func motionSlider(v *ui.Signal[float64], label string, lo, hi float64, log func(string)) {
	ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Text(func() string { return fmt.Sprintf("%s %.0f", label, math.Round(v.Get())) })
		last := math.Round(v.Peek())
		ui.StepSlider(v, lo, hi, 1).Style(s.Width(160)).OnChange(func() {
			if now := math.Round(v.Peek()); now != last {
				last = now
				log(fmt.Sprintf("%s: %.0f", label, now))
			}
		})
	})
}

// motionButton is a secondary button of a motion demo.
func motionButton(label string, onClick func()) ui.Element {
	return input.Button(label, onClick, input.ButtonOptions{Variant: feedbackSecondary})
}

// motionLoaderDemo shows a loader while loading.
func motionLoaderDemo(loader func(o feedback.LoaderOptions) ui.Element) func(log func(string)) {
	return func(log func(string)) {
		loading, label, size := ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(20.0)
		type shape struct {
			loading, label bool
			size           float64
		}
		motionDemo(func() {
			motionCheck(loading, "Loading", log)
			motionCheck(label, "Show label", log)
			motionSlider(size, "Size", 12, 48, log)
		}, func() {
			ui.Row().Style(s.Gap(24), s.Align(s.Center)).Children(func() {
				ui.DynamicOn(func() shape { return shape{loading.Get(), label.Get(), size.Get()} }, func(sh shape) {
					if !sh.loading {
						ui.Text("Done.")
						return
					}
					loader(feedback.LoaderOptions{Size: float32(sh.size), Label: "Thinking", ShowLabel: sh.label})
					loader(feedback.LoaderOptions{Size: float32(sh.size), Label: "Indexing", Color: core.Tokens().Info})
				})
			})
		})
	}
}

func motionShimmerDemo(log func(string)) {
	loading := ui.NewSignal(true)
	motionDemo(func() {
		motionCheck(loading, "Loading", log)
	}, func() {
		feedback.Shimmer(loading, feedback.ShimmerOptions{Height: 56, Label: "Loading report"}, func() {
			ui.Text("Quarterly report: 12 chapters, 340 pages.")
		})
		feedback.Shimmer(loading, feedback.ShimmerOptions{Width: 240, Height: 20}, func() {
			ui.Text("Updated today").Style(s.TextColor(core.Tokens().TextMuted))
		})
	})
}

func motionCountUpDemo(log func(string)) {
	value, duration, decimals := ui.NewSignal(1280.0), ui.NewSignal(120.0), ui.NewSignal(0.0)
	random := rand.New(rand.NewSource(1))
	type shape struct{ duration, decimals float64 }
	set := func(v float64) {
		value.Set(v)
		log(fmt.Sprintf("Value %.0f", v))
	}
	motionDemo(func() {
		motionSlider(duration, "Duration (ms)", 120, 1200, log)
		motionSlider(decimals, "Decimals", 0, 4, log)
		motionButton("Add 500", func() { set(value.Peek() + 500) })
		motionButton("Random", func() { set(float64(random.Intn(100000))) })
	}, func() {
		ui.DynamicOn(func() shape { return shape{duration.Get(), decimals.Get()} }, func(sh shape) {
			feedback.CountUp(value, feedback.CountUpOptions{Duration: time.Duration(sh.duration) * time.Millisecond, Decimals: int(sh.decimals)}).
				Style(s.FontSize(core.FontSize(32)))
		})
		feedback.CountUp(func() float64 { return value.Get() / 1000 }, feedback.CountUpOptions{Decimals: 2, Duration: time.Second})
	})
}

func motionTypewriterDemo(log func(string)) {
	text, speed, round := ui.NewSignal("The court assembles at dusk."), ui.NewSignal(30.0), ui.NewSignal(0)
	type shape struct {
		round int
		speed float64
	}
	motionDemo(func() {
		motionSlider(speed, "Speed", 5, 120, log)
		motionButton("Append", func() {
			text.Set(text.Peek() + " The music begins.")
			log("Appended")
		})
		motionButton("Restart", func() {
			text.Set("A new letter arrives from the duchess.")
			round.Set(round.Peek() + 1)
			log("Restarted")
		})
	}, func() {
		ui.Column().Children(func() {
			ui.DynamicOn(func() shape { return shape{round.Get(), speed.Get()} }, func(sh shape) {
				feedback.Typewriter(text, feedback.TypewriterOptions{Speed: sh.speed, Skippable: true, OnDone: func() { log("Finished") }})
			})
		})
	})
}

func motionShimmerTextDemo(log func(string)) {
	active := ui.NewSignal(true)
	motionDemo(func() {
		motionCheck(active, "Thinking", log)
	}, func() {
		feedback.ShimmerText("Thinking about the program…", feedback.ShimmerTextOptions{Active: active.Get})
		feedback.ShimmerText("思考中…", feedback.ShimmerTextOptions{Active: active.Get})
	})
}

func motionStaggerDemo(log func(string)) {
	round, interval, horizontal := ui.NewSignal(0), ui.NewSignal(60.0), ui.NewSignal(false)
	type shape struct {
		round      int
		interval   float64
		horizontal bool
	}
	guests := []string{"Sakiko", "Mutsumi", "Uika", "Umiri", "Nyamu"}
	motionDemo(func() {
		motionSlider(interval, "Interval (ms)", 20, 300, log)
		motionCheck(horizontal, "Horizontal", log)
		motionButton("Replay", func() {
			round.Set(round.Peek() + 1)
			log(fmt.Sprintf("Replay %d", round.Peek()))
		})
	}, func() {
		ui.Column().Children(func() {
			ui.DynamicOn(func() shape { return shape{round.Get(), interval.Get(), horizontal.Get()} }, func(sh shape) {
				opts := feedback.StaggerOptions{Interval: time.Duration(sh.interval) * time.Millisecond, Horizontal: sh.horizontal}
				feedback.Stagger(guests, func(g string) string { return g }, opts, func(g string) {
					ui.Text(g+" arrives").Style(s.Padding(6, 10), s.Background(core.Tokens().Surface), s.Radius(4), s.Margin(0, 0, 4, 0))
				})
			})
		})
	})
}

func motionReorderDemo(log func(string)) {
	order := ui.NewSignalFunc([]string{"Overture", "Masquerade", "Interlude", "Finale"}, nil)
	gap := ui.NewSignal(4.0)
	random := rand.New(rand.NewSource(1))
	set := func(next []string) {
		order.Set(next)
		log(fmt.Sprintf("Order %v", next))
	}
	motionDemo(func() {
		motionSlider(gap, "Gap", 0, 24, log)
		motionButton("Shuffle", func() {
			next := slices.Clone(order.Peek())
			random.Shuffle(len(next), func(i, j int) { next[i], next[j] = next[j], next[i] })
			set(next)
		})
		motionButton("Reverse", func() {
			next := slices.Clone(order.Peek())
			slices.Reverse(next)
			set(next)
		})
	}, func() {
		ui.Column().Style(s.Width(280)).Children(func() {
			ui.DynamicOn(gap.Get, func(g float64) {
				feedback.ReorderTransition(order, feedback.ReorderTransitionOptions{Gap: float32(g)}, func(name string) {
					ui.Text(name).Style(s.Padding(8, 12), s.Background(core.Tokens().Surface), s.Radius(4))
				})
			})
		})
	})
}

func motionLayoutDemo(log func(string)) {
	open, clip := ui.NewSignal(false), ui.NewSignal(true)
	motionDemo(func() {
		motionCheck(open, "Expanded", log)
		motionCheck(clip, "Clip", log)
	}, func() {
		ui.Column().Style(s.Align(s.Start)).Children(func() {
			ui.DynamicOn(clip.Get, func(clipped bool) {
				feedback.LayoutTransition(feedback.LayoutTransitionOptions{Clip: clipped}, func() {
					ui.Column().Style(s.Padding(12), s.Gap(6), s.Background(core.Tokens().Surface), s.Radius(4)).Children(func() {
						ui.Text("Program").Style(s.FontWeight(s.Semibold))
						ui.Show(open, func() {
							for _, p := range []string{"Overture", "Masquerade", "Interlude", "Finale"} {
								ui.Text(p)
							}
						})
					})
				})
			})
		})
	})
}

func motionPresenceDemo(log func(string)) {
	show, kind := ui.NewSignal(true), ui.NewSignal("0")
	kinds := []string{"0", "1", "2"}
	motionDemo(func() {
		motionCheck(show, "Show", log)
		navigation.SegmentedControl(kind, []navigation.Segment{{ID: "0", Label: "Fade"}, {ID: "1", Label: "Slide"}, {ID: "2", Label: "Collapse"}},
			navigation.SegmentedControlOptions{Label: "Kind"}).OnChange(func() { log("Kind " + kind.Peek()) })
	}, func() {
		ui.Column().Style(s.Width(320)).Children(func() {
			ui.DynamicOn(kind.Get, func(id string) {
				feedback.Presence(show, feedback.PresenceOptions{Kind: feedback.PresenceKind(slices.Index(kinds, id))}, func() {
					ui.Text("Your changes were saved.").Style(s.Padding(10, 12), s.Background(core.Tokens().Surface), s.Radius(4))
				})
			})
			ui.Text("Content below moves with it.").Style(s.TextColor(core.Tokens().TextMuted), s.Padding(8, 0))
		})
	})
}

func motionBlinkDemo(log func(string)) {
	price := ui.NewSignal(101.5)
	random := rand.New(rand.NewSource(1))
	motionDemo(func() {
		motionButton("Tick", func() {
			price.Set(price.Peek() + float64(random.Intn(200)-100)/50)
			log(fmt.Sprintf("Price %.2f", price.Peek()))
		})
	}, func() {
		feedback.BlinkHighlight(price, feedback.BlinkHighlightOptions{})
	})
}
