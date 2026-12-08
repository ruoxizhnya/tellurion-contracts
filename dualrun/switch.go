package dualrun

// switch.go 是权威切换记录的形状（`AuthoritySwitch`，`run.authority_switches` 的 wire 形状）。
//
// 一条记录 = **一次人类裁决**：从哪个定义切到哪个定义、依据哪份差异报告与哪份证据、
// 谁批的、什么时候、以及回退锚点。三条机械判据（设计 D-2 / §4.1）：
//
//  1. **候选链不会自己变成权威**：本形状只描述「已经做出的切换」，没有触发条件字段 ——
//     「差异在容差内」与「该切换」在形状上就是两件事。
//  2. **回退锚点必须就是旧链的冻结点**（`rollback_to == from_freeze_id`）：回退落到
//     别的冻结上等于把旧链换掉，那不是回退。
//  3. **批准人不得是 agent 身份**（`agent:` 前缀）：agent 只能提出 / 挑战，不能批准。
//
// **不做准入判定**：`to` 是否已达 `champion_candidate`、双跑是否 `completed`、结论是否为
// `consistent` / `inconsistent_attributed`、`unresolved` 是否为空，全部归 orchestration T2
// （需要状态，本包零状态）。append-only 由存储侧保证，本包只判形状。
//
// canonical 字段序 = 结构体声明序（不含 `switch_hash` 自身）；域标签
// `tellurion.dualrun.authority_switch/v1`。`decided_at` 由调用方给，包不读时钟。

import (
	"fmt"
	"strings"

	"github.com/ruoxizhnya/tellurion-contracts/canonical"
)

// authoritySwitchDomain 是 `switch_hash` 的域标签（逐字节冻结）。
const authoritySwitchDomain = "tellurion.dualrun.authority_switch/v1"

// agentIdentityPrefix 是 agent 身份前缀：agent 只能提出 / 挑战，不得批准。
const agentIdentityPrefix = "agent:"

// AuthoritySwitch 是一次权威切换（append-only 的单行事实）。
type AuthoritySwitch struct {
	// SwitchID 是切换记录标识（32 位小写 hex）。
	SwitchID string `json:"switch_id"`
	// FromDefinitionHash 是切换前（当前权威）的定义身份（64 位小写 hex）。
	FromDefinitionHash string `json:"from_definition_hash"`
	// ToDefinitionHash 是切换后的定义身份（64 位小写 hex）。
	ToDefinitionHash string `json:"to_definition_hash"`
	// FromFreezeID 是旧定义冻结点的 `freeze_id`（32 位小写 hex），也是回退锚点。
	FromFreezeID string `json:"from_freeze_id"`
	// DualRunID 是作为依据的双跑标识（32 位小写 hex）。
	DualRunID string `json:"dual_run_id"`
	// DiffRef 是差异报告坐标（`scheme://...`）。
	DiffRef string `json:"diff_ref"`
	// DiffHash 是差异报告的内容指纹（64 位小写 hex）。
	DiffHash string `json:"diff_hash"`
	// CandidateEvidenceID 是候选证据 bundle 的稳定身份（32 位小写 hex）。
	CandidateEvidenceID string `json:"candidate_evidence_id"`
	// Approver 是批准人身份（非空，且不得以 `agent:` 开头）。
	Approver string `json:"approver"`
	// DecidedAt 是批准时刻（RFC3339 UTC 秒级，`Z` 结尾）。
	DecidedAt string `json:"decided_at"`
	// RollbackTo 是回退锚点（必须等于 `FromFreezeID`）。
	RollbackTo string `json:"rollback_to"`
	// Reason 是切换理由（非空；「为什么现在换」必须写下来）。
	Reason string `json:"reason"`
	// SwitchHash 是内容指纹（64 位小写 hex），必须等于 `ComputeSwitchHash()`。
	SwitchHash string `json:"switch_hash"`
}

