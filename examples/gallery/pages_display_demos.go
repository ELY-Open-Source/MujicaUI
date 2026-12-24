package main

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/display"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// displayText is a text that stays.
func displayText(text string) func() string { return func() string { return text } }

func textDemo(log func(string)) {
	maxLines, selectable := ui.NewSignal(0.0), ui.NewSignal(true)
	name := ui.NewSignal("Coronation.md")
	saving, failNext, saveErr := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal("")
	display.Heading("Text", display.HeadingOptions{Subtitle: displayText("换行、省略、选择复制与可编辑模式"), Divider: true})
	displaySection("Parameters", func() {
		displayControls(func() {
			ui.Text(func() string { return fmt.Sprintf("MaxLines %d", int(maxLines.Get())) })
			ui.StepSlider(maxLines, 0, 4, 1).Style(s.Width(160)).OnChange(displayLog(log, "maxLines", maxLines))
			ui.Checkbox(selectable, "Selectable").OnChange(displayLog(log, "selectable", selectable))
			ui.Checkbox(saving, "Saving").OnChange(displayLog(log, "saving", saving))
			ui.Checkbox(failNext, "Next save fails").OnChange(displayLog(log, "failNext", failNext))
		})
	})
	displaySection("Display", func() {
		ui.Box().Style(s.Width(360)).Children(func() {
			type look struct {
				lines      int
				selectable bool
			}
			ui.DynamicOn(func() look { return look{int(maxLines.Get()), selectable.Get()} }, func(f look) {
				display.Text("Velvet curtains fall over the long gallery. Every candle leans toward the open door, and the quartet plays on while the guests take their places beneath the chandeliers.",
					display.TextOptions{MaxLines: f.lines, Selectable: f.selectable})
			})
		})
	})
	displaySection("Editable", func() {
		display.EditableText(name, display.EditableTextOptions{Saving: saving.Get, Error: saveErr.Get, Label: "File name",
			OnCancel: func() { log("edit canceled") }}).OnChange(func() {
			if failNext.Peek() {
				saveErr.Set("Save failed: the name is already taken.")
				log("save failed: " + name.Peek())
				return
			}
			saveErr.Set("")
			log("saved: " + name.Peek())
		})
	})
}

func headingDemo(log func(string)) {
	level, subtitle, divide := ui.NewSignal(1.0), ui.NewSignal(true), ui.NewSignal(true)
	display.Heading("Heading", display.HeadingOptions{Subtitle: displayText("三级衬线标题、副标题与装饰分隔线"), Divider: true})
	displaySection("Parameters", func() {
		displayControls(func() {
			ui.Text(func() string { return fmt.Sprintf("Level %d", int(level.Get())) })
			ui.StepSlider(level, 1, 3, 1).Style(s.Width(120)).OnChange(func() { log(fmt.Sprintf("level %d", int(level.Peek()))) })
			ui.Checkbox(subtitle, "Subtitle").OnChange(displayLog(log, "subtitle", subtitle))
			ui.Checkbox(divide, "Divider").OnChange(displayLog(log, "divide", divide))
		})
	})
	displaySection("Preview", func() {
		type look struct {
			level  int
			divide bool
		}
		ui.DynamicOn(func() look { return look{int(level.Get()), divide.Get()} }, func(f look) {
			display.Heading("The Grand Hall", display.HeadingOptions{Level: f.level, Divider: f.divide, Subtitle: func() string {
				if subtitle.Get() {
					return "Ceremonies of the winter season"
				}
				return ""
			}})
		})
	})
	displaySection("Levels", func() {
		for l := 1; l <= 3; l++ {
			display.Heading(fmt.Sprintf("Level %d · 宫廷", l), display.HeadingOptions{Level: l})
		}
	})
}

var iconTones = map[string]display.IconTone{"Inherit": display.IconInherit, "Muted": display.IconMuted, "Accent": display.IconAccent,
	"Success": display.IconSuccess, "Warning": display.IconWarning, "Danger": display.IconDanger, "Info": display.IconInfo}

func iconDemo(log func(string)) {
	name, size := ui.NewSignal("star"), ui.NewSignal("24")
	tone, labeled := ui.NewSignal("Accent"), ui.NewSignal(false)
	display.Heading("Icon", display.HeadingOptions{Subtitle: displayText("按名称取图标；尺寸与语义颜色；缺失时可见回退"), Divider: true})
	displaySection("Parameters", func() {
		displayControls(func() {
			ui.Select(name, []string{"star", "bell", "settings", "moon", "sun", "no-such-icon"}).OnChange(func() { log("name " + name.Peek()) })
			ui.Select(size, []string{"16", "20", "24"}).OnChange(func() { log("size " + size.Peek()) })
			ui.Select(tone, []string{"Inherit", "Muted", "Accent", "Success", "Warning", "Danger", "Info"}).OnChange(func() { log("tone " + tone.Peek()) })
			ui.Checkbox(labeled, "Label").OnChange(displayLog(log, "label", labeled))
		})
	})
	displaySection("Preview", func() {
		type look struct {
			name, size, tone string
			labeled          bool
		}
		ui.DynamicOn(func() look { return look{name.Get(), size.Get(), tone.Get(), labeled.Get()} }, func(f look) {
			var d float32
			fmt.Sscan(f.size, &d)
			label := ""
			if f.labeled {
				label = "Preview icon"
			}
			display.Icon(f.name, display.IconOptions{Size: d, Tone: iconTones[f.tone], Label: label})
		})
	})
	displaySection("Tones and fallback", func() {
		ui.Row().Style(s.Gap(14)).Children(func() {
			for _, t := range []string{"Inherit", "Muted", "Accent", "Success", "Warning", "Danger", "Info"} {
				display.Icon("circle-check", display.IconOptions{Size: 20, Tone: iconTones[t]}).Key(t)
			}
			display.Icon("missing-name", display.IconOptions{Size: 20})
		})
	})
}

