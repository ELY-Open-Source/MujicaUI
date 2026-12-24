package main

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/feedback"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/navigation"
)

const settingsID = "c-settings"

// settingsValues is one full set of preferences; drafts compare to saved ones with ==.
type settingsValues struct {
	workspace string
	language  string
	startPage string
	launch    bool
	theme     string
	fontSize  float64
	sidebar   float64
	reduce    bool
	telemetry bool
	crashes   bool
	history   float64
	lock      string
}

var settingsInitial = settingsValues{
	workspace: "Mujica", language: "en", startPage: "last", launch: true,
	theme: "system", fontSize: 14, sidebar: 240,
	crashes: true, history: 30, lock: "15",
}

// settingsDraft holds the edited preferences, one signal per field.
type settingsDraft struct {
	workspace, language, startPage, theme, lock *ui.Signal[string]
	launch, reduce, telemetry, crashes          *ui.Signal[bool]
	fontSize, sidebar, history                  *ui.Signal[float64]
}

type settingsDemo struct {
	tab   *ui.Signal[string]
	saved *ui.Signal[settingsValues]
	draft settingsDraft
}

func newSettingsDemo() settingsDemo {
	v := settingsInitial
	return settingsDemo{tab: ui.NewSignal("general"), saved: ui.NewSignal(v), draft: settingsDraft{
		workspace: ui.NewSignal(v.workspace), language: ui.NewSignal(v.language), startPage: ui.NewSignal(v.startPage),
		theme: ui.NewSignal(v.theme), lock: ui.NewSignal(v.lock), launch: ui.NewSignal(v.launch), reduce: ui.NewSignal(v.reduce),
		telemetry: ui.NewSignal(v.telemetry), crashes: ui.NewSignal(v.crashes), fontSize: ui.NewSignal(v.fontSize),
		sidebar: ui.NewSignal(v.sidebar), history: ui.NewSignal(v.history)}}
}

// values reads the draft as one comparable set.
func (d settingsDraft) values() settingsValues {
	return settingsValues{workspace: d.workspace.Get(), language: d.language.Get(), startPage: d.startPage.Get(), launch: d.launch.Get(),
		theme: d.theme.Get(), fontSize: d.fontSize.Get(), sidebar: d.sidebar.Get(), reduce: d.reduce.Get(), telemetry: d.telemetry.Get(),
		crashes: d.crashes.Get(), history: d.history.Get(), lock: d.lock.Get()}
}

func (d settingsDraft) load(v settingsValues) {
	d.workspace.Set(v.workspace)
	d.language.Set(v.language)
	d.startPage.Set(v.startPage)
	d.theme.Set(v.theme)
	d.lock.Set(v.lock)
	d.launch.Set(v.launch)
	d.reduce.Set(v.reduce)
	d.telemetry.Set(v.telemetry)
	d.crashes.Set(v.crashes)
	d.fontSize.Set(v.fontSize)
	d.sidebar.Set(v.sidebar)
	d.history.Set(v.history)
}

func (g *gallery) settingsView(log func(string)) {
	st := &g.cSettings
	data.Card(data.CardOptions{Title: g.t("Preferences", "偏好设置"), Footer: func() { g.settingsFooter(log) }}, func() {
		tabs := []navigation.Tab{
			{ID: "general", Label: g.t("General", "通用"), Icon: icons.Must("settings"), Panel: func() { g.settingsGeneral(log) }},
			{ID: "appearance", Label: g.t("Appearance", "外观"), Icon: icons.Must("palette"), Panel: func() { g.settingsAppearance(log) }},
			{ID: "privacy", Label: g.t("Privacy", "隐私"), Icon: icons.Must("lock"), Panel: func() { g.settingsPrivacy(log) }},
		}
		navigation.Tabs(st.tab, tabs, navigation.TabsOptions{Label: g.t("Preference groups", "设置分组")}).OnChange(func() {
			i := slices.IndexFunc(tabs, func(t navigation.Tab) bool { return t.ID == st.tab.Peek() })
			log("tab " + tabs[i].Label)
		})
	})
}

