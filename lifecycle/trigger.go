package lifecycle

// trigger.go 是**一次再验证触发**的形状（`run_evidence` kind `revalidation_trigger` 的载荷；
// 设计 §4.3 规则 6、§8.4）。
//
// 一条记录 = 一次「判据命中与否」的观测事实：哪类触发、绑定到哪个定义、看的是哪个源、
// 什么时候看到的、命中了没有。三条机械判据：
//
//  1. **只写事件，不改状态**：本对象**没有 `to` 字段**，从形状上排除「触发即迁移」。
//     严格解码会拒掉任何带 `to` 的报文（未知字段）。
//  2. **`unavailable` 必须带 `reason`**：读不到触发源不得当 `not_fired`（设计 §8.4）。
//     `fired` / `not_fired` 不强制 reason（判据命中本身已由 `source_ref` 可复核）。
//  3. **指纹由内容派生**：`trigger_hash` 不入自身 canonical，`Validate` 复算比对。
//
// **不做幂等**：同 `(definition_hash, kind, source_ref, observed_at)` 只落一行由
// orchestration T13 的记账侧保证（本包零状态）。**不做判据求值**：八类触发各自的
// 可观测源与阈值归 T13；本包只冻结词表与形状。
//
// canonical 字段序 = 结构体声明序（不含 `trigger_hash` 自身），空值写 `""`、不省略键；
// 域标签 `tellurion.lifecycle.trigger/v1`（owner = orchestration）。

import (
	"fmt"
	"strings"

	"github.com/ruoxizhnya/tellurion-contracts/canonical"
)

// triggerDomain 是 `trigger_hash` 的域标签（逐字节冻结：换标签 = 换 hash 语义）。
const triggerDomain = "tellurion.lifecycle.trigger/v1"

// TriggerKind 是再验证触发的类型（`string` 底层，八值闭集；设计 §4.3 / D-5）。
//
// 闭集就是这八类；新增一类 = 改设计 + 改这张表 + 改评估器，不是「顺手加个字符串」。
type TriggerKind string

const (
	// TriggerSnapshotChanged 是数据快照变更（底层数据集换版）。
	TriggerSnapshotChanged TriggerKind = "snapshot_changed"
	// TriggerLabelChanged 是标签口径变更（标签定义 / 未来收益窗口变了）。
	TriggerLabelChanged TriggerKind = "label_changed"
	// TriggerDefinitionChanged 是策略定义变更（参数 / 结构 / 依赖的因子变了）。
	TriggerDefinitionChanged TriggerKind = "definition_changed"
	// TriggerExecutionSemanticsChanged 是执行语义变更（成交口径 / 滑点 / 撮合时序变了）。
	TriggerExecutionSemanticsChanged TriggerKind = "execution_semantics_changed"
	// TriggerDriftDetected 是漂移命中（特征 / 收益分布漂移超阈值）。
	TriggerDriftDetected TriggerKind = "drift_detected"
	// TriggerCostCapacityInvalid 是成本或容量失效（成本模型过期 / 容量不够）。
	TriggerCostCapacityInvalid TriggerKind = "cost_capacity_invalid"
	// TriggerDependencyUpgraded 是依赖升级（引擎 / 库 / 契约版本变了）。
	TriggerDependencyUpgraded TriggerKind = "dependency_upgraded"
	// TriggerDormantRestart 是休眠后重启（长期未运行后重新启用）。
	TriggerDormantRestart TriggerKind = "dormant_restart"
)

// triggerKindNames 把八类渲染成点名串（错误信息里点全）。
func triggerKindNames() string {
	return "snapshot_changed / label_changed / definition_changed / execution_semantics_changed / " +
		"drift_detected / cost_capacity_invalid / dependency_upgraded / dormant_restart"
}

// IsValid 报告触发类型是否在八值闭集内（零值 `""` → false）。
func (k TriggerKind) IsValid() bool {
	switch k {
	case TriggerSnapshotChanged, TriggerLabelChanged, TriggerDefinitionChanged,
		TriggerExecutionSemanticsChanged, TriggerDriftDetected, TriggerCostCapacityInvalid,
		TriggerDependencyUpgraded, TriggerDormantRestart:
		return true
	default:
		return false
	}
}

// TriggerStatus 是触发的观测结论（`string` 底层，三值闭集）。
type TriggerStatus string

const (
	// TriggerFired 表示判据命中（**只表示命中，不表示状态迁移**）。
	TriggerFired TriggerStatus = "fired"
	// TriggerNotFired 表示判据确实没命中（读到了源、判据跑过、结论是不触发）。
	TriggerNotFired TriggerStatus = "not_fired"
	// TriggerUnavailable 表示源读不到 / 判据跑不了：必须带 `reason`，
	// **不得**当 `not_fired`（设计 §8.4）。
	TriggerUnavailable TriggerStatus = "unavailable"
)

