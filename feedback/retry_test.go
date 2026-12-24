package feedback

import (
	"testing"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/internal/snaptest"
	"github.com/egoist/mygo/ui"
)

func TestFailedTablesReportRetry(t *testing.T) {
	failed := func() data.DataStatus { return data.DataFailed }
	views := map[string]func(retry func()){
		"TraceViewer": func(retry func()) {
			TraceViewer(ui.NewSignal(""), []TraceSpan{}, TraceViewerOptions{Status: failed, OnRetry: retry})
		},
		"EvalResultTable": func(retry func()) {
			EvalResultTable(ui.NewSignal(""), []EvalCase{}, EvalResultTableOptions{Status: failed, OnRetry: retry})
		},
	}
	for name, view := range views {
		t.Run(name, func(t *testing.T) {
			retries := 0
			tt := snaptest.Open(t, 900, 600, core.Settings{}, ui.TesterOptions{}, func() { view(func() { retries++ }) })
			tt.Frame()
			if err := tt.Click("Retry"); err != nil {
				t.Fatal(err)
			}
			if retries != 1 {
				t.Fatalf("%d retries after a click", retries)
			}
		})
	}
}
