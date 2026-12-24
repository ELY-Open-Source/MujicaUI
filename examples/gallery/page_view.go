package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/feedback"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/layout"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// componentPage shows one component: demo, code, keys and its events.
func (g *gallery) componentPage(p page) {
	k := core.Tokens()
	layout.Container(layout.ContainerOptions{MaxWidth: 1080, Center: true}, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(24)).Children(func() {
			sub := fmt.Sprintf("%s · %s · %s", p.ID, g.t(p.ZhName, p.Name), g.categoryName(p.Category))
			display.Heading(g.pageName(p), display.HeadingOptions{Subtitle: func() string { return sub }, Divider: true})
			ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() { p.Demo(g.logFor(p.ID)) })
			layout.Grid(layout.GridOptions{Columns: []s.Track{s.Fr(3), s.Fr(2)}, Gap: layout.SpaceL}, func() {
				data.Card(data.CardOptions{Title: g.t("Code", "代码"), Footer: func() {
					input.Button(g.t("Copy", "复制"), func() {
						ui.Current().WriteClipboard(p.Code)
						g.logFor(p.ID)("code copied")
						feedback.ShowToast(feedback.ToastMessage{ID: "copied", Severity: core.SeveritySuccess, Message: g.t("Code copied", "代码已复制")})
					}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary },
						Icon: func() *ui.SVG { return icons.Must("copy") }})
				}}, func() {
					ui.Text(p.Code).Selectable().Style(s.Font(theme.MonoFont), s.FontSize(core.FontSize(theme.CaptionSize)), s.Width(s.Fill))
				})
				data.Card(data.CardOptions{Title: g.t("Keyboard", "键盘")}, func() {
					ui.Text(p.Keys).Style(s.TextColor(k.TextMuted), s.Width(s.Fill))
				})
			})
			g.eventCard(p.ID)
		})
	})
}

// pageEvents are one page's newest events, the newest first.
func (g *gallery) pageEvents(id string) []event {
	var shown []event
	all := g.events.Get()
	for i := len(all) - 1; i >= 0 && len(shown) < 8; i-- {
		if all[i].page == id {
			shown = append(shown, all[i])
		}
	}
	return shown
}

// eventCard lists the newest events of one page.
func (g *gallery) eventCard(id string) {
	k := core.Tokens()
	data.Card(data.CardOptions{Title: g.t("Events", "事件")}, func() {
		ui.For(func() []event { return g.pageEvents(id) }, func(e event) int { return e.seq }, func(e event) {
			ui.Row().Style(s.Gap(12)).Children(func() {
				ui.Text(e.at.Format("15:04:05.000")).Style(s.Font(theme.MonoFont), s.FontSize(core.FontSize(theme.CaptionSize)), s.TextColor(k.TextMuted))
				ui.Text(e.text).Style(s.Grow(1))
			})
		})
		ui.Show(func() bool { return len(g.pageEvents(id)) == 0 }, func() {
			ui.Text(g.t("Interact with the demo; its events appear here.", "操作上方示例，事件会显示在这里。")).Style(s.TextColor(k.TextMuted))
		})
	})
}

// compositePage shows one composition demo above its events.
func (g *gallery) compositePage(id string, body func(log func(string))) {
	cp := compositionOf(id)
	layout.Container(layout.ContainerOptions{MaxWidth: 1080, Center: true}, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(24)).Children(func() {
			about := g.t(cp.About, cp.ZhAbout)
			display.Heading(g.t(cp.Name, cp.ZhName), display.HeadingOptions{Subtitle: func() string { return about }, Divider: true})
			ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() { body(g.logFor(id)) })
			g.eventCard(id)
		})
	})
}
