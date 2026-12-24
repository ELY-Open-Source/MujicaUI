package finance

import (
	"fmt"
	"log/slog"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ELY-Open-Source/MujicaUI/core"
	"github.com/ELY-Open-Source/MujicaUI/data"
	"github.com/ELY-Open-Source/MujicaUI/input"
	"github.com/ELY-Open-Source/MujicaUI/navigation"
	"github.com/ELY-Open-Source/MujicaUI/theme"
)

// OrderType is limit, market, stop or stop limit.
type OrderType int

const (
	OrderLimit OrderType = iota
	OrderMarket
	OrderStop
	OrderStopLimit
)

// TimeInForce is how long an order rests.
type TimeInForce int

const (
	TIFDay TimeInForce = iota
	TIFGoodTillCanceled
	TIFImmediateOrCancel
	TIFFillOrKill
)

// OrderDraft is an order as entered.
type OrderDraft struct {
	Side     OrderSide
	Type     OrderType
	Quantity float64
	Price    float64
	Trigger  float64
	TIF      TimeInForce
}

// OrderEntryOptions configure an OrderEntry. Symbol is required.
type OrderEntryOptions struct {
	Symbol string
	// Last follows: the last price; zero means unknown.
	Last func() float64
	// TickSize and LotSize step prices and quantities; zero: 0.01, 1.
	TickSize, LotSize float64
	// MaxQuantity caps the quantity; zero means no cap.
	MaxQuantity float64
	// Initial is what Reset restores; a zero Side means buy.
	Initial OrderDraft
	// Validate adds the caller's rules, returning a message or "".
	Validate func(o OrderDraft) string
	// Check starts an async check, finished with OrderEntryState.Resolve.
	Check func(o OrderDraft, version uint64)
}

// OrderEntryState holds the form state of an OrderEntry.
type OrderEntryState struct {
	Form    input.FormState
	started bool
}

// Resolve delivers Check's result; stale versions return false.
func (s *OrderEntryState) Resolve(version uint64, err string) bool {
	return s.Form.Resolve("quantity", version, err)
}

// EndSubmit finishes a submit; a formError shows, keeping the draft.
func (s *OrderEntryState) EndSubmit(formError string) { s.Form.EndSubmit(formError) }

