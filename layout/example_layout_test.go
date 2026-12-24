package layout_test

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/layout"
)

func ExampleAppShell() {
	collapsed := ui.NewSignal(false)
	view := func() {
		core.Use(nil, func() {
			layout.AppShell(collapsed, layout.AppShellOptions{
				TitleBar: func() { layout.TitleBar("Court Records", layout.TitleBarOptions{}) },
				Sidebar:  func() { ui.Text("Chronicles") },
				Content:  func() { ui.Text("The Grand Hall") },
			})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleTitleBar() {
	view := func() {
		core.Use(nil, func() {
			layout.TitleBar("Court Records", layout.TitleBarOptions{
				Trailing: func() { ui.Button("Share") },
			})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleStatusBar() {
	opened := 0
	view := func() {
		core.Use(nil, func() {
			layout.StatusBar(layout.StatusBarOptions{
				Left: func() []layout.StatusItem {
					return []layout.StatusItem{{ID: "sync", Text: "Syncing", ShowProgress: true, Progress: 0.4}}
				},
				Right: func() []layout.StatusItem {
					return []layout.StatusItem{{ID: "bell", Label: "Notifications", Icon: icons.Must("bell"), Action: true}}
				},
				OnAction: func(id string) {
					if id == "bell" {
						opened++
					}
				},
			})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleContainer() {
	view := func() {
		core.Use(nil, func() {
			layout.Container(layout.ContainerOptions{MaxWidth: 320, Center: true}, func() {
				ui.Text("A centered column of prose.")
			})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleStack() {
	showDraft := ui.NewSignal(false)
	view := func() {
		core.Use(nil, func() {
			layout.Stack(layout.StackOptions{Horizontal: true, Gap: layout.SpaceM}, func() {
				ui.Button("Save")
				ui.Show(showDraft, func() { ui.Button("Draft") })
				ui.Button("Cancel")
			})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleGrid() {
	view := func() {
		core.Use(nil, func() {
			layout.Grid(layout.GridOptions{Columns: []s.Track{s.Fixed(96), s.Fr(1)}}, func() {
				layout.GridCell(layout.GridCellOptions{ColumnSpan: -1}, func() { ui.Text("Header") })
				ui.Text("Name")
				ui.Text("Ada")
			})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleScrollArea() {
	offset := ui.NewScrollState()
	view := func() {
		core.Use(nil, func() {
			layout.ScrollArea(offset, layout.ScrollAreaOptions{Label: "Log"}, func() {
				for range 50 {
					ui.Text("A line of the log")
				}
			}).Style(s.Height(200))
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleSplitPane() {
	split := ui.NewSignal(layout.SplitPaneState{Size: 160})
	view := func() {
		core.Use(nil, func() {
			layout.SplitPane(split, layout.SplitPaneOptions{MinFirst: 120, Collapsible: layout.SplitPaneFirst},
				func() { ui.Text("Files") },
				func() { ui.Text("Editor") },
			).Style(s.Width(s.Fill), s.Height(s.Fill))
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleAspectRatio() {
	view := func() {
		core.Use(nil, func() {
			ui.Box().Style(s.Size(320, 240)).Children(func() {
				layout.AspectRatio(layout.AspectRatioOptions{Ratio: 16.0 / 9}, func() {
					ui.Text("16 : 9")
				})
			})
		})
	}
	ui.Render(view, 400, 300, 1)
}

func ExampleDivider() {
	view := func() {
		core.Use(nil, func() {
			ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
				layout.Divider(layout.DividerOptions{Ornament: true})
				layout.Divider(layout.DividerOptions{Label: "Chapter II"})
			})
		})
	}
	ui.Render(view, 400, 300, 1)
}
