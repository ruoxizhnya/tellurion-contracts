package lifecycle

// transition.go 是**一次退役 / 降级 / 恢复迁移**的形状（`strategy.lifecycle_transitions` 的
// wire 形状，append-only 单行事实；设计 §4.3 规则 1~5、§8.3）。
//
// 一条记录 = 一次人类裁决：从哪个状态到哪个状态、为什么、依据哪些证据、谁执行的、
// 谁批准的、回退锚在哪、退役 / 取代时引用了哪个冻结点。六条机械判据：
//
//  1. **只允许 §8.3 的边**：边表是唯一真相，跳级（`suspended → active`）、跨级、
//     终态出边一律拒。
//  2. **信任边界**：`from` 必须等于该定义当前态、「`rollback_to` 必须是历史上出现过的
//     状态」这类判据需要读迁移账 —— 本包零状态，留给 strategy T12。这里只判
//     「`rollback_to` 是合法且非终态的状态」，历史性由记账方保证。
//  3. **理由 / 执行人 / 批准人必填**，且 `agent:` 身份不得作批准人（设计 §6：agent 只能
//     提出 / 挑战）。
//  4. **证据坐标 ≥1** 且都是 `scheme://`；同一坐标重复即拒（重复项无法裁决「依据了几份」）。
//  5. **退役 / 取代必带 `freeze_id`**（旧链的权威锚，M2 T4）；反向不强制（正常降级没有
//     冻结点）。
//  6. **指纹由内容派生**：`transition_hash` 不入自身 canonical，`Validate` 复算比对。
//
// canonical 字段序 = 结构体声明序（不含 `transition_hash` 自身），空值写 `""`、不省略键；
// `evidence_refs` 编码前排**副本**（升序），书写顺序不改变指纹。域标签
// `tellurion.lifecycle.transition/v1`（owner = strategy）。

import (
	"fmt"
	"strings"

	"github.com/ruoxizhnya/tellurion-contracts/canonical"
)

// transitionDomain 是 `transition_hash` 的域标签（逐字节冻结：换标签 = 换 hash 语义）。
const transitionDomain = "tellurion.lifecycle.transition/v1"

// Transition 是一次生命周期迁移（append-only 的单行事实）。
//
// 当前态**不物化**：它由该定义最新的迁移行派生（设计 §4.3 规则 2 / §7），所以本对象
// 刻意没有 `is_current` 之类的字段 —— 「哪条是当前态」是读侧算法，不是形状。
type Transition struct {
	// TransitionID 是迁移记录标识（32 位小写 hex）。
	TransitionID string `json:"transition_id"`
	// DefinitionHash 是被迁移策略的定义身份（64 位小写 hex）。
	DefinitionHash string `json:"definition_hash"`
	// From 是迁移前状态（必须是八态之一，且 `from → to` 必须在 §8.3 边表里）。
	From State `json:"from"`
	// To 是迁移后状态（同上）。
	To State `json:"to"`
	// Reason 是迁移理由（非空；「为什么现在迁移」必须写下来）。
	Reason string `json:"reason"`
	// EvidenceRefs 是证据坐标（≥1 条，每条 `scheme://` 可寻址，不得重复）。
	EvidenceRefs []string `json:"evidence_refs"`
	// Actor 是执行迁移的身份（非空；可以是 agent —— 提出不受限）。
	Actor string `json:"actor"`
	// Approver 是批准人身份（非空，且不得以 `agent:` 开头）。
	Approver string `json:"approver"`
	// RollbackTo 是回退锚（空 = 没有回退意图；非空时必须是合法且**非终态**的状态）。
	//
	// 设计 §4.3 规则 5 还要求「必须是该定义历史上出现过的状态」——本包不持有迁移账，
	// 这条历史性判据归 strategy T12（见包注释「信任边界」）。
	RollbackTo string `json:"rollback_to"`
	// FreezeID 是冻结点身份（`to` 是 `retired` / `superseded` 时必填；非空时 32 位小写 hex）。
	//
	// `superseded` 场景下这是**新定义**的冻结点（旧定义被新冻结点取代）；新定义本身
	// 由 `evidence_refs` 里的 `strategy-definition://` 坐标携带（v1 不加字段）。
	FreezeID string `json:"freeze_id"`
	// DecidedAt 是裁决时刻（RFC3339 UTC 秒级，`Z` 结尾）。
	DecidedAt string `json:"decided_at"`
	// TransitionHash 是内容指纹（64 位小写 hex），必须等于 `ComputeHash()`。
	TransitionHash string `json:"transition_hash"`
}

