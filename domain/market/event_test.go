package market

import (
	"testing"
	"time"

	cdom "github.com/ruoxizhnya/tellurion-contracts/domain"
)

// TestStandardEvent 钉住「一套词汇」与三条构造不变量：
// 类型词表只有四个；订单/成交必须带 decision_id；同时间戳由 sequence 定序。
func TestStandardEvent(t *testing.T) {
	wantTypes := []EventType{EventTypeMarket, EventTypeSignal, EventTypeOrder, EventTypeFill}
	if len(knownEventTypes) != len(wantTypes) {
		t.Fatalf("事件类型词表有 %d 项，期望 4 项（ADR-044 D2 只允许一套词汇）", len(knownEventTypes))
	}
	for _, want := range wantTypes {
		if !want.Valid() {
			t.Fatalf("事件类型 %q 不在词表内", want)
		}
	}
	if EventType("standard_market").Valid() {
		t.Fatal("不得存在 StandardMarketEvent 式的第二套命名")
	}

	ts := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC).UnixMilli()
	visibleAt := time.Date(2026, 11, 30, 15, 0, 0, 0, AsiaShanghai)
	bar, err := NewMarketBar(validFields())
	if err != nil {
		t.Fatalf("构造 bar 失败: %v", err)
	}
	marketEv, err := NewMarketEvent(bar, 7)
	if err != nil {
		t.Fatalf("NewMarketEvent 报错: %v", err)
	}
	var events []Event = []Event{marketEv}
	if events[0].EventType() != EventTypeMarket || events[0].Sequence() != 7 ||
		events[0].EventTimestampUTCms() != bar.TimestampUTCms() {
		t.Fatalf("MarketEvent 公共面不符: %+v", events[0])
	}
	if err := events[0].Validate(); err != nil {
		t.Fatalf("MarketEvent.Validate 报错: %v", err)
	}

	if _, err := NewOrderEvent("o1", "", "600000.SH", cdom.DirectionLong, 100, Missing[float64](), ts, visibleAt, 1); err == nil {
		t.Fatal("缺 decision_id 的订单必须拒绝构造")
	}
	if _, err := NewFillEvent("o1", "", "600000.SH", cdom.DirectionLong, 100, 10, 5, ts, visibleAt, 1); err == nil {
		t.Fatal("缺 decision_id 的成交必须拒绝构造")
	}
	if _, err := NewOrderEvent("o1", "d1", "600000.SH", cdom.DirectionLong, 100, Missing[float64](), ts, visibleAt, 1); err != nil {
		t.Fatalf("合法订单被拒: %v", err)
	}
	if _, err := NewFillEvent("o1", "d1", "600000.SH", cdom.DirectionLong, 100, 10, -1, ts, visibleAt, 1); err == nil {
		t.Fatal("费用为负必须拒绝（口径错）")
	}
	if _, err := NewSignalEvent("600000.SH", ts, visibleAt, 1.5, "momentum", 1); err == nil {
		t.Fatal("权重超 1 的信号必须拒绝")
	}
	if _, err := NewSignalEvent("600000.SH", ts, time.Time{}, 0.5, "momentum", 1); err == nil {
		t.Fatal("缺 visible_at 的信号必须拒绝")
	}
}

