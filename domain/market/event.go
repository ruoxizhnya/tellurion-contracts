package market

import (
	"fmt"
	"math"
	"time"

	cdom "github.com/ruoxizhnya/tellurion-contracts/domain"
)

// 标准事件词汇（V-18.P1，ADR-044 D2）。
//
// ADR-044 D2 只允许**一套**事件名字：`MarketEvent → SignalEvent → OrderEvent →
// FillEvent`。禁止同时保留 `MarketEvent` 与 `StandardMarketEvent` 之类的双命名——
// 双命名意味着双契约，双契约意味着两套实现各自演进，对拍永远对不齐。
//
// 四条硬约束落在构造器里，而不是等内核自己判：
//
//   - 单位与时点缺失**拒绝构造**（V-28.P5 / V-23.P1）；
//   - 订单与成交必须带 `decision_id`（V-01.P2：无决策引用的订单不得存在）；
//   - `sequence` 是同一时间戳内的排序键（ADR-044 D3：同时间戳按「类型+序号」排序）；
//   - 数量为正、价格为有限正数、权重落在 [0,1]（NaN/Inf 一律拒绝，不夹紧）。

// EventType 是事件类型词表。零值 "" 不是合法类型。
type EventType string

const (
	// EventTypeMarket 行情事件（携带一条 MarketBar）。
	EventTypeMarket EventType = "market"
	// EventTypeSignal 信号事件（目标权重变更意图）。
	EventTypeSignal EventType = "signal"
	// EventTypeOrder 订单事件（发往执行面的指令）。
	EventTypeOrder EventType = "order"
	// EventTypeFill 成交事件（执行面回报）。
	EventTypeFill EventType = "fill"
)

var knownEventTypes = []EventType{EventTypeMarket, EventTypeSignal, EventTypeOrder, EventTypeFill}

// validDirection 报告方向是否在 domain.Direction 词表内。
//
// 不在这里另立一套方向枚举：方向词表属 `contracts/domain`（跨仓唯一），
// 事件层只引用、只校验。
func validDirection(d cdom.Direction) bool {
	switch d {
	case cdom.DirectionLong, cdom.DirectionShort, cdom.DirectionClose, cdom.DirectionHold:
		return true
	default:
		return false
	}
}

// Valid 报告事件类型是否在词表内。
func (t EventType) Valid() bool {
	for _, k := range knownEventTypes {
		if t == k {
			return true
		}
	}
	return false
}

// String 让 EventType 可直接进日志/错误信息。
func (t EventType) String() string { return string(t) }

// Event 是所有事件的最小公共面：排序与分派只需要这三项。
type Event interface {
	// EventType 返回事件类型。
	EventType() EventType
	// EventTimestampUTCms 返回事件时间（UTC 毫秒）。逻辑时钟严格单调由队列保证。
	EventTimestampUTCms() int64
	// Sequence 返回同时间戳内的稳定序号（同类型内唯一）。
	Sequence() uint64
	// Validate 复检不变量（构造器已校验一次；反序列化后必须再校验）。
	Validate() error
}

// MarketEvent 是行情事件：一条已冻结的 MarketBar + 序号。
type MarketEvent struct {
	bar      MarketBar
	sequence uint64
}

// NewMarketEvent 构造行情事件。
func NewMarketEvent(bar MarketBar, sequence uint64) (MarketEvent, error) {
	if bar.Symbol() == "" {
		return MarketEvent{}, fmt.Errorf("market: MarketEvent 的 bar 不是经 NewMarketBar 构造的有效 bar（symbol 为空）")
	}
	return MarketEvent{bar: bar, sequence: sequence}, nil
}

// Bar 返回冻结的 bar。
func (e MarketEvent) Bar() MarketBar { return e.bar }

// EventType 返回 EventTypeMarket。
func (e MarketEvent) EventType() EventType { return EventTypeMarket }

// EventTimestampUTCms 返回 bar 的事件时间。
func (e MarketEvent) EventTimestampUTCms() int64 { return e.bar.TimestampUTCms() }

