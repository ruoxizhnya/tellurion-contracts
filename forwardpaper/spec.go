// Package forwardpaper 是前瞻 Paper 的**纯形状**（V3 M2 T1b，`v0.28.0`）。
//
// 本包只回答三个形状问题（设计 `v3-0-m2-implementation-design.md` §3.4 / §4）：
//
//  1. **预注册 spec 长什么样**：`Spec`（身份 / 账户 / 窗口 / 各引用 / 停止条件 / 注册人）；
//  2. **停止条件长什么样**：`StopCondition`（六类闭集 + 阈值量纲）；
//  3. **日循环的一行长什么样**：`RunRecord`（按日一行的状态、计数与错误）。
//
// **本包刻意不实现日循环、不做幂等、不判回退**：按日调度、`(paper_id, trading_day)`
// 唯一约束、停止只触发一次、中断回退到 shadow 全部归 orchestration T7 / core T8。
// 在这里实现调度 = 把运行语义搬进契约仓，也让「契约能过 ⟹ 可以开跑」这个假判据成立。
// `Spec.Validate` 只判「预注册是否填齐、阈值是否在量纲内」，**不**判策略是否有资格开跑。
//
// canonical 字节规则只有一份，住在 `canonical/`；本文件只决定字段序与域标签：
//
//	spec_hash = lower_hex(sha256("tellurion.forwardpaper.spec/v1" + "\n" + canonical))
//
// canonical 字段序 = 结构体声明序（**不含** `spec_hash` 自身，避免自引用）；
// `stop_conditions` 编码前先按 `kind` 升序排**副本**，不改调用方切片 —— 停止条件是
// 集合语义，书写顺序不得改变同一份 spec 的指纹。
//
// 本包零 I/O、零时钟、零存储（ADR-0004）：`registered_at` 由调用方给，包不读时钟。

package forwardpaper

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/ruoxizhnya/tellurion-contracts/canonical"
)

// specDomain 是 `spec_hash` 的域标签（逐字节冻结：换标签 = 换 hash 语义）。
const specDomain = "tellurion.forwardpaper.spec/v1"

// dateLayout 是 spec / run 记录的日期口径（`YYYY-MM-DD`，不带时区）。
const dateLayout = "2006-01-02"

// State 是前瞻 Paper 的状态（五值闭集，`string` 底层）。
type State string

const (
	// StateRegistered：已注册、尚未开跑（未注册 spec 不得进入此前的任何状态）。
	StateRegistered State = "registered"
	// StateRunning：日循环运行中。
	StateRunning State = "running"
	// StateStopped：已按预注册停止条件停止（等待人类确认完成或中止）。
	StateStopped State = "stopped"
	// StateCompleted：按预注册条件正常完成（人类确认）。
	StateCompleted State = "completed"
	// StateAborted：中止（带原因，不得自动回 running）。
	StateAborted State = "aborted"
)

// Valid 报告状态是否在五值闭集内（零值 `""` → false）。
func (s State) Valid() bool {
	switch s {
	case StateRegistered, StateRunning, StateStopped, StateCompleted, StateAborted:
		return true
	default:
		return false
	}
}

// terminal 报告该状态是否已终结（必须写明原因或停止条件）。
func (s State) terminal() bool {
	return s == StateStopped || s == StateCompleted || s == StateAborted
}

// StopKind 是停止条件的类别（六值闭集，`string` 底层）。
type StopKind string

const (
	// StopMaxDrawdown：最大回撤超过阈值即停（阈值 ∈ (0,1]，比率量纲）。
	StopMaxDrawdown StopKind = "max_drawdown"
	// StopTrackingError：跟踪误差超过阈值即停（阈值 ∈ (0,1]，比率量纲）。
	StopTrackingError StopKind = "tracking_error"
	// StopDataGapDays：数据缺口连续天数达到阈值即停（阈值 ≥ 1，整数天）。
	StopDataGapDays StopKind = "data_gap_days"
	// StopCostDrift：成本漂移超过阈值即停（阈值 ∈ (0,1]，比率量纲）。
	StopCostDrift StopKind = "cost_drift"
	// StopMaxCalendarDays：运行日历天数达到阈值即停（阈值 ≥ 1，整数天）。
	StopMaxCalendarDays StopKind = "max_calendar_days"
	// StopManual：人工停止（**无阈值**，threshold 必须为 0）。
	StopManual StopKind = "manual"
)

// Valid 报告停止条件类别是否在六值闭集内（零值 `""` → false）。
func (k StopKind) Valid() bool {
	switch k {
	case StopMaxDrawdown, StopTrackingError, StopDataGapDays, StopCostDrift, StopMaxCalendarDays, StopManual:
		return true
	default:
		return false
	}
}

