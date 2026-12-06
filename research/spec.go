package research

// spec.go 是 M0 的研究课题形状（ResearchSpec，设计 §2.1）。
//
// 它只回答「要回答什么问题、谁负责、边界与预算是多少」；不承载试验计数、
// 不承载结论、不承载订单。创建即冻结：修订只能新版本，旧版本永久可读。

// ResearchSpec 是研究课题的版本化身份与边界。
//
// 字段名 / 可空性 / 声明顺序即 canonical 字节顺序（设计 §3.2）：改字段名、
// 改类型、改顺序、加字段都要升版本并重算 hash，不能就地改。
//
// `CounterHypotheses` / `AssetScope` / `ForbiddenScope` 的 nil 与空数组语义不同：
//   - nil = 未提供（必填字段缺失 ⇒ 拒）；
//   - `[]` = 显式「没有」/ 空集合（仅 `forbidden_scope` 允许，其余要求 ≥1）。
type ResearchSpec struct {
	// ResearchID 是研究课题的稳定 ID，不随版本变。
	ResearchID string `json:"research_id"`
	// Version 是版本号；M0 只接受 "v1"。
	Version string `json:"version"`
	// Owner 是人/角色，不是 Agent 自述。
	Owner string `json:"owner"`
	// InvestmentQuestion 是要回答什么。
	InvestmentQuestion string `json:"investment_question"`
	// EconomicHypothesis 是经济/行为机制。
	EconomicHypothesis string `json:"economic_hypothesis"`
	// CounterHypotheses 是反例与替代解释，至少 1 条；canonical 按字典序。
	CounterHypotheses []string `json:"counter_hypotheses"`
	// AssetScope 是资产范围（如 a_share）；canonical 保持声明顺序（设计 §3.2）。
	AssetScope []string `json:"asset_scope"`
	// AccountScope 是账户/组合边界。
	AccountScope string `json:"account_scope"`
	// Benchmark 是基准。
	Benchmark string `json:"benchmark"`
	// PredictionHorizonDays 是预测期（正整数）。
	PredictionHorizonDays int `json:"prediction_horizon_days"`
	// HoldingHorizonDays 是持有期（正整数）。
	HoldingHorizonDays int `json:"holding_horizon_days"`
	// CapacityBudget 是容量上限（非负有限数；0 是合法值）。
	CapacityBudget float64 `json:"capacity_budget"`
	// RiskBudget 是风险预算（非负有限数；0 是合法值）。
	RiskBudget float64 `json:"risk_budget"`
	// ForbiddenScope 是禁止范围；可以是空数组（显式「无禁止范围」），nil 拒。
	ForbiddenScope []string `json:"forbidden_scope"`
	// DataRights 是数据使用权说明。
	DataRights string `json:"data_rights"`
	// DecisionRights 是谁可决定推进。
	DecisionRights string `json:"decision_rights"`
	// ApprovalPolicy 是审批规则。
	ApprovalPolicy string `json:"approval_policy"`
	// RegistrationMode 在 M0 只能是 retrospective_replay。
	RegistrationMode RegistrationMode `json:"registration_mode"`
	// EvidenceEligibility 在 M0 只能是 research_only。
	EvidenceEligibility EvidenceEligibility `json:"evidence_eligibility"`
	// ContentHash 是派生值；必须等于重算值，缺失/不符一律拒。
	ContentHash string `json:"content_hash"`
}

// validateShape 校验除 content_hash 比对以外的全部形状/取值。
func (s ResearchSpec) validateShape() error {
	if err := validateStableID("research_id", s.ResearchID); err != nil {
		return err
	}
	if err := validateVersion("version", s.Version); err != nil {
		return err
	}
	for _, field := range []struct{ name, value string }{
		{"owner", s.Owner},
		{"investment_question", s.InvestmentQuestion},
		{"economic_hypothesis", s.EconomicHypothesis},
		{"account_scope", s.AccountScope},
		{"benchmark", s.Benchmark},
		{"data_rights", s.DataRights},
		{"decision_rights", s.DecisionRights},
		{"approval_policy", s.ApprovalPolicy},
	} {
		if err := validateNonBlank(field.name, field.value); err != nil {
			return err
		}
	}
	if err := validateStringList("counter_hypotheses", s.CounterHypotheses, true, true); err != nil {
		return err
	}
	if err := validateStringList("asset_scope", s.AssetScope, true, true); err != nil {
		return err
	}
	if err := validateStringList("forbidden_scope", s.ForbiddenScope, false, true); err != nil {
		return err
	}
	if err := validatePositiveInt("prediction_horizon_days", s.PredictionHorizonDays); err != nil {
		return err
	}
	if err := validatePositiveInt("holding_horizon_days", s.HoldingHorizonDays); err != nil {
		return err
	}
	if err := validateFiniteNonNegative("capacity_budget", s.CapacityBudget); err != nil {
		return err
	}
	if err := validateFiniteNonNegative("risk_budget", s.RiskBudget); err != nil {
		return err
	}
	return validateModeEligibility(s.RegistrationMode, s.EvidenceEligibility)
}

