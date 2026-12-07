package portfolio

// decision.go 是调仓决策的纯形状（V3 M1 设计 §2.3）。
//
// 三态边界在这里落地：
//   - 决策级失败只用 `failure_reason` 承载，且**失败决策不得带可执行腿**
//     （`orders` 必须为空）——只允许「整笔成立」或「整笔不成立」；
//   - 排序责任在 core：`Validate` 只断言 `orders` 已按 symbol 升序、
//     `rejected` 已按 leg_index 升序。契约层不再排一次（两份排序 = 第二权威）。

import (
	"fmt"
	"strings"
	"time"
)

// hex32Len 是 32 位小写 hex（decision_id）的长度。
const hex32Len = 32

// LegSide 是订单腿方向（冻结词表）。
type LegSide string

// 订单腿方向取值。
const (
	// LegSideBuy：买入腿。
	LegSideBuy LegSide = "buy"
	// LegSideSell：卖出腿。
	LegSideSell LegSide = "sell"
)

// Valid 报告订单腿方向是否在冻结词表内。
func (s LegSide) Valid() bool {
	return s == LegSideBuy || s == LegSideSell
}

// LegReasonCode 是逐标的的调仓原因（冻结词表）。
type LegReasonCode string

// 调仓原因取值。
const (
	// LegReasonOpen：新开仓。
	LegReasonOpen LegReasonCode = "open"
	// LegReasonIncrease：加仓。
	LegReasonIncrease LegReasonCode = "increase"
	// LegReasonReduce：减仓。
	LegReasonReduce LegReasonCode = "reduce"
	// LegReasonClose：清仓。
	LegReasonClose LegReasonCode = "close"
	// LegReasonHoldInBand：落在缓冲带内，不调仓。
	LegReasonHoldInBand LegReasonCode = "hold_in_band"
	// LegReasonExcludedNotInUniverse：不在股票池内。
	LegReasonExcludedNotInUniverse LegReasonCode = "excluded_not_in_universe"
	// LegReasonExcludedNoPrice：无当日可用价格。
	LegReasonExcludedNoPrice LegReasonCode = "excluded_no_price"
	// LegReasonExcludedRank：被排序规则淘汰。
	LegReasonExcludedRank LegReasonCode = "excluded_rank"
)

// Valid 报告调仓原因是否在冻结词表内。
func (c LegReasonCode) Valid() bool {
	switch c {
	case LegReasonOpen, LegReasonIncrease, LegReasonReduce, LegReasonClose,
		LegReasonHoldInBand, LegReasonExcludedNotInUniverse,
		LegReasonExcludedNoPrice, LegReasonExcludedRank:
		return true
	default:
		return false
	}
}

// FailureReason 是决策级失败原因（冻结词表；`""` = 成功）。
//
// 换手超限、权重和超限这类失败**只能**用本字段承载：`reasons` 的枚举里没有
// 对应项，不得自造新枚举值。
type FailureReason string

// 决策级失败原因取值。
const (
	// FailureReasonNone：决策成立。
	FailureReasonNone FailureReason = ""
	// FailureReasonMissingPolicy：policy 读不回或哈希不符。
	FailureReasonMissingPolicy FailureReason = "missing_policy"
	// FailureReasonMissingDefinition：definition_hash 缺失。
	FailureReasonMissingDefinition FailureReason = "missing_definition"
	// FailureReasonEmptyTarget：规则选不出任何标的。
	FailureReasonEmptyTarget FailureReason = "empty_target"
	// FailureReasonWeightSumExceedsOne：Σ 目标权重 > 1。
	FailureReasonWeightSumExceedsOne FailureReason = "weight_sum_exceeds_one"
	// FailureReasonNoPrice：过滤后无可执行腿。
	FailureReasonNoPrice FailureReason = "no_price"
	// FailureReasonTurnoverExceeded：预期换手超过上限（整笔不执行）。
	FailureReasonTurnoverExceeded FailureReason = "turnover_exceeded"
	// FailureReasonUniverseEmpty：股票池解析为空集。
	FailureReasonUniverseEmpty FailureReason = "universe_empty"
)

// Valid 报告失败原因是否在冻结词表内（`""` 合法 = 决策成立）。
func (f FailureReason) Valid() bool {
	switch f {
	case FailureReasonNone, FailureReasonMissingPolicy, FailureReasonMissingDefinition,
		FailureReasonEmptyTarget, FailureReasonWeightSumExceedsOne, FailureReasonNoPrice,
		FailureReasonTurnoverExceeded, FailureReasonUniverseEmpty:
		return true
	default:
		return false
	}
}

// OrderLeg 是一条订单腿（权重增量，不是股数）。
type OrderLeg struct {
	// Symbol 是标的代码（非空）。
	Symbol string `json:"symbol"`
	// Side 是买卖方向。
	Side LegSide `json:"side"`
	// DeltaWeight 是 to_weight − 当前权重，∈ [-1,1]。
	DeltaWeight float64 `json:"delta_weight"`
	// ToWeight 是目标权重，∈ [0,1]。
	ToWeight float64 `json:"to_weight"`
}

