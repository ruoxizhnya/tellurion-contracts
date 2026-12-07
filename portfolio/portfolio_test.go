package portfolio

import (
	"strings"
	"testing"
)

// hexOf 造一个 n 位小写 hex 夹具（只用于形状测试）。
func hexOf(c byte, n int) string { return strings.Repeat(string(c), n) }

func validPolicy() PortfolioPolicy {
	sectorCap := 0.3
	volTarget := 0.18
	return PortfolioPolicy{
		PolicyID:        "equal-weight-m1",
		Version:         "v1",
		WeightRule:      WeightRuleEqual,
		ScoreTransform:  ScoreTransformNone,
		MaxPositions:    50,
		MinCashRatio:    0.05,
		MaxSingleWeight: 0.2,
		TopN:            5,
		MaxTopNWeight:   0.6,
		SectorCap:       &sectorCap,
		VolTarget:       &volTarget,
		BufferBand:      0.002,
		MaxTurnover:     0.3,
		CostAware:       true,
		Fallback:        FallbackHoldCash,
	}
}

func validDecision() RebalanceDecision {
	return RebalanceDecision{
		DecisionID:          hexOf('1', 32),
		RunID:               "run-2026-12-07",
		DefinitionHash:      hexOf('2', 64),
		PolicyHash:          hexOf('3', 64),
		AsOf:                "2026-12-07T09:30:00Z",
		FromPortfolioHash:   hexOf('4', 64),
		TargetPortfolioHash: hexOf('5', 64),
		Orders: []OrderLeg{
			{Symbol: "000001.SZ", Side: LegSideBuy, DeltaWeight: 0.1, ToWeight: 0.1},
			{Symbol: "600000.SH", Side: LegSideSell, DeltaWeight: -0.05, ToWeight: 0},
		},
		Reasons: []LegReason{
			{Symbol: "000001.SZ", Reason: LegReasonOpen},
			{Symbol: "600000.SH", Reason: LegReasonClose},
		},
		Rejected:      []RiskRejection{{LegIndex: 0, Gate: "price_limit", Reason: "limit_up"}},
		EstCost:       0.0003,
		EstTurnover:   0.15,
		FailureReason: FailureReasonNone,
	}
}

func TestPortfolioPolicyValidate(t *testing.T) {
	if err := validPolicy().Validate(); err != nil {
		t.Fatalf("基线必须合法：%v", err)
	}

	cases := []struct {
		name    string
		mutate  func(*PortfolioPolicy)
		wantSub string
	}{
		{"空 policy_id", func(p *PortfolioPolicy) { p.PolicyID = " " }, "policy_id"},
		{"version 非 v1", func(p *PortfolioPolicy) { p.Version = "v2" }, "version"},
		{"weight_rule 未知", func(p *PortfolioPolicy) { p.WeightRule = "inverse_vol" }, "weight_rule"},
		{"score_transform 未知", func(p *PortfolioPolicy) { p.ScoreTransform = "sigmoid" }, "score_transform"},
		{"fallback 未知", func(p *PortfolioPolicy) { p.Fallback = "hold_nothing" }, "fallback"},
		{"equal 配 rank", func(p *PortfolioPolicy) { p.ScoreTransform = ScoreTransformRank }, "score_transform"},
		{"max_positions 负数", func(p *PortfolioPolicy) { p.MaxPositions = -1 }, "max_positions"},
		{"min_cash_ratio > 1", func(p *PortfolioPolicy) { p.MinCashRatio = 1.01 }, "min_cash_ratio"},
		{"max_single_weight = 0", func(p *PortfolioPolicy) { p.MaxSingleWeight = 0 }, "max_single_weight"},
		{"top_n 负数", func(p *PortfolioPolicy) { p.TopN = -1 }, "top_n"},
		{"top_n>0 但 max_top_n_weight = 0", func(p *PortfolioPolicy) { p.MaxTopNWeight = 0 }, "max_top_n_weight"},
		{"top_n=0 但 max_top_n_weight 非 0", func(p *PortfolioPolicy) { p.TopN = 0 }, "max_top_n_weight"},
		{"sector_cap 超 1", func(p *PortfolioPolicy) { cap := 1.5; p.SectorCap = &cap }, "sector_cap"},
		{"vol_target 为 0", func(p *PortfolioPolicy) { v := 0.0; p.VolTarget = &v }, "vol_target"},
		{"buffer_band 负数", func(p *PortfolioPolicy) { p.BufferBand = -0.001 }, "buffer_band"},
		{"max_turnover 超 1", func(p *PortfolioPolicy) { p.MaxTurnover = 1.5 }, "max_turnover"},
		{"content_hash 非 hex", func(p *PortfolioPolicy) { p.ContentHash = "xyz" }, "content_hash"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			policy := validPolicy()
			tc.mutate(&policy)
			err := policy.Validate()
			if err == nil {
				t.Fatalf("%s 必须拒", tc.name)
			}
			if !strings.Contains(err.Error(), tc.wantSub) {
				t.Errorf("错误信息必须能定位字段 %q：%v", tc.wantSub, err)
			}
		})
	}

	// 可空字段：nil = 不设；top_n=0 与 max_top_n_weight=0 成对表示不设。
	open := validPolicy()
	open.SectorCap = nil
	open.VolTarget = nil
	open.TopN = 0
	open.MaxTopNWeight = 0
	open.MaxPositions = 0
	open.ContentHash = ""
	if err := open.Validate(); err != nil {
		t.Errorf("nil 可空字段 / 0=不限 / 空 content_hash 必须合法：%v", err)
	}

	// 非等权规则可以带分数变换。
	score := validPolicy()
	score.WeightRule = WeightRuleScoreProportional
	score.ScoreTransform = ScoreTransformZScore
	if err := score.Validate(); err != nil {
		t.Errorf("score_proportional + zscore 必须合法：%v", err)
	}
}