var displayPeople = []display.AvatarItem{
	{ID: "sakiko", Name: "Sakiko Togawa"}, {ID: "uika", Name: "Uika Misumi"}, {ID: "mutsumi", Name: "Mutsumi Wakaba"}, {ID: "umiri", Name: "Umiri Yahata"},
	{ID: "nyamu", Name: "Nyamu Yutenji"}, {ID: "tomori", Name: "Tomori Takamatsu"}, {ID: "anon", Name: "Anon Chihaya"}, {ID: "rana", Name: "Rana Kaname"},
}

func avatarGroupDemo(log func(string)) {
	most, count := ui.NewSignal(3.0), ui.NewSignal(6.0)
	display.Heading("AvatarGroup", display.HeadingOptions{Subtitle: displayText("最大显示数量、剩余数量与完整名单"), Divider: true})
	displaySection("Parameters", func() {
		displayControls(func() {
			ui.Text(func() string { return fmt.Sprintf("Max %d", int(most.Get())) })
			ui.StepSlider(most, 1, 8, 1).Style(s.Width(160)).OnChange(func() { log(fmt.Sprintf("max %d", int(most.Peek()))) })
			ui.Text(func() string { return fmt.Sprintf("People %d", int(count.Get())) })
			ui.StepSlider(count, 1, 8, 1).Style(s.Width(160)).OnChange(func() { log(fmt.Sprintf("people %d", int(count.Peek()))) })
		})
	})
	displaySection("Preview", func() {
		toggled := func(i int) func(bool) {
			return func(open bool) { log(fmt.Sprintf("group %d open=%v", i, open)) }
		}
		people := func() []display.AvatarItem { return displayPeople[:int(count.Get())] }
		ui.DynamicOn(func() int { return int(most.Get()) }, func(n int) {
			display.AvatarGroup(people, display.AvatarGroupOptions{Max: n, OnToggle: toggled(1)})
		})
		display.AvatarGroup(displayPeople, display.AvatarGroupOptions{Max: 4, Size: 24, OnToggle: toggled(2)})
	})
}

var badgeTones = map[string]display.BadgeTone{"Accent": display.BadgeAccent, "Neutral": display.BadgeNeutral, "Success": display.BadgeSuccess,
	"Warning": display.BadgeWarning, "Danger": display.BadgeDanger, "Info": display.BadgeInfo}
var badgePositions = map[string]display.BadgePosition{"TopRight": display.BadgeTopRight, "TopLeft": display.BadgeTopLeft,
	"BottomRight": display.BadgeBottomRight, "BottomLeft": display.BadgeBottomLeft}

func badgeDemo(log func(string)) {
	count, most := ui.NewSignal(120.0), ui.NewSignal(99.0)
	text, tone, pos := ui.NewSignal(""), ui.NewSignal("Accent"), ui.NewSignal("TopRight")
	display.Heading("Badge", display.HeadingOptions{Subtitle: displayText("文字或计数、上限、位置与完整朗读"), Divider: true})
	displaySection("Parameters", func() {
		displayControls(func() {
			ui.Text(func() string { return fmt.Sprintf("Count %d", int(count.Get())) })
			ui.StepSlider(count, 0, 200, 1).Style(s.Width(160)).OnChange(displayLog(log, "count", count))
			ui.Text(func() string { return fmt.Sprintf("Max %d", int(most.Get())) })
			ui.StepSlider(most, 9, 999, 10).Style(s.Width(120)).OnChange(displayLog(log, "max", most))
			ui.TextInput(text).OnChange(displayLog(log, "text", text)).Placeholder("Text overrides count").Style(s.Width(180))
			ui.Select(tone, []string{"Accent", "Neutral", "Success", "Warning", "Danger", "Info"}).OnChange(func() { log("tone " + tone.Peek()) })
			ui.Select(pos, []string{"TopRight", "TopLeft", "BottomRight", "BottomLeft"}).OnChange(func() { log("position " + pos.Peek()) })
		})
	})
	type look struct {
		most      int
		tone, pos string
	}
	now := func() look { return look{int(most.Get()), tone.Get(), pos.Get()} }
	options := func(f look) display.BadgeOptions {
		return display.BadgeOptions{Text: text.Get, Count: func() int { return int(count.Get()) }, Max: f.most, Tone: badgeTones[f.tone], Label: "Unread"}
	}
	displaySection("Inline", func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text("Inbox")
			ui.DynamicOn(now, func(f look) { display.Badge(options(f), nil) })
		})
	})
	displaySection("Corner", func() {
		ui.Box().Style(s.Padding(10)).Children(func() {
			ui.DynamicOn(now, func(f look) {
				opts := options(f)
				opts.Position = badgePositions[f.pos]
				display.Badge(opts, func() { display.Avatar("Sakiko Togawa", display.AvatarOptions{Size: 40}) })
			})
		})
	})
}

