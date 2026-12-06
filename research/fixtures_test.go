package research

import (
	"strings"
	"testing"

	contracts "github.com/ruoxizhnya/tellurion-contracts/engine"
	"github.com/ruoxizhnya/tellurion-contracts/run"
)

// 测试夹具：刻意让可排序数组以非升序出现，证明 canonical 会排序；
// 不可排序数组（asset_scope / stopping_rules）保持声明顺序，作为语义锁。
// 数字刻意用不同书写（0.00030 vs 0.0003、50_000_000）证明十进制归一。

func setContentHash(t *testing.T, hash func() (string, error), set func(string)) {
	t.Helper()
	h, err := hash()
	if err != nil {
		t.Fatalf("派生 hash 失败：%v", err)
	}
	set(h)
}

func mustScalarString(t *testing.T, v string) Scalar {
	t.Helper()
	s, err := NewStringScalar(v)
	if err != nil {
		t.Fatalf("NewStringScalar(%q)：%v", v, err)
	}
	return s
}

func mustScalarNumber(t *testing.T, v float64) Scalar {
	t.Helper()
	s, err := NewNumberScalar(v)
	if err != nil {
		t.Fatalf("NewNumberScalar(%v)：%v", v, err)
	}
	return s
}

func validResearchSpec(t *testing.T) ResearchSpec {
	t.Helper()
	s := ResearchSpec{
		ResearchID:            "e-v44-2-momentum",
		Version:               VersionV1,
		Owner:                 "research-desk",
		InvestmentQuestion:    "Does 10-day momentum survive next-open execution costs?",
		EconomicHypothesis:    "Short-horizon trend persistence under slow information diffusion.",
		CounterHypotheses:     []string{"regime_shift_explains_returns", "mean_reversion_works"},
		AssetScope:            []string{"a_share"},
		AccountScope:          "research-only paper portfolio",
		Benchmark:             "csi300",
		PredictionHorizonDays: 10,
		HoldingHorizonDays:    10,
		CapacityBudget:        50_000_000,
		RiskBudget:            0.02,
		ForbiddenScope:        []string{"xtp", "live_trading"},
		DataRights:            "research license, no redistribution",
		DecisionRights:        "research committee",
		ApprovalPolicy:        "two-person review before any promotion attempt",
		RegistrationMode:      RegistrationRetrospectiveReplay,
		EvidenceEligibility:   EvidenceResearchOnly,
	}
	setContentHash(t, s.Hash, func(h string) { s.ContentHash = h })
	return s
}

func validUniverseSpec(t *testing.T) UniverseSpec {
	t.Helper()
	members := []UniverseMember{
		{
			Symbol: "600000.SH", InclusionReason: "survivor with complete bars",
			SourceRef: "fixture:e-v44-2#600000.SH", ListedOn: "1999-11-10",
		},
		{
			Symbol: "000001.SZ", InclusionReason: "survivor with complete bars",
			SourceRef: "fixture:e-v44-2#000001.SZ", ListedOn: "1991-04-03",
		},
		{
			Symbol: "000002.SZ", InclusionReason: "delisted inside the replay window",
			SourceRef: "fixture:e-v44-2#000002.SZ", ListedOn: "1991-01-29", DelistedOn: ptr("2002-06-14"),
		},
	}
	u := UniverseSpec{
		UniverseID:          "e-v44-2-universe",
		Version:             VersionV1,
		MembershipRule:      MembershipExplicitSymbols,
		EffectiveStart:      "2025-01-02",
		EffectiveEnd:        "2026-11-13",
		Symbols:             []string{"600000.SH", "000001.SZ", "000002.SZ"},
		ListingAgeRule:      "at least 120 trading days before a fold starts",
		SuspensionRule:      "use last tradable close; never forward-fill a suspended bar",
		STRule:              "exclude ST names at the fold start",
		LiquidityRule:       "20-day median turnover >= 10m CNY",
		PriceRule:           "exclude limit-up/limit-down fills",
		DelistingRule:       "force exit on the last tradable day",
		CorporateActionRule: "adjust prices with the core corporate-action ledger",
		Members:             members,
		PITAssertion:        PITNotAsserted,
		RegistrationMode:    RegistrationRetrospectiveReplay,
		EvidenceEligibility: EvidenceResearchOnly,
	}
	setContentHash(t, u.Hash, func(h string) { u.ContentHash = h })
	return u
}