// Sequence 返回序号。
func (e MarketEvent) Sequence() uint64 { return e.sequence }

// Validate 复检不变量。
func (e MarketEvent) Validate() error {
	if e.bar.Symbol() == "" {
		return fmt.Errorf("market: MarketEvent 缺少 bar")
	}
	if e.bar.TimestampUTCms() <= 0 {
		return fmt.Errorf("market: MarketEvent(%s) 缺少事件时间", e.bar.Symbol())
	}
	return nil
}

// SignalEvent 是信号事件：目标权重意图，尚未成为订单。
//
// 它**不是**订单：权重如何变成数量是执行面的事，信号层携带数量就等于
// 让「研究/模型」隔着风控直接下单（V-02 要防的正是这条路径）。
type SignalEvent struct {
	symbol       string
	tsUTCms      int64
	visibleAt    time.Time
	targetWeight float64
	reason       string
	sequence     uint64
}

// NewSignalEvent 构造信号事件。targetWeight 必须在 [0,1] 内且有限。
func NewSignalEvent(symbol string, tsUTCms int64, visibleAt time.Time, targetWeight float64, reason string, sequence uint64) (SignalEvent, error) {
	if symbol == "" {
		return SignalEvent{}, fmt.Errorf("market: SignalEvent 缺少 symbol")
	}
	if tsUTCms <= 0 {
		return SignalEvent{}, fmt.Errorf("market: SignalEvent(%s) 的 timestamp_utc_ms 必须为正，得到 %d", symbol, tsUTCms)
	}
	if visibleAt.IsZero() {
		return SignalEvent{}, fmt.Errorf("market: SignalEvent(%s) 缺少 visible_at", symbol)
	}
	if visibleAt.Before(time.UnixMilli(tsUTCms)) {
		return SignalEvent{}, fmt.Errorf("market: SignalEvent(%s) 的 visible_at 早于事件时间", symbol)
	}
	if math.IsNaN(targetWeight) || math.IsInf(targetWeight, 0) || targetWeight < 0 || targetWeight > 1 {
		return SignalEvent{}, fmt.Errorf("market: SignalEvent(%s) 的 target_weight 必须是 [0,1] 内的有限值，得到 %v", symbol, targetWeight)
	}
	return SignalEvent{
		symbol:       symbol,
		tsUTCms:      tsUTCms,
		visibleAt:    visibleAt,
		targetWeight: targetWeight,
		reason:       reason,
		sequence:     sequence,
	}, nil
}

// Symbol 是标的代码。
func (e SignalEvent) Symbol() string { return e.symbol }

// VisibleAt 是信号的可见时间。
func (e SignalEvent) VisibleAt() time.Time { return e.visibleAt }

// TargetWeight 是目标权重（[0,1]）。
func (e SignalEvent) TargetWeight() float64 { return e.targetWeight }

// Reason 是信号来源说明（可空；不得被当作可执行载荷）。
func (e SignalEvent) Reason() string { return e.reason }

// EventType 返回 EventTypeSignal。
func (e SignalEvent) EventType() EventType { return EventTypeSignal }

// EventTimestampUTCms 返回事件时间。
func (e SignalEvent) EventTimestampUTCms() int64 { return e.tsUTCms }

// Sequence 返回序号。
func (e SignalEvent) Sequence() uint64 { return e.sequence }

// Validate 复检不变量。
func (e SignalEvent) Validate() error {
	_, err := NewSignalEvent(e.symbol, e.tsUTCms, e.visibleAt, e.targetWeight, e.reason, e.sequence)
	return err
}

// OrderEvent 是订单事件：执行面收到的指令。
//
// `decision_id` 必填（V-01.P2）：没有决策引用的订单无法归因、无法复盘，
// 事后也没法回答「这单是谁为什么下的」。限额价格用 Optional 表达——
// 市价单是**没有**限额价，不是限额价 0。
type OrderEvent struct {
	orderID    string
	decisionID string
	symbol     string
	side       cdom.Direction
	quantity   float64
	limitPrice Optional[float64]
	tsUTCms    int64
	visibleAt  time.Time
	sequence   uint64
}