// LegReason 是逐标的的调仓原因（每标的必有一条）。
type LegReason struct {
	// Symbol 是标的代码（非空）。
	Symbol string `json:"symbol"`
	// Reason 是调仓原因。
	Reason LegReasonCode `json:"reason"`
}

// RiskRejection 是一条被风控拒绝/裁剪的腿（`gate` 取 `GateOrderSteps()` 的既有 Gate 值）。
type RiskRejection struct {
	// LegIndex 指向 orders 的下标。
	LegIndex int `json:"leg_index"`
	// Gate 是风控闸门名。
	Gate string `json:"gate"`
	// Reason 是拒绝原因。
	Reason string `json:"reason"`
}

// RebalanceDecision 是「目标组合 → 可执行腿」的决策形状。
//
// `content_hash` 是派生字段（不入自身 canonical），本包允许为空。
type RebalanceDecision struct {
	// DecisionID 是 32 位小写 hex（16 字节密码学随机 → hex，复用 core 既有口径）。
	DecisionID string `json:"decision_id"`
	// RunID 是归属 run（非空）。
	RunID string `json:"run_id"`
	// DefinitionHash 是策略聚合身份（64 位小写 hex；缺失即失败）。
	DefinitionHash string `json:"definition_hash"`
	// PolicyHash 是组合策略身份（= PortfolioPolicy.content_hash）。
	PolicyHash string `json:"policy_hash"`
	// AsOf 是决策时点（RFC3339 UTC，`Z` 结尾）。
	AsOf string `json:"as_of"`
	// FromPortfolioHash 是当前组合身份。
	FromPortfolioHash string `json:"from_portfolio_hash"`
	// TargetPortfolioHash 是目标组合身份。
	TargetPortfolioHash string `json:"target_portfolio_hash"`
	// Orders 是可执行腿（已按 symbol 升序；失败决策必须为空）。
	Orders []OrderLeg `json:"orders"`
	// Reasons 是逐标的调仓原因（symbol 唯一）。
	Reasons []LegReason `json:"reasons"`
	// Rejected 是风控回写（按 leg_index 升序）。
	Rejected []RiskRejection `json:"rejected"`
	// EstCost 是预期成本占名义额比例（≥ 0）。
	EstCost float64 `json:"est_cost"`
	// EstTurnover 是预期换手（占总资产，≥ 0）。
	EstTurnover float64 `json:"est_turnover"`
	// FailureReason 是决策级失败原因（`""` = 成功）。
	FailureReason FailureReason `json:"failure_reason"`
	// ContentHash 是派生字段（可空，非空时必须是 64 位小写 hex）。
	ContentHash string `json:"content_hash"`
}

// Validate 校验身份、排序、枚举与「失败决策不得带可执行腿」。
//
// 排序只**断言**不执行：core 负责排好序再交上来，本包不提供第二份排序实现。
func (d RebalanceDecision) Validate() error {
	if strings.TrimSpace(d.DecisionID) == "" {
		return fmt.Errorf("decision_id 缺失（必须是 32 位小写 hex）")
	}
	if !isLowerHex(d.DecisionID, hex32Len) {
		return fmt.Errorf("decision_id=%q 不是 32 位小写 hex", d.DecisionID)
	}
	if strings.TrimSpace(d.RunID) == "" {
		return fmt.Errorf("run_id 必填且不能是空白")
	}
	if err := validateHex64("definition_hash", d.DefinitionHash); err != nil {
		return err
	}
	if err := validateHex64("policy_hash", d.PolicyHash); err != nil {
		return err
	}
	if err := validateRFC3339UTC("as_of", d.AsOf); err != nil {
		return err
	}
	if err := validateHex64("from_portfolio_hash", d.FromPortfolioHash); err != nil {
		return err
	}
	if err := validateHex64("target_portfolio_hash", d.TargetPortfolioHash); err != nil {
		return err
	}
	if err := validateOrders(d.Orders); err != nil {
		return err
	}
	if err := validateReasons(d.Reasons); err != nil {
		return err
	}
	if err := validateRejections(d.Rejected); err != nil {
		return err
	}
	if err := validateFinite("est_cost", d.EstCost); err != nil {
		return err
	}
	if d.EstCost < 0 {
		return fmt.Errorf("est_cost 必须 ≥ 0，得到 %v", d.EstCost)
	}
	if err := validateFinite("est_turnover", d.EstTurnover); err != nil {
		return err
	}
	if d.EstTurnover < 0 {
		return fmt.Errorf("est_turnover 必须 ≥ 0，得到 %v", d.EstTurnover)
	}
	if !d.FailureReason.Valid() {
		return fmt.Errorf("failure_reason=%q 不在冻结词表（\"\" / missing_policy / missing_definition / empty_target / weight_sum_exceeds_one / no_price / turnover_exceeded / universe_empty）", d.FailureReason)
	}
	if d.FailureReason != FailureReasonNone && len(d.Orders) > 0 {
		return fmt.Errorf("failure_reason=%q 时 orders 必须为空，得到 %d 条腿（失败决策不得带可执行腿）",
			d.FailureReason, len(d.Orders))
	}
	if d.ContentHash != "" {
		if err := validateHex64("content_hash", d.ContentHash); err != nil {
			return err
		}
	}
	return nil
}

