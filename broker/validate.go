package broker

// 下单 / 回报的结构校验（AD-1 / AD-2，CONTRACTS-REQ-02，v0.17.0）。
//
// 刻意放在契约仓：本仓定义「什么是一张合法的单 / 一份合法的回报」，
// 消费方（core / 网关）只负责把错误映射成 400，不各自重写一套判据 ——
// 否则「限价单缺价」这类规则会在两边跑偏。

import (
	"fmt"
	"math"
)

// Validate 校验下单请求的字段自洽。
//
// AD-1 交叉校验：
//   - 限价单：`limit_price` 必须给出且 > 0（缺价 400）；
//   - 市价单：`limit_price` 必须为 nil（带价也 400 —— 静默忽略会让人以为有价格保护）。
func (r OrderRequest) Validate() error {
	if !r.Side.Valid() {
		return fmt.Errorf("side %q 不在冻结词表内", r.Side)
	}
	if !r.OrderType.Valid() {
		return fmt.Errorf("order_type %q 不在冻结词表内", r.OrderType)
	}
	if r.Quantity <= 0 {
		return fmt.Errorf("quantity 必须是正整数，得到 %d", r.Quantity)
	}
	switch r.OrderType {
	case OrderLimit:
		if r.LimitPrice == nil {
			return fmt.Errorf("限价单必须给出 limit_price（市价单才允许缺价）")
		}
		if !positiveFinite(*r.LimitPrice) {
			return fmt.Errorf("限价单 limit_price 必须是有限正数，得到 %v", *r.LimitPrice)
		}
	case OrderMarket:
		if r.LimitPrice != nil {
			return fmt.Errorf("市价单不得带 limit_price（静默忽略会让人以为有价格保护），得到 %v", *r.LimitPrice)
		}
	}
	if r.ArrivalPrice != nil && !positiveFinite(*r.ArrivalPrice) {
		return fmt.Errorf("arrival_price 非 nil 时必须是有限正数，得到 %v", *r.ArrivalPrice)
	}
	return nil
}

// Validate 校验回报的状态与成交价是否自洽。
//
// AD-2 交叉校验：`avg_fill_price` 只在 `partially_filled` / `filled` 出现且 > 0；
// 其余状态必须是 nil（未成交不得写 0 —— 那会被下游当成成本价）。
func (s OrderState) Validate() error {
	if !s.Status.Valid() {
		return fmt.Errorf("status %q 不在冻结词表内", s.Status)
	}
	switch s.Status {
	case OrderPartiallyFilled, OrderFilled:
		if s.AvgFillPrice == nil {
			return fmt.Errorf("状态 %q 必须带 avg_fill_price（未成交才允许为 nil）", s.Status)
		}
		if !positiveFinite(*s.AvgFillPrice) {
			return fmt.Errorf("avg_fill_price 必须是有限正数，得到 %v", *s.AvgFillPrice)
		}
	default:
		if s.AvgFillPrice != nil {
			return fmt.Errorf("状态 %q 不得带 avg_fill_price（未成交不是均价 0），得到 %v", s.Status, *s.AvgFillPrice)
		}
	}
	if s.ArrivalPrice != nil && !positiveFinite(*s.ArrivalPrice) {
		return fmt.Errorf("arrival_price 非 nil 时必须是有限正数，得到 %v", *s.ArrivalPrice)
	}
	return nil
}

func positiveFinite(v float64) bool {
	return v > 0 && !math.IsNaN(v) && !math.IsInf(v, 0)
}
