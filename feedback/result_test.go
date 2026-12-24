package feedback

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

func TestResultActions(t *testing.T) {
	var got []string
	tt := motionFrames(t, func() {
		Result(ResultOptions{Kind: ResultFailure, Description: "The payment was declined.",
			Actions:  []ResultAction{{ID: "retry", Label: "Try again"}, {ID: "cart", Label: "Back to cart"}},
			OnAction: func(id string) { got = append(got, id) }})
	}, 600, 500)
	if !tt.HasText("Something went wrong") {
		t.Fatalf("texts %q", tt.Texts())
	}
	if err := tt.Click("Back to cart"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(got, []string{"cart", "retry"}) {
		t.Fatalf("actions %v", got)
	}
}

func TestResultTitles(t *testing.T) {
	for kind, want := range map[ResultKind]string{ResultSuccess: "操作成功", ResultFailure: "操作失败", ResultForbidden: "无访问权限"} {
		tt := ui.NewTester(func() {
			core.Use(func() core.Settings { return core.Settings{Locale: core.ZhCN} }, func() {
				Result(ResultOptions{Kind: kind})
			})
		}, 500, 400)
		if !tt.HasText(want) {
			t.Errorf("%d: texts %q", kind, tt.Texts())
		}
	}
	tt := motionFrames(t, func() { Result(ResultOptions{Title: "Order placed"}) }, 500, 400)
	if !tt.HasText("Order placed") || tt.HasText("Done") {
		t.Fatalf("custom title: %q", tt.Texts())
	}
}

func TestResultPanicsOnUnknownKind(t *testing.T) {
	mustPanic(t, "unknown kind", func() { Result(ResultOptions{Kind: 7}) })
}

func TestResultSnapshot(t *testing.T) {
	snapshot(t, "result", 520, 340, func() {
		Result(ResultOptions{
			Kind:        ResultForbidden,
			Description: "You need the Editor role to change billing settings.",
			Actions:     []ResultAction{{ID: "request", Label: "Request access"}, {ID: "back", Label: "Go back"}},
		})
	})
}
