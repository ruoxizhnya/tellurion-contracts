package research

import (
	"fmt"

	contracts "github.com/ruoxizhnya/tellurion-contracts/engine"
	"github.com/ruoxizhnya/tellurion-contracts/run"
)

// protocol.go 是 M0 的冻结协议形状（ResearchProtocol，设计 §2.4）。
//
// 它只承载「重放唯一来源」的坐标：对象引用、数据集引用、base_run_spec、
// WFA 计划、隔离带、参数空间、预算与预注册指标。切窗 / 锁档 / 指标计算都在
// core，契约层不复制算法；trial 计数与结论对象属于 orchestration 的读面，
// 不在本类型里（`parent_job_id` 只出现在 trial 行，协议本身不含它）。

// BaseRunSpec 是重放的冻结运行输入（设计 §2.4：strategy、strategy_params、
// start_date、end_date、initial_capital、commission_rate、slippage_rate、
// fill_timing、seed）。
//
// `StrategyParams` 的值是冻结标量（字符串 / 数字 / 布尔），键升序参与 hash；
// 消费方按策略 manifest 解码，契约不替策略做类型推断。
type BaseRunSpec struct {
	// Strategy 是策略标识（形状由 strategy 仓定；本包只要求非空）。
	Strategy string `json:"strategy"`
	// StrategyParams 是本次重放的生效参数；必须提供，可以是空对象。
	StrategyParams map[string]Scalar `json:"strategy_params"`
	// StartDate / EndDate 是回测区间（YYYY-MM-DD）。
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	// InitialCapital 是初始资金（有限正数，≤6 位小数）。
	InitialCapital float64 `json:"initial_capital"`
	// CommissionRate / SlippageRate 是成本口径（非负有限数，≤6 位小数）。
	CommissionRate float64 `json:"commission_rate"`
	SlippageRate   float64 `json:"slippage_rate"`
	// FillTiming 复用引擎冻结口径（next_open / same_close）。
	FillTiming contracts.FillTiming `json:"fill_timing"`
	// Seed 是随机源；0 是合法值（由调用方显式给出）。
	Seed int64 `json:"seed"`
}

// validate 校验 base_run_spec：策略、日期、本金、成本、成交口径。
func (b BaseRunSpec) validate() error {
	if err := validateNonBlank("base_run_spec.strategy", b.Strategy); err != nil {
		return err
	}
	if err := validateScalarMap("base_run_spec.strategy_params", b.StrategyParams); err != nil {
		return err
	}
	if err := validateDateRange("base_run_spec.start_date", b.StartDate, "base_run_spec.end_date", b.EndDate); err != nil {
		return err
	}
	if err := validateFinitePositive("base_run_spec.initial_capital", b.InitialCapital); err != nil {
		return err
	}
	if err := validateFiniteNonNegative("base_run_spec.commission_rate", b.CommissionRate); err != nil {
		return err
	}
	if err := validateFiniteNonNegative("base_run_spec.slippage_rate", b.SlippageRate); err != nil {
		return err
	}
	if !b.FillTiming.Valid() {
		return fmt.Errorf("%w: base_run_spec.fill_timing=%q，只接受 next_open / same_close",
			ErrInvalidEnum, string(b.FillTiming))
	}
	return nil
}

// canonical 是 base_run_spec 的 canonical 对象。
func (b BaseRunSpec) canonical() (string, error) {
	strategy, err := canonString(b.Strategy)
	if err != nil {
		return "", err
	}
	params, err := canonScalarMap(b.StrategyParams)
	if err != nil {
		return "", err
	}
	start, err := canonString(b.StartDate)
	if err != nil {
		return "", err
	}
	end, err := canonString(b.EndDate)
	if err != nil {
		return "", err
	}
	capital, err := canonFloat(b.InitialCapital)
	if err != nil {
		return "", err
	}
	commission, err := canonFloat(b.CommissionRate)
	if err != nil {
		return "", err
	}
	slippage, err := canonFloat(b.SlippageRate)
	if err != nil {
		return "", err
	}
	fill, err := canonString(string(b.FillTiming))
	if err != nil {
		return "", err
	}
	return canonObject([]canonField{
		{"strategy", strategy},
		{"strategy_params", params},
		{"start_date", start},
		{"end_date", end},
		{"initial_capital", capital},
		{"commission_rate", commission},
		{"slippage_rate", slippage},
		{"fill_timing", fill},
		{"seed", fmt.Sprintf("%d", b.Seed)},
	}), nil
}

