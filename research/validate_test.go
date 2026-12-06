package research

import (
	"errors"
	"math"
	"testing"

	contracts "github.com/ruoxizhnya/tellurion-contracts/engine"
	"github.com/ruoxizhnya/tellurion-contracts/run"
)

// 语义验收：每个拒绝项都必须咬住正确的哨兵，证明调用方能按错误类型映射
// 400（unknown_enum / hash_mismatch / …），而不是靠匹配错误文本。
func TestResearchSpecValidation(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*ResearchSpec)
		want   error
	}{
		{"nil counter_hypotheses", func(s *ResearchSpec) { s.CounterHypotheses = nil }, ErrInvalidSpec},
		{"empty counter_hypotheses", func(s *ResearchSpec) { s.CounterHypotheses = []string{} }, ErrInvalidSpec},
		{"nil asset_scope", func(s *ResearchSpec) { s.AssetScope = nil }, ErrInvalidSpec},
		{"nil forbidden_scope", func(s *ResearchSpec) { s.ForbiddenScope = nil }, ErrInvalidSpec},
		{"duplicate counter hypothesis", func(s *ResearchSpec) { s.CounterHypotheses = []string{"a", "a"} }, ErrInvalidSpec},
		{"blank owner", func(s *ResearchSpec) { s.Owner = "   " }, ErrInvalidSpec},
		{"bad research_id", func(s *ResearchSpec) { s.ResearchID = "Bad_ID" }, ErrInvalidSpec},
		{"bad version", func(s *ResearchSpec) { s.Version = "v2" }, ErrInvalidVersion},
		{"bad registration_mode", func(s *ResearchSpec) { s.RegistrationMode = "frozen" }, ErrInvalidEnum},
		{"bad evidence_eligibility", func(s *ResearchSpec) { s.EvidenceEligibility = "champion_eligible" }, ErrInvalidEnum},
		{"zero prediction horizon", func(s *ResearchSpec) { s.PredictionHorizonDays = 0 }, ErrInvalidSpec},
		{"negative capacity budget", func(s *ResearchSpec) { s.CapacityBudget = -1 }, ErrInvalidSpec},
		{"NaN risk budget", func(s *ResearchSpec) { s.RiskBudget = math.NaN() }, ErrInvalidSpec},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := validResearchSpec(t)
			tc.mutate(&s)
			expectErrorIs(t, s.Validate(), tc.want)
		})
	}
}

func TestUniverseSpecValidation(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*UniverseSpec)
		want   error
	}{
		{"nil symbols", func(u *UniverseSpec) { u.Symbols = nil }, ErrInvalidSpec},
		{"empty symbols", func(u *UniverseSpec) { u.Symbols = []string{} }, ErrInvalidSpec},
		{"duplicate symbols", func(u *UniverseSpec) { u.Symbols = append(u.Symbols, u.Symbols[0]) }, ErrInvalidSpec},
		{"nil members", func(u *UniverseSpec) { u.Members = nil }, ErrInvalidSpec},
		{"member count mismatch", func(u *UniverseSpec) { u.Members = u.Members[:2] }, ErrInvalidSpec},
		{"member set mismatch", func(u *UniverseSpec) { u.Members[0].Symbol = "999999.SH" }, ErrInvalidSpec},
		{"delisted before listed", func(u *UniverseSpec) { u.Members[2].DelistedOn = ptr("1980-01-01") }, ErrInvalidSpec},
		{"empty delisted_on", func(u *UniverseSpec) { u.Members[0].DelistedOn = ptr("") }, ErrInvalidSpec},
		{"bad effective date", func(u *UniverseSpec) { u.EffectiveEnd = "2025-1-2" }, ErrInvalidSpec},
		{"reversed effective window", func(u *UniverseSpec) { u.EffectiveEnd = "2025-01-01" }, ErrInvalidSpec},
		{"bad membership_rule", func(u *UniverseSpec) { u.MembershipRule = "dynamic_screen" }, ErrInvalidEnum},
		{"pit asserted", func(u *UniverseSpec) { u.PITAssertion = "pit_eligible" }, ErrInvalidEnum},
		{"bad registration_mode", func(u *UniverseSpec) { u.RegistrationMode = "pre_registered" }, ErrInvalidEnum},
		{"blank suspension rule", func(u *UniverseSpec) { u.SuspensionRule = " " }, ErrInvalidSpec},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			u := validUniverseSpec(t)
			tc.mutate(&u)
			expectErrorIs(t, u.Validate(), tc.want)
		})
	}
}

