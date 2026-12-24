package main

import (
	"fmt"
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/layout"
)

func layoutContainerDemo(log func(string)) {
	maxWidth, padding := ui.NewSignal(360.0), ui.NewSignal("Default")
	center, fill, clip, wide := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	layoutControls(func() {
		layoutSlider(maxWidth, "Max width", 0, 600, log)
		layoutChoice(padding, "Padding", layoutSpaces, log)
		layoutCheck(center, "Center", log)
		layoutCheck(fill, "Fill", log)
		layoutCheck(clip, "Clip", log)
		layoutCheck(wide, "Overflowing child", log)
	})
	k := core.Tokens()
	ui.Column().Style(s.Margin(16, 0, 0, 0)).Children(func() {
		layoutFrame(200, func() {
			type box struct {
				maxWidth           float64
				padding            string
				center, fill, clip bool
			}
			ui.DynamicOn(func() box {
				return box{maxWidth.Get(), padding.Get(), center.Get(), fill.Get(), clip.Get()}
			}, func(b box) {
				layout.Container(layout.ContainerOptions{MaxWidth: float32(b.maxWidth), Padding: layoutSpace(b.padding),
					Center: b.center, Fill: b.fill, Clip: b.clip}, func() {
					ui.Text("Of the Court").Style(s.FontSize(18))
					ui.Text("Prose keeps a readable measure inside a container.").Style(s.TextColor(k.TextMuted))
					ui.Show(wide, func() {
						ui.Box().Style(s.Size(900, 24), s.Background(k.Selection), s.NoShrink(true))
					})
				}).Style(s.Background(k.Surface), s.BorderWidth(1), s.BorderColor(k.Border))
			})
		})
	})
}

func layoutStackDemo(log func(string)) {
	horizontal, wrap, hide := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)
	gap, align, justify := ui.NewSignal("Default"), ui.NewSignal("Auto"), ui.NewSignal("Start")
	aligns := []string{"Auto", "Start", "Center", "End", "Stretch"}
	justifies := map[string]s.Alignment{"Start": s.Start, "Center": s.Center, "End": s.End, "SpaceBetween": s.SpaceBetween}
	layoutControls(func() {
		ui.Checkbox(horizontal, "Horizontal").OnChange(func() {
			if !horizontal.Peek() {
				wrap.Set(false)
			}
			log(fmt.Sprintf("Horizontal: %v", horizontal.Peek()))
		})
		ui.Show(horizontal, func() { layoutCheck(wrap, "Wrap", log) })
		layoutCheck(hide, "Hide Draft", log)
		layoutChoice(gap, "Gap", layoutSpaces, log)
		layoutChoice(align, "Align", aligns, log)
		layoutChoice(justify, "Justify", []string{"Start", "Center", "End", "SpaceBetween"}, log)
	})
	ui.Column().Style(s.Margin(16, 0, 0, 0), s.Width(420)).Children(func() {
		layoutFrame(200, func() {
			type stack struct {
				horizontal, wrap    bool
				gap, align, justify string
			}
			ui.DynamicOn(func() stack {
				return stack{horizontal.Get(), wrap.Get(), gap.Get(), align.Get(), justify.Get()}
			}, func(f stack) {
				layout.Stack(layout.StackOptions{Horizontal: f.horizontal, Wrap: f.wrap, Gap: layoutSpace(f.gap),
					Align: layout.StackAlign(slices.Index(aligns, f.align)), Justify: justifies[f.justify]}, func() {
					for _, n := range []string{"Save", "Draft", "Publish", "Archive", "Cancel"} {
						button := func() {
							input.Button(n, func() { log(n + " clicked") }, input.ButtonOptions{Variant: layoutVariant(input.Secondary)})
						}
						if n == "Draft" {
							ui.Show(func() bool { return !hide.Get() }, button)
							continue
						}
						button()
					}
				}).Style(s.Grow(1), s.Padding(12))
			})
		})
	})
}

