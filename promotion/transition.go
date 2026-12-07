package promotion

// transition.go 是迁移账本行的形状（`run.strategy_promotions`，append-only）。
//
// 一行 = 一次状态迁移的**事实**：谁（actor）、为什么（reason）、凭什么
// （evidence_id / evidence_hash / evidence_refs）、什么时候（decided_at）。
// 账本主键 `(definition_hash, ladder_version)`，追加不修改：回退也是一条新行，
// 不是把旧行删掉或覆盖。
//
// canonical 口径（设计 §4）：
//
//	row_hash = lower_hex(sha256("tellurion.promotion.transition/v1" + "\n" + canonical_bytes))
//
// canonical 字段序 = 结构体声明序，字符串标准转义，`evidence_refs` 按调用方给的
// 顺序写（`Validate` 要求已去重升序），不含任何自引用字段。
// 字节规则仍只有一份实现，住在 `canonical/`。

import (
	"fmt"
	"strings"
	"time"

	"github.com/ruoxizhnya/tellurion-contracts/canonical"
)

// transitionDomain 是迁移行内容指纹的域标签（逐字节冻结，换 = 换语义）。
const transitionDomain = "tellurion.promotion.transition/v1"

// Transition 是一条策略晋级迁移行（append-only 账本行）。
//
// 字段与 `run.strategy_promotions` 的列一一对应；`EvidenceRefs` 是支撑这条迁移的
// 全部证据坐标（可多条：投资验证 + 技术验证 + 差异结论）。`DecidedAt` 必须是
// RFC3339 UTC 秒级 `Z` 结尾的时间戳 —— 带时区偏移或小数秒会让同一个决策在两台
// 机器上落成两个字节串。
type Transition struct {
	// DefinitionHash 是策略定义身份（64 位小写 hex）。
	DefinitionHash string `json:"definition_hash"`
	// From 是迁移前阶段。
	From Stage `json:"from"`
	// To 是迁移后阶段（`Validate` 只判两值都合法且不相等；相邻性归调用方用 Next/Prev 判）。
	To Stage `json:"to"`
	// Actor 是发起迁移的身份（人 / agent 会话；非空）。
	Actor string `json:"actor"`
	// Reason 是迁移理由（非空；「为什么现在动」必须写下来）。
	Reason string `json:"reason"`
	// EvidenceID 是所依据 bundle 的稳定身份（32 位小写 hex）。
	EvidenceID string `json:"evidence_id"`
	// EvidenceHash 是所依据 bundle 的内容指纹（64 位小写 hex）。
	EvidenceHash string `json:"evidence_hash"`
	// EvidenceRefs 是证据坐标（非空；每项 `scheme://`；去重升序）。
	EvidenceRefs []string `json:"evidence_refs"`
	// DecidedAt 是决策时刻（RFC3339 UTC 秒级，`Z` 结尾）。
	DecidedAt string `json:"decided_at"`
}

