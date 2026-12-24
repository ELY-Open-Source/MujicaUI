package devtools

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/data"
)

func responseSample() *ApiResponse {
	return &ApiResponse{Status: 201, Duration: 182 * time.Millisecond, Size: 2048,
		Headers: []KeyValue{{Key: "Content-Type", Value: "application/json"}, {Key: "X-Trace", Value: "ab12"}},
		Body:    `{"id":7,"hall":"east wing"}`}
}

func responseTester(t *testing.T, resp *ui.Signal[*ApiResponse], opts ResponseViewerOptions, retries *int) *ui.Tester {
	opts.OnRetry = func() { *retries++ }
	return showClean(t, 640, 520, func() {
		ResponseViewer(resp.Get, opts)
	})
}

func fixedResponse(r *ApiResponse) func() *ApiResponse { return func() *ApiResponse { return r } }

func TestResponseViewerJsonTextHeaders(t *testing.T) {
	resp := ui.NewSignal(responseSample())
	n := 0
	tt := responseTester(t, resp, ResponseViewerOptions{}, &n)
	for _, s := range []string{"201 Created", "182 ms", "2 KB", `id: 7`} {
		if !tt.HasText(s) {
			t.Fatalf("missing %q in %q", s, tt.Texts())
		}
	}
	_ = tt.Click("Headers (2)")
	if !tt.HasText("X-Trace") || !tt.HasText("ab12") {
		t.Fatalf("headers: %q", tt.Texts())
	}
	resp.Set(&ApiResponse{Status: 503, Body: "upstream down"})
	tt.Frame()
	_ = tt.Click("Body")
	if !tt.HasText("503 Service Unavailable") || !tt.HasText("upstream down") {
		t.Fatalf("text body: %q", tt.Texts())
	}
}

func TestResponseViewerStates(t *testing.T) {
	status, failure := ui.NewSignal(data.DataReady), ui.NewSignal("")
	n := 0
	tt := responseTester(t, ui.NewSignal[*ApiResponse](nil), ResponseViewerOptions{Status: status.Get, Error: failure.Get}, &n)
	if !tt.HasText("Send a request to see its response") {
		t.Fatalf("none: %q", tt.Texts())
	}
	failure.Set("connection refused")
	status.Set(data.DataFailed)
	tt.Frame()
	_ = tt.Click("Retry")
	if n != 1 || !tt.HasText("connection refused") {
		t.Fatalf("failed: %q retries %d", tt.Texts(), n)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("status 42 did not panic")
		}
	}()
	responseTester(t, ui.NewSignal(&ApiResponse{Status: 42}), ResponseViewerOptions{}, &n)
}

func TestResponseViewerSnapshot(t *testing.T) {
	snapshot(t, "response_viewer", 620, 360, func() {
		ui.Column().Style(s.Padding(16)).Children(func() {
			ResponseViewer(fixedResponse(responseSample()), ResponseViewerOptions{Height: 240})
		})
	})
}

func TestResponseViewerKeyboardDisabledAndLoading(t *testing.T) {
	resp := responseSample()
	disabled := ui.NewSignal(false)
	retries := 0
	status, failure := ui.NewSignal(data.DataReady), ui.NewSignal("")
	tt := showClean(t, 640, 520, func() {
		ui.Column().Disabled(disabled).Children(func() {
			ResponseViewer(fixedResponse(resp), ResponseViewerOptions{Status: status.Get, Error: failure.Get, OnRetry: func() { retries++ }})
		})
	})
	if err := tt.Click("Body"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	if !tt.HasText("X-Trace") {
		t.Fatal("keyboard header selection")
	}
	status.Set(data.DataLoading)
	tt.Frame()
	if !tt.HasText("Loading") || tt.HasText("X-Trace") {
		t.Fatal("loading state")
	}
	status.Set(data.DataFailed)
	failure.Set("offline")
	disabled.Set(true)
	tt.Frame()
	_ = tt.Click("Retry")
	tt.Key(0, ui.KeyEnter)
	if retries != 0 {
		t.Fatal("disabled retry")
	}
}

func TestResponseViewerRejectsUnknownDataStatus(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("unknown data status accepted")
		}
	}()
	n := 0
	responseTester(t, ui.NewSignal(responseSample()), ResponseViewerOptions{Status: func() data.DataStatus { return data.DataStatus(99) }}, &n)
}

func TestResponseViewerEmptyBodyAndHeaders(t *testing.T) {
	n := 0
	tt := responseTester(t, ui.NewSignal(&ApiResponse{Status: 204}), ResponseViewerOptions{}, &n)
	if !tt.HasText("204 No Content") || !tt.HasText("Empty body") {
		t.Fatal("empty response")
	}
	_ = tt.Click("Headers (0)")
	if !tt.HasText("No headers") {
		t.Fatal("empty headers")
	}
}

func TestResponseViewerAncestorDisabledTabs(t *testing.T) {
	disabled := ui.NewSignal(false)
	tt := showClean(t, 640, 520, func() {
		ui.Column().Disabled(disabled).Children(func() {
			ResponseViewer(fixedResponse(responseSample()), ResponseViewerOptions{})
		})
	})
	if err := tt.Click("Body"); err != nil {
		t.Fatal(err)
	}
	disabled.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	if tt.HasText("X-Trace") || !tt.HasText("id: 7") {
		t.Fatal("disabled response switched tabs")
	}
}
