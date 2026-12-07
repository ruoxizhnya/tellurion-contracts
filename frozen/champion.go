// Package frozen 是冠军冻结点（冻结节）的**纯形状**（V3 M2 T1b，`v0.28.0`）。
//
// 本包只回答两个形状问题（设计 `v3-0-m2-implementation-design.md` §3.5 / §4）：
//
//  1. **冻结节长什么样**：`Champion`（策略版本 / 制品 hash / 协议与证据引用 / 两份复核 /
//     批准人与时刻 / 冻结集指纹）；
//  2. **两个身份怎么算**：`set_hash`（冻结集内容指纹，域标签
//     `tellurion.champion.frozen_set/v1`）与 `freeze_id`（冻结节身份，域标签
//     `tellurion.champion.freeze_id/v1`）。
//
// **本包刻意不做冻结期写入拒绝与解冻审计**：那是 strategy T4 的职责（`frozen_champions`
// 只追加 + 解冻必须带 actor/reason/ref）。在契约层实现「冻结期拒写」需要存储状态，
// 本包零 I/O、零时钟、零存储（ADR-0004）：`approved_at` 由调用方给，包不读时钟。
//
// canonical 字节规则只有一份，住在 `canonical/`；本文件只决定字段序与域标签：
//
//	set_hash  = lower_hex(sha256("tellurion.champion.frozen_set/v1" + "\n" + canonical))
//	freeze_id = lower_hex(sha256("tellurion.champion.freeze_id/v1" + "\n" + canonical))[0:32]
//
// 两条字段序都是**字母序**（与复核声明同口径）：冻结集的书写顺序不是语义，
// 字段序必须与结构体声明序解耦；`review_refs` 编码前排副本，不改调用方切片。

package frozen

import (
	"fmt"
	"strings"
	"time"

	"github.com/ruoxizhnya/tellurion-contracts/canonical"
)

// 两个域标签逐字节冻结：换标签 = 换 hash 语义 = 必须升版本，不得就地改。
const (
	// frozenSetDomain 是 `set_hash` 的域标签。
	frozenSetDomain = "tellurion.champion.frozen_set/v1"
	// freezeIDDomain 是 `freeze_id` 的域标签。
	freezeIDDomain = "tellurion.champion.freeze_id/v1"
)

// Champion 是冠军冻结点（`frozen_champions` 的 wire 形状）。
//
// 字段齐全才出 `set_hash`；`set_hash` 覆盖除自身外的全部字段，`freeze_id` 覆盖
// 「哪个冻结集 + 谁批的 + 何时批的」。冻结节只追加：旧冻结节永久可读，
// 解冻是另一条审计，不是修改这一行。
type Champion struct {
	// FreezeID 是冻结节身份（32 位小写 hex），必须等于 `ComputeFreezeID`。
	FreezeID string `json:"freeze_id"`
	// DefinitionHash 是被冻结策略的定义身份（64 位小写 hex）。
	DefinitionHash string `json:"definition_hash"`
	// ArtifactHash 是策略制品指纹（64 位小写 hex）。
	ArtifactHash string `json:"artifact_hash"`
	// VersionHash 是策略版本指纹（64 位小写 hex）。
	VersionHash string `json:"version_hash"`
	// ProtocolRef 是冻结时生效的研究协议引用（必填）。
	ProtocolRef string `json:"protocol_ref"`
	// EvidenceID 是支撑冻结的证据 bundle 稳定身份（32 位小写 hex）。
	EvidenceID string `json:"evidence_id"`
	// EvidenceHash 是证据 bundle 的内容指纹（64 位小写 hex）。
	EvidenceHash string `json:"evidence_hash"`
	// ReviewRefs 是投资 + 技术两份复核的报告坐标（≥2，去重升序）。
	ReviewRefs []string `json:"review_refs"`
	// ApprovedBy 是批准人身份（必填；人，不是 agent）。
	ApprovedBy string `json:"approved_by"`
	// ApprovedAt 是批准时刻（RFC3339 UTC 秒级，`Z` 结尾）。
	ApprovedAt string `json:"approved_at"`
	// SetHash 是冻结集内容指纹（64 位小写 hex），必须等于 `ComputeSetHash()`。
	SetHash string `json:"set_hash"`
}

