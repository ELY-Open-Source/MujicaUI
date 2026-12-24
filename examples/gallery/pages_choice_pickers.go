package main

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/input"
)

var choiceFruits = []input.SelectOption[string]{
	{Value: "apple", Label: "Apple"}, {Value: "banana", Label: "Banana"}, {Value: "blueberry", Label: "Blueberry"},
	{Value: "cherry", Label: "Cherry", Disabled: true}, {Value: "date", Label: "Date"}, {Value: "fig", Label: "Fig"},
}

func selectDemo(log func(string)) {
	value, picked := ui.NewSignal("banana"), ui.NewSignal("")
	clearable, disabled, noData := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)
	choiceDemo(func() {
		choiceFlag(clearable, "Clearable", log)
		choiceFlag(disabled, "Disabled", log)
		choiceFlag(noData, "No options", log)
	}, func() {
		options := func() []input.SelectOption[string] {
			if noData.Get() {
				return nil
			}
			return choiceFruits
		}
		choiceLabeled("Fruit", func() {
			ui.DynamicOn(clearable.Get, func(clear bool) {
				input.Select(value, options, input.SelectOptions{Clearable: clear, Label: "Fruit"}).Disabled(disabled).OnChange(func() {
					log(fmt.Sprintf("Fruit: %q", value.Peek()))
				})
			})
		})
		choiceLabeled("Placeholder", func() {
			input.Select(picked, choiceFruits, input.SelectOptions{Placeholder: "Pick a fruit", Clearable: true}).OnChange(func() {
				log(fmt.Sprintf("Picked: %q", picked.Peek()))
			})
		})
	})
}

func multiSelectDemo(log func(string)) {
	values := ui.NewSignalFunc([]string{"apple", "date"}, slices.Equal[[]string])
	limit, disabled := ui.NewSignal(false), ui.NewSignal(false)
	choiceDemo(func() {
		choiceFlag(limit, "Max 3", log)
		choiceFlag(disabled, "Disabled", log)
	}, func() {
		choiceLabeled("Fruits", func() {
			ui.DynamicOn(limit.Get, func(on bool) {
				most := 0
				if on {
					most = 3
				}
				r := input.MultiSelect(values, choiceFruits, input.MultiSelectOptions{Max: most, MaxTags: 2, Label: "Fruits"})
				r.Style(s.Width(320)).Disabled(disabled).OnChange(func() { log(fmt.Sprintf("Fruits: %v", values.Peek())) })
			})
		})
	})
}

var choiceFonts = []string{"Baskerville", "Bodoni", "Caslon", "Didot", "Garamond", "Georgia", "Jenson", "Palatino"}

func comboboxDemo(log func(string)) {
	value, query, asked := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
	custom, remote := ui.NewSignal(true), ui.NewSignal(false)
	at := ui.NewSignal(time.Time{})
	results := ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
	c := ui.Current()
	choiceDemo(func() {
		choiceFlag(custom, "AllowCustom", log)
		choiceFlag(remote, "Remote results", log)
	}, func() {
		// The caller fetches results for the query and hands them back.
		ui.Effect(func() {
			q := query.Get()
			if !remote.Get() || asked.Get() == q {
				return
			}
			ui.OnCleanup(c.After(choiceDelay-c.Now().Sub(at.Get()), func() {
				var found []string
				for _, f := range choiceFonts {
					if strings.Contains(strings.ToLower(f), strings.ToLower(q)) {
						found = append(found, f)
					}
				}
				results.Set(found)
				asked.Set(q)
				log(fmt.Sprintf("results for %q: %d", q, len(found)))
			}))
		})
		options := func() []string {
			if remote.Get() {
				return results.Get()
			}
			return choiceFonts
		}
		loading := func() bool { return remote.Get() && asked.Get() != query.Get() }
		choiceLabeled("Typeface", func() {
			type flags struct{ custom, remote bool }
			ui.DynamicOn(func() flags { return flags{custom.Get(), remote.Get()} }, func(f flags) {
				input.Combobox(value, options, input.ComboboxOptions{AllowCustom: f.custom, ExternalFilter: f.remote, Loading: loading, Label: "Typeface",
					OnQuery: func(q string) {
						at.Set(c.Now())
						query.Set(q)
						log(fmt.Sprintf("query: %q", q))
					}}).OnChange(func() { log(fmt.Sprintf("Typeface: %q", value.Peek())) })
			})
		})
		choiceLabeled("Disabled", func() {
			input.Combobox(ui.NewSignal("Didot"), choiceFonts, input.ComboboxOptions{}).Disabled(true)
		})
	})
}