// ratioKind 报告该类别是比率量纲（阈值 ∈ (0,1]）。
func (k StopKind) ratioKind() bool {
	return k == StopMaxDrawdown || k == StopTrackingError || k == StopCostDrift
}

// daysKind 报告该类别是天数量纲（阈值 ≥ 1 且为整数）。
func (k StopKind) daysKind() bool {
	return k == StopDataGapDays || k == StopMaxCalendarDays
}

// StopCondition 是一条预注册停止条件。
//
// `threshold` 的量纲由 `kind` 决定：比率类 ∈ (0,1]，天数类 ≥ 1 且为整数，
// `manual` 没有阈值（必须为 0）。同一份 spec 里同类条件不得出现两次。
type StopCondition struct {
	// Kind 是停止条件类别（六值闭集）。
	Kind StopKind `json:"kind"`
	// Threshold 是触发阈值（量纲随 Kind，见上）。
	Threshold float64 `json:"threshold"`
	// Note 是人读备注（可空）。
	Note string `json:"note,omitempty"`
}

// Validate 校验一条停止条件：类别合法、阈值有限且在量纲内。
func (c StopCondition) Validate() error {
	if !c.Kind.Valid() {
		return fmt.Errorf("stop_conditions.kind %q 不在六值内（max_drawdown / tracking_error / data_gap_days / cost_drift / max_calendar_days / manual）", c.Kind)
	}
	if math.IsNaN(c.Threshold) || math.IsInf(c.Threshold, 0) {
		return fmt.Errorf("stop_conditions[kind=%s].threshold 必须是有限数，得到 %v", c.Kind, c.Threshold)
	}
	switch {
	case c.Kind == StopManual:
		if c.Threshold != 0 {
			return fmt.Errorf("stop_conditions[kind=manual].threshold 必须为 0（人工停止没有阈值，得到 %v）", c.Threshold)
		}
	case c.Kind.ratioKind():
		if !(c.Threshold > 0 && c.Threshold <= 1) {
			return fmt.Errorf("stop_conditions[kind=%s].threshold 必须在 (0,1] 内（比率量纲），得到 %v", c.Kind, c.Threshold)
		}
	case c.Kind.daysKind():
		if c.Threshold < 1 {
			return fmt.Errorf("stop_conditions[kind=%s].threshold 必须 >= 1（天数量纲），得到 %v", c.Kind, c.Threshold)
		}
		if math.Trunc(c.Threshold) != c.Threshold {
			return fmt.Errorf("stop_conditions[kind=%s].threshold 必须是整数天，得到 %v", c.Kind, c.Threshold)
		}
	}
	return nil
}

// canonicalBytes 编码一条停止条件（字段序 = 结构体声明序，空备注写 `""`）。
func (c StopCondition) canonicalBytes() (string, error) {
	kind, err := canonical.String(string(c.Kind))
	if err != nil {
		return "", fmt.Errorf("stop_conditions.kind 无法编码：%v", err)
	}
	threshold, err := canonical.Number(c.Threshold)
	if err != nil {
		return "", fmt.Errorf("stop_conditions[kind=%s].threshold 无法编码：%v", c.Kind, err)
	}
	note, err := canonical.String(c.Note)
	if err != nil {
		return "", fmt.Errorf("stop_conditions[kind=%s].note 无法编码：%v", c.Kind, err)
	}
	return canonical.Object([]canonical.Field{
		{Key: "kind", Value: kind},
		{Key: "threshold", Value: threshold},
		{Key: "note", Value: note},
	}), nil
}

