// Package review 是双重复核声明的**纯形状**（V3 M2 T1b，`v0.28.0`）。
//
// 本包只回答三件事（设计 `v3-0-m2-implementation-design.md` §3.3 / §4）：
//
//  1. **一条复核声明长什么样**：`Attestation`（链 / 角色 / 决策 / 报告坐标 / 时刻）；
//  2. **决策与证据的耦合是否成立**：`approved` / `rejected` 必须带报告坐标，
//     `challenged` 必须带挑战坐标，`incomplete` 允许空报告但必须写理由；
//  3. **声明身份怎么算**：域标签 `tellurion.review.attestation_id/v1` + canonical。
//
// **本包刻意不做角色分离判定**（投资复核 / 技术复核 / 批准三者不得同人）：
// 那是 T3 / T4 的准入职责，写进契约层会让「契约能过 ⟹ 可批准」这个假判据成立。
// 本包只判形状：链、角色、决策是否在闭集内，报告 / 理由 / 坐标是否与决策匹配。
//
// canonical 字节规则只有一份，住在 `canonical/`；本文件只决定字段序与域标签：
//
//	review_id = lower_hex(sha256("tellurion.review.attestation_id/v1" + "\n" + canonical))[0:32]
//
// canonical 字段序取**字母序**（`chain, decision, decided_at, definition_hash,
// evidence_id, reviewer, role`）：复核声明的结构体字段序是给人读的，身份字段序
// 必须与书写顺序解耦，字母序最不容易在两次实现间走偏。
//
// 本包零 I/O、零时钟、零存储（ADR-0004）：`DecidedAt` 由调用方给，包不读时钟。

package review

import (
	"fmt"
	"strings"
	"time"

	"github.com/ruoxizhnya/tellurion-contracts/canonical"
)

// attestationIDDomain 是 `review_id` 的域标签（逐字节冻结：换标签 = 换 hash 语义）。
const attestationIDDomain = "tellurion.review.attestation_id/v1"

// Chain 是复核链（投资验证 / 技术验证两条独立链，`string` 底层）。
type Chain string

const (
	// ChainInvestment：投资验证链（收益、风险、容量口径）。
	ChainInvestment Chain = "investment"
	// ChainTechnical：技术验证链（实现、数据、执行口径）。
	ChainTechnical Chain = "technical"
)

// Valid 报告链是否在两值闭集内（零值 `""` → false）。
func (c Chain) Valid() bool {
	return c == ChainInvestment || c == ChainTechnical
}

// Role 是声明者在本次复核中的角色（`string` 底层）。
//
// `reviewer` 与 `approver` 的**分离**不在本包判：本包只收这两个取值，
// 谁不能同时担任两个角色由 T3 / T4 的准入判定。
type Role string

const (
	// RoleReviewer：复核人（按链签结论）。
	RoleReviewer Role = "reviewer"
	// RoleApprover：批准人（对整体晋级做人类批准）。
	RoleApprover Role = "approver"
)

// Valid 报告角色是否在两值闭集内（零值 `""` → false）。
func (r Role) Valid() bool {
	return r == RoleReviewer || r == RoleApprover
}

// Decision 是复核结论（四值闭集，`string` 底层）。
type Decision string

const (
	// DecisionApproved：通过（必须带报告坐标；理由可空）。
	DecisionApproved Decision = "approved"
	// DecisionRejected：否决（必须带报告坐标与理由）。
	DecisionRejected Decision = "rejected"
	// DecisionChallenged：提出挑战（必须带 ≥1 个挑战坐标与理由）。
	DecisionChallenged Decision = "challenged"
	// DecisionIncomplete：复核未完成（报告坐标可空，但理由必填）。
	DecisionIncomplete Decision = "incomplete"
)

// Valid 报告决策是否在四值闭集内（零值 `""` → false）。
func (d Decision) Valid() bool {
	switch d {
	case DecisionApproved, DecisionRejected, DecisionChallenged, DecisionIncomplete:
		return true
	default:
		return false
	}
}

// requiresReport 报告该决策是否必然产出报告（`approved` / `rejected`）。
func (d Decision) requiresReport() bool {
	return d == DecisionApproved || d == DecisionRejected
}