func TestLabelSpecValidation(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*LabelSpec)
		want   error
	}{
		{"nil primary metrics", func(l *LabelSpec) { l.PrimaryMetrics = nil }, ErrInvalidSpec},
		{"empty primary metrics", func(l *LabelSpec) { l.PrimaryMetrics = []string{} }, ErrInvalidSpec},
		{"unknown primary metric", func(l *LabelSpec) { l.PrimaryMetrics = []string{"sharpe"} }, ErrInvalidEnum},
		{"unversioned return definition", func(l *LabelSpec) { l.ReturnDefinitionRef = "core.walkforward.metrics" }, ErrInvalidSpec},
		{"empty benchmark pointer", func(l *LabelSpec) { l.BenchmarkRef = ptr("") }, ErrInvalidSpec},
		{"bad signal time", func(l *LabelSpec) { l.SignalTime = "midday" }, ErrInvalidEnum},
		{"bad execution time", func(l *LabelSpec) { l.ExecutionTime = "close" }, ErrInvalidEnum},
		{"bad label window", func(l *LabelSpec) { l.LabelWindow = "full_sample" }, ErrInvalidEnum},
		{"bad label type", func(l *LabelSpec) { l.LabelType = "training_label" }, ErrInvalidEnum},
		{"bad registration_mode", func(l *LabelSpec) { l.RegistrationMode = "frozen" }, ErrInvalidEnum},
		{"zero holding horizon", func(l *LabelSpec) { l.HoldingHorizonDays = 0 }, ErrInvalidSpec},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			l := validLabelSpec(t)
			tc.mutate(&l)
			expectErrorIs(t, l.Validate(), tc.want)
		})
	}
}