// choiceAtlas is the cascader demo's pretend server data.
var choiceAtlas = map[string][]input.CascaderNode{
	"":      {{Value: "eu", Label: "Europe"}, {Value: "as", Label: "Asia"}, {Value: "aq", Label: "Antarctica", Disabled: true}},
	"eu":    {{Value: "fr", Label: "France"}, {Value: "it", Label: "Italy"}},
	"as":    {{Value: "jp", Label: "Japan"}, {Value: "cn", Label: "China"}},
	"eu/fr": {{Value: "paris", Label: "Paris", Leaf: true}, {Value: "lyon", Label: "Lyon", Leaf: true}},
	"eu/it": {{Value: "rome", Label: "Rome", Leaf: true}},
	"as/jp": {{Value: "tokyo", Label: "Tokyo", Leaf: true}, {Value: "kyoto", Label: "Kyoto", Leaf: true}},
	"as/cn": {{Value: "beijing", Label: "Beijing", Leaf: true}},
}

func cascaderDemo(log func(string)) {
	path := ui.NewSignalFunc([]string(nil), slices.Equal[[]string])
	// The map is replaced on each write, so every write is a change.
	levels := ui.NewSignalFunc(map[string]input.CascaderLevel{"": {Nodes: choiceAtlas[""]}},
		func(_, _ map[string]input.CascaderLevel) bool { return false })
	anyLevel, fail, disabled := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	c := ui.Current()
	put := func(key string, lv input.CascaderLevel) {
		m := maps.Clone(levels.Peek())
		m[key] = lv
		levels.Set(m)
	}
	pending := map[string]func(){}
	ui.OnCleanup(func() {
		for _, cancel := range pending {
			cancel()
		}
	})
	level := func(p []string) input.CascaderLevel {
		if lv, ok := levels.Get()[strings.Join(p, "/")]; ok {
			return lv
		}
		return input.CascaderLevel{Status: input.CascaderIdle}
	}
	load := func(p []string) {
		key := strings.Join(p, "/")
		put(key, input.CascaderLevel{Status: input.CascaderLoading})
		pending[key] = c.After(choiceDelay, func() {
			delete(pending, key)
			if fail.Peek() {
				put(key, input.CascaderLevel{Status: input.CascaderFailed, Err: errors.New("server busy")})
				log(fmt.Sprintf("load %q failed", key))
				return
			}
			put(key, input.CascaderLevel{Nodes: choiceAtlas[key]})
			log(fmt.Sprintf("loaded %q", key))
		})
		log(fmt.Sprintf("load %q", key))
	}
	choiceDemo(func() {
		choiceFlag(anyLevel, "AnyLevel", log)
		choiceFlag(fail, "Fail loads", log)
		choiceFlag(disabled, "Disabled", log)
	}, func() {
		choiceLabeled("City (children load on demand)", func() {
			ui.DynamicOn(anyLevel.Get, func(any_ bool) {
				r := input.Cascader(path, input.CascaderOptions{Level: level, Load: load, AnyLevel: any_, Label: "City"})
				r.Style(s.Width(320)).Disabled(disabled).OnChange(func() { log(fmt.Sprintf("path: %v", path.Peek())) })
			})
		})
	})
}

var choiceRoles = []input.TreeSelectNode{
	{ID: "court", Label: "Court", Children: []input.TreeSelectNode{
		{ID: "king", Label: "King"}, {ID: "queen", Label: "Queen"}, {ID: "jester", Label: "Jester", Disabled: true},
		{ID: "guard", Label: "Royal guard", Children: []input.TreeSelectNode{{ID: "captain", Label: "Captain"}, {ID: "archer", Label: "Archer"}}},
	}},
	{ID: "church", Label: "Church", Children: []input.TreeSelectNode{{ID: "bishop", Label: "Bishop"}, {ID: "monk", Label: "Monk"}}},
	{ID: "merchant", Label: "Merchant"},
}

func treeSelectDemo(log func(string)) {
	sel := ui.NewSignalFunc([]string{"queen", "bishop"}, slices.Equal[[]string])
	multiple, independent, disabled := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)
	choiceDemo(func() {
		input.Switch(multiple, "Multiple", input.SwitchOptions{}).OnChange(func() {
			v := sel.Peek()
			sel.Set(v[:min(len(v), 1)])
			log(fmt.Sprintf("Multiple = %v", multiple.Peek()))
		})
		choiceFlag(independent, "Independent rule", log)
		choiceFlag(disabled, "Disabled", log)
	}, func() {
		choiceLabeled("Roles", func() {
			type flags struct{ multiple, independent bool }
			ui.DynamicOn(func() flags { return flags{multiple.Get(), independent.Get()} }, func(f flags) {
				rule := input.TreeSelectCascade
				if f.independent {
					rule = input.TreeSelectIndependent
				}
				opts := input.TreeSelectOptions{Multiple: f.multiple, Rule: rule, MaxTags: 2, Label: "Roles"}
				r := input.TreeSelect(sel, choiceRoles, opts)
				r.Style(s.Width(320)).Disabled(disabled).OnChange(func() { log(fmt.Sprintf("Roles: %v", sel.Peek())) })
			})
		})
	})
}
