// Package risk 承载风控规则快照的跨仓唯一形状与 hash 纯函数。
//
// 三条边界（CT-03）：
//
//   - **只落形状与编码**：`Snapshot` / `SnapshotRule` / `Scope` / `RuleType` 的字段集、
//     冻结词表、4 个哨兵、`MaxParamsBytes` 与 `Snapshot.Hash()`。`Bundle` / `ParseBundle` /
//     `ForScope` 刻意**不迁**——它们带 decode、默认值填充与进程内索引，属服务策略。
//   - **零 I/O、零时钟、零环境依赖**：包内不读时间、不连库、不读环境变量（ADR-0004）。
//     `CreatedAt` 只是被承载的字段，hash 不覆盖它。
//   - **编码逐字节搬运**：`Snapshot.Hash()` 必须与 `tellurion-risk:internal/rule/snapshot.go`
//     的 `SnapshotHash` 产出同一个 hex。**禁止**改用 `engine.NewCanonical`：两套编码器的帧
//     结构、域标签写法与参数规范化都不同（见 `docs/API.md` §5.6），换编码 = 全历史
//     `risk_rules_hash` 作废，且 `quant.run_provenance` 与 `run.run_artifacts` 两处锚点同时失效。
//
// **scope 语义（2026-11-11 主任裁决，正式口径）**：core 的进程级策略源选择顺序是
// `global` → `strategy` —— global 提供组合级基线，strategy 提供单策略覆盖，找不到
// global 时回退 strategy 是**正常优先级语义**，不是兜底；`account` / `symbol` 不参与
// 进程级选择。选中 scope 内**四类规则各恰好一条**，缺一类或同类多条 ⇒ 拒（歧义不猜）。
// 每类 `params` 由消费方按冻结词典严格解码，未知键 ⇒ 拒。
//
// 本包只提供 `Scope.ProcessLevel` 与 `Snapshot.ValidateScope` 两个**纯判定**；
// 真正的 fallback 选择（`ForScope`）仍属服务策略，不迁（CT-03 ④）。
package risk

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// DomainSnapshotHash 是 risk_rules_hash 的域标签，**逐字节冻结**。
//
// 改它 = 全历史 risk_rules_hash 作废（`tellurion-risk:docs/db-schema.md` §5、
// `tellurion-risk:docs/api-schema.md` §4）。要改必须走 ADR 级裁决并升域标签到 v2。
const DomainSnapshotHash = "tellurion.risk_snapshot_hash.v1"

// MaxParamsBytes 是规则参数 JSON 的体积上限；超限 fail-loud，不截断。
//
// ⚠️ 与 `engine/abi.go` 的 `MaxParamsBytes`（4096，wasm initialize 的 params 区上限）
// **同名不同值不同义**，别为了「统一」改成 4096——那会拒掉今天所有合法快照。
const MaxParamsBytes = 64 << 10

// RuleType 是冻结的规则类型枚举。旧读者遇未知类型必须 fail-closed 拒收。
// 选中 scope 内**旧四类规则各恰好一条**；缺一类或同类多条 ⇒ 拒（歧义不猜，
// 见 Snapshot.ValidateScope）。`parameter_bounds` / `governance_blacklist` /
// `overnight_budget` 三族新规则是**可选**规则
// （ADR-046 D1）：至多一条/类/scope，缺失不破坏 ValidateScope。
// 新增类型 = MINOR；改既有取值的语义 = breaking。
type RuleType string

const (
	// RuleTypePositionSizing 仓位规模规则。
	RuleTypePositionSizing RuleType = "position_sizing"
	// RuleTypeStopLoss 止损规则。
	RuleTypeStopLoss RuleType = "stop_loss"
	// RuleTypeRegime 市场状态规则。
	RuleTypeRegime RuleType = "regime"
	// RuleTypeTakeProfit 止盈规则。
	RuleTypeTakeProfit RuleType = "take_profit"
	// RuleTypeParameterBounds 硬参数边界规则（V-33.P2 / ADR-046 D1）。
	//
	// 它是**可选**族：选中 scope 内旧四类仍要求各恰好一条，本类至多一条；
	// 缺它不影响 ValidateScope —— 但缺它时裁剪器必须拒绝执行
	// （「裁剪规则缺失即拒绝执行」，V-33.P6）。
	// 熔断阈值（`max_drawdown_limit` / `daily_loss_limit` / `consecutive_loss_limit`）
	// 是**本族内的可选字段**，不另立族（I-V36.P2 / ADR-046 D5）。
	RuleTypeParameterBounds RuleType = "parameter_bounds"
	// RuleTypeGovernanceBlacklist 治理黑名单规则（V-31.P2 / ADR-046 D1）。
	//
	// **可选**族，至多一条/scope。params 的关键字段是 `list_id` /
	// `list_version_hash` / `as_of` / `source_policy`；名单条目本身按
	// `list_version_hash` 内容寻址，**不在快照里内联全量标的**。
	RuleTypeGovernanceBlacklist RuleType = "governance_blacklist"
	// RuleTypeOvernightBudget 隔夜风险预算规则（V-32.P2 / ADR-046 D1）。
	//
	// **可选**族，至多一条/scope。params 的关键字段是 `threshold_set_version` /
	// `exposure_cap_multiplier` / `leverage_cap` / `conservative_default`；
	// 缺数据时按 `conservative_default` 默认降仓，**不是放行**。
	RuleTypeOvernightBudget RuleType = "overnight_budget"
)

