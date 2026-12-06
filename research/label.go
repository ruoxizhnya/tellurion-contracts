package research

import (
	"fmt"

	contracts "github.com/ruoxizhnya/tellurion-contracts/engine"
)

// label.go 是 M0 的评估标签形状（LabelSpec，设计 §2.3）。
//
// 它只描述「按什么口径评估」，不做标签生成、训练/验证切分、purge/embargo
// 计算或模型训练。return_definition_ref / metric_caliber_ref 只引用 core 的
// 指标口径，契约层不复制指标算法。

// LabelSpec 是规则策略评估标签的版本化口径。
//
// `signal_time` / `execution_time` **复用** `engine.FillTiming` 的冻结词表
// （`same_close` / `next_open`）：设计 §2.3 明确不新增 `close` 等未登记值。
//
// `benchmark_ref` 是可空版本化外部引用：nil = 无基准（wire 出 `null`）；
// 空串不是「无基准」，一律拒。
type LabelSpec struct {
	// LabelID 是标签稳定 ID。
	LabelID string `json:"label_id"`
	// Version 是版本号；M0 只接受 "v1"。
	Version string `json:"version"`
	// LabelType 在 M0 只能是 rule_strategy_evaluation（评估标签，不是训练标签）。
	LabelType LabelType `json:"label_type"`
	// ReturnDefinitionRef 是 core 现有指标口径 ID（如 `ashare-metric-v1`）；
	// 契约不复制算法，也不允许自造未登记 ID（可解析性由 core 校验）。
	ReturnDefinitionRef string `json:"return_definition_ref"`
	// MetricCaliberRef 是主指标口径的版本化引用；必须与 return_definition_ref 可对账。
	MetricCaliberRef string `json:"metric_caliber_ref"`
	// PrimaryMetrics 是主指标集合；至少 1 项、升序、必须是冻结词表子集。
	PrimaryMetrics []string `json:"primary_metrics"`
	// BenchmarkRef 为 nil 表示无基准（不猜一个默认基准）；非 nil 必须是版本化外部引用。
	BenchmarkRef *string `json:"benchmark_ref"`
	// PredictionHorizonDays / HoldingHorizonDays 必须与协议口径一致（正整数）。
	PredictionHorizonDays int `json:"prediction_horizon_days"`
	HoldingHorizonDays    int `json:"holding_horizon_days"`
	// SignalTime / ExecutionTime 复用引擎成交时点词表（same_close / next_open）。
	SignalTime    contracts.FillTiming `json:"signal_time"`
	ExecutionTime contracts.FillTiming `json:"execution_time"`
	// LabelWindow 在 M0 只能是 train_test_fold。
	LabelWindow LabelWindow `json:"label_window"`
	// 策略/标签处理口径：停牌、退市、可交易、成本、重叠标签。
	SuspensionPolicy  string `json:"suspension_policy"`
	DelistingPolicy   string `json:"delisting_policy"`
	TradabilityPolicy string `json:"tradability_policy"`
	CostTreatment     string `json:"cost_treatment"`
	OverlapPolicy     string `json:"overlap_policy"`
	// RegistrationMode / EvidenceEligibility 在 M0 只能是
	// retrospective_replay / research_only。
	RegistrationMode    RegistrationMode    `json:"registration_mode"`
	EvidenceEligibility EvidenceEligibility `json:"evidence_eligibility"`
	// ContentHash 是派生值；缺失/不符一律拒（自身不参与 hash）。
	ContentHash string `json:"content_hash"`
}

// validateShape 校验除 content_hash 比对以外的全部形状/取值。
func (l LabelSpec) validateShape() error {
	if err := validateStableID("label_id", l.LabelID); err != nil {
		return err
	}
	if err := validateVersion("version", l.Version); err != nil {
		return err
	}
	if !l.LabelType.valid() {
		return &invalidEnumError{field: "label_type", got: string(l.LabelType), allowed: string(LabelRuleStrategyEvaluation)}
	}
	if err := validateVersionedRef("return_definition_ref", l.ReturnDefinitionRef); err != nil {
		return err
	}
	if err := validateVersionedRef("metric_caliber_ref", l.MetricCaliberRef); err != nil {
		return err
	}
	if err := validateMetrics("primary_metrics", l.PrimaryMetrics, true); err != nil {
		return err
	}
	if err := validateOptionalVersionedRef("benchmark_ref", l.BenchmarkRef); err != nil {
		return err
	}
	if err := validatePositiveInt("prediction_horizon_days", l.PredictionHorizonDays); err != nil {
		return err
	}
	if err := validatePositiveInt("holding_horizon_days", l.HoldingHorizonDays); err != nil {
		return err
	}
	for _, field := range []struct {
		name string
		got  contracts.FillTiming
	}{
		{"signal_time", l.SignalTime},
		{"execution_time", l.ExecutionTime},
	} {
		if !field.got.Valid() {
			return fmt.Errorf("%w: %s=%q，只接受 %s / %s（复用 engine.FillTiming 词表）",
				ErrInvalidEnum, field.name, string(field.got), contracts.FillTimingSameClose, contracts.FillTimingNextOpen)
		}
	}
	if !l.LabelWindow.valid() {
		return &invalidEnumError{field: "label_window", got: string(l.LabelWindow), allowed: string(LabelWindowTrainTestFold)}
	}
	for _, field := range []struct{ name, value string }{
		{"suspension_policy", l.SuspensionPolicy},
		{"delisting_policy", l.DelistingPolicy},
		{"tradability_policy", l.TradabilityPolicy},
		{"cost_treatment", l.CostTreatment},
		{"overlap_policy", l.OverlapPolicy},
	} {
		if err := validateNonBlank(field.name, field.value); err != nil {
			return err
		}
	}
	return validateModeEligibility(l.RegistrationMode, l.EvidenceEligibility)
}