// WPAPlan 是协议冻结的 walk-forward 生效参数。
//
// 与 `domain.WalkForwardParams` 的 `*int` 请求形态刻意不同（设计 §2.4）：
// 协议里四个参数全部必填正整数，不得让 core 用 250/60/60 补齐。
type WFAPlan struct {
	TrainDays    int `json:"train_days"`
	TestDays     int `json:"test_days"`
	StepDays     int `json:"step_days"`
	MinTrainDays int `json:"min_train_days"`
}

// validate 校验四个参数都是正整数。
func (w WFAPlan) validate() error {
	for _, field := range []struct {
		name  string
		value int
	}{
		{"wfa_plan.train_days", w.TrainDays},
		{"wfa_plan.test_days", w.TestDays},
		{"wfa_plan.step_days", w.StepDays},
		{"wfa_plan.min_train_days", w.MinTrainDays},
	} {
		if err := validatePositiveInt(field.name, field.value); err != nil {
			return err
		}
	}
	return nil
}

// canonical 是 wfa_plan 的 canonical 对象。
func (w WFAPlan) canonical() string {
	return canonObject([]canonField{
		{"train_days", canonInt(w.TrainDays)},
		{"test_days", canonInt(w.TestDays)},
		{"step_days", canonInt(w.StepDays)},
		{"min_train_days", canonInt(w.MinTrainDays)},
	})
}

// TrialBudget 是 trial 预算与计数规则（设计 §5）。
//
// `CountingRule` 固定为 `attempts`：`max_trials` 计入 attempt/提交次数
// （含失败与重试），不是仅 `trial_id` 去重数。真正执行「超预算 → 409」的是
// orchestration 的提交端点，契约只冻结规则名。
type TrialBudget struct {
	// MaxTrials 是本次协议允许的最大 attempt 数（正整数）。
	MaxTrials int `json:"max_trials"`
	// CountingRule 是计数规则；M0 唯一取值 attempts。
	CountingRule string `json:"counting_rule"`
}

// validate 校验预算与计数规则。
func (t TrialBudget) validate() error {
	if err := validatePositiveInt("trial_budget.max_trials", t.MaxTrials); err != nil {
		return err
	}
	if t.CountingRule != CountingRuleAttempts {
		return fmt.Errorf("%w: trial_budget.counting_rule=%q，M0 只接受 %q",
			ErrInvalidEnum, t.CountingRule, CountingRuleAttempts)
	}
	return nil
}

// canonical 是 trial_budget 的 canonical 对象。
func (t TrialBudget) canonical() (string, error) {
	rule, err := canonString(t.CountingRule)
	if err != nil {
		return "", err
	}
	return canonObject([]canonField{
		{"max_trials", canonInt(t.MaxTrials)},
		{"counting_rule", rule},
	}), nil
}

