package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/layout"
)

// overtureState is the continuity proof: values that must survive theme changes.
type overtureState struct {
	note     *ui.Signal[string]
	tempo    *ui.Signal[float64]
	sealed   *ui.Signal[bool]
	switches *ui.Signal[int]
}

func newOvertureState() overtureState {
	return overtureState{ui.NewSignal(""), ui.NewSignal(0.0), ui.NewSignal(false), ui.NewSignal(0)}
}

func (g *gallery) overturePage() {
	k := core.Tokens()
	c := ui.Current()
	layout.Container(layout.ContainerOptions{MaxWidth: 1080, Center: true}, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(32)).Children(func() {
			subtitle := g.t("One hundred court-gothic components for MyGo native UI.", "为 MyGo 原生界面打造的一百件宫廷哥特组件。")
			display.Heading("MujicaUI", display.HeadingOptions{Subtitle: func() string { return subtitle }, Divider: true})
			ui.Text(g.t(
				"Every pixel here is drawn by Go. No HTML, no WebView. Ivory and charcoal, a wine accent, old gold on the edges.",
				"这里每一个像素都由 Go 绘制。没有 HTML，没有 WebView。象牙白与炭黑，酒红为主色，旧金只落在边缘。",
			)).Style(s.TextColor(k.TextMuted), s.Width(s.Fill))
			layout.Grid(layout.GridOptions{Columns: []s.Track{s.Fr(1), s.Fr(1), s.Fr(1)}}, func() {
				data.Statistic(float64(len(g.pages)), data.StatisticOptions{Title: g.t("Components", "组件")})
				data.Statistic(2.0, data.StatisticOptions{Title: g.t("Themes", "主题")})
				data.Statistic(3.0, data.StatisticOptions{Title: g.t("Densities", "密度")})
			})
			g.continuity()
			ui.DynamicOn(func() int {
				if c.Size().Get().Width < 1000 {
					return 2
				}
				return 3
			}, g.categoryGrid)
		})
	})
}

// continuity holds live state while the user flips theme and density.
func (g *gallery) continuity() {
	o := &g.overture
	k := core.Tokens()
	data.Card(data.CardOptions{Title: g.t("Proof of continuity", "连续性证明"), Decorated: true}, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
			ui.Text(g.t(
				"Type a line, move the slider, then switch theme or density above, or press ⌘K. Nothing resets: not the text, not the caret, not the focus.",
				"写下一行字，拖动滑块，再切换上方的主题或密度，或按 ⌘K。什么都不会重置：文字、光标、焦点都留在原处。",
			)).Style(s.Width(s.Fill))
			note, _ := input.TextInput(o.note, input.TextInputOptions{Placeholder: g.t("A line for the court ledger", "写给宫廷账簿的一行"), Label: g.t("Ledger line", "账簿")})
			note.OnChange(func() { g.logFor(overtureID)("ledger line edited") })
			input.Slider(o.tempo, input.SliderOptions{Max: 100, Step: 1, ShowValue: true, Label: g.t("Tempo", "速度")}).OnChange(func() {
				g.logFor(overtureID)(fmt.Sprintf("tempo %.0f", o.tempo.Peek()))
			})
			input.Checkbox(o.sealed, g.t("Seal with wax", "以火漆封缄"), input.CheckboxOptions{}).OnChange(func() {
				g.logFor(overtureID)(fmt.Sprintf("sealed %v", o.sealed.Peek()))
			})
			ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
				input.Button(g.t("Cycle theme", "切换主题"), func() {
					g.cycleTheme()
					g.logFor(overtureID)("theme " + g.mode.Peek())
				}, input.ButtonOptions{Icon: func() *ui.SVG { return icons.Must("moon") }})
				input.Button(g.t("Cycle density", "切换密度"), func() {
					g.cycleDensity()
					g.logFor(overtureID)("density " + g.density.Peek())
				}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }})
				format := g.t("%d switches · %d characters kept", "已切换 %d 次 · 保留 %d 个字符")
				ui.Text(func() string { return fmt.Sprintf(format, o.switches.Get(), len([]rune(o.note.Get()))) }).Style(s.TextColor(k.TextMuted))
			})
		})
	})
}

// categoryGrid lists the ten PRD groups as doors into the gallery.
func (g *gallery) categoryGrid(cols int) {
	tracks := make([]s.Track, cols)
	for i := range tracks {
		tracks[i] = s.Fr(1)
	}
	var cats []string
	first := map[string]page{}
	count := map[string]int{}
	for _, p := range g.pages {
		if _, ok := first[p.Category]; !ok {
			cats = append(cats, p.Category)
			first[p.Category] = p
		}
		count[p.Category]++
	}
	layout.Grid(layout.GridOptions{Columns: tracks}, func() {
		for _, cat := range cats {
			ui.Box().Children(func() {
				data.Card(data.CardOptions{Title: g.categoryName(cat), Footer: func() {
					input.Button(g.t("Enter", "进入"), func() {
						g.selected.Set(first[cat].ID)
						g.logFor(overtureID)("enter " + cat)
					}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Outline }})
				}}, func() {
					ui.Text(fmt.Sprintf(g.t("%d components, from %s", "%d 个组件，始于 %s"), count[cat], g.pageName(first[cat]))).
						Style(s.TextColor(core.Tokens().TextMuted))
				})
			})
		}
	})
}