// TestEventAccessors 覆盖四类事件的全部访问器与复检路径：
// 事件是内核与执行面之间唯一的传递形状，访问器错一个字段就是一笔错单。
func TestEventAccessors(t *testing.T) {
	ts := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC).UnixMilli()
	visibleAt := time.Date(2026, 11, 30, 15, 0, 0, 0, AsiaShanghai)

	sig, err := NewSignalEvent("600000.SH", ts, visibleAt, 0.4, "momentum", 3)
	if err != nil {
		t.Fatalf("NewSignalEvent 报错: %v", err)
	}
	if sig.Symbol() != "600000.SH" || sig.TargetWeight() != 0.4 || sig.Reason() != "momentum" ||
		sig.EventType() != EventTypeSignal || sig.Sequence() != 3 || sig.EventTimestampUTCms() != ts ||
		!sig.VisibleAt().Equal(visibleAt) {
		t.Fatalf("SignalEvent 访问器不符: %+v", sig)
	}
	if err := sig.Validate(); err != nil {
		t.Fatalf("SignalEvent.Validate 报错: %v", err)
	}

	order, err := NewOrderEvent("o-1", "d-1", "600000.SH", cdom.DirectionLong, 100, Some(10.5), ts, visibleAt, 4)
	if err != nil {
		t.Fatalf("NewOrderEvent 报错: %v", err)
	}
	if order.OrderID() != "o-1" || order.DecisionID() != "d-1" || order.Side() != cdom.DirectionLong ||
		order.Quantity() != 100 || order.EventType() != EventTypeOrder || order.Sequence() != 4 {
		t.Fatalf("OrderEvent 访问器不符: %+v", order)
	}
	if price, ok := order.LimitPrice().Get(); !ok || price != 10.5 {
		t.Fatalf("限价单的 limit_price 应存在，得到 (%v,%v)", price, ok)
	}
	if err := order.Validate(); err != nil {
		t.Fatalf("OrderEvent.Validate 报错: %v", err)
	}
	marketOrder, err := NewOrderEvent("o-2", "d-1", "600000.SH", cdom.DirectionClose, 100, Missing[float64](), ts, visibleAt, 5)
	if err != nil {
		t.Fatalf("市价单应可构造: %v", err)
	}
	if marketOrder.LimitPrice().Present() {
		t.Fatal("市价单的 limit_price 必须是缺失，不是 0")
	}

	fill, err := NewFillEvent("o-1", "d-1", "600000.SH", cdom.DirectionLong, 100, 10.5, 5.25, ts, visibleAt, 6)
	if err != nil {
		t.Fatalf("NewFillEvent 报错: %v", err)
	}
	if fill.OrderID() != "o-1" || fill.DecisionID() != "d-1" || fill.Symbol() != "600000.SH" ||
		fill.Side() != cdom.DirectionLong || fill.Quantity() != 100 || fill.Price() != 10.5 ||
		fill.Fee() != 5.25 || fill.EventType() != EventTypeFill || fill.Sequence() != 6 ||
		!fill.VisibleAt().Equal(visibleAt) || fill.EventTimestampUTCms() != ts {
		t.Fatalf("FillEvent 访问器不符: %+v", fill)
	}
	if err := fill.Validate(); err != nil {
		t.Fatalf("FillEvent.Validate 报错: %v", err)
	}

	// 复检路径必须真的复检：绕过构造器直接拼出的零值事件必须被判非法。
	if err := (SignalEvent{}).Validate(); err == nil {
		t.Fatal("零值 SignalEvent 必须复检失败")
	}
	if err := (OrderEvent{}).Validate(); err == nil {
		t.Fatal("零值 OrderEvent 必须复检失败")
	}
	if err := (FillEvent{}).Validate(); err == nil {
		t.Fatal("零值 FillEvent 必须复检失败")
	}
	if err := (MarketEvent{}).Validate(); err == nil {
		t.Fatal("零值 MarketEvent 必须复检失败")
	}
	if validDirection(cdom.Direction("sideways")) {
		t.Fatal("非词表方向必须判非法")
	}

	bar2, err := NewMarketBar(validFields())
	if err != nil {
		t.Fatalf("构造 bar 失败: %v", err)
	}
	mev, err := NewMarketEvent(bar2, 9)
	if err != nil {
		t.Fatalf("NewMarketEvent 报错: %v", err)
	}
	if mev.Bar().Symbol() != bar2.Symbol() || EventTypeMarket.String() != "market" {
		t.Fatal("MarketEvent.Bar / EventType.String 不符")
	}
	if order.Symbol() != "600000.SH" || !order.VisibleAt().Equal(visibleAt) || order.EventTimestampUTCms() != ts {
		t.Fatal("OrderEvent 的 symbol/visible_at/timestamp 访问器不符")
	}
}
