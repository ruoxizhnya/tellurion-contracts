package strategy

// Package strategy 只放 **V3 M1 策略聚合的纯形状**（V3 M1 设计 §2.1）。
//
// 边界（ADR-053 D4 裁定的字面执行）：
//   - 本包**没有** `ContentHash()` / `DefinitionHash()` / `Hash()` 之类的派生方法：
//     `definition_hash` 的字段集合、域标签（`tellurion.strategy.definition/v1`）
//     与派生时机全部归 strategy 装配仓；契约层只给形状与原语。
//   - 字节原语在 `canonical/`（唯一一份）；本包不重写任何编码规则，
//     也不持有任何域标签。
//
// `StrategyDefinition` 是**聚合身份**：它引用既有的 artifact / version 与各
// policy，不替代 `asset.Definition`，也不替代 `run_spec_hash`。

import (
	"fmt"
	"strings"

	"github.com/ruoxizhnya/tellurion-contracts/research"
)

// schemaVersionV1 是 M1 唯一接受的 `version` 取值。
const schemaVersionV1 = "v1"

// hex64Len 是 64 位小写 hex（content / version / config / definition hash）的长度。
const hex64Len = 64

// SignalRef 是一条信号引用：指向 core 因子账本里的 `factor_id` 与 `version`。
//
// 它只承载坐标，不承载因子生命周期（ADR-045：账本唯一权威归 core `pkg/mining`）。
type SignalRef struct {
	// FactorID 是因子稳定 ID（非空）。
	FactorID string `json:"factor_id"`
	// Version 是因子版本（非空）。
	Version string `json:"version"`
}

// PolicyRef 是组合策略的版本化对象引用三元组（与 `research.SpecRef` 同构）。
//
// 单独成类型而不是复用 `SpecRef`：域标签与错误码要能区分「引用的是 policy
// 而非 spec」。三元组缺一即拒。
type PolicyRef struct {
	// PolicyID 是被引用策略的稳定 ID（非空）。
	PolicyID string `json:"policy_id"`
	// Version 是被引用策略的版本（非空）。
	Version string `json:"version"`
	// ContentHash 是被引用策略的 64 位小写 hex。
	ContentHash string `json:"content_hash"`
}

// Validate 校验三元组形状：三个字段缺一即拒。
func (p PolicyRef) Validate() error {
	if strings.TrimSpace(p.PolicyID) == "" {
		return fmt.Errorf("portfolio_ref.policy_id 必填且不能是空白")
	}
	if strings.TrimSpace(p.Version) == "" {
		return fmt.Errorf("portfolio_ref.version 必填且不能是空白")
	}
	if err := validateHex64("portfolio_ref.content_hash", p.ContentHash); err != nil {
		return err
	}
	return nil
}

// StrategyDefinition 是策略聚合的纯形状（M1 字段集，逐字冻结）。
//
// 字段集合即 canonical 的字段来源；`definition_hash` **不入自身 canonical**
// （写进去立刻自指），且**允许为空**：装配仓派生后才回填。
type StrategyDefinition struct {
	// StrategyID 是稳定策略 ID（非空）。
	StrategyID string `json:"strategy_id"`
	// Version 是聚合版本；M1 只接受 "v1"。
	Version string `json:"version"`
	// ProtocolRef 指向 M0 冻结的研究协议（三元组缺一即拒）。
	ProtocolRef research.ProtocolRef `json:"protocol_ref"`
	// UniverseRef 指向 M0 UniverseSpec。
	UniverseRef research.SpecRef `json:"universe_ref"`
	// LabelRef 指向 M0 LabelSpec。
	LabelRef research.SpecRef `json:"label_ref"`
	// SignalRefs 是信号引用（≥1；同一 factor_id 不得重复，避免权重合并歧义）。
	SignalRefs []SignalRef `json:"signal_refs"`
	// PortfolioRef 指向组合策略（三元组缺一即拒）。
	PortfolioRef PolicyRef `json:"portfolio_ref"`
	// RiskPolicyRef 是风控规则引用；nil = 未绑定（canonical 写 null）。
	RiskPolicyRef *string `json:"risk_policy_ref"`
	// ExecutionRef 是执行口径引用（如 next_open）。
	ExecutionRef string `json:"execution_ref"`
	// CostModelRef 是版本化费用模型引用。
	CostModelRef string `json:"cost_model_ref"`
	// CodeArtifactHash 是策略字节码 hash；"" = builtin 无独立字节码。
	CodeArtifactHash string `json:"code_artifact_hash"`
	// VersionHash 是 strategy 资产的既有 version_hash（64 位小写 hex）。
	VersionHash string `json:"version_hash"`
	// ConfigHash 是参数包 hash（64 位小写 hex）。
	ConfigHash string `json:"config_hash"`
	// DefinitionHash 是本聚合身份（派生字段；可空，非空时必须是 64 位小写 hex）。
	DefinitionHash string `json:"definition_hash"`
}