// ResearchProtocol 是创建即冻结的研究协议。
//
// 修改授权/问题/票池/标签/成本/参数空间/预算或指标 = 新版本；旧版本与旧
// trial 永久可读。契约不做 decode / 默认值 / 版本替换：所有引用必须显式给出，
// 缺失即拒（设计 §3.4 禁止「最新版本」隐式解析）。
//
// `FrozenAt` 是服务端创建时刻，**不进入 canonical_bytes**（设计 §3.1）：
// 同一内容重放（即使登记两次拿到不同时刻）必须同 hash。
type ResearchProtocol struct {
	// ProtocolID 是协议稳定 ID。
	ProtocolID string `json:"protocol_id"`
	// Version 是版本号；M0 只接受 "v1"。
	Version string `json:"version"`
	// ResearchRef / UniverseRef / LabelRef 是三个对象引用三元组。
	ResearchRef SpecRef `json:"research_ref"`
	UniverseRef SpecRef `json:"universe_ref"`
	LabelRef    SpecRef `json:"label_ref"`
	// SnapshotRef 是数据集坐标（数据集身份 + 可选版本 + 来源）。
	SnapshotRef SnapshotRef `json:"snapshot_ref"`
	// BaselineRef 是可空的版本化外部引用；nil = 无基线。
	BaselineRef *string `json:"baseline_ref"`
	// BaseRunSpec 是重放唯一来源。
	BaseRunSpec BaseRunSpec `json:"base_run_spec"`
	// WFAPlan 是冻结的四项正整数切窗参数。
	WFAPlan WFAPlan `json:"wfa_plan"`
	// PurgeEmbargo 复用 run.PurgeEmbargoSpec 的形状与语义；合计必须 ≥1。
	PurgeEmbargo run.PurgeEmbargoSpec `json:"purge_embargo"`
	// ParameterSpace 是冻结参数空间（键升序、值仅标量）；重放不得扩张。
	ParameterSpace map[string]Scalar `json:"parameter_space"`
	// TrialBudget 是 attempt 预算与计数规则。
	TrialBudget TrialBudget `json:"trial_budget"`
	// PrimaryMetric 是预注册主指标。
	PrimaryMetric string `json:"primary_metric"`
	// SecondaryMetrics 是预注册次指标（升序，不能包含主指标）。
	SecondaryMetrics []string `json:"secondary_metrics"`
	// RiskConstraints 是风险约束文本。
	RiskConstraints string `json:"risk_constraints"`
	// CostModelRef 是版本化成本模型引用。
	CostModelRef string `json:"cost_model_ref"`
	// ExecutionAssumptions 是执行假设文本。
	ExecutionAssumptions string `json:"execution_assumptions"`
	// RandomSeeds 是随机种子集合（升序）。
	RandomSeeds []int64 `json:"random_seeds"`
	// StoppingRules 是停止规则文本（至少 1 条）。
	StoppingRules []string `json:"stopping_rules"`
	// PassFailInconclusiveRules 是三态结论映射规则文本。
	PassFailInconclusiveRules string `json:"pass_fail_inconclusive_rules"`
	// RegistrationMode / EvidenceEligibility 在 M0 只能是
	// retrospective_replay / research_only。
	RegistrationMode    RegistrationMode    `json:"registration_mode"`
	EvidenceEligibility EvidenceEligibility `json:"evidence_eligibility"`
	// FrozenAt 是服务端创建时刻（RFC3339 UTC 秒级）；不参与 hash。
	FrozenAt string `json:"frozen_at"`
	// ContentHash 是派生值；缺失/不符一律拒（自身不参与 hash）。
	ContentHash string `json:"content_hash"`
}

