package devtools

import (
	"fmt"
	"log/slog"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/agent"
	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/icons"
	"github.com/ELY-Open-Source/MujicaUI/input"
)

// KeyValue holds an editable pair and enable flag; ID names its row.
type KeyValue struct {
	ID         string
	Key, Value string
	Enabled    bool
}

// KeyValueInputOptions configure a KeyValueInput.
type KeyValueInputOptions struct {
	// KeyPlaceholder and ValuePlaceholder default to "Key" and "Value".
	KeyPlaceholder, ValuePlaceholder string
	// Label names the editor for assistive technology.
	Label string
	// MaxHeight caps the rows; zero means 320.
	MaxHeight float32
}

// keyValueRow is a row as it shows: its pair and its place.
type keyValueRow struct {
	kv KeyValue
	at int
}

// KeyValueInput edits virtualized pairs with enable, add and remove.
func KeyValueInput(rows *ui.Signal[[]KeyValue], opts KeyValueInputOptions) ui.Element {
	if rows == nil || opts.MaxHeight < 0 {
		panic("mujica: KeyValueInput needs rows")
	}
	kp, vp := opts.KeyPlaceholder, opts.ValuePlaceholder
	if kp == "" {
		kp = core.Msg("key_value_input.key")
	}
	if vp == "" {
		vp = core.Msg("key_value_input.value")
	}
	name := "mujica: KeyValueInput"
	if opts.Label != "" {
		name = fmt.Sprintf("mujica: KeyValueInput %q", opts.Label)
	}
	maxH := opts.MaxHeight
	if maxH == 0 {
		maxH = 320
	}
	type table struct {
		ids  []string
		byID map[string]keyValueRow
	}
	id := func(kv KeyValue) string { return kv.ID }
	all := ui.NewMemoFunc(func() table {
		v := rows.Get()
		core.Unique(v, id, name)
		t := table{make([]string, len(v)), make(map[string]keyValueRow, len(v))}
		for i, kv := range v {
			t.ids[i], t.byID[kv.ID] = kv.ID, keyValueRow{kv, i}
		}
		return t
	}, nil)
	ui.Effect(func() { all.Get() })
	u := core.Density().Unit()
	root := ui.Column().Style(s.NoShrink(true), s.Gap(u*2))
	if opts.Label != "" {
		root.Label(opts.Label)
	}
	store := func(v []KeyValue) {
		rows.Set(v)
		root.SetChanged()
		slog.Debug("mujica: key_value_input change", "rows", len(v))
	}
	edit := func(key string, change func(*KeyValue)) {
		v := slices.Clone(rows.Peek())
		i := slices.IndexFunc(v, func(kv KeyValue) bool { return kv.ID == key })
		if i < 0 {
			return
		}
		was := v[i]
		change(&v[i])
		if v[i] != was {
			store(v)
		}
	}
	row := func(key string) {
		var last keyValueRow
		at := ui.NewMemo(func() keyValueRow {
			if r, ok := all.Get().byID[key]; ok {
				last = r
			}
			return last
		})
		now := at.Peek().kv
		on, k, v := ui.NewSignal(now.Enabled), ui.NewSignal(now.Key), ui.NewSignal(now.Value)
		ui.Watch(func() bool { return at.Get().kv.Enabled }, func(x, _ bool) { on.Set(x) })
		ui.Watch(func() string { return at.Get().kv.Key }, func(x, _ string) { k.Set(x) })
		ui.Watch(func() string { return at.Get().kv.Value }, func(x, _ string) { v.Set(x) })
		rowName := func() string { return fmt.Sprintf(core.Msg("key_value_input.row"), at.Get().at+1) }
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
			box := input.Checkbox(on, "", input.CheckboxOptions{}).Label(rowName)
			box.OnChange(func() { edit(key, func(kv *KeyValue) { kv.Enabled = on.Peek() }) })
			// The field's name carries the row number, which moves as rows go.
			field := func(value *ui.Signal[string], hint string, grow float32, change func(*KeyValue)) {
				wrap, in := input.TextInput(value, input.TextInputOptions{Placeholder: hint})
				in.Label(func() string { return rowName() + " " + hint })
				wrap.Style(s.Grow(grow), s.Basis(0), s.MinWidth(0)).OnChange(func() { edit(key, change) })
			}
			field(k, kp, 1, func(kv *KeyValue) { kv.Key = k.Peek() })
			field(v, vp, 2, func(kv *KeyValue) { kv.Value = v.Peek() })
			core.IconAction(icons.Must("x"), func() string { return fmt.Sprintf(core.Msg("key_value_input.remove"), at.Get().at+1) }, func() {
				store(slices.DeleteFunc(slices.Clone(rows.Peek()), func(kv KeyValue) bool { return kv.ID == key }))
			})
		})
	}
	return root.Children(func() {
		agent.AgentRows(func() []string { return all.Get().ids }, func(key string) string { return key }, row).
			Style(s.Shrink(1), s.MaxHeight(maxH))
		input.Button(core.Msg("key_value_input.add"), func() {
			v := rows.Peek()
			store(append(slices.Clone(v), KeyValue{ID: keyValueNewID(v), Enabled: true}))
		}, input.ButtonOptions{
			Variant: func() input.ButtonVariant { return input.Ghost },
			Icon:    func() *ui.SVG { return icons.Must("plus") },
		}).Style(s.AlignSelf(s.Start))
	})
}

// keyValueNewID returns an ID no row uses.
func keyValueNewID(rows []KeyValue) string {
	for n := len(rows) + 1; ; n++ {
		id := fmt.Sprintf("kv-%d", n)
		if !slices.ContainsFunc(rows, func(kv KeyValue) bool { return kv.ID == id }) {
			return id
		}
	}
}

// keyValueEnabled returns the enabled pairs with a key.
func keyValueEnabled(rows []KeyValue) []KeyValue {
	var out []KeyValue
	for _, kv := range rows {
		if kv.Enabled && kv.Key != "" {
			out = append(out, kv)
		}
	}
	return out
}
