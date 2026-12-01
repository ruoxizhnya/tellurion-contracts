package risk

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
)

// parameter_bounds 规则族的 params 形状（V-33.P2 / ADR-046 D1）。
//
// 为什么形状住在契约仓：core 的裁剪器与 risk 服务的参数校验必须解码出**同一个**
// 边界。各写一份 struct 的后果是「risk 认为合法、core 认为越界」，而这类分歧
// 只有等到某次真实下单被裁掉才会被发现。
//
// 解码是**严格**的（DisallowUnknownFields）：未知键 fail-closed，不忽略。
// 忽略一个拼错的键等于让那一条边界静默失效 —— 这是本族最危险的失效方式。

// ParameterBounds 是硬参数边界规则的内容。
//
// 权重类字段一律是**无杠杆组合内**的比例（0,1]；杠杆上限单独给出
// （1 = 不放大）。止损是相对成本价的跌幅比例（0.05 = 亏 5% 止损）。
type ParameterBounds struct {
	// MaxPositionWeight 单票权重上限，(0,1]。
	MaxPositionWeight float64 `json:"max_position_weight"`
	// MaxLeverage 组合杠杆上限，>= 1（1 = 不允许杠杆）。
	MaxLeverage float64 `json:"max_leverage"`
	// StopLossMin / StopLossMax 止损比例的允许区间，[0,1)，min <= max。
	StopLossMin float64 `json:"stop_loss_min"`
	StopLossMax float64 `json:"stop_loss_max"`
	// IndustryExposureCap 单行业暴露上限，(0,1]。
	IndustryExposureCap float64 `json:"industry_exposure_cap"`
	// StyleExposureCap 单风格暴露上限，(0,1]。
	StyleExposureCap float64 `json:"style_exposure_cap"`
	// DailyTurnoverCap 是日换手上限（相对组合净值）。
	//
	// **AD-10 裁决（CONTRACTS-REQ-02，v0.17.0）：三态 + fail-closed，禁止 0 = 「不限」。**
	//   - nil = **未配置** ⇒ 消费方必须**拒跑**（`Validate` 返回 `ErrInvalidParams`）；
	//     未配置 ≠ 不限，把它读成「不限」等于把换手风控悄悄关掉；
	//   - > 0 = 生效上限；
	//   - `0` / 负数 / NaN / Inf = **非法值**（不是「不限」，也不是「未配置」）。
	DailyTurnoverCap *float64 `json:"daily_turnover_cap,omitempty"`
	// BoundsVersion 是边界版本号；改边界 = 新版本，不得原地改。
	BoundsVersion string `json:"bounds_version"`

	// 以下是**熔断阈值**（I-V36.P2 / ADR-046 D5）：承载在 `parameter_bounds` 内的
	// 可选字段，**不新增第四族**（新增族会让旧读者在 `Hash` 的未知类型分支 fail-closed）。
	//
	// 三态语义（指针是必要的，缺省不能退化成 0）：
	//   - 缺键 / `null` ⇒ 未登记（`nil`）：消费方必须套用**保守默认并告警**
	//     （V-36.P2 的「阈值缺失→默认保守并告警」）。契约刻意**不**在这里写默认常数值——
	//     默认多松多紧属消费侧策略；契约只负责让「未登记」可判定（`MissingCircuitThresholds`）。
	//   - 显式给值 ⇒ 必须落在合法域内。`0` **不是**「关闭这道闸」的写法：比例阈值的
	//     0 等于「一有亏损就熔断」，语义与「不启用」正好相反，故一律拒收；
	//     真想停用某个维度就不要登记该键，让默认路径与告警说话。

	// MaxDrawdownLimit 最大回撤熔断阈值，(0,1]；口径 = core `pkg/backtest/metrics`
	// 的最大回撤（ADR-048 D1/D2：risk 不重算净值）。
	MaxDrawdownLimit *float64 `json:"max_drawdown_limit,omitempty"`
	// DailyLossLimit 单日亏损熔断阈值，(0,1]；口径 = 组合状态机按相邻两日权益算出的当日亏损。
	DailyLossLimit *float64 `json:"daily_loss_limit,omitempty"`
	// ConsecutiveLossLimit 连续亏损笔数阈值，>= 1。
	ConsecutiveLossLimit *int `json:"consecutive_loss_limit,omitempty"`

	// ParticipationCap 是单笔可占**当日成交量**的比例，即流动性门（I-V34）的上限来源，
	// 取值 `(0,1]`（0.1 = 单笔不得超过当日成交量的 10%）。
	//
	// 三态（v0.22.0，AD-10 同一纪律）：
	//   - nil（缺键 / `null`）= **未登记**：流动性门**不在适用集**，消费方不得启用它，
	//     也不得读成「参与率无限」；这是「本部署没声明这道门」，不是「配置缺失」。
	//   - `(0,1]` = 生效上限；
	//   - 显式 `0` / 负数 / NaN / Inf / `> 1` = **非法值**（0 不是「不限」，写它一律拒）。
	//
	// 与 `daily_turnover_cap` 的区别（**不可互相顶替**）：换手占的是自己的净值，
	// 参与率占的是市场成交量，量纲不同；拿换手上限当参与率上限就是凭空造上限。
	ParticipationCap *float64 `json:"participation_cap,omitempty"`
}

// circuitThresholdKeys 是熔断阈值键的**冻结顺序**（`MissingCircuitThresholds` 的输出序）。
// 顺序固定是为了让告警文本可对拍：同一份边界必须永远报同一串键名。
var circuitThresholdKeys = []string{
	"max_drawdown_limit",
	"daily_loss_limit",
	"consecutive_loss_limit",
}