// validateShape 校验除 content_hash 比对以外的全部形状/取值。
func (p ResearchProtocol) validateShape() error {
	if err := validateStableID("protocol_id", p.ProtocolID); err != nil {
		return err
	}
	if err := validateVersion("version", p.Version); err != nil {
		return err
	}
	for _, ref := range []struct {
		field string
		ref   SpecRef
	}{
		{"research_ref", p.ResearchRef},
		{"universe_ref", p.UniverseRef},
		{"label_ref", p.LabelRef},
	} {
		if err := ref.ref.Validate(); err != nil {
			return fmt.Errorf("%s：%w", ref.field, err)
		}
	}
	if err := p.SnapshotRef.Validate(); err != nil {
		return err
	}
	if err := validateOptionalVersionedRef("baseline_ref", p.BaselineRef); err != nil {
		return err
	}
	if err := p.BaseRunSpec.validate(); err != nil {
		return err
	}
	if err := p.WFAPlan.validate(); err != nil {
		return err
	}
	if err := p.PurgeEmbargo.Validate(); err != nil {
		return fmt.Errorf("purge_embargo：%w", err)
	}
	if err := validateScalarMap("parameter_space", p.ParameterSpace); err != nil {
		return err
	}
	if err := p.TrialBudget.validate(); err != nil {
		return err
	}
	if !validMetric(p.PrimaryMetric) {
		return &invalidEnumError{
			field:   "primary_metric",
			got:     p.PrimaryMetric,
			allowed: "avg_test_sharpe|avg_test_return|avg_degradation|overall_pass",
		}
	}
	if err := validateMetrics("secondary_metrics", p.SecondaryMetrics, false); err != nil {
		return err
	}
	for i, metric := range p.SecondaryMetrics {
		if metric == p.PrimaryMetric {
			return fmt.Errorf("%w: secondary_metrics[%d]=%q 与 primary_metric 重复（主/次指标必须互斥）",
				ErrInvalidSpec, i, metric)
		}
	}
	if err := validateNonBlank("risk_constraints", p.RiskConstraints); err != nil {
		return err
	}
	if err := validateVersionedRef("cost_model_ref", p.CostModelRef); err != nil {
		return err
	}
	if err := validateNonBlank("execution_assumptions", p.ExecutionAssumptions); err != nil {
		return err
	}
	if p.RandomSeeds == nil {
		return fmt.Errorf("%w: random_seeds 必填（未提供与空数组不是一回事；空数组请写 []）", ErrInvalidSpec)
	}
	if err := validateInt64List("random_seeds", p.RandomSeeds); err != nil {
		return err
	}
	if err := validateStringList("stopping_rules", p.StoppingRules, true, true); err != nil {
		return err
	}
	if err := validateNonBlank("pass_fail_inconclusive_rules", p.PassFailInconclusiveRules); err != nil {
		return err
	}
	if err := validateModeEligibility(p.RegistrationMode, p.EvidenceEligibility); err != nil {
		return err
	}
	if _, err := parseRFC3339UTC("frozen_at", p.FrozenAt); err != nil {
		return err
	}
	return nil
}

// validateInt64List 校验 int64 数组：nil 由调用方判，重复项拒。
func validateInt64List(field string, values []int64) error {
	seen := make(map[int64]bool, len(values))
	for _, v := range values {
		if seen[v] {
			return fmt.Errorf("%w: %s 重复出现 %d", ErrInvalidSpec, field, v)
		}
		seen[v] = true
	}
	return nil
}

// canonicalPurgeEmbargo 编码 run.PurgeEmbargoSpec（字段按声明顺序）。
func canonicalPurgeEmbargo(p run.PurgeEmbargoSpec) string {
	return canonObject([]canonField{
		{"purge_days", canonInt(p.PurgeDays)},
		{"embargo_days", canonInt(p.EmbargoDays)},
	})
}

