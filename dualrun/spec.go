// Package dualrun 是策略双跑（候选链 vs 当前权威链）的**纯形状**（V3 M3 T1a）。
//
// 本包只回答五个形状问题（设计 `v3-0-m3-implementation-design.md` §4.1 / §5）：
//
//  1. **双跑预注册长什么样**：`Spec`（两链定义身份 / 冻结点锚 / 窗口 / 各引用 / 注册人）；
//  2. **容差表长什么样**：`Tolerance` + `ToleranceItem`（五维、逐指标、绝对/相对容差、最小样本）；
//  3. **日账一行长什么样**：`DailyRecord` + `ChainDay` / `DiffConclusion`（两链当日状态与四值结论）；
//  4. **日账指纹怎么算**：`DailyRecord.ComputeHash`（域标签 `tellurion.dualrun.daily/v1`）；
//  5. **权威切换记录长什么样**：`AuthoritySwitch`（append-only 的单行事实）。
//
// **本包刻意不实现状态机、不做调度、不做 I/O**：按日跑两链、`(dual_run_id, trading_day)`
// 唯一约束与幂等、候选失败隔离、切换先要求 `champion_candidate` 且必须人类批准，分别归
// orchestration T2 / core T3。在契约层实现调度会让「契约能过 ⟹ 可以开跑 / 可以切换」
// 这个假判据成立。
//
// canonical 字节规则只有一份，住在 `canonical/`；本包只决定字段序与域标签：
//
//	spec_hash    = lower_hex(sha256("tellurion.dualrun.spec/v1" + "\n" + canonical))
//	content_hash = lower_hex(sha256("tellurion.dualrun.tolerance/v1" + "\n" + canonical))
//	daily_hash   = lower_hex(sha256("tellurion.dualrun.daily/v1" + "\n" + canonical))
//	switch_hash  = lower_hex(sha256("tellurion.dualrun.authority_switch/v1" + "\n" + canonical))
//
// canonical 字段序 = 结构体声明序（各对象**不含自己的 hash 字段**，避免自引用）；
// 集合字段（容差条目 / 决策号 / 超差条目 / 归因）编码前先排**副本**，不改调用方切片 ——
// 书写顺序不得改变同一行的指纹。
//
// 本包零 I/O、零时钟、零存储（ADR-0004）：`registered_at` / `decided_at` 由调用方给，
// 包不读时钟。
package dualrun

import (
	"fmt"
	"strings"
	"time"

	"github.com/ruoxizhnya/tellurion-contracts/canonical"
)

// specDomain 是 `spec_hash` 的域标签（逐字节冻结：换标签 = 换 hash 语义）。
const specDomain = "tellurion.dualrun.spec/v1"

// dateLayout 是窗口与日账的日期口径（`YYYY-MM-DD`，不带时区）。
const dateLayout = "2006-01-02"