func TestResearchProtocolValidation(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*ResearchProtocol)
		want   error
	}{
		{"bad protocol_id", func(p *ResearchProtocol) { p.ProtocolID = "Bad_ID" }, ErrInvalidSpec},
		{"bad version", func(p *ResearchProtocol) { p.Version = "v2" }, ErrInvalidVersion},
		{"bad research ref version", func(p *ResearchProtocol) { p.ResearchRef.Version = "v2" }, ErrInvalidVersion},
		{"missing research ref hash", func(p *ResearchProtocol) { p.ResearchRef.ContentHash = "" }, ErrHashMissing},
		{"bad universe ref id", func(p *ResearchProtocol) { p.UniverseRef.ID = "" }, ErrInvalidSpec},
		{"bad label ref hash", func(p *ResearchProtocol) { p.LabelRef.ContentHash = "ABC" }, ErrHashMissing},
		{"blank snapshot identity", func(p *ResearchProtocol) { p.SnapshotRef.DatasetIdentity = " " }, ErrInvalidSpec},
		{"empty data version", func(p *ResearchProtocol) { p.SnapshotRef.DataVersion = ptr("") }, ErrInvalidSpec},
		{"blank snapshot source", func(p *ResearchProtocol) { p.SnapshotRef.Source = " " }, ErrInvalidSpec},
		{"unversioned baseline", func(p *ResearchProtocol) { p.BaselineRef = ptr("legacy") }, ErrInvalidSpec},
		{"empty baseline", func(p *ResearchProtocol) { p.BaselineRef = ptr("") }, ErrInvalidSpec},
		{"nil strategy params", func(p *ResearchProtocol) { p.BaseRunSpec.StrategyParams = nil }, ErrInvalidSpec},
		{"zero initial capital", func(p *ResearchProtocol) { p.BaseRunSpec.InitialCapital = 0 }, ErrInvalidSpec},
		{"negative commission", func(p *ResearchProtocol) { p.BaseRunSpec.CommissionRate = -0.1 }, ErrInvalidSpec},
		{"too precise commission", func(p *ResearchProtocol) { p.BaseRunSpec.CommissionRate = 0.0000001 }, ErrInvalidSpec},
		{"bad fill timing", func(p *ResearchProtocol) { p.BaseRunSpec.FillTiming = contracts.FillTiming("close") }, ErrInvalidEnum},
		{"reversed base dates", func(p *ResearchProtocol) { p.BaseRunSpec.EndDate = "2025-01-01" }, ErrInvalidSpec},
		{"zero wfa train days", func(p *ResearchProtocol) { p.WFAPlan.TrainDays = 0 }, ErrInvalidSpec},
		{"zero purge and embargo", func(p *ResearchProtocol) { p.PurgeEmbargo = run.PurgeEmbargoSpec{} }, nil},
		{"nil parameter_space", func(p *ResearchProtocol) { p.ParameterSpace = nil }, ErrInvalidSpec},
		{"zero max trials", func(p *ResearchProtocol) { p.TrialBudget.MaxTrials = 0 }, ErrInvalidSpec},
		{"blank counting rule", func(p *ResearchProtocol) { p.TrialBudget.CountingRule = " " }, ErrInvalidEnum},
		{"non-attempts counting rule", func(p *ResearchProtocol) { p.TrialBudget.CountingRule = "trial_ids" }, ErrInvalidEnum},
		{"unknown primary metric", func(p *ResearchProtocol) { p.PrimaryMetric = "sharpe" }, ErrInvalidEnum},
		{"nil secondary metrics", func(p *ResearchProtocol) { p.SecondaryMetrics = nil }, ErrInvalidSpec},
		{"primary duplicated in secondary", func(p *ResearchProtocol) {
			p.SecondaryMetrics = []string{"overall_pass"}
		}, ErrInvalidSpec},
		{"unversioned cost model", func(p *ResearchProtocol) { p.CostModelRef = "core.fees.ashare" }, ErrInvalidSpec},
		{"nil random seeds", func(p *ResearchProtocol) { p.RandomSeeds = nil }, ErrInvalidSpec},
		{"duplicate random seeds", func(p *ResearchProtocol) { p.RandomSeeds = []int64{7, 7} }, ErrInvalidSpec},
		{"empty stopping rules", func(p *ResearchProtocol) { p.StoppingRules = []string{} }, ErrInvalidSpec},
		{"blank pass-fail rules", func(p *ResearchProtocol) { p.PassFailInconclusiveRules = "" }, ErrInvalidSpec},
		{"non-UTC frozen_at", func(p *ResearchProtocol) { p.FrozenAt = "2026-12-06T15:30:00+08:00" }, ErrInvalidSpec},
		{"fractional frozen_at", func(p *ResearchProtocol) { p.FrozenAt = "2026-12-06T15:30:00.123Z" }, ErrInvalidSpec},
		{"bad registration_mode", func(p *ResearchProtocol) { p.RegistrationMode = "frozen" }, ErrInvalidEnum},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := validProtocol(t)
			tc.mutate(&p)
			if tc.want == nil {
				if err := p.Validate(); err == nil {
					t.Fatal("零隔离带必须被拒，却绿了")
				}
				return
			}
			expectErrorIs(t, p.Validate(), tc.want)
		})
	}

	// 主/次指标互斥的另一个方向：主指标不在次指标里。
	p := validProtocol(t)
	p.SecondaryMetrics = []string{"avg_test_return", "avg_test_sharpe", "avg_degradation"}
	if err := p.Validate(); err != nil {
		t.Fatalf("黄金协议本身应合法：%v", err)
	}
}

