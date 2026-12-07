package portfolio

// Package portfolio 只放 **V3 M1 组合与调仓的纯形状**（V3 M1 设计 §2.2 / §2.3）。
//
// 边界（ADR-053 D4 裁定的字面执行）：
//   - 本包**没有** `ContentHash()` / `PolicyHash()` / `RebalanceHash()` 之类的
//     派生方法：`policy_hash` / `rebalance_hash` / `portfolio_snapshot_hash` 的
//     字段集合、域标签与派生时机全部归 core；契约层只给形状与原语。
//   - 字节原语在 `canonical/`（唯一一份）。排序责任在 core：本包的 `Validate`
//     只**断言**已排序（两份排序逻辑 = 第二权威）。
//
// 本包不做权重计算、不读库、不排序、不碰风控结论。

import (
	"fmt"
	"math"
	"strings"
)

// schemaVersionV1 是 M1 唯一接受的 `version` 取值。
const schemaVersionV1 = "v1"

// WeightRule 是目标权重规则（冻结词表）。
type WeightRule string

// 权重规则取值。
const (
	// WeightRuleEqual：等权；不接受分数变换。
	WeightRuleEqual WeightRule = "equal"
	// WeightRuleScoreProportional：按调用方给定的分数向量按比例分配。
	WeightRuleScoreProportional WeightRule = "score_proportional"
	// WeightRuleRiskBudget：按风险预算分配。
	WeightRuleRiskBudget WeightRule = "risk_budget"
)

// Valid 报告权重规则是否在冻结词表内。
func (w WeightRule) Valid() bool {
	switch w {
	case WeightRuleEqual, WeightRuleScoreProportional, WeightRuleRiskBudget:
		return true
	default:
		return false
	}
}

// ScoreTransform 是分数变换（冻结词表）。
type ScoreTransform string

// 分数变换取值。
const (
	// ScoreTransformNone：不变换。
	ScoreTransformNone ScoreTransform = "none"
	// ScoreTransformRank：按秩变换。
	ScoreTransformRank ScoreTransform = "rank"
	// ScoreTransformZScore：按 z-score 变换。
	ScoreTransformZScore ScoreTransform = "zscore"
)

// Valid 报告分数变换是否在冻结词表内。
func (s ScoreTransform) Valid() bool {
	switch s {
	case ScoreTransformNone, ScoreTransformRank, ScoreTransformZScore:
		return true
	default:
		return false
	}
}

// FallbackMode 是约束不可行时的确定性兜底（冻结词表）。
type FallbackMode string

// 兜底取值。
const (
	// FallbackHoldCash：目标 = 全现金。
	FallbackHoldCash FallbackMode = "hold_cash"
	// FallbackHoldCurrent：目标 = 当前组合。
	FallbackHoldCurrent FallbackMode = "hold_current"
	// FallbackEqualWeight：目标 = 等权。
	FallbackEqualWeight FallbackMode = "equal_weight"
)

// Valid 报告兜底模式是否在冻结词表内。
func (f FallbackMode) Valid() bool {
	switch f {
	case FallbackHoldCash, FallbackHoldCurrent, FallbackEqualWeight:
		return true
	default:
		return false
	}
}

// PortfolioPolicy 是确定性组合策略的纯形状（M1 字段集，逐字冻结）。
//
// `content_hash` 是派生字段（不入自身 canonical），本包允许为空。
type PortfolioPolicy struct {
	// PolicyID 是稳定策略 ID（非空）。
	PolicyID string `json:"policy_id"`
	// Version 是策略版本；M1 只接受 "v1"。
	Version string `json:"version"`
	// WeightRule 是目标权重规则。
	WeightRule WeightRule `json:"weight_rule"`
	// ScoreTransform 是分数变换；WeightRule=equal 时必须为 none。
	ScoreTransform ScoreTransform `json:"score_transform"`
	// MaxPositions 是持仓数上限；0 = 不限。
	MaxPositions int `json:"max_positions"`
	// MinCashRatio 是现金占比下限，∈ [0,1]。
	MinCashRatio float64 `json:"min_cash_ratio"`
	// MaxSingleWeight 是单标的上限，∈ (0,1]。
	MaxSingleWeight float64 `json:"max_single_weight"`
	// TopN 是集中度约束的前 N；0 = 不限。
	TopN int `json:"top_n"`
	// MaxTopNWeight 是前 N 权重和上限；TopN=0 时必须为 0。
	MaxTopNWeight float64 `json:"max_top_n_weight"`
	// SectorCap 是单一板块总权重上限；nil = 不限。
	SectorCap *float64 `json:"sector_cap"`
	// VolTarget 是年化波动目标；nil = 不设。
	VolTarget *float64 `json:"vol_target"`
	// BufferBand 是调仓缓冲带（|Δw| < band 不调仓），≥ 0。
	BufferBand float64 `json:"buffer_band"`
	// MaxTurnover 是单次调仓名义额 / 总资产上限，∈ (0,1]。
	MaxTurnover float64 `json:"max_turnover"`
	// CostAware 报告构建期是否把预期成本计入排序。
	CostAware bool `json:"cost_aware"`
	// Fallback 是确定性兜底模式。
	Fallback FallbackMode `json:"fallback"`
	// ContentHash 是派生字段（可空，非空时必须是 64 位小写 hex）。
	ContentHash string `json:"content_hash"`
}