// Spec 是双跑的预注册 spec（`run.dual_run_specs` 的 wire 形状，append-only）。
//
// 未注册（`spec_hash` 空 / 缺 `tolerance_ref` / 缺 `authority_freeze_id`）不得启动；
// `spec_hash` 由内容派生，注册后改任何一项 = 新 spec，不是「就地更新同一份预注册」。
// 两链必须同窗口、同日历、同股票池、同成本、同风险、同基线、同口径锁
// （`universe_ref` / `cost_model_ref` / `risk_policy_ref` / `baseline_ref` / `shadow_spec_hash`
// 各只有一份，形状上就没有「两链各带一套」的余地）。
type Spec struct {
	// DualRunID 是双跑标识（32 位小写 hex，orchestration 生成）。
	DualRunID string `json:"dual_run_id"`
	// CandidateDefinitionHash 是候选策略的定义身份（64 位小写 hex）。
	CandidateDefinitionHash string `json:"candidate_definition_hash"`
	// CandidatePaperID 是候选 ForwardPaper 的标识（必填）。
	CandidatePaperID string `json:"candidate_paper_id"`
	// AuthorityDefinitionHash 是当前权威策略的定义身份（64 位小写 hex）。
	AuthorityDefinitionHash string `json:"authority_definition_hash"`
	// AuthorityFreezeID 是当前权威冻结点的 `freeze_id`（32 位小写 hex）；
	// 没有冻结点 ⇒ 不得双跑（身份缺失即拒，不得用空串补）。
	AuthorityFreezeID string `json:"authority_freeze_id"`
	// WindowStart 是双跑窗口起始日（`YYYY-MM-DD`，闭区间）。
	WindowStart string `json:"window_start"`
	// WindowEnd 是双跑窗口结束日（`YYYY-MM-DD`，闭区间，不得早于 WindowStart）。
	WindowEnd string `json:"window_end"`
	// CalendarRef 是交易日历引用（必填）。
	CalendarRef string `json:"calendar_ref"`
	// UniverseRef 是股票池引用（两链必须同一 universe，形状上只有一份）。
	UniverseRef string `json:"universe_ref"`
	// CostModelRef 是成本口径引用（两链同一）。
	CostModelRef string `json:"cost_model_ref"`
	// RiskPolicyRef 是风险策略引用（两链同一）。
	RiskPolicyRef string `json:"risk_policy_ref"`
	// BaselineRef 是基线引用（两链同一；没有基线的比较不可复核）。
	BaselineRef string `json:"baseline_ref"`
	// ToleranceRef 是容差表引用（`dual_run_tolerance/v1` 的 id + hash）。
	ToleranceRef string `json:"tolerance_ref"`
	// ShadowSpecHash 是口径锁（core 实际生效值，64 位小写 hex；两链必须同一）。
	ShadowSpecHash string `json:"shadow_spec_hash"`
	// RegisteredBy 是注册人身份（人；`agent:` 前缀可以注册，但不得注册带切换意图的 spec ——
	// 意图判定归 T2 / T3，本包只判形状）。
	RegisteredBy string `json:"registered_by"`
	// RegisteredAt 是注册时刻（RFC3339 UTC 秒级，`Z` 结尾）。
	RegisteredAt string `json:"registered_at"`
	// SpecHash 是内容指纹（64 位小写 hex），必须等于 `ComputeSpecHash()`。
	SpecHash string `json:"spec_hash"`
}

// Validate 校验预注册 spec 的形状（不判「这条候选是否有资格开跑」：那是 T2 / T3 的职责）。
//
// 逐项点名：引用与 Paper 身份 → 两链定义身份 / 冻结点 / 口径锁 → 窗口 → 注册时刻 →
// 最后复算 `spec_hash`。任何一项不合法都拒，不存在「默认允许」。
func (s Spec) Validate() error {
	for _, field := range []struct {
		name  string
		value string
	}{
		{"candidate_paper_id", s.CandidatePaperID},
		{"calendar_ref", s.CalendarRef},
		{"universe_ref", s.UniverseRef},
		{"cost_model_ref", s.CostModelRef},
		{"risk_policy_ref", s.RiskPolicyRef},
		{"baseline_ref", s.BaselineRef},
		{"tolerance_ref", s.ToleranceRef},
		{"registered_by", s.RegisteredBy},
	} {
		if strings.TrimSpace(field.value) == "" {
			return fmt.Errorf("%s 必填（缺失即拒，不得用空串补）", field.name)
		}
	}
	if err := validateLowerHex("dual_run_id", s.DualRunID, 32); err != nil {
		return err
	}
	if err := validateLowerHex("candidate_definition_hash", s.CandidateDefinitionHash, 64); err != nil {
		return err
	}
	if err := validateLowerHex("authority_definition_hash", s.AuthorityDefinitionHash, 64); err != nil {
		return err
	}
	if err := validateLowerHex("authority_freeze_id", s.AuthorityFreezeID, 32); err != nil {
		return err
	}
	if err := validateLowerHex("shadow_spec_hash", s.ShadowSpecHash, 64); err != nil {
		return err
	}

	start, err := parseDate("window_start", s.WindowStart)
	if err != nil {
		return err
	}
	end, err := parseDate("window_end", s.WindowEnd)
	if err != nil {
		return err
	}
	if start.After(end) {
		return fmt.Errorf("window_start=%q 晚于 window_end=%q（窗口为空或反向）", s.WindowStart, s.WindowEnd)
	}

	if err := validateTimestamp("registered_at", s.RegisteredAt); err != nil {
		return err
	}

	if err := validateLowerHex("spec_hash", s.SpecHash, 64); err != nil {
		return err
	}
	want, err := s.ComputeSpecHash()
	if err != nil {
		return fmt.Errorf("spec_hash 无法复算：%v", err)
	}
	if s.SpecHash != want {
		return fmt.Errorf("spec_hash=%q 与复算值 %q 不一致（预注册指纹必须由内容派生，不得自报）", s.SpecHash, want)
	}
	return nil
}