// triggerStatusNames 把三值渲染成点名串。
func triggerStatusNames() string {
	return "fired / not_fired / unavailable"
}

// IsValid 报告触发状态是否在三值闭集内（零值 `""` → false）。
func (s TriggerStatus) IsValid() bool {
	switch s {
	case TriggerFired, TriggerNotFired, TriggerUnavailable:
		return true
	default:
		return false
	}
}

// Trigger 是一次再验证触发的观测事实（append-only 事件）。
type Trigger struct {
	// TriggerID 是触发事件标识（32 位小写 hex）。
	TriggerID string `json:"trigger_id"`
	// DefinitionHash 是被再验证的策略定义身份（64 位小写 hex）。
	DefinitionHash string `json:"definition_hash"`
	// Kind 是触发类型（八类闭集）。
	Kind TriggerKind `json:"kind"`
	// State 是观测结论（fired / not_fired / unavailable）。
	//
	// 字段名沿用设计 §4.3 的 `state`，**不是**生命周期状态 `State` —— 本字段是
	// `TriggerStatus` 类型，与 `Transition.From` / `Transition.To` 不共享词表。
	State TriggerStatus `json:"state"`
	// SourceRef 是观测源坐标（`scheme://` 可寻址，例如 `report://analytics/...`）。
	SourceRef string `json:"source_ref"`
	// ObservedAt 是观测时刻（RFC3339 UTC 秒级，`Z` 结尾）。
	ObservedAt string `json:"observed_at"`
	// Reason 是结论原因（`state=unavailable` 必填；其余状态可空）。
	Reason string `json:"reason"`
	// TriggerHash 是内容指纹（64 位小写 hex），必须等于 `ComputeHash()`。
	TriggerHash string `json:"trigger_hash"`
}

// Validate 校验一次触发事件的形状（不判判据算得对不对：八类可观测源归 orchestration T13）。
//
// 逐项点名：身份 → kind / state 词表 → 观测源 → 时刻 → 三态耦合（`unavailable` 必带
// reason）→ 指纹复算。
func (t Trigger) Validate() error {
	if err := validateLowerHex("trigger_id", t.TriggerID, 32); err != nil {
		return err
	}
	if err := validateLowerHex("definition_hash", t.DefinitionHash, 64); err != nil {
		return err
	}
	if !t.Kind.IsValid() {
		return fmt.Errorf("kind=%q 不在八类触发内（%s）", t.Kind, triggerKindNames())
	}
	if !t.State.IsValid() {
		return fmt.Errorf("state=%q 不在三值内（%s）", t.State, triggerStatusNames())
	}
	if err := validateAddressable("source_ref", t.SourceRef); err != nil {
		return err
	}
	if err := validateTimestamp("observed_at", t.ObservedAt); err != nil {
		return err
	}
	if t.State == TriggerUnavailable && strings.TrimSpace(t.Reason) == "" {
		return fmt.Errorf("state=unavailable 时 reason 必填（读不到触发源不得当 not_fired，必须说明为什么读不到）")
	}

	if err := validateLowerHex("trigger_hash", t.TriggerHash, 64); err != nil {
		return err
	}
	want, err := t.ComputeHash()
	if err != nil {
		return fmt.Errorf("trigger_hash 无法复算：%v", err)
	}
	if t.TriggerHash != want {
		return fmt.Errorf("trigger_hash=%q 与复算值 %q 不一致（触发指纹必须由内容派生，不得自报）", t.TriggerHash, want)
	}
	return nil
}

// ComputeHash 用内容派生触发指纹（64 位小写 hex）。
//
// canonical 字段序 = 结构体声明序（**不含** `trigger_hash` 自身），空值写 `""`、不省略键。
func (t Trigger) ComputeHash() (string, error) {
	parts := []struct{ key, value string }{
		{"trigger_id", t.TriggerID},
		{"definition_hash", t.DefinitionHash},
		{"kind", string(t.Kind)},
		{"state", string(t.State)},
		{"source_ref", t.SourceRef},
		{"observed_at", t.ObservedAt},
		{"reason", t.Reason},
	}
	fields := make([]canonical.Field, 0, len(parts))
	for _, part := range parts {
		encoded, err := canonical.String(part.value)
		if err != nil {
			return "", fmt.Errorf("%s 无法编码：%v", part.key, err)
		}
		fields = append(fields, canonical.Field{Key: part.key, Value: encoded})
	}
	return canonical.Hash(triggerDomain, []byte(canonical.Object(fields))), nil
}
