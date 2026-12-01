package contracts

// 回测请求的结构校验（AD-3 / AD-4，CONTRACTS-REQ-02，v0.17.0）。
//
// 本仓定义「什么是一份合法的回测请求」，消费方只把错误映射成 400；
// 「0 ⇒ 取默认」这类兜底不再允许存在。

import (
	"fmt"
	"math"
)

// Validate 校验回测请求的必填字段与三态字段。
//
// AD-3：`initial_capital` **必填**且必须 > 0 —— 未填（Go 零值 0）与显式 0 都拒，
// 不再有「不填就 1e6」的默认。
// AD-4：`risk_free_rate` 为 nil = 未提供（引擎按默认口径）；显式 0 = 0%（合法）；
// 负数 / NaN / Inf / >= 1 非法。
func (r BacktestRequest) Validate() error {
	if !positiveFiniteFloat(r.InitialCapital) {
		return fmt.Errorf("initial_capital 必填且必须为正有限值（未填与 0 都拒，不再默认 1e6），得到 %v", r.InitialCapital)
	}
	if r.RiskFreeRate != nil {
		v := *r.RiskFreeRate
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v >= 1 {
			return fmt.Errorf("risk_free_rate 必须是 [0,1) 内的有限值（0 合法；未提供请省略或传 null），得到 %v", v)
		}
	}
	return nil
}

func positiveFiniteFloat(v float64) bool {
	return v > 0 && !math.IsNaN(v) && !math.IsInf(v, 0)
}