// NewOrderEvent 构造订单事件。
func NewOrderEvent(orderID, decisionID, symbol string, side cdom.Direction, quantity float64, limitPrice Optional[float64], tsUTCms int64, visibleAt time.Time, sequence uint64) (OrderEvent, error) {
	if orderID == "" {
		return OrderEvent{}, fmt.Errorf("market: OrderEvent 缺少 order_id")
	}
	if decisionID == "" {
		return OrderEvent{}, fmt.Errorf("market: OrderEvent(%s) 缺少 decision_id（无决策引用的订单不得存在）", orderID)
	}
	if symbol == "" {
		return OrderEvent{}, fmt.Errorf("market: OrderEvent(%s) 缺少 symbol", orderID)
	}
	if !validDirection(side) {
		return OrderEvent{}, fmt.Errorf("market: OrderEvent(%s) 的 side 非法：%q", orderID, side)
	}
	if math.IsNaN(quantity) || math.IsInf(quantity, 0) || quantity <= 0 {
		return OrderEvent{}, fmt.Errorf("market: OrderEvent(%s) 的 quantity 必须是有限正数，得到 %v", orderID, quantity)
	}
	if price, ok := limitPrice.Get(); ok {
		if math.IsNaN(price) || math.IsInf(price, 0) || price <= 0 {
			return OrderEvent{}, fmt.Errorf("market: OrderEvent(%s) 的 limit_price 必须是有限正数，得到 %v", orderID, price)
		}
	}
	if tsUTCms <= 0 {
		return OrderEvent{}, fmt.Errorf("market: OrderEvent(%s) 的 timestamp_utc_ms 必须为正，得到 %d", orderID, tsUTCms)
	}
	if visibleAt.IsZero() {
		return OrderEvent{}, fmt.Errorf("market: OrderEvent(%s) 缺少 visible_at", orderID)
	}
	return OrderEvent{
		orderID:    orderID,
		decisionID: decisionID,
		symbol:     symbol,
		side:       side,
		quantity:   quantity,
		limitPrice: limitPrice,
		tsUTCms:    tsUTCms,
		visibleAt:  visibleAt,
		sequence:   sequence,
	}, nil
}

// OrderID 是订单号。
func (e OrderEvent) OrderID() string { return e.orderID }

// DecisionID 是决策引用（必填）。
func (e OrderEvent) DecisionID() string { return e.decisionID }

// Symbol 是标的代码。
func (e OrderEvent) Symbol() string { return e.symbol }

// Side 是买卖方向。
func (e OrderEvent) Side() cdom.Direction { return e.side }

// Quantity 是委托数量（单位：股）。
func (e OrderEvent) Quantity() float64 { return e.quantity }

// LimitPrice 是限额价；市价单为 Missing。
func (e OrderEvent) LimitPrice() Optional[float64] { return e.limitPrice }

// VisibleAt 是该订单的可见时间。
func (e OrderEvent) VisibleAt() time.Time { return e.visibleAt }

// EventType 返回 EventTypeOrder。
func (e OrderEvent) EventType() EventType { return EventTypeOrder }

// EventTimestampUTCms 返回事件时间。
func (e OrderEvent) EventTimestampUTCms() int64 { return e.tsUTCms }

// Sequence 返回序号。
func (e OrderEvent) Sequence() uint64 { return e.sequence }

// Validate 复检不变量。
func (e OrderEvent) Validate() error {
	_, err := NewOrderEvent(e.orderID, e.decisionID, e.symbol, e.side, e.quantity, e.limitPrice, e.tsUTCms, e.visibleAt, e.sequence)
	return err
}

// FillEvent 是成交事件：执行面的回报。`decision_id` 沿订单链传递，必填。
type FillEvent struct {
	orderID    string
	decisionID string
	symbol     string
	side       cdom.Direction
	quantity   float64
	price      float64
	fee        float64
	tsUTCms    int64
	visibleAt  time.Time
	sequence   uint64
}