// settingsPanel lays one tab's fields in a readable column.
func settingsPanel(fields func()) {
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(560), s.Gap(20), s.Padding(16, 0, 4, 0)).Children(fields)
}

// workspaceError checks the one free-text preference.
func (g *gallery) workspaceError(name string) string {
	if strings.TrimSpace(name) == "" {
		return g.t("Name the workspace.", "请为工作区命名。")
	}
	return ""
}

// compositeText is a description that stays.
func compositeText(v string) func() string { return func() string { return v } }

// compositeSwitch is a labelled switch that logs its changes.
func compositeSwitch(on *ui.Signal[bool], label, what string, log func(string)) ui.Element {
	el := input.Switch(on, label, input.SwitchOptions{})
	el.OnChange(func() { log(fmt.Sprintf("%s %v", what, on.Peek())) })
	return el
}

func (g *gallery) settingsGeneral(log func(string)) {
	d := g.cSettings.draft
	settingsPanel(func() {
		bad := func() string { return g.workspaceError(d.workspace.Get()) }
		input.FormField(g.t("Workspace name", "工作区名称"), input.FormFieldOptions{Required: true, Error: bad,
			Description: compositeText(g.t("Shown in the title bar.", "显示在标题栏中。"))}, func() ui.Element {
			root, in := input.TextInput(d.workspace, input.TextInputOptions{Error: bad})
			root.OnChange(func() { log(fmt.Sprintf("workspace %q", d.workspace.Peek())) })
			return in
		})
		input.FormField(g.t("Language", "语言"), input.FormFieldOptions{}, func() ui.Element {
			el := input.Select(d.language, []input.SelectOption[string]{
				{Value: "en", Label: "English"}, {Value: "zh", Label: "简体中文"}, {Value: "ja", Label: "日本語"},
			}, input.SelectOptions{})
			el.OnChange(func() { log("language " + d.language.Peek()) })
			return el
		})
		input.FormField(g.t("On startup", "启动时"), input.FormFieldOptions{}, func() ui.Element {
			el := input.RadioGroup(d.startPage, []input.RadioItem[string]{
				{Value: "blank", Label: g.t("Open a blank page", "打开空白页")},
				{Value: "last", Label: g.t("Reopen the last session", "恢复上次会话")},
				{Value: "home", Label: g.t("Open the home page", "打开主页")},
			}, input.RadioGroupOptions{})
			el.OnChange(func() { log("startup " + d.startPage.Peek()) })
			return el
		})
		input.FormField(g.t("Login item", "登录项"), input.FormFieldOptions{}, func() ui.Element {
			return compositeSwitch(d.launch, g.t("Launch at login", "登录时启动"), "launch at login", log)
		})
	})
}

func (g *gallery) settingsAppearance(log func(string)) {
	d := g.cSettings.draft
	settingsPanel(func() {
		input.FormField(g.t("Theme", "主题"), input.FormFieldOptions{}, func() ui.Element {
			el := input.RadioGroup(d.theme, []input.RadioItem[string]{
				{Value: "system", Label: g.t("System", "跟随系统")}, {Value: "light", Label: g.t("Light", "浅色")}, {Value: "dark", Label: g.t("Dark", "深色")},
			}, input.RadioGroupOptions{Horizontal: true})
			el.OnChange(func() { log("theme " + d.theme.Peek()) })
			return el
		})
		input.FormField(g.t("Text size", "文字大小"), input.FormFieldOptions{}, func() ui.Element {
			el := input.Slider(d.fontSize, input.SliderOptions{Min: 12, Max: 20, Step: 1, ShowValue: true,
				Marks:  []input.SliderMark{{Value: 12, Label: "12"}, {Value: 16, Label: "16"}, {Value: 20, Label: "20"}},
				Format: func(v float64) string { return fmt.Sprintf("%.0f pt", v) }})
			el.OnChange(func() { log(fmt.Sprintf("text size %.0f", d.fontSize.Peek())) })
			return el
		})
		input.FormField(g.t("Sidebar width", "侧栏宽度"), input.FormFieldOptions{Description: compositeText(g.t("In DIPs, from 180 to 360.", "单位 DIP，180 至 360。"))}, func() ui.Element {
			root, in := input.NumberInput(d.sidebar, input.NumberInputOptions{Min: 180, Max: 360, Step: 10})
			root.OnChange(func() { log(fmt.Sprintf("sidebar width %.0f", d.sidebar.Peek())) })
			return in
		})
		input.FormField(g.t("Motion", "动效"), input.FormFieldOptions{}, func() ui.Element {
			return compositeSwitch(d.reduce, g.t("Reduce motion", "减少动效"), "reduce motion", log)
		})
	})
}