// Attestation 是一条复核声明（`run.promotion_reviews` 的 wire 形状）。
//
// 同一 `(definition_hash, chain, role)` 的**最新**声明是当前结论，旧行保留：
// 声明是 append-only 的事实，不是可覆盖的状态位。
type Attestation struct {
	// ReviewID 是声明身份（32 位小写 hex），必须等于 `ComputeReviewID`。
	ReviewID string `json:"review_id"`
	// Chain 是复核链（investment / technical）。
	Chain Chain `json:"chain"`
	// DefinitionHash 是被复核策略的定义身份（64 位小写 hex）。
	DefinitionHash string `json:"definition_hash"`
	// EvidenceID 是复核所依据证据 bundle 的稳定身份（32 位小写 hex）。
	EvidenceID string `json:"evidence_id"`
	// Reviewer 是声明者身份（人 / agent 会话；非空）。
	Reviewer string `json:"reviewer"`
	// Role 是声明者的角色（reviewer / approver）。
	Role Role `json:"role"`
	// Decision 是复核结论（approved / rejected / challenged / incomplete）。
	Decision Decision `json:"decision"`
	// Reason 是结论理由：除 `approved` 外必填（`approved` 可以是「无异议」）。
	Reason string `json:"reason"`
	// ReportRef 是复核报告坐标（`approved` / `rejected` 必填，须含 `://`）。
	ReportRef string `json:"report_ref"`
	// ReportHash 是复核报告内容指纹（`approved` / `rejected` 必填，64 位小写 hex）。
	ReportHash string `json:"report_hash"`
	// ChallengeRefs 是挑战坐标（`challenged` 必填，≥1，去重升序）。
	ChallengeRefs []string `json:"challenge_refs"`
	// DecidedAt 是决策时刻（RFC3339 UTC 秒级，`Z` 结尾）。
	DecidedAt string `json:"decided_at"`
}

// Validate 校验声明的**形状**与「决策 ↔ 证据」耦合（不判角色分离：那是 T3 / T4）。
//
// 逐项点名：身份与词表 → 报告坐标（按决策）→ 理由（按决策）→ 挑战坐标 → 时刻 →
// 最后复算 `review_id`。任何一项不合法都拒，不存在「默认允许」。
func (a Attestation) Validate() error {
	if err := validateLowerHex("review_id", a.ReviewID, 32); err != nil {
		return err
	}
	if !a.Chain.Valid() {
		return fmt.Errorf("chain %q 不在两值内（investment / technical）", a.Chain)
	}
	if err := validateLowerHex("definition_hash", a.DefinitionHash, 64); err != nil {
		return err
	}
	if err := validateLowerHex("evidence_id", a.EvidenceID, 32); err != nil {
		return err
	}
	if strings.TrimSpace(a.Reviewer) == "" {
		return fmt.Errorf("reviewer 必填（复核声明必须说明是谁签的）")
	}
	if !a.Role.Valid() {
		return fmt.Errorf("role %q 不在两值内（reviewer / approver）", a.Role)
	}
	if !a.Decision.Valid() {
		return fmt.Errorf("decision %q 不在四值内（approved / rejected / challenged / incomplete）", a.Decision)
	}

	if err := validateReport(a.Decision, a.ReportRef, a.ReportHash); err != nil {
		return err
	}

	if a.Decision == DecisionApproved {
		// approved 允许空理由（「无异议」不需要辩解），其余决策必须说明为什么。
	} else if strings.TrimSpace(a.Reason) == "" {
		return fmt.Errorf("reason 必填（decision=%s 必须说明为什么，approved 才允许空理由）", a.Decision)
	}

	if a.Decision == DecisionChallenged {
		if len(a.ChallengeRefs) == 0 {
			return fmt.Errorf("challenge_refs 至少需要一项（challenged 没有挑战坐标就只是断言）")
		}
	} else if len(a.ChallengeRefs) > 0 {
		return fmt.Errorf("challenge_refs 只属于 challenged（decision=%s 不得夹带挑战坐标）", a.Decision)
	}
	for i, ref := range a.ChallengeRefs {
		if strings.TrimSpace(ref) == "" {
			return fmt.Errorf("challenge_refs[%d] 是空白", i)
		}
		if !strings.Contains(ref, "://") {
			return fmt.Errorf("challenge_refs[%d]=%q 必须是可寻址坐标（scheme://...）", i, ref)
		}
		if i > 0 && ref <= a.ChallengeRefs[i-1] {
			return fmt.Errorf("challenge_refs 必须去重且升序，challenge_refs[%d]=%q 不大于前一项 %q", i, ref, a.ChallengeRefs[i-1])
		}
	}

	if err := validateDecidedAt(a.DecidedAt); err != nil {
		return err
	}

	wantID, err := a.ComputeReviewID()
	if err != nil {
		return fmt.Errorf("review_id 无法复算：%v", err)
	}
	if a.ReviewID != wantID {
		return fmt.Errorf("review_id=%q 与复算值 %q 不一致（声明身份必须由内容派生，不得自报）", a.ReviewID, wantID)
	}
	return nil
}