// validateOrders 断言订单腿已按 symbol 升序且无重复，并校验逐腿取值域。
func validateOrders(orders []OrderLeg) error {
	for i, leg := range orders {
		if strings.TrimSpace(leg.Symbol) == "" {
			return fmt.Errorf("orders[%d].symbol 必填且不能是空白", i)
		}
		if i > 0 && leg.Symbol <= orders[i-1].Symbol {
			return fmt.Errorf("orders 必须按 symbol 升序且无重复：orders[%d].symbol=%q 不大于 orders[%d].symbol=%q",
				i, leg.Symbol, i-1, orders[i-1].Symbol)
		}
		if !leg.Side.Valid() {
			return fmt.Errorf("orders[%d].side=%q 不在冻结词表（buy / sell）", i, leg.Side)
		}
		if err := validateFinite(fmt.Sprintf("orders[%d].delta_weight", i), leg.DeltaWeight); err != nil {
			return err
		}
		if leg.DeltaWeight < -1 || leg.DeltaWeight > 1 {
			return fmt.Errorf("orders[%d].delta_weight 必须在 [-1,1]，得到 %v", i, leg.DeltaWeight)
		}
		if err := validateFinite(fmt.Sprintf("orders[%d].to_weight", i), leg.ToWeight); err != nil {
			return err
		}
		if leg.ToWeight < 0 || leg.ToWeight > 1 {
			return fmt.Errorf("orders[%d].to_weight 必须在 [0,1]，得到 %v", i, leg.ToWeight)
		}
	}
	return nil
}

// validateReasons 断言 symbol 唯一且原因在冻结词表内。
func validateReasons(reasons []LegReason) error {
	seen := make(map[string]struct{}, len(reasons))
	for i, reason := range reasons {
		if strings.TrimSpace(reason.Symbol) == "" {
			return fmt.Errorf("reasons[%d].symbol 必填且不能是空白", i)
		}
		if _, dup := seen[reason.Symbol]; dup {
			return fmt.Errorf("reasons 重复出现 symbol=%q（每标的只能有一条原因）", reason.Symbol)
		}
		seen[reason.Symbol] = struct{}{}
		if !reason.Reason.Valid() {
			return fmt.Errorf("reasons[%d].reason=%q 不在冻结词表（open / increase / reduce / close / hold_in_band / excluded_not_in_universe / excluded_no_price / excluded_rank）",
				i, reason.Reason)
		}
	}
	return nil
}

// validateRejections 断言风控回写按 leg_index 升序（同一腿被多道闸门拒绝时同值合法）。
func validateRejections(rejected []RiskRejection) error {
	for i, rejection := range rejected {
		if rejection.LegIndex < 0 {
			return fmt.Errorf("rejected[%d].leg_index 必须 ≥ 0，得到 %d", i, rejection.LegIndex)
		}
		if i > 0 && rejection.LegIndex < rejected[i-1].LegIndex {
			return fmt.Errorf("rejected 必须按 leg_index 升序：rejected[%d].leg_index=%d 小于 rejected[%d].leg_index=%d",
				i, rejection.LegIndex, i-1, rejected[i-1].LegIndex)
		}
		if strings.TrimSpace(rejection.Gate) == "" {
			return fmt.Errorf("rejected[%d].gate 必填且不能是空白", i)
		}
		if strings.TrimSpace(rejection.Reason) == "" {
			return fmt.Errorf("rejected[%d].reason 必填且不能是空白", i)
		}
	}
	return nil
}

// validateRFC3339UTC 校验 `as_of`：能被 RFC3339 解析，且时区必须是 UTC（`Z` 结尾）。
func validateRFC3339UTC(field, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s 缺失（要求 RFC3339 UTC，Z 结尾）", field)
	}
	if _, err := time.Parse(time.RFC3339, value); err != nil {
		return fmt.Errorf("%s=%q 不是 RFC3339 时间戳：%v", field, value, err)
	}
	if !strings.HasSuffix(value, "Z") {
		return fmt.Errorf("%s=%q 不是 UTC（必须 Z 结尾，拒本地时区与非零偏移）", field, value)
	}
	return nil
}

// validateHex64 校验 64 位小写 hex 字段。
func validateHex64(field, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s 缺失（必须是 64 位小写 hex）", field)
	}
	if !isLowerHex(value, 64) {
		return fmt.Errorf("%s=%q 不是 64 位小写 hex", field, value)
	}
	return nil
}

// isLowerHex 报告 s 是否恰好 n 位 [0-9a-f]。
func isLowerHex(s string, n int) bool {
	if len(s) != n {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}