// canonicalBytes 假定 validateShape 已通过；它只负责编码。
func (s ResearchSpec) canonicalBytes() ([]byte, error) {
	hypotheses, err := canonStrings(sortStringsCopy(s.CounterHypotheses))
	if err != nil {
		return nil, err
	}
	assets, err := canonStrings(s.AssetScope) // 声明顺序，不排序
	if err != nil {
		return nil, err
	}
	forbidden, err := canonStrings(sortStringsCopy(s.ForbiddenScope))
	if err != nil {
		return nil, err
	}
	id, err := canonString(s.ResearchID)
	if err != nil {
		return nil, err
	}
	version, err := canonString(s.Version)
	if err != nil {
		return nil, err
	}
	owner, err := canonString(s.Owner)
	if err != nil {
		return nil, err
	}
	question, err := canonString(s.InvestmentQuestion)
	if err != nil {
		return nil, err
	}
	hypothesis, err := canonString(s.EconomicHypothesis)
	if err != nil {
		return nil, err
	}
	account, err := canonString(s.AccountScope)
	if err != nil {
		return nil, err
	}
	benchmark, err := canonString(s.Benchmark)
	if err != nil {
		return nil, err
	}
	rights, err := canonString(s.DataRights)
	if err != nil {
		return nil, err
	}
	decision, err := canonString(s.DecisionRights)
	if err != nil {
		return nil, err
	}
	approval, err := canonString(s.ApprovalPolicy)
	if err != nil {
		return nil, err
	}
	mode, err := canonString(string(s.RegistrationMode))
	if err != nil {
		return nil, err
	}
	eligibility, err := canonString(string(s.EvidenceEligibility))
	if err != nil {
		return nil, err
	}
	capacity, err := canonFloat(s.CapacityBudget)
	if err != nil {
		return nil, err
	}
	riskBudget, err := canonFloat(s.RiskBudget)
	if err != nil {
		return nil, err
	}
	return []byte(canonObject([]canonField{
		{"research_id", id},
		{"version", version},
		{"owner", owner},
		{"investment_question", question},
		{"economic_hypothesis", hypothesis},
		{"counter_hypotheses", hypotheses},
		{"asset_scope", assets},
		{"account_scope", account},
		{"benchmark", benchmark},
		{"prediction_horizon_days", canonInt(s.PredictionHorizonDays)},
		{"holding_horizon_days", canonInt(s.HoldingHorizonDays)},
		{"capacity_budget", capacity},
		{"risk_budget", riskBudget},
		{"forbidden_scope", forbidden},
		{"data_rights", rights},
		{"decision_rights", decision},
		{"approval_policy", approval},
		{"registration_mode", mode},
		{"evidence_eligibility", eligibility},
	})), nil
}

// deriveHash 由 canonical 内容派生 content_hash（不读 s.ContentHash）。
func (s ResearchSpec) deriveHash() (string, error) {
	canonical, err := s.canonicalBytes()
	if err != nil {
		return "", err
	}
	return hashCanonical(DomainResearchSpecHash, canonical), nil
}

// CanonicalBytes 返回 canonical UTF-8 JSON 字节（不含 content_hash）。
//
// 只做形状校验，不比对 content_hash：调用方需要先拿到派生值再写回字段。
// 任何形状不自洽都返回错误，不产出「能编码但不合法」的字节。
func (s ResearchSpec) CanonicalBytes() ([]byte, error) {
	if err := s.validateShape(); err != nil {
		return nil, err
	}
	return s.canonicalBytes()
}

// Hash 派生 content_hash（64 位小写 hex），不读 s.ContentHash。
func (s ResearchSpec) Hash() (string, error) {
	if err := s.validateShape(); err != nil {
		return "", err
	}
	return s.deriveHash()
}

// Validate 校验形状并核对声称的 content_hash。
//
// 缺 hash / 非 hex / 与重算值不符一律 fail-closed；错误可用 errors.Is 分类
// 到 ErrHashMissing / ErrHashMismatch。
func (s ResearchSpec) Validate() error {
	if err := s.validateShape(); err != nil {
		return err
	}
	if err := validateHex64("content_hash", s.ContentHash); err != nil {
		return err
	}
	derived, err := s.deriveHash()
	if err != nil {
		return err
	}
	if s.ContentHash != derived {
		return fmtHashMismatch("ResearchSpec", s.ContentHash, derived)
	}
	return nil
}