// MissingCircuitThresholds 返回**未登记**的熔断阈值键名（按冻结顺序）；全部登记时返回 nil。
//
// 纯函数（ADR-0004）。消费方用它落实「阈值缺失→默认保守并告警」：既不能把 nil 当 0
// 用（那会把熔断关掉），也不能静默补默认值不留痕（那样审计看不出这份边界缺过什么）。
func (b ParameterBounds) MissingCircuitThresholds() []string {
	var missing []string
	if b.MaxDrawdownLimit == nil {
		missing = append(missing, circuitThresholdKeys[0])
	}
	if b.DailyLossLimit == nil {
		missing = append(missing, circuitThresholdKeys[1])
	}
	if b.ConsecutiveLossLimit == nil {
		missing = append(missing, circuitThresholdKeys[2])
	}
	return missing
}

// Validate 校验边界自身是否自洽（E-V33-4 的 golden 判据之一）。
func (b ParameterBounds) Validate() error {
	if b.BoundsVersion == "" {
		return fmt.Errorf("%w: parameter_bounds 缺少 bounds_version（改边界必须升版本）", ErrInvalidParams)
	}
	for name, v := range map[string]float64{
		"max_position_weight":   b.MaxPositionWeight,
		"industry_exposure_cap": b.IndustryExposureCap,
		"style_exposure_cap":    b.StyleExposureCap,
	} {
		if math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 || v > 1 {
			return fmt.Errorf("%w: parameter_bounds.%s 必须是 (0,1] 内的有限值，得到 %v", ErrInvalidParams, name, v)
		}
	}
	if math.IsNaN(b.MaxLeverage) || math.IsInf(b.MaxLeverage, 0) || b.MaxLeverage < 1 {
		return fmt.Errorf("%w: parameter_bounds.max_leverage 必须 >= 1，得到 %v", ErrInvalidParams, b.MaxLeverage)
	}
	for name, v := range map[string]float64{"stop_loss_min": b.StopLossMin, "stop_loss_max": b.StopLossMax} {
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v >= 1 {
			return fmt.Errorf("%w: parameter_bounds.%s 必须在 [0,1) 内，得到 %v", ErrInvalidParams, name, v)
		}
	}
	if b.StopLossMin > b.StopLossMax {
		return fmt.Errorf("%w: parameter_bounds.stop_loss_min(%v) 大于 stop_loss_max(%v)",
			ErrInvalidParams, b.StopLossMin, b.StopLossMax)
	}
	// AD-10：未配置（nil）必须 fail-closed —— 拒跑，不得当成「不限」。
	if b.DailyTurnoverCap == nil {
		return fmt.Errorf("%w: parameter_bounds.daily_turnover_cap 未配置（nil）：换手风控不得当成「不限」，必须显式给出 > 0 的上限", ErrInvalidParams)
	}
	if math.IsNaN(*b.DailyTurnoverCap) || math.IsInf(*b.DailyTurnoverCap, 0) || *b.DailyTurnoverCap <= 0 {
		return fmt.Errorf("%w: parameter_bounds.daily_turnover_cap 必须为正有限值，得到 %v", ErrInvalidParams, *b.DailyTurnoverCap)
	}
	for _, c := range []struct {
		name string
		v    *float64
	}{
		{"max_drawdown_limit", b.MaxDrawdownLimit},
		{"daily_loss_limit", b.DailyLossLimit},
	} {
		if c.v == nil {
			continue // 未登记 ⇒ 消费方按保守默认并告警，不在这里拍常数。
		}
		if math.IsNaN(*c.v) || math.IsInf(*c.v, 0) || *c.v <= 0 || *c.v > 1 {
			return fmt.Errorf("%w: parameter_bounds.%s 必须是 (0,1] 内的有限值（未登记请省略该键，不要写 0），得到 %v",
				ErrInvalidParams, c.name, *c.v)
		}
	}
	if b.ConsecutiveLossLimit != nil && *b.ConsecutiveLossLimit < 1 {
		return fmt.Errorf("%w: parameter_bounds.consecutive_loss_limit 必须 >= 1（未登记请省略该键），得到 %d",
			ErrInvalidParams, *b.ConsecutiveLossLimit)
	}
	// 参与率上限（v0.22.0）：nil = 未登记（流动性门不在适用集，不是「无限」），
	// 显式值必须落在 (0,1]；0 不是「不限」，是非法值。
	if b.ParticipationCap != nil {
		if math.IsNaN(*b.ParticipationCap) || math.IsInf(*b.ParticipationCap, 0) ||
			*b.ParticipationCap <= 0 || *b.ParticipationCap > 1 {
			return fmt.Errorf("%w: parameter_bounds.participation_cap 必须是 (0,1] 内的有限值（未登记请省略该键，不要写 0），得到 %v",
				ErrInvalidParams, *b.ParticipationCap)
		}
	}
	return nil
}

// ParseParameterBounds 严格解码 parameter_bounds 的 params。
//
// 未知键 / 缺必填键 / 非对象 / 尾部多余内容一律报错（fail-closed）。
func ParseParameterBounds(raw json.RawMessage) (ParameterBounds, error) {
	var bounds ParameterBounds
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&bounds); err != nil {
		return ParameterBounds{}, fmt.Errorf("%w: parameter_bounds params 解码失败: %v", ErrInvalidParams, err)
	}
	if dec.More() {
		return ParameterBounds{}, fmt.Errorf("%w: parameter_bounds params 有尾部多余内容", ErrInvalidParams)
	}
	if err := bounds.Validate(); err != nil {
		return ParameterBounds{}, err
	}
	return bounds, nil
}
