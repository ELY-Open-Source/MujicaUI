package devtools

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/agent"
	"github.com/ELY-Open-Source/MujicaUI/code"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/navigation"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ApiResponse is an HTTP response the caller received.
type ApiResponse struct {
	Status   int
	Duration time.Duration
	// Size is the body size in bytes.
	Size    int64
	Headers []KeyValue
	Body    string
}

// ResponseViewerOptions configure a ResponseViewer.
type ResponseViewerOptions struct {
	// Status replaces the response while loading or failed.
	Status func() data.DataStatus
	Error  func() string
	// Height of the body; zero means 320.
	Height float32
	// OnRetry runs on a click on a failed load's retry.
	OnRetry func()
}

const (
	responseEmpty = iota
	responseJSON
	responseText
)

// responseMeta is what the status line shows.
type responseMeta struct {
	status   int
	duration time.Duration
	size     int64
}

// responseHeader is a header with its place, as a name may repeat.
type responseHeader struct {
	n  int
	kv KeyValue
}

// ResponseViewer shows response metadata, body and headers; resp follows, and nil is no response yet.
func ResponseViewer(resp func() *ApiResponse, opts ResponseViewerOptions) ui.Element {
	if opts.Height < 0 {
		panic("mujica: ResponseViewer needs Height >= 0, a 1xx–5xx Status and Size >= 0")
	}
	if resp == nil {
		panic("mujica: ResponseViewer requires non-nil resp")
	}
	h := opts.Height
	if h == 0 {
		h = 320
	}
	status := ui.NewMemo(func() data.DataStatus {
		st := data.DataReady
		if opts.Status != nil {
			st = opts.Status()
		}
		if st != data.DataReady && st != data.DataLoading && st != data.DataFailed {
			panic("mujica: ResponseViewer needs a known status")
		}
		return st
	})
	cur := ui.NewMemoFunc(func() *ApiResponse {
		r := resp()
		if r != nil && (r.Status < 100 || r.Status > 599 || r.Size < 0 || r.Duration < 0) {
			panic("mujica: ResponseViewer needs Height >= 0, a 1xx–5xx Status and Size >= 0")
		}
		return r
	}, nil)
	ui.Effect(func() {
		status.Get()
		cur.Get()
	})
	// The shown response; a panel on its way out reads the empty one.
	shown := func() ApiResponse {
		if r := cur.Get(); r != nil {
			return *r
		}
		return ApiResponse{}
	}
	u := core.Density().Unit()
	tab := ui.NewSignal("body")
	state := ui.NewSignalFunc(JsonViewerState{}, nil)
	count := ui.NewMemo(func() int { return len(shown().Headers) })
	tabs := ui.NewMemoFunc(func() []navigation.Tab {
		n := count.Get()
		return []navigation.Tab{
			{ID: "body", Label: core.Msg("response_viewer.body"), Panel: func() { responseBody(shown, state, h) }},
			{ID: "headers", Label: fmt.Sprintf(core.Msg("response_viewer.headers"), n), Panel: func() {
				ui.Column().Style(s.Height(h)).Children(func() { responseHeaders(shown, h) })
			}},
		}
	}, nil)
	retry := func() {
		slog.Debug("mujica: response_viewer retry")
		if opts.OnRetry != nil {
			opts.OnRetry()
		}
	}
	root := ui.Column().Style(s.NoShrink(true), s.Gap(u*3)).Label(core.Msg("response_viewer.label"))
	return root.Children(func() {
		ui.Show(func() bool { return status.Get() != data.DataReady || cur.Get() == nil }, func() {
			ui.Column().Style(s.Height(h)).Children(func() {
				data.DataPlaceholder(status.Get, opts.Error, nil, core.Msg("response_viewer.none"), retry)
			})
		}, func() {
			ui.Row().Style(s.Gap(u*4), s.Align(s.Center)).Role(ui.RoleStatus).Children(func() {
				ui.DynamicOn(func() responseMeta {
					r := shown()
					return responseMeta{r.Status, r.Duration, r.Size}
				}, func(m responseMeta) {
					responseStatus(m.status)
					agent.AgentCaption(agent.AgentDuration(m.duration))
					agent.AgentCaption(code.ProcessListBytes(uint64(m.size)))
				})
			})
			navigation.Tabs(tab, tabs, navigation.TabsOptions{Label: core.Msg("response_viewer.label")})
		})
	})
}

// responseBody shows the body as a JSON tree when it is JSON, else as text.
func responseBody(shown func() ApiResponse, state *ui.Signal[JsonViewerState], h float32) {
	body := ui.NewMemo(func() string { return shown().Body })
	kind := ui.NewMemo(func() int {
		switch {
		case body.Get() == "":
			return responseEmpty
		case json.Valid([]byte(body.Get())):
			return responseJSON
		}
		return responseText
	})
	ui.Column().Style(s.Height(h)).Children(func() {
		ui.DynamicOn(kind.Get, func(k int) {
			switch k {
			case responseEmpty:
				agent.AgentCaption(core.Msg("response_viewer.empty"))
			case responseJSON:
				JsonViewer(body, state, JsonViewerOptions{Height: h})
			default:
				agent.AgentCode("", body, h)
			}
		})
	})
}

// responseStatus shows "200 OK" with a severity icon and tone.
func responseStatus(code int) {
	sev := core.SeveritySuccess
	switch {
	case code >= 500:
		sev = core.SeverityError
	case code >= 400:
		sev = core.SeverityWarning
	case code >= 300 || code < 200:
		sev = core.SeverityInfo
	}
	devtoolsSeverity(sev, strings.TrimSpace(fmt.Sprintf("%d %s", code, http.StatusText(code))))
}

// responseHeaders lists headers as name and value rows.
func responseHeaders(shown func() ApiResponse, h float32) {
	k := core.Tokens()
	d := core.Density()
	rows := func() []responseHeader {
		var out []responseHeader
		for i, kv := range shown().Headers {
			out = append(out, responseHeader{i, kv})
		}
		return out
	}
	ui.Show(func() bool { return len(shown().Headers) == 0 }, func() {
		agent.AgentCaption(core.Msg("response_viewer.no_headers"))
	}, func() {
		agent.AgentWellRows(rows, func(r responseHeader) int { return r.n }, func(r responseHeader) {
			ui.Row().Style(s.MinHeight(d.ControlHeight()), s.Gap(d.Unit()*3)).Children(func() {
				ui.Text(r.kv.Key).Style(s.TextColor(k.AccentText), s.FontWeight(600), s.Width(200), s.NoShrink(true))
				ui.Text(r.kv.Value).Selectable().Style(s.Grow(1), s.Shrink(1))
			})
		}, h).Style(s.Font(theme.MonoFont))
	})
}
