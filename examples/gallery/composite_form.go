package main

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/datetime"
	"github.com/ELY-Open-Source/MujicaUI/feedback"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

const formID = "c-form"

// Simulated latencies of the name check and the server.
const (
	formCheckDelay  = 400 * time.Millisecond
	formSubmitDelay = 900 * time.Millisecond
)

// formPhase is what the form composite shows.
type formPhase int

const (
	formEditing formPhase = iota
	formSucceeded
	formFailed
)

type formSubmitDemo struct {
	st       *input.FormState
	name     *ui.Signal[string]
	password *ui.Signal[string]
	debut    *ui.Signal[core.Date]
	tags     *ui.Signal[[]string]
	terms    *ui.Signal[bool]
	failNext *ui.Signal[bool]
	phase    *ui.Signal[formPhase]
	failure  string
}

func newFormSubmitDemo() formSubmitDemo {
	return formSubmitDemo{st: &input.FormState{}, name: ui.NewSignal(""), password: ui.NewSignal(""), debut: ui.NewSignal(core.Date{}),
		tags: ui.NewSignalFunc([]string(nil), nil), terms: ui.NewSignal(false), failNext: ui.NewSignal(false), phase: ui.NewSignal(formEditing)}
}

// reset empties the form for a new entry, keeping the signals the view reads.
func (d *formSubmitDemo) reset() {
	d.st, d.failure = &input.FormState{}, ""
	d.name.Set("")
	d.password.Set("")
	d.debut.Set(core.Date{})
	d.tags.Set(nil)
	d.terms.Set(false)
	d.failNext.Set(false)
	d.phase.Set(formEditing)
}

// formTaken are the names the simulated archive already holds.
var formTaken = []string{"admin", "oblivionis"}

func (g *gallery) formView(log func(string)) {
	d := &g.cForm
	data.Card(data.CardOptions{Title: g.t("Audition entry", "试演报名")}, func() {
		ui.DynamicOn(d.phase.Get, func(phase formPhase) {
			switch phase {
			case formSucceeded:
				g.formSuccess(log)
			case formFailed:
				g.formFailure(log)
			default:
				ui.Column().Style(s.Width(s.Fill), s.MaxWidth(640), s.Gap(16)).Children(func() { g.formEdit(log) })
			}
		})
	})
}

func (g *gallery) formEdit(log func(string)) {
	d, c := &g.cForm, ui.Current()
	st := d.st
	input.Switch(d.failNext, g.t("The server rejects the next submit", "服务器拒绝下一次提交"), input.SwitchOptions{}).
		Disabled(st.Submitting).OnChange(func() { log(fmt.Sprintf("fail next submit %v", d.failNext.Peek())) })
	refusal := g.t("The archive is closed for the night. Your entry was not sent.", "档案馆今夜已闭馆，报名未送达。")
	submit := func() {
		fail := ""
		if d.failNext.Peek() {
			d.failNext.Set(false)
			fail = refusal
		}
		// The password is never logged, not even its length.
		log(fmt.Sprintf("submitted %q, debut %s, roles %q", d.name.Peek(), d.debut.Peek().Format("2006-01-02"), d.tags.Peek()))
		go func() {
			time.Sleep(formSubmitDelay)
			c.Post(func() {
				st.EndSubmit("")
				d.failure = fail
				if fail != "" {
					d.phase.Set(formFailed)
				} else {
					d.phase.Set(formSucceeded)
				}
				log(fmt.Sprintf("server answered, error %q", fail))
			})
		}()
	}
	label, send := g.t("Submitting…", "正在提交…"), g.t("Submit entry", "提交报名")
	feedback.LoadingOverlay(st.Submitting, feedback.LoadingOverlayOptions{Label: label}, func() {
		input.Form(st, submit, input.FormOptions{Horizontal: true, SubmitLabel: func() string { return send },
			OnReset: func() { log("reset to initial values") }}, func(f *input.FormScope) {
			g.formFields(f, log)
		}).Style(s.Width(s.Fill))
	}).Style(s.Width(s.Fill))
}