// NewFillEvent 构造成交事件。price 必须为正，fee 必须非负（费用为负说明口径错）。
func NewFillEvent(orderID, decisionID, symbol string, side cdom.Direction, quantity, price, fee float64, tsUTCms int64, visibleAt time.Time, sequence uint64) (FillEvent, error) {
	if orderID == "" {
		return FillEvent{}, fmt.Errorf("market: FillEvent 缺少 order_id")
	}
	if decisionID == "" {
		return FillEvent{}, fmt.Errorf("market: FillEvent(%s) 缺少 decision_id（成交必须能回溯到决策）", orderID)
	}
	if symbol == "" {
		return FillEvent{}, fmt.Errorf("market: FillEvent(%s) 缺少 symbol", orderID)
	}
	if !validDirection(side) {
		return FillEvent{}, fmt.Errorf("market: FillEvent(%s) 的 side 非法：%q", orderID, side)
	}
	if math.IsNaN(quantity) || math.IsInf(quantity, 0) || quantity <= 0 {
		return FillEvent{}, fmt.Errorf("market: FillEvent(%s) 的 quantity 必须是有限正数，得到 %v", orderID, quantity)
	}
	if math.IsNaN(price) || math.IsInf(price, 0) || price <= 0 {
		return FillEvent{}, fmt.Errorf("market: FillEvent(%s) 的 price 必须是有限正数，得到 %v", orderID, price)
	}
	if math.IsNaN(fee) || math.IsInf(fee, 0) || fee < 0 {
		return FillEvent{}, fmt.Errorf("market: FillEvent(%s) 的 fee 必须是有限非负数，得到 %v", orderID, fee)
	}
	if tsUTCms <= 0 {
		return FillEvent{}, fmt.Errorf("market: FillEvent(%s) 的 timestamp_utc_ms 必须为正，得到 %d", orderID, tsUTCms)
	}
	if visibleAt.IsZero() {
		return FillEvent{}, fmt.Errorf("market: FillEvent(%s) 缺少 visible_at", orderID)
	}
	return FillEvent{
		orderID:    orderID,
		decisionID: decisionID,
		symbol:     symbol,
		side:       side,
		quantity:   quantity,
		price:      price,
		fee:        fee,
		tsUTCms:    tsUTCms,
		visibleAt:  visibleAt,
		sequence:   sequence,
	}, nil
}

// OrderID 是订单号。
func (e FillEvent) OrderID() string { return e.orderID }

// DecisionID 是决策引用（必填）。
func (e FillEvent) DecisionID() string { return e.decisionID }

// Symbol 是标的代码。
func (e FillEvent) Symbol() string { return e.symbol }

// Side 是成交方向。
func (e FillEvent) Side() cdom.Direction { return e.side }

// Quantity 是成交数量（单位：股）。
func (e FillEvent) Quantity() float64 { return e.quantity }

// Price 是成交价。
func (e FillEvent) Price() float64 { return e.price }

// Fee 是费用（佣金 + 印花税 + 过户费，非负）。
func (e FillEvent) Fee() float64 { return e.fee }

// VisibleAt 是成交的可见时间（成交回报到达时刻）。
func (e FillEvent) VisibleAt() time.Time { return e.visibleAt }

// EventType 返回 EventTypeFill。
func (e FillEvent) EventType() EventType { return EventTypeFill }

// EventTimestampUTCms 返回事件时间。
func (e FillEvent) EventTimestampUTCms() int64 { return e.tsUTCms }

// Sequence 返回序号。
func (e FillEvent) Sequence() uint64 { return e.sequence }

// Validate 复检不变量。
func (e FillEvent) Validate() error {
	_, err := NewFillEvent(e.orderID, e.decisionID, e.symbol, e.side, e.quantity, e.price, e.fee, e.tsUTCms, e.visibleAt, e.sequence)
	return err
}