func layoutGridDemo(log func(string)) {
	first, gap, rowGap := ui.NewSignal("Fixed 120"), ui.NewSignal("Default"), ui.NewSignal("Default")
	header, tall := ui.NewSignal(true), ui.NewSignal(true)
	tracks := map[string]s.Track{"Fixed 120": s.Fixed(120), "Fit content": s.FitContent(), "Fr 1": s.Fr(1), "Fr 2": s.Fr(2)}
	layoutControls(func() {
		layoutChoice(first, "First column", []string{"Fixed 120", "Fit content", "Fr 1", "Fr 2"}, log)
		layoutChoice(gap, "Gap", layoutSpaces, log)
		layoutChoice(rowGap, "Row gap", layoutSpaces, log)
		layoutCheck(header, "Header spans all", log)
		layoutCheck(tall, "First cell spans 2 rows", log)
	})
	k := core.Tokens()
	cell := func(text string) {
		ui.Box().Style(s.Align(s.Center), s.Justify(s.Center), s.Padding(8), s.Background(k.Surface), s.BorderWidth(1), s.BorderColor(k.Border), s.Radius(4)).
			Children(func() { ui.Text(text).Style(s.TextColor(k.TextMuted)) })
	}
	ui.Column().Style(s.Margin(16, 0, 0, 0), s.Width(520)).Children(func() {
		type grid struct {
			first, gap, rowGap string
			header, tall       bool
		}
		ui.DynamicOn(func() grid { return grid{first.Get(), gap.Get(), rowGap.Get(), header.Get(), tall.Get()} }, func(f grid) {
			layout.Grid(layout.GridOptions{Columns: []s.Track{tracks[f.first], s.Fr(1), s.Fr(1)},
				Gap: layoutSpace(f.gap), RowGap: layoutSpace(f.rowGap)}, func() {
				if f.header {
					layout.GridCell(layout.GridCellOptions{ColumnSpan: -1}, func() { cell("Header, ColumnSpan -1") })
				}
				span := 1
				if f.tall {
					span = 2
				}
				layout.GridCell(layout.GridCellOptions{RowSpan: span}, func() { cell(f.first) })
				for i := range 4 {
					cell(fmt.Sprintf("Cell %d", i+1))
				}
			})
		})
	})
}

func layoutScrollAreaDemo(log func(string)) {
	direction := ui.NewSignal("Vertical")
	offset := ui.NewScrollState()
	dirs := map[string]layout.ScrollDirection{"Vertical": layout.ScrollVertical, "Horizontal": layout.ScrollHorizontal, "Both": layout.ScrollBoth}
	layoutControls(func() {
		layoutChoice(direction, "Direction", []string{"Vertical", "Horizontal", "Both"}, log)
		secondary := input.ButtonOptions{Variant: layoutVariant(input.Secondary)}
		input.Button("Top", func() {
			offset.ScrollTo(0, 0)
			log("scroll to start")
		}, secondary)
		input.Button("Middle", func() {
			offset.ScrollTo(ui.Untrack(offset.MaxX)/2, ui.Untrack(offset.MaxY)/2)
			log("scroll to middle")
		}, secondary)
		input.Button("End", func() {
			offset.ScrollTo(math.MaxFloat32, math.MaxFloat32)
			log("scroll to end")
		}, secondary)
	})
	k := core.Tokens()
	ui.Column().Style(s.Margin(16, 0, 0, 0), s.Width(420)).Children(func() {
		ui.DynamicOn(direction.Get, func(d string) {
			layout.ScrollArea(offset, layout.ScrollAreaOptions{Direction: dirs[d], Label: "Ledger"}, func() {
				for i := range 40 {
					ui.Text(fmt.Sprintf("%02d  Ledger line of the treasury, folio %d, carried over from the last quarter", i+1, i+7)).
						Style(s.SingleLine(true), s.Padding(4, 12))
				}
			}).Style(s.Height(220), s.Background(k.Surface), s.BorderWidth(1), s.BorderColor(k.Border), s.Radius(4))
		})
	})
	var lastX, lastY float32
	ui.Effect(func() {
		x, y := offset.X(), offset.Y()
		if x != lastX || y != lastY {
			lastX, lastY = x, y
			log(fmt.Sprintf("offset %.0f, %.0f", x, y))
		}
	})
	layoutNote(func() string {
		return fmt.Sprintf("Offset %.0f, %.0f of %.0f, %.0f", offset.X(), offset.Y(), offset.MaxX(), offset.MaxY())
	})
}
