package feedback

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func TestEmptyStateKinds(t *testing.T) {
	kind, query := ui.NewSignal(EmptyNoData), ui.NewSignal("")
	tt := motionFrames(t, func() {
		ui.DynamicOn(kind.Get, func(k EmptyKind) { EmptyState(EmptyStateOptions{Kind: k, Query: query.Get}) })
	}, 500, 400)
	if !tt.HasText("Nothing here yet") || !tt.HasText("Items you add will appear here.") {
		t.Fatalf("no data: %q", tt.Texts())
	}
	kind.Set(EmptyNoResults)
	query.Set("invoice")
	tt.Frame()
	if !tt.HasText("No results") || !tt.HasText("Nothing matches “invoice”.") {
		t.Fatalf("no results: %q", tt.Texts())
	}
	query.Set("")
	tt.Frame()
	if !tt.HasText("Try other words or clear the filters.") {
		t.Fatalf("no results without query: %q", tt.Texts())
	}
}

func TestEmptyStateActionKeyboard(t *testing.T) {
	n := 0
	tt := snaptest.Open(t, 500, 400, core.Settings{Locale: core.ZhCN}, ui.TesterOptions{}, func() {
		EmptyState(EmptyStateOptions{Kind: EmptyNoResults, Query: func() string { return "发票" }, Action: "清除搜索", OnAction: func() { n++ }})
	})
	if !tt.HasText("没有与“发票”匹配的内容。") {
		t.Fatalf("texts %q", tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	click(t, tt, "清除搜索")
	if n != 2 {
		t.Fatalf("actions %d", n)
	}
}

func TestEmptyStatePanics(t *testing.T) {
	ran := 0
	for name, o := range map[string]EmptyStateOptions{
		"icon and no icon":   {Icon: icons.Must("inbox"), NoIcon: true},
		"query without kind": {Query: func() string { return "x" }},
		"unknown kind":       {Kind: 9},
	} {
		func() {
			defer func() {
				ran++
				if recover() == nil {
					t.Errorf("%s: no panic", name)
				}
			}()
			ui.Render(used(func() { EmptyState(o) }), 300, 200, 1)
		}()
	}
	if ran != 3 {
		t.Fatalf("ran %d cases", ran)
	}
}

func TestEmptyStateSnapshot(t *testing.T) {
	snapshot(t, "empty_state", 640, 280, func() {
		ui.Row().Style(s.Padding(12), s.Gap(12)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Basis(0)).Children(func() {
				EmptyState(EmptyStateOptions{Action: "New project"})
			})
			ui.Column().Style(s.Grow(1), s.Basis(0)).Children(func() {
				EmptyState(EmptyStateOptions{Kind: EmptyNoResults, Query: func() string { return "quarterly" }, Action: "Clear search"})
			})
		})
	})
}