// Validate 校验冻结点的形状与自洽（不判「现在能不能冻结」：冻结期写入由 T4 判）。
//
// 逐项点名：身份 → 四个内容 hash → 协议 / 证据 / 批准人 → 复核坐标 → 时刻 →
// `set_hash` 复算 → `freeze_id` 复算。
func (c Champion) Validate() error {
	if err := validateLowerHex("freeze_id", c.FreezeID, 32); err != nil {
		return err
	}
	for _, field := range []struct{ name, value string }{
		{"definition_hash", c.DefinitionHash},
		{"artifact_hash", c.ArtifactHash},
		{"version_hash", c.VersionHash},
		{"evidence_hash", c.EvidenceHash},
	} {
		if err := validateLowerHex(field.name, field.value, 64); err != nil {
			return err
		}
	}
	if strings.TrimSpace(c.ProtocolRef) == "" {
		return fmt.Errorf("protocol_ref 必填（冻结必须写明生效的是哪份协议）")
	}
	if err := validateLowerHex("evidence_id", c.EvidenceID, 32); err != nil {
		return err
	}
	if strings.TrimSpace(c.ApprovedBy) == "" {
		return fmt.Errorf("approved_by 必填（冻结必须有人类批准人）")
	}
	if len(c.ReviewRefs) < 2 {
		return fmt.Errorf("review_refs 至少需要两项（投资 + 技术两条复核链各一份报告），得到 %d", len(c.ReviewRefs))
	}
	for i, ref := range c.ReviewRefs {
		if strings.TrimSpace(ref) == "" {
			return fmt.Errorf("review_refs[%d] 是空白", i)
		}
		if !strings.Contains(ref, "://") {
			return fmt.Errorf("review_refs[%d]=%q 必须是可寻址坐标（scheme://...）", i, ref)
		}
		if i > 0 && ref <= c.ReviewRefs[i-1] {
			return fmt.Errorf("review_refs 必须去重且升序，review_refs[%d]=%q 不大于前一项 %q", i, ref, c.ReviewRefs[i-1])
		}
	}
	if err := validateApprovedAt(c.ApprovedAt); err != nil {
		return err
	}

	if err := validateLowerHex("set_hash", c.SetHash, 64); err != nil {
		return err
	}
	wantSet, err := c.ComputeSetHash()
	if err != nil {
		return fmt.Errorf("set_hash 无法复算：%v", err)
	}
	if c.SetHash != wantSet {
		return fmt.Errorf("set_hash=%q 与复算值 %q 不一致（冻结集指纹必须由内容派生，不得自报）", c.SetHash, wantSet)
	}
	wantID, err := ComputeFreezeID(c.SetHash, c.ApprovedBy, c.ApprovedAt)
	if err != nil {
		return fmt.Errorf("freeze_id 无法复算：%v", err)
	}
	if c.FreezeID != wantID {
		return fmt.Errorf("freeze_id=%q 与复算值 %q 不一致（冻结节身份必须由 set_hash + 批准信息派生）", c.FreezeID, wantID)
	}
	return nil
}