func (g *gallery) settingsPrivacy(log func(string)) {
	d := g.cSettings.draft
	settingsPanel(func() {
		input.FormField(g.t("Usage data", "使用数据"), input.FormFieldOptions{Description: compositeText(g.t("Nothing leaves this demo.", "本示例不会发送任何数据。"))}, func() ui.Element {
			return compositeSwitch(d.telemetry, g.t("Share anonymous usage data", "共享匿名使用数据"), "usage data", log)
		})
		input.FormField(g.t("Crash reports", "崩溃报告"), input.FormFieldOptions{}, func() ui.Element {
			return compositeSwitch(d.crashes, g.t("Send crash reports", "发送崩溃报告"), "crash reports", log)
		})
		input.FormField(g.t("Keep history", "保留历史"), input.FormFieldOptions{Description: compositeText(g.t("Days, from 0 to 365; 0 keeps none.", "天数，0 至 365；0 表示不保留。"))}, func() ui.Element {
			root, in := input.NumberInput(d.history, input.NumberInputOptions{Min: 0, Max: 365, Step: 1})
			root.OnChange(func() { log(fmt.Sprintf("history %.0f days", d.history.Peek())) })
			return in
		})
		input.FormField(g.t("Lock after", "自动锁定"), input.FormFieldOptions{}, func() ui.Element {
			el := input.Select(d.lock, []input.SelectOption[string]{
				{Value: "never", Label: g.t("Never", "从不")}, {Value: "5", Label: g.t("5 minutes", "5 分钟")},
				{Value: "15", Label: g.t("15 minutes", "15 分钟")}, {Value: "60", Label: g.t("1 hour", "1 小时")},
			}, input.SelectOptions{})
			el.OnChange(func() { log("lock after " + d.lock.Peek()) })
			return el
		})
	})
}

// settingsFooter flags unsaved changes and holds Reset and Save.
func (g *gallery) settingsFooter(log func(string)) {
	st := &g.cSettings
	dirty := func() bool { return st.draft.values() != st.saved.Get() }
	invalid := func() bool { return g.workspaceError(st.draft.workspace.Get()) != "" }
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
		unsaved, saved := g.t("Unsaved changes", "有未保存的更改"), g.t("All changes saved", "更改均已保存")
		feedback.StatusIndicator(func() feedback.Status {
			if dirty() {
				return feedback.StatusWarning
			}
			return feedback.StatusSuccess
		}, feedback.StatusIndicatorOptions{Label: func() string {
			if dirty() {
				return unsaved
			}
			return saved
		}})
		ui.Box().Style(s.Grow(1))
		input.Button(g.t("Reset", "重置"), func() {
			st.draft.load(settingsInitial)
			log("reset to initial values")
		}, input.ButtonOptions{Variant: func() input.ButtonVariant { return input.Secondary }}).
			Disabled(func() bool { return st.draft.values() == settingsInitial })
		done := g.t("Settings saved", "设置已保存")
		input.Button(g.t("Save", "保存"), func() {
			st.saved.Set(st.draft.values())
			log("saved")
			feedback.ShowToast(feedback.ToastMessage{ID: "settings-saved", Severity: core.SeveritySuccess, Message: done})
		}, input.ButtonOptions{}).Disabled(func() bool { return !dirty() || invalid() })
	})
}