// validateReport 判报告坐标与决策的耦合：
//   - `approved` / `rejected`：坐标与指纹都必填；
//   - 其余决策：允许缺省，但**给了就必须合法**（半张坐标不得冒充报告）。
func validateReport(decision Decision, ref, hash string) error {
	if decision.requiresReport() {
		if strings.TrimSpace(ref) == "" {
			return fmt.Errorf("report_ref 必填（decision=%s 必须带复核报告坐标）", decision)
		}
		if !strings.Contains(ref, "://") {
			return fmt.Errorf("report_ref=%q 必须是可寻址坐标（scheme://...）", ref)
		}
		if err := validateLowerHex("report_hash", hash, 64); err != nil {
			return fmt.Errorf("decision=%s：%v", decision, err)
		}
		return nil
	}
	if strings.TrimSpace(ref) != "" {
		if !strings.Contains(ref, "://") {
			return fmt.Errorf("report_ref=%q 必须是可寻址坐标（scheme://...）", ref)
		}
	}
	if strings.TrimSpace(hash) != "" {
		if err := validateLowerHex("report_hash", hash, 64); err != nil {
			return err
		}
	}
	return nil
}

// ComputeReviewID 用声明内容派生身份（32 位小写 hex = 域标签 hash 的前 32 字符）。
//
// 入参只含身份相关的七项；`reason` / `report_*` / `challenge_refs` 是结论内容，
// 不进身份 —— 否则同一份声明换个理由就成了「另一条声明」，账本无法按身份去重。
func (a Attestation) ComputeReviewID() (string, error) {
	return ComputeReviewID(a.Chain, a.DefinitionHash, a.EvidenceID, a.Reviewer, a.Role, a.Decision, a.DecidedAt)
}

// ComputeReviewID 派生复核声明身份（32 位小写 hex）。
//
// 域标签 `tellurion.review.attestation_id/v1`，canonical 字段序**字母序**：
// `chain, decision, decided_at, definition_hash, evidence_id, reviewer, role`。
// 任一词表值不在闭集内即拒：拼错的链 / 角色 / 决策派生出的身份无法与任何真实声明对上。
func ComputeReviewID(chain Chain, definitionHash, evidenceID, reviewer string, role Role, decision Decision, decidedAt string) (string, error) {
	if !chain.Valid() {
		return "", fmt.Errorf("chain %q 不在两值内（investment / technical）", chain)
	}
	if !role.Valid() {
		return "", fmt.Errorf("role %q 不在两值内（reviewer / approver）", role)
	}
	if !decision.Valid() {
		return "", fmt.Errorf("decision %q 不在四值内（approved / rejected / challenged / incomplete）", decision)
	}
	if err := validateLowerHex("definition_hash", definitionHash, 64); err != nil {
		return "", err
	}
	if err := validateLowerHex("evidence_id", evidenceID, 32); err != nil {
		return "", err
	}
	if strings.TrimSpace(reviewer) == "" {
		return "", fmt.Errorf("reviewer 必填（身份不能由空串派生）")
	}
	if err := validateDecidedAt(decidedAt); err != nil {
		return "", err
	}

	parts := []struct{ key, value string }{
		{"chain", string(chain)},
		{"decision", string(decision)},
		{"decided_at", decidedAt},
		{"definition_hash", definitionHash},
		{"evidence_id", evidenceID},
		{"reviewer", reviewer},
		{"role", string(role)},
	}
	fields := make([]canonical.Field, 0, len(parts))
	for _, part := range parts {
		encoded, err := canonical.String(part.value)
		if err != nil {
			return "", fmt.Errorf("%s 无法编码：%v", part.key, err)
		}
		fields = append(fields, canonical.Field{Key: part.key, Value: encoded})
	}
	full := canonical.Hash(attestationIDDomain, []byte(canonical.Object(fields)))
	return full[:32], nil
}

// validateDecidedAt 校验决策时刻是 RFC3339 UTC 秒级、`Z` 结尾。
func validateDecidedAt(value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("decided_at 必填（复核必须有决策时刻）")
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return fmt.Errorf("decided_at=%q 不是 RFC3339 时间戳：%v", value, err)
	}
	if !strings.HasSuffix(value, "Z") {
		return fmt.Errorf("decided_at=%q 必须以 Z 结尾（UTC 口径，不得写时区偏移）", value)
	}
	if parsed.Nanosecond() != 0 {
		return fmt.Errorf("decided_at=%q 带小数秒：决策时刻必须秒级", value)
	}
	if parsed.Format(time.RFC3339) != value {
		return fmt.Errorf("decided_at=%q 不是规范写法（秒级 UTC 应写成 %q）", value, parsed.Format(time.RFC3339))
	}
	return nil
}

// validateLowerHex 校验「小写 hex + 定长」的身份字段（32 / 64）。
func validateLowerHex(field, value string, length int) error {
	if value == "" {
		return fmt.Errorf("%s 必填（身份缺失即拒，不得用空串补）", field)
	}
	if len(value) != length {
		return fmt.Errorf("%s 必须是 %d 位小写 hex，得到 %d 位 %q", field, length, len(value), value)
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return fmt.Errorf("%s 必须是 %d 位小写 hex，第 %d 位 %q 不合法", field, length, i, string(c))
		}
	}
	return nil
}
