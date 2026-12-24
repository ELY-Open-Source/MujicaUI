package devtools

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func apiSignal(req ApiRequest) *ui.Signal[ApiRequest] { return ui.NewSignalFunc(req, nil) }

func apiTester(t *testing.T, req *ui.Signal[ApiRequest], sending *bool, off *ui.Signal[bool], sends, changes *int) *ui.Tester {
	return devtoolsTester(t, func() {
		ui.Column().Style(s.Padding(8)).Children(func() {
			ApiRequestBuilder(req, ApiRequestBuilderOptions{Sending: func() bool { return *sending }, OnSend: func() { *sends++ }}).
				OnChange(func() { *changes++ }).Disabled(off.Get)
		})
	}, 760, 520)
}

func TestApiRequestBuilderBuildAndSend(t *testing.T) {
	req := apiSignal(ApiRequest{})
	sending, off, sends, changes := false, ui.NewSignal(false), 0, 0
	tt := apiTester(t, req, &sending, off, &sends, &changes)
	if req.Peek().Method != "GET" {
		t.Fatalf("default method %q", req.Peek().Method)
	}
	_ = tt.Click("Send") // disabled without a URL
	_ = tt.Click("Request URL")
	tt.Type("ftp://court")
	if !tt.HasText("Enter a valid HTTP or HTTPS URL") || sends != 0 {
		t.Fatalf("invalid URL: %q", tt.Texts())
	}
	req.Set(ApiRequest{Method: "GET"})
	tt.Frame()
	_ = tt.Click("Request URL")
	tt.Type("https://court.example/guests")
	_ = tt.Click("Add row")
	_ = tt.Click("Row 1 Key")
	tt.Type("page")
	tt.Key(0, ui.KeyTab)
	tt.Type("2")
	if !tt.HasText("GET https://court.example/guests?page=2") || !tt.HasText("Params (1)") {
		t.Fatalf("preview: %q", tt.Texts())
	}
	_ = tt.Click("Request URL")
	tt.Key(0, ui.KeyEnter)
	_ = tt.Click("Send")
	if sends != 2 {
		t.Fatalf("sends %d", sends)
	}
	_ = tt.Click("Method")
	_ = tt.Click("POST")
	_ = tt.Click("Body")
	if changes == 0 || req.Peek().Method != "POST" || tt.HasText("GET and HEAD requests usually carry no body.") {
		t.Fatalf("method %q", req.Peek().Method)
	}
}

func TestApiRequestBuilderSendingAndDisabled(t *testing.T) {
	req := apiSignal(ApiRequest{URL: "https://court.example"})
	sending, off, sends, changes := true, ui.NewSignal(false), 0, 0
	tt := apiTester(t, req, &sending, off, &sends, &changes)
	_ = tt.Click("Request URL")
	tt.Key(0, ui.KeyEnter)
	if sends != 0 {
		t.Fatal("sent while sending")
	}
	sending = false
	off.Set(true)
	tt.Frame()
	_ = tt.Click("Send")
	_ = tt.Click("Request URL")
	tt.Type("x")
	if sends != 0 || req.Peek().URL != "https://court.example" {
		t.Fatalf("disabled: %q sends %d", req.Peek().URL, sends)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("unknown method did not panic")
		}
	}()
	off.Set(false)
	apiTester(t, apiSignal(ApiRequest{Method: "BREW"}), &sending, off, &sends, &changes)
}

func TestApiRequestBuilderFollowsSet(t *testing.T) {
	req := apiSignal(ApiRequest{})
	sending, off, sends, changes := false, ui.NewSignal(false), 0, 0
	tt := apiTester(t, req, &sending, off, &sends, &changes)
	req.Set(ApiRequest{Method: "PUT", URL: "https://court.example/x"})
	tt.Frame()
	if !tt.HasText("PUT https://court.example/x") || changes != 0 {
		t.Fatalf("set: %q changes %d", tt.Texts(), changes)
	}
}

func TestApiRequestBuilderSnapshot(t *testing.T) {
	snapshot(t, "api_request_builder", 720, 330, func() {
		req := apiSignal(ApiRequest{Method: "POST", URL: "https://court.example/guests",
			Params:  []KeyValue{{ID: "n", Key: "notify", Value: "true", Enabled: true}},
			Headers: []KeyValue{{ID: "a", Key: "Accept", Value: "application/json", Enabled: true}}})
		ui.Column().Style(s.Padding(16)).Children(func() { ApiRequestBuilder(req, ApiRequestBuilderOptions{}) })
	})
}

func TestApiRequestBuilderDisabledPreservesDefault(t *testing.T) {
	req := apiSignal(ApiRequest{})
	sends := 0
	devtoolsTester(t, func() {
		ui.Column().Disabled(true).Children(func() { ApiRequestBuilder(req, ApiRequestBuilderOptions{OnSend: func() { sends++ }}) })
	}, 600, 400)
	if req.Peek().Method != "" || sends != 0 {
		t.Fatal("disabled request changed")
	}
}

func TestApiRequestBuilderAncestorDisabledTabs(t *testing.T) {
	disabled := ui.NewSignal(false)
	request := apiSignal(ApiRequest{URL: "https://court.example", Params: []KeyValue{{ID: "p", Key: "page", Value: "1", Enabled: true}}, Headers: []KeyValue{{ID: "a", Key: "Accept", Value: "application/json", Enabled: true}}})
	tt := devtoolsTester(t, func() {
		ui.Column().Disabled(disabled.Get).Children(func() { ApiRequestBuilder(request, ApiRequestBuilderOptions{}) })
	}, 760, 520)
	if err := tt.Click("Params (1)"); err != nil {
		t.Fatal(err)
	}
	disabled.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	if !tt.HasText("page") || tt.HasText("Accept") {
		t.Fatal("disabled request switched tabs")
	}
}