var ruleTypes = map[RuleType]struct{}{
	RuleTypePositionSizing:      {},
	RuleTypeStopLoss:            {},
	RuleTypeRegime:              {},
	RuleTypeTakeProfit:          {},
	RuleTypeParameterBounds:     {},
	RuleTypeGovernanceBlacklist: {},
	RuleTypeOvernightBudget:     {},
}

// Scope 是规则的适用范围。进程级策略源的选择顺序是 `global` → `strategy`
// （global 组合级基线，strategy 单策略覆盖；global → strategy 回退是**正式优先级语义**，
// 不是兜底）；`account` / `symbol` 不参与进程级选择。找不到可用规则 = 拒绝开跑，
// **不许**回落到默认限额。
//
// ⚠️ 与 `engine/abi.go` 的 `ScopeSymbol`（`StrategyScope` 的取值 `"symbol"`，指
// 「每实例绑定一个 symbol」）**不是同一个概念**：这里指「规则适用范围」。
// 两者禁止用类型别名互转。
type Scope string

const (
	// ScopeGlobal 全局规则。
	ScopeGlobal Scope = "global"
	// ScopeAccount 账户级规则。**不参与**进程级策略源选择（core 的 pickScope 只读 global / strategy）。
	ScopeAccount Scope = "account"
	// ScopeStrategy 策略级规则。global 无规则时作为进程级策略源（正常优先级回退）。
	ScopeStrategy Scope = "strategy"
	// ScopeSymbol 标的级规则。**不参与**进程级策略源选择。
	ScopeSymbol Scope = "symbol"
)

var scopes = map[Scope]struct{}{
	ScopeGlobal:   {},
	ScopeAccount:  {},
	ScopeStrategy: {},
	ScopeSymbol:   {},
}

// Valid 报告 scope 是否在冻结枚举里（纯函数，ADR-0004）。
func (s Scope) Valid() bool {
	_, ok := scopes[s]
	return ok
}

// SnapshotRule 是快照里的一条生效规则（active revision 的内容身份）。
// draft 永不进快照：能到达 runtime 的只有 active_revision。
type SnapshotRule struct {
	RuleID      string          `json:"rule_id"`
	Revision    int             `json:"revision"`
	Scope       Scope           `json:"scope"`
	Type        RuleType        `json:"type"`
	Params      json.RawMessage `json:"params"`
	VersionHash string          `json:"version_hash"`
}

// Snapshot 是内容寻址的规则快照：risk_rules_hash 是回测结果里的可复现锚点。
//
// 不变量：同一 hash 的规则包字节一致；内容变 ⇒ 必然是新 hash，
// 原地改内容是绝对禁止项（写入与读取都重新 derive 校验）。
type Snapshot struct {
	RiskRulesHash string         `json:"risk_rules_hash"`
	Rules         []SnapshotRule `json:"rules"`
	CreatedAt     time.Time      `json:"created_at"`
}

// Clone 返回深拷贝（Rules 与每个 Params 都拷），避免调用方与来源共享可变内存。
func (s Snapshot) Clone() Snapshot {
	out := s
	out.Rules = make([]SnapshotRule, len(s.Rules))
	for i, r := range s.Rules {
		r.Params = append(json.RawMessage(nil), r.Params...)
		out.Rules[i] = r
	}
	return out
}