// Spec 是前瞻 Paper 的预注册 spec（`run.forward_paper_specs` 的 wire 形状）。
//
// 未注册（`spec_hash` 空 / 停止条件为空）不得启动；`spec_hash` 由内容派生，
// 注册后改任何一项 = 新 spec，不是「就地更新同一份预注册」。
type Spec struct {
	// PaperID 是前瞻 Paper 的标识（必填）。
	PaperID string `json:"paper_id"`
	// DefinitionHash 是被验证策略的定义身份（64 位小写 hex）。
	DefinitionHash string `json:"definition_hash"`
	// ProtocolRef 是研究协议引用（必填；与 shadow 的证据口径一致）。
	ProtocolRef string `json:"protocol_ref"`
	// AccountID 是 Paper 账户标识（必填；与真钱账户分开）。
	AccountID string `json:"account_id"`
	// UniverseRef 是股票池引用（必填）。
	UniverseRef string `json:"universe_ref"`
	// StartDate 是运行起始日（`YYYY-MM-DD`）。
	StartDate string `json:"start_date"`
	// EndDate 是运行结束日（`YYYY-MM-DD`，不得早于 StartDate）。
	EndDate string `json:"end_date"`
	// CalendarRef 是交易日历引用（必填）。
	CalendarRef string `json:"calendar_ref"`
	// CostModelRef 是成本模型引用（必填）。
	CostModelRef string `json:"cost_model_ref"`
	// RiskPolicyRef 是风控策略引用（必填）。
	RiskPolicyRef string `json:"risk_policy_ref"`
	// BaselineRef 是对照基线引用（必填；没有基线的比较不可复核）。
	BaselineRef string `json:"baseline_ref"`
	// StopConditions 是预注册停止条件（≥1 条，类别不得重复）。
	StopConditions []StopCondition `json:"stop_conditions"`
	// RegisteredBy 是注册人身份（必填）。
	RegisteredBy string `json:"registered_by"`
	// RegisteredAt 是注册时刻（RFC3339 UTC 秒级，`Z` 结尾）。
	RegisteredAt string `json:"registered_at"`
	// SpecHash 是 spec 内容指纹（64 位小写 hex），必须等于 `ComputeSpecHash()`。
	SpecHash string `json:"spec_hash"`
}

// Validate 校验预注册 spec 的形状（不判「这条策略是否有资格开跑」：那是 T7 的职责）。
//
// 逐项点名：身份与引用 → 日期窗口 → 注册时刻 → 停止条件（非空、逐条、去重）→
// 最后复算 `spec_hash`。
func (s Spec) Validate() error {
	for _, field := range []struct {
		name  string
		value string
	}{
		{"paper_id", s.PaperID},
		{"protocol_ref", s.ProtocolRef},
		{"account_id", s.AccountID},
		{"universe_ref", s.UniverseRef},
		{"calendar_ref", s.CalendarRef},
		{"cost_model_ref", s.CostModelRef},
		{"risk_policy_ref", s.RiskPolicyRef},
		{"baseline_ref", s.BaselineRef},
		{"registered_by", s.RegisteredBy},
	} {
		if strings.TrimSpace(field.value) == "" {
			return fmt.Errorf("%s 必填（缺失即拒，不得用空串补）", field.name)
		}
	}
	if err := validateLowerHex("definition_hash", s.DefinitionHash, 64); err != nil {
		return err
	}

	start, err := parseDate("start_date", s.StartDate)
	if err != nil {
		return err
	}
	end, err := parseDate("end_date", s.EndDate)
	if err != nil {
		return err
	}
	if start.After(end) {
		return fmt.Errorf("start_date=%q 晚于 end_date=%q（窗口为空或反向）", s.StartDate, s.EndDate)
	}

	if err := validateTimestamp("registered_at", s.RegisteredAt); err != nil {
		return err
	}

	if len(s.StopConditions) == 0 {
		return fmt.Errorf("stop_conditions 至少需要一项（没有停止条件的预注册不得开跑）")
	}
	seen := make(map[StopKind]bool, len(s.StopConditions))
	for i, cond := range s.StopConditions {
		if err := cond.Validate(); err != nil {
			return fmt.Errorf("stop_conditions[%d]：%v", i, err)
		}
		if seen[cond.Kind] {
			return fmt.Errorf("stop_conditions[kind=%s] 重复（同类条件只能有一条，阈值冲突无法裁决）", cond.Kind)
		}
		seen[cond.Kind] = true
	}

	if err := validateLowerHex("spec_hash", s.SpecHash, 64); err != nil {
		return err
	}
	wantHash, err := s.ComputeSpecHash()
	if err != nil {
		return fmt.Errorf("spec_hash 无法复算：%v", err)
	}
	if s.SpecHash != wantHash {
		return fmt.Errorf("spec_hash=%q 与复算值 %q 不一致（预注册指纹必须由内容派生，不得自报）", s.SpecHash, wantHash)
	}
	return nil
}