// Validate 校验切换记录的形状（不判准入：候选阶段、双跑结论与未决项归 T2）。
func (s AuthoritySwitch) Validate() error {
	if err := validateLowerHex("switch_id", s.SwitchID, 32); err != nil {
		return err
	}
	if err := validateLowerHex("from_definition_hash", s.FromDefinitionHash, 64); err != nil {
		return err
	}
	if err := validateLowerHex("to_definition_hash", s.ToDefinitionHash, 64); err != nil {
		return err
	}
	if s.FromDefinitionHash == s.ToDefinitionHash {
		return fmt.Errorf("from_definition_hash 与 to_definition_hash 相同（原地不动不是一次权威切换）")
	}
	if err := validateLowerHex("from_freeze_id", s.FromFreezeID, 32); err != nil {
		return err
	}
	if err := validateLowerHex("dual_run_id", s.DualRunID, 32); err != nil {
		return err
	}
	if err := validateAddressable("diff_ref", s.DiffRef); err != nil {
		return err
	}
	if err := validateLowerHex("diff_hash", s.DiffHash, 64); err != nil {
		return err
	}
	if err := validateLowerHex("candidate_evidence_id", s.CandidateEvidenceID, 32); err != nil {
		return err
	}
	approver := strings.TrimSpace(s.Approver)
	if approver == "" {
		return fmt.Errorf("approver 必填（切换必须有人类批准人）")
	}
	if strings.HasPrefix(approver, agentIdentityPrefix) {
		return fmt.Errorf("approver=%q 是 agent 身份：agent 只能提出 / 挑战，不得批准权威切换", s.Approver)
	}
	if err := validateTimestamp("decided_at", s.DecidedAt); err != nil {
		return err
	}
	if err := validateLowerHex("rollback_to", s.RollbackTo, 32); err != nil {
		return err
	}
	if s.RollbackTo != s.FromFreezeID {
		return fmt.Errorf("rollback_to=%q 必须等于 from_freeze_id=%q（回退锚点只能是旧链的冻结点）", s.RollbackTo, s.FromFreezeID)
	}
	if strings.TrimSpace(s.Reason) == "" {
		return fmt.Errorf("reason 必填（切换理由不能留空，否则审计只能看到「权威换了」）")
	}

	if err := validateLowerHex("switch_hash", s.SwitchHash, 64); err != nil {
		return err
	}
	want, err := s.ComputeSwitchHash()
	if err != nil {
		return fmt.Errorf("switch_hash 无法复算：%v", err)
	}
	if s.SwitchHash != want {
		return fmt.Errorf("switch_hash=%q 与复算值 %q 不一致（切换指纹必须由内容派生，不得自报）", s.SwitchHash, want)
	}
	return nil
}

// ComputeSwitchHash 用内容派生切换记录指纹（64 位小写 hex）。
//
// canonical 字段序 = 结构体声明序（**不含** `switch_hash` 自身），空值写 `""`、不省略键。
func (s AuthoritySwitch) ComputeSwitchHash() (string, error) {
	parts := []struct{ key, value string }{
		{"switch_id", s.SwitchID},
		{"from_definition_hash", s.FromDefinitionHash},
		{"to_definition_hash", s.ToDefinitionHash},
		{"from_freeze_id", s.FromFreezeID},
		{"dual_run_id", s.DualRunID},
		{"diff_ref", s.DiffRef},
		{"diff_hash", s.DiffHash},
		{"candidate_evidence_id", s.CandidateEvidenceID},
		{"approver", s.Approver},
		{"decided_at", s.DecidedAt},
		{"rollback_to", s.RollbackTo},
		{"reason", s.Reason},
	}
	fields := make([]canonical.Field, 0, len(parts))
	for _, part := range parts {
		encoded, err := canonical.String(part.value)
		if err != nil {
			return "", fmt.Errorf("%s 无法编码：%v", part.key, err)
		}
		fields = append(fields, canonical.Field{Key: part.key, Value: encoded})
	}
	return canonical.Hash(authoritySwitchDomain, []byte(canonical.Object(fields))), nil
}
