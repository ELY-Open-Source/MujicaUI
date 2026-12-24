package chat

import (
	"log/slog"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
)

// ContextKind is what a piece of context is.
type ContextKind int

const (
	ContextFile ContextKind = iota
	ContextDoc
	ContextWeb
)

func (k ContextKind) icon() string {
	switch k {
	case ContextFile:
		return "file"
	case ContextDoc:
		return "file-text"
	case ContextWeb:
		return "globe"
	}
	panic("mujica: unknown ContextKind")
}

func (k ContextKind) group() string {
	return [...]string{"context_mention_menu.file", "context_mention_menu.doc", "context_mention_menu.web"}[k]
}

// ContextItem describes a file, document or webpage mention.
type ContextItem struct {
	// ID is the item's stable identity; required.
	ID     string
	Label  string
	Detail string
	Kind   ContextKind
}

// ContextMentionOptions configure a ContextMentionMenu.
type ContextMentionOptions struct {
	// Loading follows caller-owned asynchronous fetching.
	Loading func() bool
	// OnQuery takes the mention text as it opens or changes, to request fresh results.
	OnQuery func(query string)
}

// ContextMentionMenu groups results for the active mention query; onChoose takes the chosen item, after its trigger is consumed; composer and in are what PromptComposer returned for value.
func ContextMentionMenu[V ui.ListValue[ContextItem]](composer, in ui.Element, value *ui.Signal[string], items V, onChoose func(item ContextItem), opts ContextMentionOptions) {
	if !composer.Valid() || !in.Valid() || value == nil {
		panic("mujica: ContextMentionMenu needs composer and value")
	}
	read := core.List[ContextItem](items)
	if _, fixed := any(items).([]ContextItem); read == nil && !fixed {
		panic("mujica: ContextMentionMenu requires non-nil items")
	}
	if onChoose == nil {
		panic("mujica: ContextMentionMenu requires non-nil onChoose")
	}
	// grouped holds the items in file, doc, web order.
	grouped := ui.NewMemoFunc(func() []ContextItem {
		all := read()
		var out []ContextItem
		for kind := ContextFile; kind <= ContextWeb; kind++ {
			for _, it := range all {
				if it.ID == "" || it.Label == "" {
					panic("mujica: ContextItem needs ID and Label")
				}
				if it.Kind == kind {
					out = append(out, it)
				}
			}
		}
		if len(out) != len(all) {
			panic("mujica: unknown ContextKind")
		}
		return out
	}, slices.Equal[[]ContextItem])
	ui.Untrack(grouped.Get)
	query := func() (string, bool) {
		text := value.Get()
		at := contextMentionAt(text)
		if at < 0 {
			return "", false
		}
		return text[at+1:], true
	}
	type request struct {
		query string
		on    bool
	}
	// Opening or changing queries requests caller-owned results.
	off := core.Disabled(composer)
	ui.Watch(func() request {
		q, typing := query()
		return request{q, typing && in.Focused() && !off()}
	}, func(now, _ request) {
		if now.on && opts.OnQuery != nil {
			opts.OnQuery(now.query)
		}
	})
	slashMenuShow(composer, in, slashMenu{
		query: query,
		rows: func() []slashMenuRow {
			var rows []slashMenuRow
			for _, it := range grouped.Get() {
				rows = append(rows, slashMenuRow{key: it.ID, label: it.Label, detail: it.Detail, icon: it.Kind.icon(), group: core.Msg(it.Kind.group())})
			}
			return rows
		},
		pick: func(i int, _ slashMenuHow) {
			it := grouped.Peek()[i]
			value.Set(value.Peek()[:contextMentionAt(value.Peek())])
			composer.SetChanged()
			slog.Debug("mujica: context_mention_menu choose", "id", it.ID)
			onChoose(it)
		},
		name:    "ContextMentionMenu",
		empty:   core.Msg("context_mention_menu.empty"),
		label:   core.Msg("context_mention_menu.label"),
		loading: opts.Loading,
		busy:    core.Msg("context_mention_menu.loading"),
	})
}

// contextMentionAt returns where the trailing "@query" starts, or -1.
func contextMentionAt(s string) int {
	at := strings.LastIndexByte(s, '@')
	if at < 0 || strings.ContainsAny(s[at+1:], " \t\n") || at > 0 && !strings.ContainsRune(" \t\n", rune(s[at-1])) {
		return -1
	}
	return at
}