// Validate 校验形状与取值域（请求级拒绝会在进决策前就挡住这些值）。
func (p PortfolioPolicy) Validate() error {
	if strings.TrimSpace(p.PolicyID) == "" {
		return fmt.Errorf("policy_id 必填且不能是空白")
	}
	if p.Version != schemaVersionV1 {
		return fmt.Errorf("version=%q，M1 只接受 %q", p.Version, schemaVersionV1)
	}
	if !p.WeightRule.Valid() {
		return fmt.Errorf("weight_rule=%q 不在冻结词表（equal / score_proportional / risk_budget）", p.WeightRule)
	}
	if !p.ScoreTransform.Valid() {
		return fmt.Errorf("score_transform=%q 不在冻结词表（none / rank / zscore）", p.ScoreTransform)
	}
	if !p.Fallback.Valid() {
		return fmt.Errorf("fallback=%q 不在冻结词表（hold_cash / hold_current / equal_weight）", p.Fallback)
	}
	if p.WeightRule == WeightRuleEqual && p.ScoreTransform != ScoreTransformNone {
		return fmt.Errorf("weight_rule=equal 时 score_transform 必须为 none，得到 %q（等权不接受分数变换）", p.ScoreTransform)
	}
	if p.MaxPositions < 0 {
		return fmt.Errorf("max_positions 必须 ≥ 0，得到 %d", p.MaxPositions)
	}
	if err := validateFinite("min_cash_ratio", p.MinCashRatio); err != nil {
		return err
	}
	if p.MinCashRatio < 0 || p.MinCashRatio > 1 {
		return fmt.Errorf("min_cash_ratio 必须在 [0,1]，得到 %v", p.MinCashRatio)
	}
	if err := validateFinite("max_single_weight", p.MaxSingleWeight); err != nil {
		return err
	}
	if p.MaxSingleWeight <= 0 || p.MaxSingleWeight > 1 {
		return fmt.Errorf("max_single_weight 必须在 (0,1]，得到 %v", p.MaxSingleWeight)
	}
	if p.TopN < 0 {
		return fmt.Errorf("top_n 必须 ≥ 0，得到 %d", p.TopN)
	}
	if err := validateFinite("max_top_n_weight", p.MaxTopNWeight); err != nil {
		return err
	}
	if p.TopN > 0 {
		if p.MaxTopNWeight <= 0 || p.MaxTopNWeight > 1 {
			return fmt.Errorf("top_n=%d > 0 时 max_top_n_weight 必须在 (0,1]，得到 %v", p.TopN, p.MaxTopNWeight)
		}
	} else if p.MaxTopNWeight != 0 {
		return fmt.Errorf("top_n=0（不限）时 max_top_n_weight 必须为 0，得到 %v", p.MaxTopNWeight)
	}
	if p.SectorCap != nil {
		if err := validateFinite("sector_cap", *p.SectorCap); err != nil {
			return err
		}
		if *p.SectorCap <= 0 || *p.SectorCap > 1 {
			return fmt.Errorf("sector_cap 非 nil 时必须在 (0,1]，得到 %v", *p.SectorCap)
		}
	}
	if p.VolTarget != nil {
		if err := validateFinite("vol_target", *p.VolTarget); err != nil {
			return err
		}
		if *p.VolTarget <= 0 {
			return fmt.Errorf("vol_target 非 nil 时必须 > 0，得到 %v", *p.VolTarget)
		}
	}
	if err := validateFinite("buffer_band", p.BufferBand); err != nil {
		return err
	}
	if p.BufferBand < 0 {
		return fmt.Errorf("buffer_band 必须 ≥ 0，得到 %v", p.BufferBand)
	}
	if err := validateFinite("max_turnover", p.MaxTurnover); err != nil {
		return err
	}
	if p.MaxTurnover <= 0 || p.MaxTurnover > 1 {
		return fmt.Errorf("max_turnover 必须在 (0,1]，得到 %v", p.MaxTurnover)
	}
	if p.ContentHash != "" {
		if err := validateHex64("content_hash", p.ContentHash); err != nil {
			return err
		}
	}
	return nil
}

// validateFinite 拒绝 NaN / Inf（值不可表达即不可冻结）。
func validateFinite(field string, v float64) error {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return fmt.Errorf("%s 必须是有限数，得到 %v", field, v)
	}
	return nil
}