// ComputeSpecHash 用内容派生预注册指纹（64 位小写 hex）。
//
// canonical 字段序 = 结构体声明序（不含 `spec_hash` 自身）：
// `paper_id, definition_hash, protocol_ref, account_id, universe_ref, start_date,
// end_date, calendar_ref, cost_model_ref, risk_policy_ref, baseline_ref,
// stop_conditions, registered_by, registered_at`。
// `stop_conditions` 先按 `kind` 升序排**副本**再编码（集合语义），不改原切片。
func (s Spec) ComputeSpecHash() (string, error) {
	stopConditions, err := canonicalStopConditions(s.StopConditions)
	if err != nil {
		return "", err
	}
	parts := []struct{ key, value string }{
		{"paper_id", s.PaperID},
		{"definition_hash", s.DefinitionHash},
		{"protocol_ref", s.ProtocolRef},
		{"account_id", s.AccountID},
		{"universe_ref", s.UniverseRef},
		{"start_date", s.StartDate},
		{"end_date", s.EndDate},
		{"calendar_ref", s.CalendarRef},
		{"cost_model_ref", s.CostModelRef},
		{"risk_policy_ref", s.RiskPolicyRef},
		{"baseline_ref", s.BaselineRef},
	}
	fields := make([]canonical.Field, 0, len(parts)+3)
	for _, part := range parts {
		encoded, err := canonical.String(part.value)
		if err != nil {
			return "", fmt.Errorf("%s 无法编码：%v", part.key, err)
		}
		fields = append(fields, canonical.Field{Key: part.key, Value: encoded})
	}
	fields = append(fields, canonical.Field{Key: "stop_conditions", Value: stopConditions})
	registeredBy, err := canonical.String(s.RegisteredBy)
	if err != nil {
		return "", fmt.Errorf("registered_by 无法编码：%v", err)
	}
	fields = append(fields, canonical.Field{Key: "registered_by", Value: registeredBy})
	registeredAt, err := canonical.String(s.RegisteredAt)
	if err != nil {
		return "", fmt.Errorf("registered_at 无法编码：%v", err)
	}
	fields = append(fields, canonical.Field{Key: "registered_at", Value: registeredAt})
	return canonical.Hash(specDomain, []byte(canonical.Object(fields))), nil
}

// canonicalStopConditions 编码停止条件数组：按 kind 升序排副本，原切片不动。
func canonicalStopConditions(conditions []StopCondition) (string, error) {
	sorted := make([]StopCondition, len(conditions))
	copy(sorted, conditions)
	sort.Slice(sorted, func(i, j int) bool { return string(sorted[i].Kind) < string(sorted[j].Kind) })
	objects := make([]string, len(sorted))
	for i, cond := range sorted {
		encoded, err := cond.canonicalBytes()
		if err != nil {
			return "", err
		}
		objects[i] = encoded
	}
	return canonical.ObjectArray(objects), nil
}

// RunRecord 是日循环的一行（`(paper_id, trading_day)` 唯一，重复触发幂等返回既有行）。
//
// 状态迁移（`stopped → completed` / `stopped → aborted`）由 T7 判；本结构体只保证
// 「终结状态必须写明原因」：只写一个空的 `error_code` 会让「为什么停」永久丢失。
type RunRecord struct {
	// PaperID 是所属 Paper 标识（必填）。
	PaperID string `json:"paper_id"`
	// TradingDay 是交易日（`YYYY-MM-DD`）。
	TradingDay string `json:"trading_day"`
	// State 是当日状态（五值闭集）。
	State State `json:"state"`
	// RunID 是当日 run 标识（可空：未真正提交 run 的登记日）。
	RunID string `json:"run_id"`
	// DecisionID 是当日决策标识（可空：无决策的登记日）。
	DecisionID string `json:"decision_id"`
	// Filled 是当日成交笔数（>= 0）。
	Filled int `json:"filled"`
	// ErrorCode 是错误 / 停止原因代码（终结状态下与 ErrorMessage 至少一个非空；
	// 停止条件触发可用 `stop_condition`）。
	ErrorCode string `json:"error_code,omitempty"`
	// ErrorMessage 是错误 / 停止原因人读文本（同上）。
	ErrorMessage string `json:"error_message,omitempty"`
}

// Validate 校验日循环一行：状态词表、日期、Paper 身份、成交计数与终结原因。
func (r RunRecord) Validate() error {
	if strings.TrimSpace(r.PaperID) == "" {
		return fmt.Errorf("paper_id 必填（日循环行必须说明属于哪份预注册）")
	}
	if _, err := parseDate("trading_day", r.TradingDay); err != nil {
		return err
	}
	if !r.State.Valid() {
		return fmt.Errorf("state %q 不在五值内（registered / running / stopped / completed / aborted）", r.State)
	}
	if r.Filled < 0 {
		return fmt.Errorf("filled 不能为负，得到 %d", r.Filled)
	}
	if r.State.terminal() &&
		strings.TrimSpace(r.ErrorCode) == "" && strings.TrimSpace(r.ErrorMessage) == "" {
		return fmt.Errorf("state=%s 时 error_code / error_message 至少一个非空（终结必须留下原因，停止条件可用 stop_condition）", r.State)
	}
	return nil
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
		return fmt.Errorf("%s 必填（注册必须有时刻）", field)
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
