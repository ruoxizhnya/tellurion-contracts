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
	// DailyTurnoverCap 日换手上限（相对组合净值），> 0。
	DailyTurnoverCap float64 `json:"daily_turnover_cap"`
	// BoundsVersion 是边界版本号；改边界 = 新版本，不得原地改。
	BoundsVersion string `json:"bounds_version"`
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
	if math.IsNaN(b.DailyTurnoverCap) || math.IsInf(b.DailyTurnoverCap, 0) || b.DailyTurnoverCap <= 0 {
		return fmt.Errorf("%w: parameter_bounds.daily_turnover_cap 必须为正有限值，得到 %v", ErrInvalidParams, b.DailyTurnoverCap)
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