// OrderEntry edits an order and hands it to onSubmit once checked; call EndSubmit once placed.
func OrderEntry(draft *ui.Signal[OrderDraft], state *OrderEntryState, onSubmit func(OrderDraft), opts OrderEntryOptions) ui.Element {
	if opts.Symbol == "" {
		panic("mujica: OrderEntry needs a Symbol")
	}
	if opts.TickSize < 0 || opts.LotSize < 0 || opts.MaxQuantity < 0 {
		panic("mujica: OrderEntry TickSize, LotSize, MaxQuantity and Last cannot be negative")
	}
	if draft == nil {
		panic(fmt.Sprintf("mujica: OrderEntry %q requires non-nil draft", opts.Symbol))
	}
	if state == nil {
		panic(fmt.Sprintf("mujica: OrderEntry %q requires non-nil state", opts.Symbol))
	}
	if onSubmit == nil {
		panic(fmt.Sprintf("mujica: OrderEntry %q requires non-nil onSubmit", opts.Symbol))
	}
	tick, lot := opts.TickSize, opts.LotSize
	if tick == 0 {
		tick = 0.01
	}
	if lot == 0 {
		lot = 1
	}
	last := func() float64 {
		if opts.Last == nil {
			return 0
		}
		v := opts.Last()
		if v < 0 {
			panic("mujica: OrderEntry TickSize, LotSize, MaxQuantity and Last cannot be negative")
		}
		return v
	}
	initial := opts.Initial
	if initial.Side == 0 {
		initial.Side = SideBuy
	}
	now := draft.Peek()
	sideID := func(v OrderSide) string {
		if v == SideSell {
			return "sell"
		}
		return "buy"
	}
	side := ui.NewSignal(sideID(now.Side))
	kind, tif := ui.NewSignal(now.Type), ui.NewSignal(now.TIF)
	quantity, price, trigger := ui.NewSignal(now.Quantity), ui.NewSignal(now.Price), ui.NewSignal(now.Trigger)
	ui.Watch(draft.Get, func(d, _ OrderDraft) {
		// The first build starts the draft at Initial.
		if !state.started {
			state.started = true
			draft.Set(initial)
			d = initial
		}
		side.Set(sideID(d.Side))
		kind.Set(d.Type)
		tif.Set(d.TIF)
		quantity.Set(d.Quantity)
		price.Set(d.Price)
		trigger.Set(d.Trigger)
	})
	priceSpec := input.NumberInputResolve(input.NumberInputOptions{Step: tick})
	k := core.Tokens()
	u := core.Density().Unit()
	root := ui.Column().Style(s.Gap(u*4), s.MaxWidth(360)).Role(ui.RoleGroup).Label(core.Msg("order_entry.label"))
	edit := func(el ui.Element, apply func(d *OrderDraft)) ui.Element {
		el.OnChange(func() {
			d := draft.Peek()
			apply(&d)
			if d != draft.Peek() {
				draft.Set(d)
				root.SetChanged()
			}
		})
		return el
	}
	var submits [3]string
	for _, v := range []OrderSide{SideBuy, SideSell} {
		submits[v] = fmt.Sprintf(core.Msg(fmt.Sprintf("order_entry.submit%d", v)), opts.Symbol)
	}
	msgs := orderEntryMessages{
		quantityPositive: core.Msg("order_entry.quantity_positive"), quantityMax: core.Msg("order_entry.quantity_max"),
		triggerPositive: core.Msg("order_entry.trigger_positive"), triggerAbove: core.Msg("order_entry.trigger_above"),
		triggerBelow: core.Msg("order_entry.trigger_below"), pricePositive: core.Msg("order_entry.price_positive"),
	}
	return root.Children(func() {
		sides := []navigation.Segment{{ID: "buy", Label: core.Msg("order_entry.buy")}, {ID: "sell", Label: core.Msg("order_entry.sell")}}
		edit(navigation.SegmentedControl(side, sides, navigation.SegmentedControlOptions{Equal: true, Label: core.Msg("order_entry.side")}), func(d *OrderDraft) {
			d.Side = SideBuy
			if side.Peek() == "sell" {
				d.Side = SideSell
			}
		})
		var types []input.SelectOption[OrderType]
		for t := OrderLimit; t <= OrderStopLimit; t++ {
			types = append(types, input.SelectOption[OrderType]{Value: t, Label: core.Msg(fmt.Sprintf("order_entry.type%d", t))})
		}
		ui.Row().Style(s.Gap(u*3), s.Align(s.Center)).Children(func() {
			ui.Text(opts.Symbol).Style(s.Font(theme.SerifFont), s.FontSize(core.FontSize(theme.H3Size)), s.FontWeight(600), s.Grow(1))
			edit(input.Select(kind, types, input.SelectOptions{Label: core.Msg("order_entry.type")}), func(d *OrderDraft) { d.Type = kind.Peek() })
		})
		submit := func() string {
			if draft.Get().Side == SideSell {
				return submits[SideSell]
			}
			return submits[SideBuy]
		}
		send := func() {
			d := draft.Peek()
			slog.Debug("mujica: order_entry submitted", "side", d.Side, "type", d.Type)
			onSubmit(d)
		}
		input.Form(&state.Form, send, input.FormOptions{SubmitLabel: submit, OnReset: func() { root.SetChanged() }}, func(f *input.FormScope) {
			input.FormItem(f, "quantity", draft, input.FormItemOptions[OrderDraft]{Label: core.Msg("order_entry.quantity"), Required: true, Initial: initial,
				Validate: func(o OrderDraft) string { return orderEntryCheck(o, opts, msgs) },
				Async:    opts.Check,
			}, func() ui.Element {
				root, in := input.NumberInput(quantity, input.NumberInputOptions{Step: lot, Error: func() string { return state.Form.Error("quantity") }})
				edit(root, func(d *OrderDraft) { d.Quantity = quantity.Peek() })
				return in
			})
			ui.Show(func() bool { t := draft.Get().Type; return t == OrderStop || t == OrderStopLimit }, func() {
				input.FormItem(f, "trigger", trigger, input.FormItemOptions[float64]{Label: core.Msg("order_entry.trigger"), Required: true, Initial: initial.Trigger,
					Validate: func(float64) string { return orderEntryTrigger(draft.Get(), last(), msgs) },
				}, func() ui.Element {
					root, in := input.NumberInput(trigger, input.NumberInputOptions{Step: tick, Error: func() string { return state.Form.Error("trigger") }})
					edit(root, func(d *OrderDraft) { d.Trigger = trigger.Peek() })
					return in
				})
			})
			ui.Show(func() bool { t := draft.Get().Type; return t == OrderLimit || t == OrderStopLimit }, func() {
				input.FormItem(f, "price", price, input.FormItemOptions[float64]{Label: core.Msg("order_entry.price"), Required: true, Initial: initial.Price,
					Validate: func(v float64) string {
						if v <= 0 {
							return msgs.pricePositive
						}
						return ""
					},
				}, func() ui.Element {
					root, in := input.NumberInput(price, input.NumberInputOptions{Step: tick, Error: func() string { return state.Form.Error("price") }})
					edit(root, func(d *OrderDraft) { d.Price = price.Peek() })
					return in
				})
			})
			var tifs []input.SelectOption[TimeInForce]
			for t := TIFDay; t <= TIFFillOrKill; t++ {
				tifs = append(tifs, input.SelectOption[TimeInForce]{Value: t, Label: core.Msg(fmt.Sprintf("order_entry.tif%d", t))})
			}
			input.FormItem(f, "tif", tif, input.FormItemOptions[TimeInForce]{Label: core.Msg("order_entry.tif"), Initial: initial.TIF}, func() ui.Element {
				return edit(input.Select(tif, tifs, input.SelectOptions{Label: core.Msg("order_entry.tif")}), func(d *OrderDraft) { d.TIF = tif.Peek() })
			})
		})
		ui.Row().Style(s.Gap(u*2), s.Align(s.Center)).Children(func() {
			ui.Text(core.Msg("order_entry.estimate")).Style(s.TextColor(k.TextMuted))
			ui.Text(func() string {
				d := draft.Get()
				if p := orderEntryPrice(d, last()); p > 0 && d.Quantity > 0 {
					return "≈ " + data.StatisticFormat(p*d.Quantity, priceSpec.Decimals)
				}
				return "—"
			}).Style(s.FontFeatures("tnum"), s.FontWeight(600))
		})
	})
}