// canonicalBytes 假定 validateShape 已通过。
//
// **不编码** `content_hash` 与 `frozen_at`（设计 §3.1 的 hash 排除字段）。
func (p ResearchProtocol) canonicalBytes() ([]byte, error) {
	protocolID, err := canonString(p.ProtocolID)
	if err != nil {
		return nil, err
	}
	version, err := canonString(p.Version)
	if err != nil {
		return nil, err
	}
	researchRef, err := p.ResearchRef.canonical()
	if err != nil {
		return nil, err
	}
	universeRef, err := p.UniverseRef.canonical()
	if err != nil {
		return nil, err
	}
	labelRef, err := p.LabelRef.canonical()
	if err != nil {
		return nil, err
	}
	snapshotRef, err := p.SnapshotRef.canonical()
	if err != nil {
		return nil, err
	}
	baseline := "null"
	if p.BaselineRef != nil {
		baseline, err = canonString(*p.BaselineRef)
		if err != nil {
			return nil, err
		}
	}
	baseRun, err := p.BaseRunSpec.canonical()
	if err != nil {
		return nil, err
	}
	parameterSpace, err := canonScalarMap(p.ParameterSpace)
	if err != nil {
		return nil, err
	}
	trialBudget, err := p.TrialBudget.canonical()
	if err != nil {
		return nil, err
	}
	primary, err := canonString(p.PrimaryMetric)
	if err != nil {
		return nil, err
	}
	secondary, err := canonStrings(sortStringsCopy(p.SecondaryMetrics))
	if err != nil {
		return nil, err
	}
	riskConstraints, err := canonString(p.RiskConstraints)
	if err != nil {
		return nil, err
	}
	costModel, err := canonString(p.CostModelRef)
	if err != nil {
		return nil, err
	}
	execution, err := canonString(p.ExecutionAssumptions)
	if err != nil {
		return nil, err
	}
	seeds := canonInts(sortInt64Copy(p.RandomSeeds))
	stopping, err := canonStrings(p.StoppingRules) // 声明顺序，不排序
	if err != nil {
		return nil, err
	}
	rules, err := canonString(p.PassFailInconclusiveRules)
	if err != nil {
		return nil, err
	}
	mode, err := canonString(string(p.RegistrationMode))
	if err != nil {
		return nil, err
	}
	eligibility, err := canonString(string(p.EvidenceEligibility))
	if err != nil {
		return nil, err
	}
	return []byte(canonObject([]canonField{
		{"protocol_id", protocolID},
		{"version", version},
		{"research_ref", researchRef},
		{"snapshot_ref", snapshotRef},
		{"universe_ref", universeRef},
		{"label_ref", labelRef},
		{"baseline_ref", baseline},
		{"base_run_spec", baseRun},
		{"wfa_plan", p.WFAPlan.canonical()},
		{"purge_embargo", canonicalPurgeEmbargo(p.PurgeEmbargo)},
		{"parameter_space", parameterSpace},
		{"trial_budget", trialBudget},
		{"primary_metric", primary},
		{"secondary_metrics", secondary},
		{"risk_constraints", riskConstraints},
		{"cost_model_ref", costModel},
		{"execution_assumptions", execution},
		{"random_seeds", seeds},
		{"stopping_rules", stopping},
		{"pass_fail_inconclusive_rules", rules},
		{"registration_mode", mode},
		{"evidence_eligibility", eligibility},
	})), nil
}

// deriveHash 由 canonical 内容派生 content_hash（不读 p.ContentHash）。
func (p ResearchProtocol) deriveHash() (string, error) {
	canonical, err := p.canonicalBytes()
	if err != nil {
		return "", err
	}
	return hashCanonical(DomainResearchProtocolHash, canonical), nil
}

// CanonicalBytes 返回 canonical UTF-8 JSON 字节（不含 content_hash / frozen_at）。
func (p ResearchProtocol) CanonicalBytes() ([]byte, error) {
	if err := p.validateShape(); err != nil {
		return nil, err
	}
	return p.canonicalBytes()
}

// Hash 派生 content_hash（64 位小写 hex），不读 p.ContentHash 与 p.FrozenAt。
func (p ResearchProtocol) Hash() (string, error) {
	if err := p.validateShape(); err != nil {
		return "", err
	}
	return p.deriveHash()
}

// Validate 校验形状并核对声称的 content_hash。
func (p ResearchProtocol) Validate() error {
	if err := p.validateShape(); err != nil {
		return err
	}
	if err := validateHex64("content_hash", p.ContentHash); err != nil {
		return err
	}
	derived, err := p.deriveHash()
	if err != nil {
		return err
	}
	if p.ContentHash != derived {
		return fmtHashMismatch("ResearchProtocol", p.ContentHash, derived)
	}
	return nil
}