func tagDemo(log func(string)) {
	all := []string{"Baroque", "Gothic", "Rococo", "Court"}
	tags := ui.NewSignalFunc(slices.Clone(all), slices.Equal[[]string])
	icon, clickable := ui.NewSignal(true), ui.NewSignal(true)
	closable, disabled := ui.NewSignal(true), ui.NewSignal(false)
	display.Heading("Tag", display.HeadingOptions{Subtitle: displayText("标签文字、图标；点击与关闭分离"), Divider: true})
	displaySection("Parameters", func() {
		displayControls(func() {
			ui.Checkbox(icon, "Icon").OnChange(displayLog(log, "icon", icon))
			ui.Checkbox(clickable, "Clickable").OnChange(displayLog(log, "clickable", clickable))
			ui.Checkbox(closable, "Closable").OnChange(displayLog(log, "closable", closable))
			ui.Checkbox(disabled, "Disabled").OnChange(displayLog(log, "dis", disabled))
			input.Button("Reset tags", func() {
				tags.Set(slices.Clone(all))
				log("reset")
			}, input.ButtonOptions{Variant: layoutVariant(input.Ghost)})
		})
	})
	displaySection("Preview", func() {
		type look struct{ icon, clickable, closable bool }
		ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
			ui.For(tags, func(t string) string { return t }, func(t string) {
				ui.Box().Children(func() {
					ui.DynamicOn(func() look { return look{icon.Get(), clickable.Get(), closable.Get()} }, func(f look) {
						var opts display.TagOptions
						if f.icon {
							opts.Icon = "star"
						}
						if f.clickable {
							opts.OnClick = func() { log("clicked " + t) }
						}
						if f.closable {
							opts.OnClose = func() {
								log("closed " + t)
								tags.Set(slices.DeleteFunc(slices.Clone(tags.Peek()), func(v string) bool { return v == t }))
							}
						}
						display.Tag(t, opts).Disabled(disabled)
					})
				})
			})
		})
	})
}

func linkDemo(log func(string)) {
	url, external := ui.NewSignal("https://example.com/charter"), ui.NewSignal("")
	display.Heading("Link", display.HeadingOptions{Subtitle: displayText("外部地址或应用内动作；键盘激活；打开失败反馈"), Divider: true})
	displaySection("Parameters", func() {
		displayControls(func() {
			ui.TextInput(url).OnChange(displayLog(log, "url", url)).Placeholder("URL (empty = in-app action)").Style(s.Width(320))
			input.Button("Simulate open failure", func() {
				external.Set("No application can open this link.")
				log("open failure set")
			}, input.ButtonOptions{Variant: layoutVariant(input.Secondary)})
			input.Button("Clear error", func() {
				external.Set("")
				log("open failure cleared")
			}, input.ButtonOptions{Variant: layoutVariant(input.Ghost)})
		})
	})
	displaySection("Preview", func() {
		display.Link("Read the court charter", display.LinkOptions{URL: url.Get, Error: external.Get,
			OnClick: func() { log("activated " + url.Peek()) }})
		display.Link("Show the guest list", display.LinkOptions{OnClick: func() { log("in-app action") }})
	})
}

func kbdDemo(log func(string)) {
	combo := ui.NewSignal("Mod+Shift+P")
	display.Heading("Kbd", display.HeadingOptions{Subtitle: displayText("单键与组合键；按平台显示 Command 或 Ctrl"), Divider: true})
	displaySection("Parameters", func() {
		displayControls(func() {
			ui.TextInput(combo).OnChange(func() { log("keys " + combo.Peek()) }).Placeholder("Keys joined by +").Style(s.Width(220))
		})
	})
	displaySection("Preview", func() {
		split := func(text string) []string {
			var keys []string
			for _, k := range strings.Split(text, "+") {
				if k = strings.TrimSpace(k); k != "" {
					keys = append(keys, k)
				}
			}
			return keys
		}
		ui.DynamicOn(combo.Get, func(text string) {
			if keys := split(text); len(keys) > 0 {
				display.Kbd(keys)
			}
		})
	})
	displaySection("Common", func() {
		for _, row := range [][]string{{"Mod", "K"}, {"Mod", "Shift", "P"}, {"Alt", "Up"}, {"Esc"}, {"Ctrl", "Tab"}} {
			ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
				display.Kbd(row)
				ui.Text(strings.Join(row, " + ")).Style(s.TextColor(core.Tokens().TextMuted))
			})
		}
	})
}