// orderEntryMessages is the built-in copy the checks answer with.
type orderEntryMessages struct {
	quantityPositive, quantityMax, triggerPositive, triggerAbove, triggerBelow, pricePositive string
}

// orderEntryPrice is the expected fill price, or 0 if unknown.
func orderEntryPrice(o OrderDraft, last float64) float64 {
	switch o.Type {
	case OrderLimit, OrderStopLimit:
		return o.Price
	case OrderStop:
		return o.Trigger
	}
	return last
}

// orderEntryCheck checks the quantity, then the caller's rules.
func orderEntryCheck(o OrderDraft, opts OrderEntryOptions, m orderEntryMessages) string {
	switch {
	case o.Quantity <= 0:
		return m.quantityPositive
	case opts.MaxQuantity > 0 && o.Quantity > opts.MaxQuantity:
		return fmt.Sprintf(m.quantityMax, data.StatisticFormat(opts.MaxQuantity, 0))
	}
	if opts.Validate != nil {
		return opts.Validate(o)
	}
	return ""
}

// orderEntryTrigger checks a stop's side of the last price.
func orderEntryTrigger(o OrderDraft, last float64, m orderEntryMessages) string {
	switch {
	case o.Trigger <= 0:
		return m.triggerPositive
	case last > 0 && o.Side == SideBuy && o.Trigger <= last:
		return m.triggerAbove
	case last > 0 && o.Side == SideSell && o.Trigger >= last:
		return m.triggerBelow
	}
	return ""
}