// Validate 校验迁移行的**形状**（不判准入：门禁归 orchestration T3）。
//
// 逐项点名：定义身份 / from / to / actor / reason / evidence_id / evidence_hash /
// evidence_refs / decided_at。任何一项不合法都拒，不存在「默认允许」。
func (t Transition) Validate() error {
	if err := validateLowerHex("definition_hash", t.DefinitionHash, 64); err != nil {
		return err
	}
	if !t.From.Valid() {
		return fmt.Errorf("from %q 不在 8 级阶梯内（draft / research_ready / event_validated / independently_challenged / shadow / forward_paper / champion_candidate / frozen_champion）", t.From)
	}
	if !t.To.Valid() {
		return fmt.Errorf("to %q 不在 8 级阶梯内（draft / research_ready / event_validated / independently_challenged / shadow / forward_paper / champion_candidate / frozen_champion）", t.To)
	}
	if t.From == t.To {
		return fmt.Errorf("from 与 to 都是 %s：迁移行必须真的换了阶段（原地不动不是一次迁移）", t.From)
	}
	if strings.TrimSpace(t.Actor) == "" {
		return fmt.Errorf("actor 必填（任何一次迁移都必须有可追责的发起者）")
	}
	if strings.TrimSpace(t.Reason) == "" {
		return fmt.Errorf("reason 必填（迁移理由不能留空，否则审计只能看到「它变了」）")
	}
	if err := validateLowerHex("evidence_id", t.EvidenceID, 32); err != nil {
		return err
	}
	if err := validateLowerHex("evidence_hash", t.EvidenceHash, 64); err != nil {
		return err
	}
	if len(t.EvidenceRefs) == 0 {
		return fmt.Errorf("evidence_refs 至少需要一项（没有证据坐标的迁移不可复核）")
	}
	for i, ref := range t.EvidenceRefs {
		if strings.TrimSpace(ref) == "" {
			return fmt.Errorf("evidence_refs[%d] 是空白", i)
		}
		if !strings.Contains(ref, "://") {
			return fmt.Errorf("evidence_refs[%d]=%q 必须是可寻址坐标（scheme://...）", i, ref)
		}
		if i > 0 && ref <= t.EvidenceRefs[i-1] {
			return fmt.Errorf("evidence_refs 必须去重且升序，evidence_refs[%d]=%q 不大于前一项 %q", i, ref, t.EvidenceRefs[i-1])
		}
	}
	if err := validateDecidedAt(t.DecidedAt); err != nil {
		return err
	}
	return nil
}

// ContentHash 派生迁移行的内容指纹（64 位小写 hex）。
//
// canonical 字段序 = 结构体声明序：`definition_hash, from, to, actor, reason,
// evidence_id, evidence_hash, evidence_refs, decided_at`。本函数不排序、不改值：
// `evidence_refs` 按调用方给的顺序写（`Validate` 已要求它升序）。
func (t Transition) ContentHash() (string, error) {
	pairs := []struct{ key, value string }{
		{"definition_hash", t.DefinitionHash},
		{"from", string(t.From)},
		{"to", string(t.To)},
		{"actor", t.Actor},
		{"reason", t.Reason},
		{"evidence_id", t.EvidenceID},
		{"evidence_hash", t.EvidenceHash},
	}
	fields := make([]canonical.Field, 0, 9)
	for _, pair := range pairs {
		encoded, err := canonical.String(pair.value)
		if err != nil {
			return "", fmt.Errorf("%s 无法编码：%v", pair.key, err)
		}
		fields = append(fields, canonical.Field{Key: pair.key, Value: encoded})
	}
	refs, err := canonical.StringArray(t.EvidenceRefs)
	if err != nil {
		return "", fmt.Errorf("evidence_refs 无法编码：%v", err)
	}
	fields = append(fields, canonical.Field{Key: "evidence_refs", Value: refs})
	decidedAt, err := canonical.String(t.DecidedAt)
	if err != nil {
		return "", fmt.Errorf("decided_at 无法编码：%v", err)
	}
	fields = append(fields, canonical.Field{Key: "decided_at", Value: decidedAt})
	return canonical.Hash(transitionDomain, []byte(canonical.Object(fields))), nil
}

// validateDecidedAt 校验决策时刻是 RFC3339 UTC 秒级、`Z` 结尾。
//
// 三条都要：可解析（形状），`Z` 字面（口径，不写 `+00:00`），无小数秒
// （秒级的同一个决策必须得到同一字节串）。
func validateDecidedAt(value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("decided_at 必填（迁移必须有决策时刻）")
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return fmt.Errorf("decided_at=%q 不是 RFC3339 时间戳：%v", value, err)
	}
	if !strings.HasSuffix(value, "Z") {
		return fmt.Errorf("decided_at=%q 必须以 Z 结尾（UTC 口径，不得写时区偏移）", value)
	}
	if parsed.Location() != time.UTC {
		return fmt.Errorf("decided_at=%q 不是 UTC（解析出 %s）", value, parsed.Location())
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