func TestRebalanceDecisionValidate(t *testing.T) {
	if err := validDecision().Validate(); err != nil {
		t.Fatalf("基线必须合法：%v", err)
	}

	cases := []struct {
		name    string
		mutate  func(*RebalanceDecision)
		wantSub string
	}{
		{"decision_id 非 32 hex", func(d *RebalanceDecision) { d.DecisionID = hexOf('1', 31) }, "decision_id"},
		{"decision_id 大写", func(d *RebalanceDecision) { d.DecisionID = strings.ToUpper(hexOf('a', 32)) }, "decision_id"},
		{"run_id 空", func(d *RebalanceDecision) { d.RunID = "" }, "run_id"},
		{"definition_hash 空", func(d *RebalanceDecision) { d.DefinitionHash = "" }, "definition_hash"},
		{"policy_hash 非 hex", func(d *RebalanceDecision) { d.PolicyHash = "policy" }, "policy_hash"},
		{"as_of 非 RFC3339", func(d *RebalanceDecision) { d.AsOf = "2026/12/07 09:30" }, "as_of"},
		{"as_of 非 UTC", func(d *RebalanceDecision) { d.AsOf = "2026-12-07T09:30:00+08:00" }, "as_of"},
		{"from_portfolio_hash 空", func(d *RebalanceDecision) { d.FromPortfolioHash = "" }, "from_portfolio_hash"},
		{"target_portfolio_hash 空", func(d *RebalanceDecision) { d.TargetPortfolioHash = "" }, "target_portfolio_hash"},
		{"orders 未排序", func(d *RebalanceDecision) {
			d.Orders = []OrderLeg{
				{Symbol: "600000.SH", Side: LegSideBuy, DeltaWeight: 0.1, ToWeight: 0.1},
				{Symbol: "000001.SZ", Side: LegSideBuy, DeltaWeight: 0.1, ToWeight: 0.1},
			}
		}, "orders"},
		{"orders 重复 symbol", func(d *RebalanceDecision) {
			d.Orders = []OrderLeg{
				{Symbol: "000001.SZ", Side: LegSideBuy, DeltaWeight: 0.1, ToWeight: 0.1},
				{Symbol: "000001.SZ", Side: LegSideBuy, DeltaWeight: 0.1, ToWeight: 0.1},
			}
		}, "orders"},
		{"orders side 未知", func(d *RebalanceDecision) { d.Orders[0].Side = "short" }, "side"},
		{"orders delta 越界", func(d *RebalanceDecision) { d.Orders[0].DeltaWeight = 1.2 }, "delta_weight"},
		{"orders to_weight 越界", func(d *RebalanceDecision) { d.Orders[0].ToWeight = 1.2 }, "to_weight"},
		{"reasons 重复 symbol", func(d *RebalanceDecision) { d.Reasons[1].Symbol = d.Reasons[0].Symbol }, "reasons"},
		{"reasons 枚举未知", func(d *RebalanceDecision) { d.Reasons[0].Reason = "rebalance" }, "reason"},
		{"rejected 未按 leg_index 升序", func(d *RebalanceDecision) {
			d.Rejected = []RiskRejection{{LegIndex: 1, Gate: "a", Reason: "b"}, {LegIndex: 0, Gate: "a", Reason: "b"}}
		}, "rejected"},
		{"est_cost 负数", func(d *RebalanceDecision) { d.EstCost = -0.1 }, "est_cost"},
		{"est_turnover 负数", func(d *RebalanceDecision) { d.EstTurnover = -0.1 }, "est_turnover"},
		{"failure_reason 未知", func(d *RebalanceDecision) { d.FailureReason = "model_broken" }, "failure_reason"},
		{"content_hash 非 hex", func(d *RebalanceDecision) { d.ContentHash = "deadbeef" }, "content_hash"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			decision := validDecision()
			tc.mutate(&decision)
			err := decision.Validate()
			if err == nil {
				t.Fatalf("%s 必须拒", tc.name)
			}
			if !strings.Contains(err.Error(), tc.wantSub) {
				t.Errorf("错误信息必须能定位字段 %q：%v", tc.wantSub, err)
			}
		})
	}

	// 失败决策的合法形态：orders 空 + reasons 逐标的写明。
	failed := validDecision()
	failed.Orders = nil
	failed.FailureReason = FailureReasonTurnoverExceeded
	failed.Reasons = []LegReason{
		{Symbol: "000001.SZ", Reason: LegReasonHoldInBand},
		{Symbol: "600000.SH", Reason: LegReasonHoldInBand},
	}
	if err := failed.Validate(); err != nil {
		t.Errorf("失败决策 orders 为空必须合法：%v", err)
	}
}