func validLabelSpec(t *testing.T) LabelSpec {
	t.Helper()
	l := LabelSpec{
		LabelID:               "wfa-eval-v1",
		Version:               VersionV1,
		LabelType:             LabelRuleStrategyEvaluation,
		ReturnDefinitionRef:   "ashare-metric-v1",
		MetricCaliberRef:      "core.walkforward.metric_caliber/v1",
		PrimaryMetrics:        []string{"overall_pass", "avg_test_sharpe", "avg_test_return"},
		BenchmarkRef:          ptr("csi300-v1"),
		PredictionHorizonDays: 10,
		HoldingHorizonDays:    10,
		SignalTime:            contracts.FillTimingSameClose,
		ExecutionTime:         contracts.FillTimingNextOpen,
		LabelWindow:           LabelWindowTrainTestFold,
		SuspensionPolicy:      "mark suspended days as not tradable",
		DelistingPolicy:       "force exit on the last tradable day",
		TradabilityPolicy:     "exclude limit-up/limit-down fills",
		CostTreatment:         "commission_rate=0.0003, slippage_rate=0.001",
		OverlapPolicy:         "no training labels in M0; fold-level evaluation only",
		RegistrationMode:      RegistrationRetrospectiveReplay,
		EvidenceEligibility:   EvidenceResearchOnly,
	}
	setContentHash(t, l.Hash, func(h string) { l.ContentHash = h })
	return l
}

func validBaseRunSpec(t *testing.T) BaseRunSpec {
	t.Helper()
	return BaseRunSpec{
		Strategy: "momentum",
		StrategyParams: map[string]Scalar{
			"lookback_days": mustScalarNumber(t, 10),
			"top_n":         mustScalarNumber(t, 5),
			"rebalance":     mustScalarString(t, "daily"),
		},
		StartDate:      "2025-01-02",
		EndDate:        "2026-11-13",
		InitialCapital: 1_000_000,
		CommissionRate: 0.0003,
		SlippageRate:   0.001,
		FillTiming:     contracts.FillTimingNextOpen,
		Seed:           7,
	}
}

func validProtocol(t *testing.T) ResearchProtocol {
	t.Helper()
	research := validResearchSpec(t)
	universe := validUniverseSpec(t)
	label := validLabelSpec(t)
	p := ResearchProtocol{
		ProtocolID: "replay-e-v44-2",
		Version:    VersionV1,
		ResearchRef: SpecRef{
			ID: research.ResearchID, Version: research.Version, ContentHash: research.ContentHash,
		},
		SnapshotRef: SnapshotRef{
			DatasetIdentity: "tellurion-data:bars:ashare",
			DataVersion:     ptr("2026-11-13"),
			Source:          "tellurion-data:fixture:e-v44-2@2026-11-13",
		},
		UniverseRef: SpecRef{
			ID: universe.UniverseID, Version: universe.Version, ContentHash: universe.ContentHash,
		},
		LabelRef: SpecRef{
			ID: label.LabelID, Version: label.Version, ContentHash: label.ContentHash,
		},
		BaselineRef: ptr("legacy-e-v44-2/v1"),
		BaseRunSpec: validBaseRunSpec(t),
		WFAPlan: WFAPlan{
			TrainDays: 90, TestDays: 90, StepDays: 90, MinTrainDays: 90,
		},
		PurgeEmbargo: run.PurgeEmbargoSpec{PurgeDays: 2, EmbargoDays: 2},
		ParameterSpace: map[string]Scalar{
			"lookback_days": mustScalarNumber(t, 10),
			"top_n":         mustScalarNumber(t, 5),
			"rebalance":     mustScalarString(t, "daily"),
		},
		TrialBudget: TrialBudget{
			MaxTrials:    12,
			CountingRule: CountingRuleAttempts,
		},
		PrimaryMetric:             string(MetricOverallPass),
		SecondaryMetrics:          []string{"avg_test_return", "avg_test_sharpe", "avg_degradation"},
		RiskConstraints:           "max 2% daily loss; no leverage",
		CostModelRef:              "core.fees.ashare/v1",
		ExecutionAssumptions:      "next_open fills with 0.1% slippage; no partial fills",
		RandomSeeds:               []int64{11, 7},
		StoppingRules:             []string{"trial_budget_exhausted", "daily_loss_limit_hit"},
		PassFailInconclusiveRules: "passed only when locked+valid+nonzero OOS fills+overall_pass; missing lock/data or zero fills => inconclusive",
		RegistrationMode:          RegistrationRetrospectiveReplay,
		EvidenceEligibility:       EvidenceResearchOnly,
		FrozenAt:                  "2026-12-06T15:30:00Z",
	}
	setContentHash(t, p.Hash, func(h string) { p.ContentHash = h })
	return p
}

func validProtocolRef(t *testing.T) ProtocolRef {
	t.Helper()
	return ProtocolRef{
		ProtocolID:  "replay-e-v44-2",
		Version:     VersionV1,
		ContentHash: strings.Repeat("e", 64),
	}
}

func validResearchContext(t *testing.T) ResearchContext {
	t.Helper()
	return ResearchContext{
		ProtocolRef:         validProtocolRef(t),
		TrialID:             strings.Repeat("1", 32),
		RegistrationMode:    RegistrationRetrospectiveReplay,
		EvidenceEligibility: EvidenceResearchOnly,
	}
}

func ptr(s string) *string { return &s }