// Validate 校验形状与取值域；`definition_hash` 允许为空（未派生 = 未密封）。
func (d StrategyDefinition) Validate() error {
	if strings.TrimSpace(d.StrategyID) == "" {
		return fmt.Errorf("strategy_id 必填且不能是空白")
	}
	if d.Version != schemaVersionV1 {
		return fmt.Errorf("version=%q，M1 只接受 %q", d.Version, schemaVersionV1)
	}
	if err := d.ProtocolRef.Validate(); err != nil {
		return fmt.Errorf("protocol_ref：%w", err)
	}
	if err := d.UniverseRef.Validate(); err != nil {
		return fmt.Errorf("universe_ref：%w", err)
	}
	if err := d.LabelRef.Validate(); err != nil {
		return fmt.Errorf("label_ref：%w", err)
	}
	if err := validateSignalRefs(d.SignalRefs); err != nil {
		return err
	}
	if err := d.PortfolioRef.Validate(); err != nil {
		return err
	}
	if d.RiskPolicyRef != nil && strings.TrimSpace(*d.RiskPolicyRef) == "" {
		return fmt.Errorf("risk_policy_ref 非 nil 时不能是空白（未绑定请写 null）")
	}
	if strings.TrimSpace(d.ExecutionRef) == "" {
		return fmt.Errorf("execution_ref 必填且不能是空白")
	}
	if strings.TrimSpace(d.CostModelRef) == "" {
		return fmt.Errorf("cost_model_ref 必填且不能是空白")
	}
	if d.CodeArtifactHash != "" {
		if err := validateHex64("code_artifact_hash", d.CodeArtifactHash); err != nil {
			return err
		}
	}
	if err := validateHex64("version_hash", d.VersionHash); err != nil {
		return err
	}
	if err := validateHex64("config_hash", d.ConfigHash); err != nil {
		return err
	}
	if d.DefinitionHash != "" {
		if err := validateHex64("definition_hash", d.DefinitionHash); err != nil {
			return err
		}
	}
	return nil
}

// ValidateSealed 是 Validate 加「已密封」：`definition_hash` 必须非空。
func (d StrategyDefinition) ValidateSealed() error {
	if err := d.Validate(); err != nil {
		return err
	}
	if strings.TrimSpace(d.DefinitionHash) == "" {
		return fmt.Errorf("definition_hash 必填（未密封的定义不得进入身份链）")
	}
	return nil
}

// validateSignalRefs 校验信号引用：≥1、每项非空白、factor_id 不得重复。
//
// 本包**不排序**：排序是 owner 的入 canonical 责任，这里只断言「不得重复」，
// 因为重复 factor_id 会让权重合并出现两种都看似合理的解释。
func validateSignalRefs(refs []SignalRef) error {
	if len(refs) == 0 {
		return fmt.Errorf("signal_refs 至少需要一项")
	}
	seen := make(map[string]struct{}, len(refs))
	for i, ref := range refs {
		if strings.TrimSpace(ref.FactorID) == "" {
			return fmt.Errorf("signal_refs[%d].factor_id 必填且不能是空白", i)
		}
		if strings.TrimSpace(ref.Version) == "" {
			return fmt.Errorf("signal_refs[%d].version 必填且不能是空白", i)
		}
		if _, dup := seen[ref.FactorID]; dup {
			return fmt.Errorf("signal_refs 重复出现 factor_id=%q（重复即拒，避免权重合并歧义）", ref.FactorID)
		}
		seen[ref.FactorID] = struct{}{}
	}
	return nil
}

// validateHex64 校验 64 位小写 hex 字段。
func validateHex64(field, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s 缺失（必须是 64 位小写 hex）", field)
	}
	if !isLowerHex(value, hex64Len) {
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