// ComputeSetHash 派生冻结集内容指纹（64 位小写 hex）。
//
// canonical 字段序**字母序**（不含 `set_hash` 自身）：
// `approved_at, approved_by, artifact_hash, definition_hash, evidence_hash,
// evidence_id, protocol_ref, review_refs, version_hash`。
// `review_refs` 先排副本再编码（`Validate` 要求已升序，这里仍排一次：编码函数
// 不得依赖调用方守规矩）。
func (c Champion) ComputeSetHash() (string, error) {
	refs, err := canonical.StringArray(canonical.SortStrings(c.ReviewRefs))
	if err != nil {
		return "", fmt.Errorf("review_refs 无法编码：%v", err)
	}
	parts := []struct{ key, value string }{
		{"approved_at", c.ApprovedAt},
		{"approved_by", c.ApprovedBy},
		{"artifact_hash", c.ArtifactHash},
		{"definition_hash", c.DefinitionHash},
		{"evidence_hash", c.EvidenceHash},
		{"evidence_id", c.EvidenceID},
		{"protocol_ref", c.ProtocolRef},
	}
	fields := make([]canonical.Field, 0, len(parts)+2)
	for _, part := range parts {
		encoded, err := canonical.String(part.value)
		if err != nil {
			return "", fmt.Errorf("%s 无法编码：%v", part.key, err)
		}
		fields = append(fields, canonical.Field{Key: part.key, Value: encoded})
	}
	fields = append(fields, canonical.Field{Key: "review_refs", Value: refs})
	versionHash, err := canonical.String(c.VersionHash)
	if err != nil {
		return "", fmt.Errorf("version_hash 无法编码：%v", err)
	}
	fields = append(fields, canonical.Field{Key: "version_hash", Value: versionHash})
	return canonical.Hash(frozenSetDomain, []byte(canonical.Object(fields))), nil
}

// ComputeFreezeID 派生冻结节身份（32 位小写 hex = 域标签 hash 的前 32 字符）。
//
// 域标签 `tellurion.champion.freeze_id/v1`，canonical 字段序**字母序**：
// `approved_at, approved_by, set_hash`。三项任一为空即拒：空身份派生出的 id
// 会与「缺失」这个事实绑定，无法与任何真实批准对上。
func ComputeFreezeID(setHash, approvedBy, approvedAt string) (string, error) {
	if err := validateLowerHex("set_hash", setHash, 64); err != nil {
		return "", err
	}
	if strings.TrimSpace(approvedBy) == "" {
		return "", fmt.Errorf("approved_by 必填（身份不能由空串派生）")
	}
	if err := validateApprovedAt(approvedAt); err != nil {
		return "", err
	}
	approvedAtField, err := canonical.String(approvedAt)
	if err != nil {
		return "", fmt.Errorf("approved_at 无法编码：%v", err)
	}
	approvedByField, err := canonical.String(approvedBy)
	if err != nil {
		return "", fmt.Errorf("approved_by 无法编码：%v", err)
	}
	setHashField, err := canonical.String(setHash)
	if err != nil {
		return "", fmt.Errorf("set_hash 无法编码：%v", err)
	}
	body := canonical.Object([]canonical.Field{
		{Key: "approved_at", Value: approvedAtField},
		{Key: "approved_by", Value: approvedByField},
		{Key: "set_hash", Value: setHashField},
	})
	full := canonical.Hash(freezeIDDomain, []byte(body))
	return full[:32], nil
}

// validateApprovedAt 校验批准时刻是 RFC3339 UTC 秒级、`Z` 结尾。
func validateApprovedAt(value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("approved_at 必填（冻结必须有批准时刻）")
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return fmt.Errorf("approved_at=%q 不是 RFC3339 时间戳：%v", value, err)
	}
	if !strings.HasSuffix(value, "Z") {
		return fmt.Errorf("approved_at=%q 必须以 Z 结尾（UTC 口径，不得写时区偏移）", value)
	}
	if parsed.Nanosecond() != 0 {
		return fmt.Errorf("approved_at=%q 带小数秒：批准时刻必须秒级", value)
	}
	if parsed.Format(time.RFC3339) != value {
		return fmt.Errorf("approved_at=%q 不是规范写法（秒级 UTC 应写成 %q）", value, parsed.Format(time.RFC3339))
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