func (g *gallery) formFields(f *input.FormScope, log func(string)) {
	d, c := &g.cForm, ui.Current()
	st := d.st
	taken := g.t("That name is taken.", "该名称已被占用。")
	short, weak := g.t("Use at least 2 characters.", "至少 2 个字符。"), g.t("Use at least 8 characters.", "至少 8 个字符。")
	agree := g.t("Accept the terms to continue.", "请先同意条款。")
	input.FormItem(f, "name", d.name, input.FormItemOptions[string]{Label: g.t("Stage name", "艺名"), Required: true,
		Description: compositeText(g.t("Checked against the archive; “Oblivionis” is taken.", "将与档案核对；“Oblivionis”已被占用。")),
		Validate: func(v string) string {
			if len([]rune(strings.TrimSpace(v))) < 2 {
				return short
			}
			return ""
		},
		Async: func(v string, version uint64) {
			log(fmt.Sprintf("name check started v%d", version))
			go func() {
				time.Sleep(formCheckDelay)
				msg := ""
				for _, t := range formTaken {
					if strings.EqualFold(strings.TrimSpace(v), t) {
						msg = taken
					}
				}
				c.Post(func() {
					log(fmt.Sprintf("name check v%d: %q, kept %v", version, msg, st.Resolve("name", version, msg)))
				})
			}()
		}}, func() ui.Element {
		_, in := input.TextInput(d.name, input.TextInputOptions{})
		return in
	})
	input.FormItem(f, "password", d.password, input.FormItemOptions[string]{Label: g.t("Password", "密码"), Required: true,
		Validate: func(v string) string {
			if len([]rune(v)) < 8 {
				return weak
			}
			return ""
		}}, func() ui.Element {
		_, in := input.PasswordInput(d.password, input.PasswordInputOptions{OnSubmit: st.Submit})
		return in
	})
	input.FormItem(f, "debut", d.debut, input.FormItemOptions[core.Date]{Label: g.t("Debut date", "首演日期"), Required: true}, func() ui.Element {
		root, in := datetime.DatePicker(d.debut, datetime.DatePickerOptions{Clearable: true})
		root.OnChange(func() { log("debut " + d.debut.Peek().Format("2006-01-02")) })
		return in
	})
	input.FormItem(f, "roles", d.tags, input.FormItemOptions[[]string]{Label: g.t("Roles", "担当"), Required: true,
		Description: compositeText(g.t("Up to 4; press Enter after each.", "最多 4 个；每个后按 Enter。"))}, func() ui.Element {
		root, in := input.TagsInput(d.tags, input.TagsInputOptions{Max: 4, Invalid: func() bool { return st.Error("roles") != "" },
			Placeholder: g.t("keyboard, bass…", "键盘、贝斯…")})
		root.OnChange(func() { log(fmt.Sprintf("roles %q", d.tags.Peek())) })
		return in
	})
	input.FormItem(f, "terms", d.terms, input.FormItemOptions[bool]{Label: g.t("Terms", "条款"),
		Validate: func(v bool) string {
			if !v {
				return agree
			}
			return ""
		}}, func() ui.Element {
		el := input.Checkbox(d.terms, g.t("I accept the covenant of the masquerade", "我接受假面舞会的盟约"), input.CheckboxOptions{})
		el.OnChange(func() { log(fmt.Sprintf("terms %v", d.terms.Peek())) })
		return el
	})
}

func (g *gallery) formSuccess(log func(string)) {
	d := &g.cForm
	feedback.Result(feedback.ResultOptions{Kind: feedback.ResultSuccess, Title: g.t("Entry received", "报名已收到"),
		Description: fmt.Sprintf(g.t("%s, your debut on %s is on the ledger.", "%s，你在 %s 的首演已登记。"), d.name.Peek(), d.debut.Peek().Format("2006-01-02")),
		Actions:     []feedback.ResultAction{{ID: "new", Label: g.t("New entry", "新的报名")}},
		OnAction: func(string) {
			d.reset()
			log("new entry")
		}})
}

func (g *gallery) formFailure(log func(string)) {
	d := &g.cForm
	feedback.Result(feedback.ResultOptions{Kind: feedback.ResultFailure, Title: g.t("Entry not sent", "报名未送达"), Description: d.failure,
		Actions: []feedback.ResultAction{{ID: "retry", Label: g.t("Retry", "重试")}, {ID: "back", Label: g.t("Back to the form", "返回表单")}},
		OnAction: func(id string) {
			if id == "retry" {
				d.st.Submit()
				log("retry")
			} else {
				log("back to the form")
			}
			d.phase.Set(formEditing)
		}})
}