// canonicalBytes 假定 validateShape 已通过；primary_metrics 按字典序。
func (l LabelSpec) canonicalBytes() ([]byte, error) {
	labelID, err := canonString(l.LabelID)
	if err != nil {
		return nil, err
	}
	version, err := canonString(l.Version)
	if err != nil {
		return nil, err
	}
	labelType, err := canonString(string(l.LabelType))
	if err != nil {
		return nil, err
	}
	returnDef, err := canonString(l.ReturnDefinitionRef)
	if err != nil {
		return nil, err
	}
	caliber, err := canonString(l.MetricCaliberRef)
	if err != nil {
		return nil, err
	}
	metrics, err := canonStrings(sortStringsCopy(l.PrimaryMetrics))
	if err != nil {
		return nil, err
	}
	benchmark := "null"
	if l.BenchmarkRef != nil {
		benchmark, err = canonString(*l.BenchmarkRef)
		if err != nil {
			return nil, err
		}
	}
	signal, err := canonString(string(l.SignalTime))
	if err != nil {
		return nil, err
	}
	execution, err := canonString(string(l.ExecutionTime))
	if err != nil {
		return nil, err
	}
	window, err := canonString(string(l.LabelWindow))
	if err != nil {
		return nil, err
	}
	policies := make([]canonField, 0, 5)
	for _, pair := range []struct{ key, value string }{
		{"suspension_policy", l.SuspensionPolicy},
		{"delisting_policy", l.DelistingPolicy},
		{"tradability_policy", l.TradabilityPolicy},
		{"cost_treatment", l.CostTreatment},
		{"overlap_policy", l.OverlapPolicy},
	} {
		enc, err := canonString(pair.value)
		if err != nil {
			return nil, err
		}
		policies = append(policies, canonField{pair.key, enc})
	}
	mode, err := canonString(string(l.RegistrationMode))
	if err != nil {
		return nil, err
	}
	eligibility, err := canonString(string(l.EvidenceEligibility))
	if err != nil {
		return nil, err
	}
	fields := []canonField{
		{"label_id", labelID},
		{"version", version},
		{"label_type", labelType},
		{"return_definition_ref", returnDef},
		{"metric_caliber_ref", caliber},
		{"primary_metrics", metrics},
		{"benchmark_ref", benchmark},
		{"prediction_horizon_days", canonInt(l.PredictionHorizonDays)},
		{"holding_horizon_days", canonInt(l.HoldingHorizonDays)},
		{"signal_time", signal},
		{"execution_time", execution},
		{"label_window", window},
	}
	fields = append(fields, policies...)
	fields = append(fields,
		canonField{"registration_mode", mode},
		canonField{"evidence_eligibility", eligibility},
	)
	return []byte(canonObject(fields)), nil
}

// deriveHash 由 canonical 内容派生 content_hash（不读 l.ContentHash）。
func (l LabelSpec) deriveHash() (string, error) {
	canonical, err := l.canonicalBytes()
	if err != nil {
		return "", err
	}
	return hashCanonical(DomainLabelSpecHash, canonical), nil
}

// CanonicalBytes 返回 canonical UTF-8 JSON 字节（不含 content_hash）。
func (l LabelSpec) CanonicalBytes() ([]byte, error) {
	if err := l.validateShape(); err != nil {
		return nil, err
	}
	return l.canonicalBytes()
}

// Hash 派生 content_hash（64 位小写 hex），不读 l.ContentHash。
func (l LabelSpec) Hash() (string, error) {
	if err := l.validateShape(); err != nil {
		return "", err
	}
	return l.deriveHash()
}

// Validate 校验形状并核对声称的 content_hash。
func (l LabelSpec) Validate() error {
	if err := l.validateShape(); err != nil {
		return err
	}
	if err := validateHex64("content_hash", l.ContentHash); err != nil {
		return err
	}
	derived, err := l.deriveHash()
	if err != nil {
		return err
	}
	if l.ContentHash != derived {
		return fmtHashMismatch("LabelSpec", l.ContentHash, derived)
	}
	return nil
}