// ComputeSpecHash 用内容派生预注册指纹（64 位小写 hex）。
//
// canonical 字段序 = 结构体声明序（**不含** `spec_hash` 自身），空值写 `""`、不省略键。
func (s Spec) ComputeSpecHash() (string, error) {
	parts := []struct{ key, value string }{
		{"dual_run_id", s.DualRunID},
		{"candidate_definition_hash", s.CandidateDefinitionHash},
		{"candidate_paper_id", s.CandidatePaperID},
		{"authority_definition_hash", s.AuthorityDefinitionHash},
		{"authority_freeze_id", s.AuthorityFreezeID},
		{"window_start", s.WindowStart},
		{"window_end", s.WindowEnd},
		{"calendar_ref", s.CalendarRef},
		{"universe_ref", s.UniverseRef},
		{"cost_model_ref", s.CostModelRef},
		{"risk_policy_ref", s.RiskPolicyRef},
		{"baseline_ref", s.BaselineRef},
		{"tolerance_ref", s.ToleranceRef},
		{"shadow_spec_hash", s.ShadowSpecHash},
		{"registered_by", s.RegisteredBy},
		{"registered_at", s.RegisteredAt},
	}
	fields := make([]canonical.Field, 0, len(parts))
	for _, part := range parts {
		encoded, err := canonical.String(part.value)
		if err != nil {
			return "", fmt.Errorf("%s 无法编码：%v", part.key, err)
		}
		fields = append(fields, canonical.Field{Key: part.key, Value: encoded})
	}
	return canonical.Hash(specDomain, []byte(canonical.Object(fields))), nil
}

// parseDate 解析 `YYYY-MM-DD` 日期（不接受时区、不接受非规范写法）。
func parseDate(field, value string) (time.Time, error) {
	if strings.TrimSpace(value) == "" {
		return time.Time{}, fmt.Errorf("%s 必填（日期不能留空）", field)
	}
	parsed, err := time.Parse(dateLayout, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("%s=%q 必须是 YYYY-MM-DD 日期：%v", field, value, err)
	}
	if parsed.Format(dateLayout) != value {
		return time.Time{}, fmt.Errorf("%s=%q 不是规范写法（应写成 %q）", field, value, parsed.Format(dateLayout))
	}
	return parsed, nil
}

// validateTimestamp 校验时刻是 RFC3339 UTC 秒级、`Z` 结尾。
func validateTimestamp(field, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s 必填（必须有时刻）", field)
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return fmt.Errorf("%s=%q 不是 RFC3339 时间戳：%v", field, value, err)
	}
	if !strings.HasSuffix(value, "Z") {
		return fmt.Errorf("%s=%q 必须以 Z 结尾（UTC 口径，不得写时区偏移）", field, value)
	}
	if parsed.Nanosecond() != 0 {
		return fmt.Errorf("%s=%q 带小数秒：时刻必须秒级", field, value)
	}
	if parsed.Format(time.RFC3339) != value {
		return fmt.Errorf("%s=%q 不是规范写法（秒级 UTC 应写成 %q）", field, value, parsed.Format(time.RFC3339))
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

// validateNumber 校验数值符合 canonical 数字口径（有限、≤6 位小数）。
//
// 判据只有一份实现（`canonical.Number`）：静默四舍五入会让两个不同的冻结值
// 落成同一个 hash，所以超出即拒，不取整。
func validateNumber(field string, value float64) error {
	if _, err := canonical.Number(value); err != nil {
		return fmt.Errorf("%s 必须是 ≤6 位小数的有限数（不四舍五入）：%v", field, err)
	}
	return nil
}

// validateAddressable 校验引用是可寻址坐标（`scheme://...`）。
func validateAddressable(field, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s 必填（坐标缺失即拒）", field)
	}
	if !strings.Contains(value, "://") {
		return fmt.Errorf("%s=%q 必须是可寻址坐标（scheme://...）", field, value)
	}
	return nil
}