// Validate 校验一条迁移记录的形状（不判「这条迁移该不该发生」：当前态与历史归 strategy T12）。
//
// 逐项点名：身份 → 两态与边 → 理由 / 执行人 / 批准人 → 证据坐标 → 冻结点 → 回退锚 →
// 时刻 → 指纹复算。任何一项不合法都拒，不存在「默认允许」。
func (t Transition) Validate() error {
	if err := validateLowerHex("transition_id", t.TransitionID, 32); err != nil {
		return err
	}
	if err := validateLowerHex("definition_hash", t.DefinitionHash, 64); err != nil {
		return err
	}
	if err := validateState("from", t.From); err != nil {
		return err
	}
	if err := validateState("to", t.To); err != nil {
		return err
	}
	if !IsAllowedTransition(t.From, t.To) {
		return fmt.Errorf("迁移 %s → %s 不在 §8.3 的边表里（跳级 / 跨级 / 终态出边一律拒；%s 允许的去向：%s）",
			t.From, t.To, t.From, joinStates(AllowedTransitions(t.From)))
	}

	if strings.TrimSpace(t.Reason) == "" {
		return fmt.Errorf("reason 必填（迁移理由不能留空，否则审计只能看到「状态变了」）")
	}
	if strings.TrimSpace(t.Actor) == "" {
		return fmt.Errorf("actor 必填（必须有执行迁移的身份）")
	}
	approver := strings.TrimSpace(t.Approver)
	if approver == "" {
		return fmt.Errorf("approver 必填（任何边都必须有人类批准人）")
	}
	if strings.HasPrefix(approver, agentIdentityPrefix) {
		return fmt.Errorf("approver=%q 是 agent 身份：agent 只能提出 / 挑战，不得批准生命周期迁移", t.Approver)
	}

	if len(t.EvidenceRefs) == 0 {
		return fmt.Errorf("evidence_refs 至少需要 1 条（没有证据的迁移不可复核）")
	}
	seen := make(map[string]bool, len(t.EvidenceRefs))
	for i, ref := range t.EvidenceRefs {
		if err := validateAddressable(fmt.Sprintf("evidence_refs[%d]", i), ref); err != nil {
			return err
		}
		if seen[ref] {
			return fmt.Errorf("evidence_refs[%d]=%q 重复（同一坐标只算一份证据）", i, ref)
		}
		seen[ref] = true
	}

	if t.To.IsTerminal() && strings.TrimSpace(t.FreezeID) == "" {
		return fmt.Errorf("to=%s 时 freeze_id 必填（退役 / 取代必须引用冻结点：没有冻结点就没有权威锚）", t.To)
	}
	if t.FreezeID != "" {
		if err := validateLowerHex("freeze_id", t.FreezeID, 32); err != nil {
			return err
		}
	}

	if t.RollbackTo != "" {
		rollback := State(t.RollbackTo)
		if err := validateState("rollback_to", rollback); err != nil {
			return err
		}
		if rollback.IsTerminal() {
			return fmt.Errorf("rollback_to=%q 是终态：终态没有出边，回退锚不能落在终态（历史出现不等于可回退）", t.RollbackTo)
		}
	}

	if err := validateTimestamp("decided_at", t.DecidedAt); err != nil {
		return err
	}

	if err := validateLowerHex("transition_hash", t.TransitionHash, 64); err != nil {
		return err
	}
	want, err := t.ComputeHash()
	if err != nil {
		return fmt.Errorf("transition_hash 无法复算：%v", err)
	}
	if t.TransitionHash != want {
		return fmt.Errorf("transition_hash=%q 与复算值 %q 不一致（迁移指纹必须由内容派生，不得自报）", t.TransitionHash, want)
	}
	return nil
}

// ComputeHash 用内容派生迁移指纹（64 位小写 hex）。
//
// canonical 字段序 = 结构体声明序（**不含** `transition_hash` 自身），空值写 `""`、不省略键；
// `evidence_refs` 排**副本**后升序编码（书写顺序不改变指纹，也不改调用方切片）。
func (t Transition) ComputeHash() (string, error) {
	parts := []struct{ key, value string }{
		{"transition_id", t.TransitionID},
		{"definition_hash", t.DefinitionHash},
		{"from", string(t.From)},
		{"to", string(t.To)},
		{"reason", t.Reason},
	}
	fields := make([]canonical.Field, 0, len(parts)+4)
	for _, part := range parts {
		encoded, err := canonical.String(part.value)
		if err != nil {
			return "", fmt.Errorf("%s 无法编码：%v", part.key, err)
		}
		fields = append(fields, canonical.Field{Key: part.key, Value: encoded})
	}
	refs, err := canonical.StringArray(canonical.SortStrings(t.EvidenceRefs))
	if err != nil {
		return "", fmt.Errorf("evidence_refs 无法编码：%v", err)
	}
	fields = append(fields, canonical.Field{Key: "evidence_refs", Value: refs})
	for _, part := range []struct{ key, value string }{
		{"actor", t.Actor},
		{"approver", t.Approver},
		{"rollback_to", t.RollbackTo},
		{"freeze_id", t.FreezeID},
		{"decided_at", t.DecidedAt},
	} {
		encoded, err := canonical.String(part.value)
		if err != nil {
			return "", fmt.Errorf("%s 无法编码：%v", part.key, err)
		}
		fields = append(fields, canonical.Field{Key: part.key, Value: encoded})
	}
	return canonical.Hash(transitionDomain, []byte(canonical.Object(fields))), nil
}

// joinStates 把状态列表渲染成 `a / b` 的点名串（空列表写「无出边」）。
func joinStates(states []State) string {
	if len(states) == 0 {
		return "无出边"
	}
	parts := make([]string, len(states))
	for i, state := range states {
		parts[i] = string(state)
	}
	return strings.Join(parts, " / ")
}