// Hash 由快照内容派生 risk_rules_hash：按 rule_id 升序后逐条写进长度前缀域。
//
// **不含** CreatedAt —— 同一内容永远同一 hash，快照缓存按 hash 永不失效。
// **不读** s.RiskRulesHash —— 声称值只参与 Verify 的比对，不参与派生。
func (s Snapshot) Hash() (string, error) {
	return snapshotHash(s.Rules)
}

// Verify 重新 derive 并与声称的 RiskRulesHash 比对。
// 内容寻址被破坏即 fail-loud 返回 ErrSnapshotMismatch，不吞、不回退。
func (s Snapshot) Verify() error {
	derived, err := s.Hash()
	if err != nil {
		return err
	}
	if s.RiskRulesHash != derived {
		return fmt.Errorf("%w: derived %s, claimed %q", ErrSnapshotMismatch, derived, s.RiskRulesHash)
	}
	return nil
}

// snapshotHash 是 risk `SnapshotHash` 的逐字节搬运（编码细节见包注释）。
func snapshotHash(rules []SnapshotRule) (string, error) {
	if len(rules) == 0 {
		return "", fmt.Errorf("%w: snapshot must contain at least one active rule", ErrInvalidParams)
	}
	sorted := make([]SnapshotRule, len(rules))
	copy(sorted, rules)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].RuleID < sorted[j].RuleID })
	for i := 1; i < len(sorted); i++ {
		if sorted[i].RuleID == sorted[i-1].RuleID {
			return "", fmt.Errorf("%w: duplicate rule_id %q", ErrInvalidParams, sorted[i].RuleID)
		}
	}

	var b strings.Builder
	b.WriteString(DomainSnapshotHash)
	b.WriteByte('\n')
	writeField(&b, "rule_count", strconv.Itoa(len(sorted)))
	for _, r := range sorted {
		if r.RuleID == "" {
			return "", fmt.Errorf("%w: rule_id is required", ErrInvalidParams)
		}
		if r.Revision <= 0 {
			return "", fmt.Errorf("%w: %s revision must be > 0", ErrInvalidParams, r.RuleID)
		}
		if _, ok := ruleTypes[r.Type]; !ok {
			// 旧读者遇未知类型必须 fail-closed 拒收。
			return "", fmt.Errorf("%w: %q", ErrInvalidRuleType, r.Type)
		}
		if _, ok := scopes[r.Scope]; !ok {
			return "", fmt.Errorf("%w: %q", ErrInvalidScope, r.Scope)
		}
		if r.VersionHash == "" {
			return "", fmt.Errorf("%w: %s version_hash is required", ErrInvalidParams, r.RuleID)
		}
		params, err := canonicalParams(r.Params)
		if err != nil {
			return "", err
		}
		writeField(&b, "rule_id", r.RuleID)
		writeField(&b, "revision", strconv.Itoa(r.Revision))
		writeField(&b, "scope", string(r.Scope))
		writeField(&b, "type", string(r.Type))
		writeField(&b, "params", string(params))
		writeField(&b, "version_hash", r.VersionHash)
	}
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:]), nil
}

// writeField 写一帧「长度前缀」文本：`len(key):key=len(value):value\n`。
// 长度前缀避免拼接歧义（空串与分隔符不会产生同一 canonical 串）。
func writeField(b *strings.Builder, key, value string) {
	fmt.Fprintf(b, "%d:%s=%d:%s\n", len(key), key, len(value), value)
}

// canonicalParams 把参数规范化成「键有序、无多余空白」的 JSON 对象字节。
// 规范化是 hash 可复现的前提：同一对象的不同书写必须同 hash。
//
// 刻意用 `UseNumber` + `json.Marshal`（与 risk 一致）：`engine` 的 canonical
// 显式拒绝 json.Number，换成它会让浮点参数的字节表示改变。
func canonicalParams(raw json.RawMessage) ([]byte, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, fmt.Errorf("%w: params is required", ErrInvalidParams)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, fmt.Errorf("%w: params is not valid JSON: %v", ErrInvalidParams, err)
	}
	if dec.More() {
		return nil, fmt.Errorf("%w: params has trailing content", ErrInvalidParams)
	}
	if _, ok := v.(map[string]any); !ok {
		return nil, fmt.Errorf("%w: params must be a JSON object", ErrInvalidParams)
	}
	out, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("%w: params cannot be canonicalised: %v", ErrInvalidParams, err)
	}
	if len(out) > MaxParamsBytes {
		return nil, fmt.Errorf("%w: params exceed %d bytes", ErrInvalidParams, MaxParamsBytes)
	}
	return out, nil
}