func TestProtocolRefAndContextValidation(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*ProtocolRef)
		want   error
	}{
		{"bad protocol_id", func(r *ProtocolRef) { r.ProtocolID = "Bad_ID" }, ErrInvalidSpec},
		{"bad version", func(r *ProtocolRef) { r.Version = "v2" }, ErrInvalidVersion},
		{"missing hash", func(r *ProtocolRef) { r.ContentHash = "" }, ErrHashMissing},
		{"short hash", func(r *ProtocolRef) { r.ContentHash = "abcd" }, ErrHashMissing},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := validProtocolRef(t)
			tc.mutate(&r)
			expectErrorIs(t, r.Validate(), tc.want)
		})
	}

	ctxCases := []struct {
		name   string
		mutate func(*ResearchContext)
		want   error
	}{
		{"bad trial id", func(c *ResearchContext) { c.TrialID = "xyz" }, ErrInvalidSpec},
		{"uppercase trial id", func(c *ResearchContext) { c.TrialID = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA" }, ErrInvalidSpec},
		{"bad protocol ref", func(c *ResearchContext) { c.ProtocolRef.ProtocolID = "" }, ErrInvalidSpec},
		{"bad registration_mode", func(c *ResearchContext) { c.RegistrationMode = "frozen" }, ErrInvalidEnum},
		{"bad eligibility", func(c *ResearchContext) { c.EvidenceEligibility = "champion" }, ErrInvalidEnum},
	}
	for _, tc := range ctxCases {
		t.Run(tc.name, func(t *testing.T) {
			c := validResearchContext(t)
			tc.mutate(&c)
			expectErrorIs(t, c.Validate(), tc.want)
		})
	}
}

// hash 是派生值，不是声明值：改内容不换 hash 必须拒；重算后必须绿。
func TestHashMismatchAndRecompute(t *testing.T) {
	s := validResearchSpec(t)
	if err := s.Validate(); err != nil {
		t.Fatalf("黄金 ResearchSpec 应合法：%v", err)
	}

	changed := s
	changed.Owner = "someone-else"
	expectErrorIs(t, changed.Validate(), ErrHashMismatch)

	changed.ContentHash = ""
	expectErrorIs(t, changed.Validate(), ErrHashMissing)

	changed.ContentHash = "ABCDEF"
	expectErrorIs(t, changed.Validate(), ErrHashMissing)

	recomputed := changed
	h, err := recomputed.Hash()
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	recomputed.ContentHash = h
	if err := recomputed.Validate(); err != nil {
		t.Fatalf("重算 hash 后应合法：%v", err)
	}
	if h == s.ContentHash {
		t.Fatal("内容变了，hash 不应复用旧值")
	}
}

// 三个 spec 都要有同一套 hash 缺失/不符/重算语义（防止只给 ResearchSpec 做了）。
func TestHashGateAppliedToAllObjects(t *testing.T) {
	t.Run("UniverseSpec", func(t *testing.T) {
		u := validUniverseSpec(t)
		u.EffectiveEnd = "2026-11-14"
		expectErrorIs(t, u.Validate(), ErrHashMismatch)
		u.ContentHash = ""
		expectErrorIs(t, u.Validate(), ErrHashMissing)
	})
	t.Run("LabelSpec", func(t *testing.T) {
		l := validLabelSpec(t)
		l.PrimaryMetrics = []string{"avg_test_sharpe"}
		expectErrorIs(t, l.Validate(), ErrHashMismatch)
		l.ContentHash = ""
		expectErrorIs(t, l.Validate(), ErrHashMissing)
	})
	t.Run("ResearchProtocol", func(t *testing.T) {
		p := validProtocol(t)
		p.TrialBudget.MaxTrials = 13
		expectErrorIs(t, p.Validate(), ErrHashMismatch)
		p.ContentHash = ""
		expectErrorIs(t, p.Validate(), ErrHashMissing)
	})
}

// 冻结协议不允许「未提供，按默认」：四个 WFA 参数必须显式正整数。
func TestProtocolRequiresExplicitWFA(t *testing.T) {
	p := validProtocol(t)
	p.WFAPlan = WFAPlan{}
	err := p.Validate()
	if !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("WFA 四参数缺失必须 ErrInvalidSpec，got %v", err)
	}
}

func expectErrorIs(t *testing.T, err, want error) {
	t.Helper()
	if err == nil {
		t.Fatalf("应返回错误 %v，却绿了", want)
	}
	if !errors.Is(err, want) {
		t.Errorf("错误链不含 %v：got %v", want, err)
	}
}
