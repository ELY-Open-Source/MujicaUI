package main

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/navigation"
)

const overtureID = "overture"

// composition is one PRD §8 demo that combines components.
type composition struct {
	ID, Name, ZhName, About, ZhAbout, Icon string
}

var compositions = []composition{
	{settingsID, "Settings", "设置页", "Tabs of labelled controls with save, reset and an unsaved-changes flag.", "分页的带标签控件，可保存、重置，并标出未保存的更改。", "settings"},
	{filesID, "File list", "文件列表", "Filter, select, rename and delete files; drop or pick files to add them.", "筛选、选择、重命名与删除文件；拖入或选取文件以添加。", "folder"},
	{formID, "Form submission", "表单提交", "Validated fields, an async name check, a guarded submit and its result.", "带校验的字段、异步名称检查、防重复提交及其结果。", "file-text"},
}

func compositionOf(id string) composition {
	for _, cp := range compositions {
		if cp.ID == id {
			return cp
		}
	}
	panic("gallery: no composition " + id)
}

// categoryZh names each PRD group in Chinese.
var categoryZh = map[string]string{
	"Layout": "布局与桌面", "Display": "基础展示", "Inputs": "基础输入", "Choices": "选择控件",
	"Forms": "表单组合", "Date & Time": "日期与时间", "Navigation": "导航", "Data": "内容与数据",
	"Overlays": "浮层与菜单", "Feedback": "反馈与状态",
	"Charts I":               "通用图表一",
	"Charts II":              "通用图表二",
	"Market Charts":          "行情图表",
	"Trading":                "报价与交易",
	"Markets":                "市场与资产",
	"Chat Messages":          "对话消息",
	"Chat Input":             "对话输入",
	"Chat Sessions":          "对话会话",
	"Agent":                  "智能体",
	"Agent Ops & Motion":     "智能体运维与动效",
	"Git":                    "版本控制",
	"Terminal & Code":        "终端与代码",
	"Media":                  "媒体",
	"Projects":               "项目管理",
	"Files & Collaboration":  "文件与协作",
	"Messaging & Mail":       "通讯与邮件",
	"Calendar":               "日历",
	"Dashboards & Dev Tools": "仪表盘与开发工具",
	"Settings & Account":     "设置与账户",
	"Essentials":             "通用补充",
	"Diagrams":               "图表",
}

// matches reports whether p fits the search query in English or Chinese.
func matches(p page, q string) bool {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return true
	}
	for _, s := range []string{p.ID, p.Name, p.ZhName, p.Category, categoryZh[p.Category]} {
		if strings.Contains(strings.ToLower(s), q) {
			return true
		}
	}
	return false
}

func (g *gallery) categoryName(cat string) string {
	zh, ok := categoryZh[cat]
	if !ok {
		panic("gallery: unknown category " + cat)
	}
	return g.t(cat, zh)
}

func (g *gallery) pageName(p page) string { return g.t(p.Name, p.ZhName) }

// sections groups the pages that match the query by category, in PRD order.
func (g *gallery) sections() []navigation.SidebarSection {
	out := []navigation.SidebarSection{{ID: overtureID, Title: g.t("Overture", "序章"), Items: []navigation.SidebarItem{
		{ID: overtureID, Label: g.t("Overture", "序章"), Icon: icons.Must("house")},
	}}}
	var comps []navigation.SidebarItem
	query := g.query.Get()
	q := strings.ToLower(strings.TrimSpace(query))
	for _, cp := range compositions {
		if q == "" || strings.Contains(strings.ToLower(cp.ID+" "+cp.Name+" "+cp.ZhName), q) {
			comps = append(comps, navigation.SidebarItem{ID: cp.ID, Label: g.t(cp.Name, cp.ZhName), Icon: icons.Must(cp.Icon)})
		}
	}
	if len(comps) > 0 {
		out = append(out, navigation.SidebarSection{ID: "compositions", Title: g.t("Compositions", "组合示例"), Items: comps})
	}
	index := map[string]int{}
	for _, p := range g.pages {
		if !matches(p, query) {
			continue
		}
		i, ok := index[p.Category]
		if !ok {
			i = len(out)
			index[p.Category] = i
			out = append(out, navigation.SidebarSection{ID: p.Category, Title: g.categoryName(p.Category)})
		}
		out[i].Items = append(out[i].Items, navigation.SidebarItem{ID: p.ID, Label: p.ID + "  " + g.pageName(p)})
	}
	return out
}

func (g *gallery) sidebar() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Padding(8, 8, 0, 8)).Children(func() {
		root, _ := input.SearchInput(g.query, input.SearchInputOptions{Placeholder: g.t("Search · 搜索", "搜索 · Search")})
		root.OnChange(func() { g.logFor("shell")("search " + g.query.Peek()) })
	})
	ui.Show(func() bool { return g.query.Get() != "" && len(g.sections()) == 1 }, func() {
		ui.Text(g.t("No component matches.", "没有匹配的组件。")).Style(s.Padding(8, 16))
	})
	navigation.Sidebar(g.selected, g.sections, navigation.SidebarOptions{}).OnChange(func() {
		g.logFor("shell")("open " + g.selected.Peek())
	})
}

func (g *gallery) commandPalette() {
	cmds := []navigation.Command{
		{ID: overtureID, Label: g.t("Overture", "序章"), Group: g.t("Go to", "前往")},
		{ID: "theme", Label: g.t("Cycle theme", "切换主题"), Group: g.t("Window", "窗口"), Keywords: []string{"dark", "light", "深色", "浅色"}},
		{ID: "density", Label: g.t("Cycle density", "切换密度"), Group: g.t("Window", "窗口"), Keywords: []string{"compact", "紧凑"}},
		{ID: "locale", Label: g.t("Switch to Chinese", "切换到英文"), Group: g.t("Window", "窗口"), Keywords: []string{"language", "语言"}},
	}
	for _, cp := range compositions {
		cmds = append(cmds, navigation.Command{ID: "page:" + cp.ID, Label: g.t(cp.Name, cp.ZhName), Group: g.t("Compositions", "组合示例"),
			Keywords: []string{cp.Name, cp.ZhName, "composition", "组合"}})
	}
	for _, p := range g.pages {
		cmds = append(cmds, navigation.Command{ID: "page:" + p.ID, Label: p.ID + " " + g.pageName(p), Group: g.categoryName(p.Category),
			Keywords: []string{p.Name, p.ZhName, p.Category, categoryZh[p.Category]}})
	}
	navigation.CommandPalette(g.palette, cmds, navigation.CommandPaletteOptions{OnAction: g.runCommand})
}

func (g *gallery) runCommand(id string) {
	g.logFor("shell")("command " + id)
	switch {
	case id == overtureID:
		g.selected.Set(overtureID)
	case id == "theme":
		g.cycleTheme()
	case id == "density":
		g.cycleDensity()
	case id == "locale":
		g.zh.Set(!g.zh.Peek())
	case strings.HasPrefix(id, "page:"):
		g.selected.Set(strings.TrimPrefix(id, "page:"))
	default:
		panic("gallery: unknown command " + id)
	}
}
