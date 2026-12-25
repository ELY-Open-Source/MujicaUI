package feedback

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
)

func TestTablesReportSubmitAndSort(t *testing.T) {
	var submitted string
	var sorted ui.SortOrder
	sort := func(o ui.SortOrder) { sorted = o }
	type table struct {
		row, header, id, column string
		view                    func()
	}
	views := map[string]table{
		"CostBreakdown": {"opus", "Calls", "opus", "calls", func() {
			CostBreakdown(ui.NewSignal(""), []CostItem{{Model: "opus", Cost: 1}}, CostBreakdownOptions{
				OnSubmit: func(name string) { submitted = name }, OnSort: sort}).Style(s.Height(300))
		}},
		"EvalResultTable": {"Recall", "Score", "e1", "score", func() {
			EvalResultTable(ui.NewSignal(""), []EvalCase{{ID: "e1", Name: "Recall"}}, EvalResultTableOptions{
				OnSubmit: func(r EvalCase) { submitted = r.ID }, OnSort: sort}).Style(s.Height(300))
		}},
		"TraceViewer": {"plan", "Duration", "s1", "duration", func() {
			TraceViewer(ui.NewSignal(""), []TraceSpan{{ID: "s1", Name: "plan", End: 1}}, TraceViewerOptions{
				OnSubmit: func(id string) { submitted = id }, OnSort: sort}).Style(s.Height(400))
		}},
	}
	ran := 0
	for name, v := range views {
		t.Run(name, func(t *testing.T) {
			ran++
			submitted, sorted = "", ui.SortOrder{}
			tt := snaptest.Open(t, 900, 600, core.Settings{}, ui.TesterOptions{}, v.view)
			tt.Frame()
			if err := tt.Click(v.row); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyEnter)
			if submitted != v.id {
				t.Fatalf("submitted %q", submitted)
			}
			if err := tt.Click(v.header); err != nil {
				t.Fatal(err)
			}
			if sorted != (ui.SortOrder{Column: v.column}) {
				t.Fatalf("sorted %+v", sorted)
			}
		})
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

func TestToolRegistryPanelReportsSubmit(t *testing.T) {
	var submitted []string
	tt := snaptest.Open(t, 800, 420, core.Settings{}, ui.TesterOptions{}, func() {
		ToolRegistryPanel(ui.NewSignal(""), []AgentTool{{Name: "read_file"}}, ToolRegistryPanelOptions{
			OnSubmit: func(item AgentTool) { submitted = append(submitted, item.Name) }}).Style(s.Height(300))
	})
	tt.Frame()
	if err := tt.Click("read_file"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if len(submitted) != 1 || submitted[0] != "read_file" {
		t.Fatalf("submitted %q", submitted)
	}
}