// 失败决策不得带可执行腿：只允许「整笔成立」或「整笔不成立」。
func TestRebalanceFailedDecisionHasNoOrders(t *testing.T) {
	for _, reason := range []FailureReason{
		FailureReasonMissingPolicy,
		FailureReasonMissingDefinition,
		FailureReasonEmptyTarget,
		FailureReasonWeightSumExceedsOne,
		FailureReasonNoPrice,
		FailureReasonTurnoverExceeded,
		FailureReasonUniverseEmpty,
	} {
		decision := validDecision()
		decision.FailureReason = reason
		if len(decision.Orders) == 0 {
			t.Fatalf("夹具应带 orders")
		}
		err := decision.Validate()
		if err == nil {
			t.Errorf("failure_reason=%q + orders 非空必须拒", reason)
			continue
		}
		if !strings.Contains(err.Error(), "orders") {
			t.Errorf("错误必须点名 orders：%v", err)
		}

		decision.Orders = nil
		if err := decision.Validate(); err != nil {
			t.Errorf("failure_reason=%q 且 orders 为空必须合法：%v", reason, err)
		}
	}
}

func TestEnumVocabularies(t *testing.T) {
	weightRules := map[WeightRule]bool{
		WeightRuleEqual: true, WeightRuleScoreProportional: true, WeightRuleRiskBudget: true,
		WeightRule("inverse_vol"): false, WeightRule(""): false,
	}
	for v, want := range weightRules {
		if got := v.Valid(); got != want {
			t.Errorf("WeightRule(%q).Valid() = %v，期望 %v", v, got, want)
		}
	}
	transforms := map[ScoreTransform]bool{
		ScoreTransformNone: true, ScoreTransformRank: true, ScoreTransformZScore: true,
		ScoreTransform("sigmoid"): false, ScoreTransform(""): false,
	}
	for v, want := range transforms {
		if got := v.Valid(); got != want {
			t.Errorf("ScoreTransform(%q).Valid() = %v，期望 %v", v, got, want)
		}
	}
	fallbacks := map[FallbackMode]bool{
		FallbackHoldCash: true, FallbackHoldCurrent: true, FallbackEqualWeight: true,
		FallbackMode("hold_nothing"): false, FallbackMode(""): false,
	}
	for v, want := range fallbacks {
		if got := v.Valid(); got != want {
			t.Errorf("FallbackMode(%q).Valid() = %v，期望 %v", v, got, want)
		}
	}
	sides := map[LegSide]bool{
		LegSideBuy: true, LegSideSell: true, LegSide("short"): false, LegSide(""): false,
	}
	for v, want := range sides {
		if got := v.Valid(); got != want {
			t.Errorf("LegSide(%q).Valid() = %v，期望 %v", v, got, want)
		}
	}
	reasonCodes := map[LegReasonCode]bool{
		LegReasonOpen: true, LegReasonIncrease: true, LegReasonReduce: true, LegReasonClose: true,
		LegReasonHoldInBand:                true,
		LegReasonExcludedNotInUniverse:     true,
		LegReasonExcludedNoPrice:           true,
		LegReasonExcludedRank:              true,
		LegReasonCode("turnover_exceeded"): false,
		LegReasonCode(""):                  false,
	}
	for v, want := range reasonCodes {
		if got := v.Valid(); got != want {
			t.Errorf("LegReasonCode(%q).Valid() = %v，期望 %v", v, got, want)
		}
	}
	failureReasons := map[FailureReason]bool{
		FailureReasonNone: true, FailureReasonMissingPolicy: true, FailureReasonMissingDefinition: true,
		FailureReasonEmptyTarget: true, FailureReasonWeightSumExceedsOne: true, FailureReasonNoPrice: true,
		FailureReasonTurnoverExceeded: true, FailureReasonUniverseEmpty: true,
		FailureReason("environment_failed"): false,
	}
	for v, want := range failureReasons {
		if got := v.Valid(); got != want {
			t.Errorf("FailureReason(%q).Valid() = %v，期望 %v", v, got, want)
		}
	}
}
