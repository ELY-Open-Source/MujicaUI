package devtools

import (
	"fmt"
	"log/slog"
	"net/url"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/agent"
	"github.com/ELY-Open-Source/MujicaUI/code"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/navigation"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// ApiRequest holds request data sent by the caller.
type ApiRequest struct {
	// Method is GET when empty.
	Method  string
	URL     string
	Params  []KeyValue
	Headers []KeyValue
	Body    string
}

// ApiRequestBuilderOptions configure an ApiRequestBuilder.
type ApiRequestBuilderOptions struct {
	// Sending follows: it shows the request in flight and blocks another send.
	Sending func() bool
	// OnSend asks the caller to send the request.
	OnSend func()
}

var apiMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}

// apiRequestMethod is the method a request shows.
func apiRequestMethod(req ApiRequest) string {
	if req.Method == "" {
		return "GET"
	}
	return req.Method
}

// ApiRequestBuilder edits requests and reports send actions.
func ApiRequestBuilder(req *ui.Signal[ApiRequest], opts ApiRequestBuilderOptions) ui.Element {
	if req == nil {
		panic("mujica: ApiRequestBuilder needs a request")
	}
	sending := opts.Sending
	if sending == nil {
		sending = func() bool { return false }
	}
	ui.Effect(func() {
		if m := apiRequestMethod(req.Get()); !slices.Contains(apiMethods, m) {
			panic("mujica: ApiRequestBuilder method " + m + " is not offered")
		}
	})
	u := core.Density().Unit()
	root := ui.Column().Style(s.NoShrink(true), s.Gap(u*3))
	off := core.Disabled(root)
	ui.AfterFrame(func() {
		if v := req.Peek(); v.Method == "" && !off() {
			v.Method = "GET"
			req.Set(v)
		}
	})
	edit := func(change func(*ApiRequest)) {
		v := req.Peek()
		v.Method = apiRequestMethod(v)
		change(&v)
		req.Set(v)
		root.SetChanged()
	}
	invalid := func() bool {
		_, err := apiRequestURL(req.Get())
		return err != nil
	}
	send := func() {
		v := req.Peek()
		if _, err := apiRequestURL(v); err != nil || sending() {
			return
		}
		slog.Debug("mujica: api_request_builder send", "method", apiRequestMethod(v)) // Request URLs may contain secrets.
		if opts.OnSend != nil {
			opts.OnSend()
		}
	}
	return root.Children(func() {
		ui.Row().Style(s.Gap(u*2), s.Align(s.Start)).Children(func() {
			methods := make([]input.SelectOption[string], len(apiMethods))
			for i, m := range apiMethods {
				methods[i] = input.SelectOption[string]{Value: m, Label: m}
			}
			method := devtoolsMirror(func() string { return apiRequestMethod(req.Get()) })
			input.Select(method, methods, input.SelectOptions{Label: core.Msg("api_request_builder.method")}).
				OnChange(func() { edit(func(v *ApiRequest) { v.Method = method.Peek() }) })
			address := devtoolsMirror(func() string { return req.Get().URL })
			field, _ := input.TextInput(address, input.TextInputOptions{Placeholder: "https://", Label: core.Msg("api_request_builder.url"),
				OnSubmit: send, Error: func() string {
					if req.Get().URL != "" && invalid() {
						return core.Msg("api_request_builder.invalid_url")
					}
					return ""
				}})
			field.Style(s.Grow(1)).OnChange(func() { edit(func(v *ApiRequest) { v.URL = address.Peek() }) })
			input.Button(core.Msg("api_request_builder.send"), send, input.ButtonOptions{
				Icon: func() *ui.SVG { return icons.Must("upload") }, Loading: sending,
			}).Disabled(invalid)
		})
		ui.Show(func() bool { return !invalid() }, func() {
			code.CodeMono(func() string {
				v := req.Get()
				full, _ := apiRequestURL(v)
				return apiRequestMethod(v) + " " + full
			}).Style(s.TextColor(core.Tokens().TextMuted))
		})
		pairs := func(label string, part func(*ApiRequest) *[]KeyValue) func() {
			return func() {
				get := func() []KeyValue {
					v := req.Get()
					return *part(&v)
				}
				rows := ui.NewSignalFunc(slices.Clone(ui.Untrack(get)), slices.Equal[[]KeyValue])
				ui.WatchFunc(get, func(now, _ []KeyValue) { rows.Set(slices.Clone(now)) }, slices.Equal[[]KeyValue])
				KeyValueInput(rows, KeyValueInputOptions{Label: core.Msg(label)}).
					OnChange(func() { edit(func(v *ApiRequest) { *part(v) = slices.Clone(rows.Peek()) }) })
			}
		}
		params := pairs("api_request_builder.params_label", func(v *ApiRequest) *[]KeyValue { return &v.Params })
		headers := pairs("api_request_builder.headers_label", func(v *ApiRequest) *[]KeyValue { return &v.Headers })
		body := func() {
			ui.Show(func() bool {
				m := apiRequestMethod(req.Get())
				return m == "GET" || m == "HEAD"
			}, func() { agent.AgentCaption(core.Msg("api_request_builder.no_body")) })
			text := devtoolsMirror(func() string { return req.Get().Body })
			area, in := input.TextArea(text, input.TextAreaOptions{Label: core.Msg("api_request_builder.body"), MinHeight: 120, MaxHeight: 320})
			area.OnChange(func() { edit(func(v *ApiRequest) { v.Body = text.Peek() }) })
			in.Style(s.Font(theme.MonoFont))
		}
		tabs := func() []navigation.Tab {
			v := req.Get()
			return []navigation.Tab{
				{ID: "params", Label: fmt.Sprintf(core.Msg("api_request_builder.params"), len(keyValueEnabled(v.Params))), Panel: params},
				{ID: "headers", Label: fmt.Sprintf(core.Msg("api_request_builder.headers"), len(keyValueEnabled(v.Headers))), Panel: headers},
				{ID: "body", Label: core.Msg("api_request_builder.body"), Panel: body},
			}
		}
		navigation.Tabs(ui.NewSignal("params"), tabs, navigation.TabsOptions{Label: core.Msg("api_request_builder.parts")})
	})
}

// apiRequestURL joins enabled query parameters with a validated URL.
func apiRequestURL(req ApiRequest) (string, error) {
	if req.URL == "" {
		return "", fmt.Errorf("empty URL")
	}
	u, err := url.Parse(req.URL)
	if err != nil {
		return "", err
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", fmt.Errorf("the URL needs http:// or https:// and a host")
	}
	q := u.Query()
	for _, kv := range keyValueEnabled(req.Params) {
		q.Add(kv.Key, kv.Value)
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}
