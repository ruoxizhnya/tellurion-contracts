// Package monitor 是「实际 vs 预期」五维监控的**纯形状**（V3 M3 T7）。
//
// 本包只回答四个形状问题（设计 `v3-0-m3-implementation-design.md` §4.2 / §5）：
//
//  1. **五维快照长什么样**：`ActualVsExpected`（定义身份 / 周期 / 五维 / coverage / 未决项）；
//  2. **单维长什么样**：`Dimension`（present / absent / unavailable + 两侧坐标与指标对）；
//  3. **单个指标对长什么样**：`MetricPair`（actual / expected / delta / tolerance_status）；
//  4. **快照指纹怎么算**：`ComputeSnapshotID`（前 32 位）与 `ComputeContentHash`（64 位）。
//
// **本包不算任何指标、不读库、不读时钟、不持状态**（ADR-0004）：actual = core 执行账、
// expected = ForwardPaper spec / 基线，两侧都由调用方给；五维计算归 core T8，
// TCA / 漂移 / 归因报告归 analytics T9。在契约层算指标会让「契约能过 ⟹ 数字可信」成立。
//
// 维度名沿用 `dualrun.Dimension` 的五值词表（设计 §4.2 与双跑共用同一张表）：
// 两个阶段各写一份维度名，汇总时就会出现「同一维两种叫法」。三态
// `present / absent / unavailable` 与 M2 证据包同口径，本包不另造第二套。
//
// canonical 字节规则只有一份，住在 `canonical/`；本包只决定字段序与域标签：
//
//	snapshot_id  = lower_hex(sha256("tellurion.monitor.actual_expected_id/v1" + "\n" + body))[:32]
//	content_hash = lower_hex(sha256("tellurion.monitor.actual_expected/v1" + "\n" + body))
//
// `body` = 去掉 `snapshot_id` 与 `content_hash` 两个派生字段后的 canonical 字节
// （两者同源，只是域标签与截断不同）。
//
// canonical 字段序 = 结构体声明序（对象**不含自己的派生字段**，避免自引用）；
// 集合字段（dimensions / metrics / unresolved）编码前先排**副本**，不改调用方切片 ——
// 书写顺序不得改变同一份内容的指纹。`dimensions` 仍要求按名字升序**书写**（`Validate` 判定：
// 固定书写序才能让人眼 diff 可读），排序副本只是为了让「同一份内容换书写顺序」不产生第二个 hash。
//
// 数字 ≤6 位小数、超界即拒（不四舍五入）；日期 `YYYY-MM-DD`；包内零 I/O、零时钟、零存储。
package monitor

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/ruoxizhnya/tellurion-contracts/canonical"
	"github.com/ruoxizhnya/tellurion-contracts/dualrun"
)

const (
	// snapshotIDDomain 是 `snapshot_id` 的域标签（逐字节冻结：换标签 = 换 hash 语义）。
	snapshotIDDomain = "tellurion.monitor.actual_expected_id/v1"
	// contentHashDomain 是 `content_hash` 的域标签（逐字节冻结）。
	contentHashDomain = "tellurion.monitor.actual_expected/v1"
	// snapshotIDLength 是快照身份的长度（64 位 content hash 的前 32 位）。
	snapshotIDLength = 32
	// dateLayout 是周期口径（`YYYY-MM-DD`，不带时区）。
	dateLayout = "2006-01-02"
	// deltaTolerance 是 delta 自洽判据的容差（浮点减法误差，不是业务容差）。
	deltaTolerance = 1e-9
)

// dimensionOrder 是五维的冻结顺序（只用于「缺哪一维」的点名与遍历；
// 编码与书写都按名字升序，不按这张表）。
var dimensionOrder = []dualrun.Dimension{
	dualrun.DimensionReturns,
	dualrun.DimensionExposure,
	dualrun.DimensionFills,
	dualrun.DimensionRisk,
	dualrun.DimensionStability,
}

// dimensionNames 把五维渲染成 `a / b / c` 的点名串。
func dimensionNames() string {
	parts := make([]string, len(dimensionOrder))
	for i, dimension := range dimensionOrder {
		parts[i] = string(dimension)
	}
	return strings.Join(parts, " / ")
}

// Coverage 是五维快照的顶层覆盖状态（三值闭集，`string` 底层；优先级同 M2 bundle）。
type Coverage string

const (
	// CoverageComplete：五维全 `present` 且没有未决项（**只有**这种情况才允许 complete）。
	CoverageComplete Coverage = "complete"
	// CoverageIncomplete：有维度 `absent`，或有未决项 —— 结论可用但不完整。
	CoverageIncomplete Coverage = "incomplete"
	// CoverageUnavailable：任一维 `unavailable`（缺输入不得写成 complete / incomplete）。
	CoverageUnavailable Coverage = "unavailable"
)

// Valid 报告覆盖状态是否在三值闭集内（零值 `""` → false）。
func (c Coverage) Valid() bool {
	switch c {
	case CoverageComplete, CoverageIncomplete, CoverageUnavailable:
		return true
	default:
		return false
	}
}

// DimensionStatus 是单维的可用状态（三值闭集，`string` 底层；与 M2 证据包同口径）。
type DimensionStatus string

const (
	// DimensionPresent：该维两侧都有坐标与数值。
	DimensionPresent DimensionStatus = "present"
	// DimensionAbsent：该维不该有（例如本期没有成交），必须写 reason 且不带任何数值。
	DimensionAbsent DimensionStatus = "absent"
	// DimensionUnavailable：该维输入读不到（**不得**降级为 absent，也不得用 0 顶替）。
	DimensionUnavailable DimensionStatus = "unavailable"
)

// Valid 报告维度状态是否在三值闭集内（零值 `""` → false）。
func (s DimensionStatus) Valid() bool {
	switch s {
	case DimensionPresent, DimensionAbsent, DimensionUnavailable:
		return true
	default:
		return false
	}
}

// ToleranceStatus 是单个指标对与声明容差的关系（三值闭集，`string` 底层）。
//
// 这是本包定义的词表（双跑 `dualrun.Conclusion` 是日级四值结论，粒度不同，不复用）。
type ToleranceStatus string

const (
	// ToleranceWithin：差异在声明容差内。
	ToleranceWithin ToleranceStatus = "within"
	// ToleranceExceeded：差异超出声明容差。
	ToleranceExceeded ToleranceStatus = "exceeded"
	// ToleranceUnavailable：没有可比的两侧（缺一侧或读不到），不得判 within。
	ToleranceUnavailable ToleranceStatus = "unavailable"
)

// Valid 报告容差状态是否在三值闭集内（零值 `""` → false）。
func (t ToleranceStatus) Valid() bool {
	switch t {
	case ToleranceWithin, ToleranceExceeded, ToleranceUnavailable:
		return true
	default:
		return false
	}
}

// toleranceStatusNames 把三值渲染成点名串。
func toleranceStatusNames() string {
	return "within / exceeded / unavailable"
}

// MetricPair 是一个指标在两侧的成对取值。
//
// 三态由**字段本身**表达，不靠 0：
//   - 两侧都有值 ⇒ `delta` 必填且必须等于 `actual - expected`，`tolerance_status` 是
//     `within` / `exceeded`；
//   - 只有一侧（或两侧都空）⇒ `delta` 必须为 null、`tolerance_status` 必须是 `unavailable`，
//     且该指标必须登记进 `ActualVsExpected.Unresolved`（缺输入不得被 coverage 读成完整）。
type MetricPair struct {
	// Name 是指标名（非空小写字母 / 数字 / 下划线；同一维内不得重复）。
	Name string `json:"name"`
	// Actual 是实际值（null = 未产出；**不折 0**）。
	Actual *float64 `json:"actual"`
	// Expected 是预期值（null = 未产出；**不折 0**）。
	Expected *float64 `json:"expected"`
	// Delta 是 `actual - expected`（两侧都有值才允许非 null）。
	Delta *float64 `json:"delta"`
	// ToleranceStatus 是本指标与声明容差的关系（within / exceeded / unavailable）。
	ToleranceStatus ToleranceStatus `json:"tolerance_status"`
}

// Validate 校验一个指标对：名字 → 容差状态词表 → 两侧三态耦合 → 数值口径 → delta 自洽。
func (m MetricPair) Validate() error {
	if strings.TrimSpace(m.Name) == "" {
		return fmt.Errorf("metrics.name 必填（指标对必须点名到指标）")
	}
	prefix := "metrics[name=" + m.Name + "]"
	if !m.ToleranceStatus.Valid() {
		return fmt.Errorf("%s.tolerance_status %q 不在三值内（%s）", prefix, m.ToleranceStatus, toleranceStatusNames())
	}

	complete := m.Actual != nil && m.Expected != nil
	if !complete {
		if m.ToleranceStatus != ToleranceUnavailable {
			return fmt.Errorf("%s 缺一侧取值时 tolerance_status 必须是 unavailable，得到 %q（没有两侧就没有可比的差异）", prefix, m.ToleranceStatus)
		}
		if m.Delta != nil {
			return fmt.Errorf("%s 缺一侧取值时 delta 必须为 null（不得拿 0 或单侧值冒充差异）", prefix)
		}
		if m.Actual != nil {
			if err := validateNumber(prefix+".actual", *m.Actual); err != nil {
				return err
			}
		}
		if m.Expected != nil {
			if err := validateNumber(prefix+".expected", *m.Expected); err != nil {
				return err
			}
		}
		return nil
	}

	if err := validateNumber(prefix+".actual", *m.Actual); err != nil {
		return err
	}
	if err := validateNumber(prefix+".expected", *m.Expected); err != nil {
		return err
	}
	if m.ToleranceStatus == ToleranceUnavailable {
		return fmt.Errorf("%s 两侧都有值时 tolerance_status 不得是 unavailable（有两侧就必须给出 within / exceeded）", prefix)
	}
	if m.Delta == nil {
		return fmt.Errorf("%s.delta 必填（两侧都有值时差异必须给出，不得留 null）", prefix)
	}
	if err := validateNumber(prefix+".delta", *m.Delta); err != nil {
		return err
	}
	if want := *m.Actual - *m.Expected; math.Abs(*m.Delta-want) > deltaTolerance {
		return fmt.Errorf("%s.delta=%v 与 actual-expected=%v 不一致（容差 1e-9：delta 必须由两侧派生，不得自报）", prefix, *m.Delta, want)
	}
	return nil
}

// canonicalBytes 编码一个指标对（字段序 = 结构体声明序；null 写 `null`）。
func (m MetricPair) canonicalBytes() (string, error) {
	name, err := canonical.String(m.Name)
	if err != nil {
		return "", fmt.Errorf("metrics.name 无法编码：%v", err)
	}
	actual, err := canonicalOptionalNumber(m.Actual)
	if err != nil {
		return "", fmt.Errorf("metrics[name=%s].actual 无法编码：%v", m.Name, err)
	}
	expected, err := canonicalOptionalNumber(m.Expected)
	if err != nil {
		return "", fmt.Errorf("metrics[name=%s].expected 无法编码：%v", m.Name, err)
	}
	delta, err := canonicalOptionalNumber(m.Delta)
	if err != nil {
		return "", fmt.Errorf("metrics[name=%s].delta 无法编码：%v", m.Name, err)
	}
	toleranceStatus, err := canonical.String(string(m.ToleranceStatus))
	if err != nil {
		return "", fmt.Errorf("metrics[name=%s].tolerance_status 无法编码：%v", m.Name, err)
	}
	return canonical.Object([]canonical.Field{
		{Key: "name", Value: name},
		{Key: "actual", Value: actual},
		{Key: "expected", Value: expected},
		{Key: "delta", Value: delta},
		{Key: "tolerance_status", Value: toleranceStatus},
	}), nil
}

// Dimension 是五维监控的一维。
//
// 三态的形状判据（设计 §4.2 / §6）：
//   - `present`：`actual_ref` / `expected_ref` 都必须是可寻址坐标（`scheme://`）、两侧 hash
//     都是 64 位小写 hex、`metrics` 至少 1 条；`reason` 可空；
//   - `absent` / `unavailable`：`reason` 必填、`metrics` 必须为空（形状上就不带任何数值）、
//     四个坐标 / hash 字段必须为空（没有可比对象就没有坐标）；
//   - `metrics` 必须写成 `[]` 而不是 `null`：空集与「没上报」在 wire 上必须可区分。
type Dimension struct {
	// Name 是维度名（五值闭集，与 `dualrun.Dimension` 共用同一张词表）。
	Name string `json:"name"`
	// Status 是该维状态（present / absent / unavailable）。
	Status DimensionStatus `json:"status"`
	// ActualRef 是实际侧坐标（`present` 必填且带 `://`）。
	ActualRef string `json:"actual_ref"`
	// ActualHash 是实际侧内容指纹（`present` 必填，64 位小写 hex）。
	ActualHash string `json:"actual_hash"`
	// ExpectedRef 是预期侧坐标（`present` 必填且带 `://`）。
	ExpectedRef string `json:"expected_ref"`
	// ExpectedHash 是预期侧内容指纹（`present` 必填，64 位小写 hex）。
	ExpectedHash string `json:"expected_hash"`
	// Metrics 是逐指标成对取值（`present` 至少 1 条；其余状态必须为空数组）。
	Metrics []MetricPair `json:"metrics"`
	// Reason 是状态原因（`absent` / `unavailable` 必填）。
	Reason string `json:"reason"`
}

// Validate 校验一维：维度名 → 状态词表 → 指标对 → 状态与坐标 / 数值的耦合。
func (d Dimension) Validate() error {
	if !dualrun.Dimension(d.Name).Valid() {
		return fmt.Errorf("name %q 不在五维内（%s）", d.Name, dimensionNames())
	}
	if !d.Status.Valid() {
		return fmt.Errorf("dimensions[name=%s].status %q 不在三值内（present / absent / unavailable）", d.Name, d.Status)
	}
	if d.Metrics == nil {
		return fmt.Errorf("dimensions[name=%s].metrics 必须写成空数组 []（nil 在 wire 上是 null，对端会把「空」读成「没上报」）", d.Name)
	}
	seen := make(map[string]bool, len(d.Metrics))
	for i, metric := range d.Metrics {
		if err := metric.Validate(); err != nil {
			return fmt.Errorf("dimensions[name=%s].metrics[%d]：%v", d.Name, i, err)
		}
		if seen[metric.Name] {
			return fmt.Errorf("dimensions[name=%s].metrics 里 %q 重复（同一指标只能有一对，两对无法裁决差异）", d.Name, metric.Name)
		}
		seen[metric.Name] = true
	}

	prefix := "dimensions[name=" + d.Name + "]"
	switch d.Status {
	case DimensionPresent:
		if err := validateAddressable(prefix+".actual_ref", d.ActualRef); err != nil {
			return err
		}
		if err := validateAddressable(prefix+".expected_ref", d.ExpectedRef); err != nil {
			return err
		}
		if err := validateLowerHex(prefix+".actual_hash", d.ActualHash, 64); err != nil {
			return err
		}
		if err := validateLowerHex(prefix+".expected_hash", d.ExpectedHash, 64); err != nil {
			return err
		}
		if len(d.Metrics) == 0 {
			return fmt.Errorf("%s status=present 时 metrics 至少需要 1 条（present 却没有任何可比的指标对）", prefix)
		}
	default:
		if strings.TrimSpace(d.Reason) == "" {
			return fmt.Errorf("%s status=%s 时 reason 必填（缺这一维必须说明为什么，否则审计只看到「它不好」）", prefix, d.Status)
		}
		if len(d.Metrics) != 0 {
			return fmt.Errorf("%s status=%s 时 metrics 必须为空（形状上就不带任何数值；读不到不得用 0 顶替）", prefix, d.Status)
		}
		for _, field := range []struct {
			name  string
			value string
		}{
			{"actual_ref", d.ActualRef},
			{"actual_hash", d.ActualHash},
			{"expected_ref", d.ExpectedRef},
			{"expected_hash", d.ExpectedHash},
		} {
			if field.value != "" {
				return fmt.Errorf("%s status=%s 时 %s 必须为空（没有可比对象就没有坐标）", prefix, d.Status, field.name)
			}
		}
	}
	return nil
}

// canonicalBytes 编码一维（字段序 = 结构体声明序；`metrics` 按 name 升序排副本）。
func (d Dimension) canonicalBytes() (string, error) {
	name, err := canonical.String(d.Name)
	if err != nil {
		return "", fmt.Errorf("dimensions.name 无法编码：%v", err)
	}
	status, err := canonical.String(string(d.Status))
	if err != nil {
		return "", fmt.Errorf("dimensions[name=%s].status 无法编码：%v", d.Name, err)
	}
	actualRef, err := canonical.String(d.ActualRef)
	if err != nil {
		return "", fmt.Errorf("dimensions[name=%s].actual_ref 无法编码：%v", d.Name, err)
	}
	actualHash, err := canonical.String(d.ActualHash)
	if err != nil {
		return "", fmt.Errorf("dimensions[name=%s].actual_hash 无法编码：%v", d.Name, err)
	}
	expectedRef, err := canonical.String(d.ExpectedRef)
	if err != nil {
		return "", fmt.Errorf("dimensions[name=%s].expected_ref 无法编码：%v", d.Name, err)
	}
	expectedHash, err := canonical.String(d.ExpectedHash)
	if err != nil {
		return "", fmt.Errorf("dimensions[name=%s].expected_hash 无法编码：%v", d.Name, err)
	}
	metrics, err := canonicalMetrics(d.Metrics)
	if err != nil {
		return "", err
	}
	reason, err := canonical.String(d.Reason)
	if err != nil {
		return "", fmt.Errorf("dimensions[name=%s].reason 无法编码：%v", d.Name, err)
	}
	return canonical.Object([]canonical.Field{
		{Key: "name", Value: name},
		{Key: "status", Value: status},
		{Key: "actual_ref", Value: actualRef},
		{Key: "actual_hash", Value: actualHash},
		{Key: "expected_ref", Value: expectedRef},
		{Key: "expected_hash", Value: expectedHash},
		{Key: "metrics", Value: metrics},
		{Key: "reason", Value: reason},
	}), nil
}

// ActualVsExpected 是五维「实际 vs 预期」快照（`run_evidence` kind `actual_vs_expected` 的载荷核心）。
//
// `dimensions` **必须恰好 5 条**且按 name 升序：缺维是组装腿 bug，直接拒（不是 `absent`）。
// `snapshot_id` / `content_hash` 由内容派生（两个域标签、同一份 body），必须等于复算值。
type ActualVsExpected struct {
	// SnapshotID 是派生身份（32 位小写 hex；不进 canonical）。
	SnapshotID string `json:"snapshot_id"`
	// DefinitionHash 是被监控策略的定义身份（64 位小写 hex）。
	DefinitionHash string `json:"definition_hash"`
	// DualRunID 是来源双跑标识（可空；非空时必须是 32 位小写 hex）。
	DualRunID string `json:"dual_run_id"`
	// PeriodStart 是监控周期起始日（`YYYY-MM-DD`）。
	PeriodStart string `json:"period_start"`
	// PeriodEnd 是监控周期结束日（`YYYY-MM-DD`，不得早于 PeriodStart）。
	PeriodEnd string `json:"period_end"`
	// Dimensions 是五维（恰好 5 条，按 name 升序书写）。
	Dimensions []Dimension `json:"dimensions"`
	// Coverage 是顶层覆盖状态（complete / incomplete / unavailable）。
	Coverage Coverage `json:"coverage"`
	// Unresolved 是未决项（`维度名.指标名`，升序去重；空集合写成 `[]`）。
	Unresolved []string `json:"unresolved"`
	// ContentHash 是派生指纹（64 位小写 hex；不进 canonical）。
	ContentHash string `json:"content_hash"`
}

// Validate 校验快照：定义身份 → 周期 → 五维（数量 / 升序 / 逐维）→ coverage 耦合 →
// 未决项（格式 / 升序 / 与指标对互证）→ 两个派生字段复算。
func (a ActualVsExpected) Validate() error {
	if err := validateLowerHex("definition_hash", a.DefinitionHash, 64); err != nil {
		return err
	}
	if a.DualRunID != "" {
		if err := validateLowerHex("dual_run_id", a.DualRunID, 32); err != nil {
			return err
		}
	}

	start, err := parseDate("period_start", a.PeriodStart)
	if err != nil {
		return err
	}
	end, err := parseDate("period_end", a.PeriodEnd)
	if err != nil {
		return err
	}
	if end.Before(start) {
		return fmt.Errorf("period_end=%q 早于 period_start=%q（周期为空或反向）", a.PeriodEnd, a.PeriodStart)
	}

	if len(a.Dimensions) != len(dimensionOrder) {
		return fmt.Errorf("dimensions 必须恰好 %d 条（%s），得到 %d 条；缺维是组装腿 bug，不是 absent",
			len(dimensionOrder), dimensionNames(), len(a.Dimensions))
	}
	byName := make(map[string]Dimension, len(a.Dimensions))
	present, unavailable := 0, 0
	for i, dimension := range a.Dimensions {
		if err := dimension.Validate(); err != nil {
			return fmt.Errorf("dimensions[%d]：%v", i, err)
		}
		if i > 0 && a.Dimensions[i-1].Name >= dimension.Name {
			return fmt.Errorf("dimensions 必须按 name 升序且不重复：第 %d 条 %q 不小于第 %d 条 %q",
				i-1, a.Dimensions[i-1].Name, i, dimension.Name)
		}
		byName[dimension.Name] = dimension
		switch dimension.Status {
		case DimensionPresent:
			present++
		case DimensionUnavailable:
			unavailable++
		}
	}

	if !a.Coverage.Valid() {
		return fmt.Errorf("coverage %q 不在三值内（complete / incomplete / unavailable）", a.Coverage)
	}
	switch {
	case unavailable > 0:
		if a.Coverage != CoverageUnavailable {
			return fmt.Errorf("%d 个维度 status=unavailable 时 coverage 必须是 unavailable，得到 %q（缺输入不得写成 complete / incomplete）",
				unavailable, a.Coverage)
		}
	case present == len(dimensionOrder) && len(a.Unresolved) == 0:
		// complete 只在这里被允许；incomplete 同样合法（保守写法）。
	default:
		if a.Coverage != CoverageIncomplete {
			return fmt.Errorf("只有五维全 present 且 unresolved 为空才允许 coverage=complete；当前 present=%d/%d、unresolved=%d 条，得到 %q（只能是 incomplete）",
				present, len(dimensionOrder), len(a.Unresolved), a.Coverage)
		}
	}

	if a.Unresolved == nil {
		return fmt.Errorf("unresolved 必须写成空数组 []（nil 在 wire 上是 null，对端会把「空」读成「没上报」）")
	}
	resolved := make(map[string]bool, len(a.Unresolved))
	for i, entry := range a.Unresolved {
		dimName, metricName, ok := strings.Cut(entry, ".")
		if !ok {
			return fmt.Errorf("unresolved[%d]=%q 必须是「维度名.指标名」", i, entry)
		}
		if !dualrun.Dimension(dimName).Valid() {
			return fmt.Errorf("unresolved[%d]=%q 的维度名 %q 不在五维内（%s）", i, entry, dimName, dimensionNames())
		}
		if !isMetricName(metricName) {
			return fmt.Errorf("unresolved[%d]=%q 的指标名必须非空、且只含小写字母 / 数字 / 下划线", i, entry)
		}
		if i > 0 && a.Unresolved[i-1] >= entry {
			return fmt.Errorf("unresolved 必须升序且不重复：第 %d 条 %q 不小于第 %d 条 %q",
				i-1, a.Unresolved[i-1], i, entry)
		}
		resolved[entry] = true
		if dimension, ok := byName[dimName]; ok && dimension.Status != DimensionUnavailable {
			if !hasMetric(dimension, metricName) {
				return fmt.Errorf("unresolved[%d]=%q：维度 %s 是 %s，其 metrics 里没有该指标（只有 unavailable 维可以不出现）",
					i, entry, dimName, dimension.Status)
			}
		}
	}

	for _, dimension := range a.Dimensions {
		if dimension.Status == DimensionUnavailable {
			continue
		}
		for _, metric := range dimension.Metrics {
			if metric.Actual != nil && metric.Expected == nil ||
				metric.Actual == nil && metric.Expected != nil ||
				metric.Actual == nil && metric.Expected == nil {
				key := dimension.Name + "." + metric.Name
				if !resolved[key] {
					return fmt.Errorf("dimensions[name=%s].metrics[name=%s] 不是两侧都有值，必须登记进 unresolved（%q）：否则缺输入会被 coverage 读成完整",
						dimension.Name, metric.Name, key)
				}
			}
		}
	}

	if err := validateLowerHex("snapshot_id", a.SnapshotID, snapshotIDLength); err != nil {
		return err
	}
	wantID, err := a.ComputeSnapshotID()
	if err != nil {
		return fmt.Errorf("snapshot_id 无法复算：%v", err)
	}
	if a.SnapshotID != wantID {
		return fmt.Errorf("snapshot_id=%q 与复算值 %q 不一致（快照身份必须由内容派生，不得自报）", a.SnapshotID, wantID)
	}

	if err := validateLowerHex("content_hash", a.ContentHash, 64); err != nil {
		return err
	}
	wantHash, err := a.ComputeContentHash()
	if err != nil {
		return fmt.Errorf("content_hash 无法复算：%v", err)
	}
	if a.ContentHash != wantHash {
		return fmt.Errorf("content_hash=%q 与复算值 %q 不一致（快照指纹必须由内容派生，不得自报）", a.ContentHash, wantHash)
	}
	return nil
}

// ComputeSnapshotID 用内容派生快照身份（域标签 `…actual_expected_id/v1` 的 64 位 hash 前 32 位）。
func (a ActualVsExpected) ComputeSnapshotID() (string, error) {
	body, err := a.canonicalBody()
	if err != nil {
		return "", err
	}
	return canonical.Hash(snapshotIDDomain, []byte(body))[:snapshotIDLength], nil
}

// ComputeContentHash 用内容派生快照指纹（64 位小写 hex）。
//
// canonical 字段序 = 结构体声明序（**不含** `snapshot_id` 与 `content_hash` 自身）：
// `definition_hash, dual_run_id, period_start, period_end, dimensions, coverage, unresolved`；
// `dimensions` 按 name 升序、`metrics` 按 name 升序、`unresolved` 升序，各排**副本**。
func (a ActualVsExpected) ComputeContentHash() (string, error) {
	body, err := a.canonicalBody()
	if err != nil {
		return "", err
	}
	return canonical.Hash(contentHashDomain, []byte(body)), nil
}

// canonicalBody 编码两个派生字段之外的 body（`snapshot_id` / `content_hash` 同源）。
func (a ActualVsExpected) canonicalBody() (string, error) {
	definitionHash, err := canonical.String(a.DefinitionHash)
	if err != nil {
		return "", fmt.Errorf("definition_hash 无法编码：%v", err)
	}
	dualRunID, err := canonical.String(a.DualRunID)
	if err != nil {
		return "", fmt.Errorf("dual_run_id 无法编码：%v", err)
	}
	periodStart, err := canonical.String(a.PeriodStart)
	if err != nil {
		return "", fmt.Errorf("period_start 无法编码：%v", err)
	}
	periodEnd, err := canonical.String(a.PeriodEnd)
	if err != nil {
		return "", fmt.Errorf("period_end 无法编码：%v", err)
	}
	dimensions, err := canonicalDimensions(a.Dimensions)
	if err != nil {
		return "", err
	}
	coverage, err := canonical.String(string(a.Coverage))
	if err != nil {
		return "", fmt.Errorf("coverage 无法编码：%v", err)
	}
	unresolved, err := canonical.StringArray(canonical.SortStrings(a.Unresolved))
	if err != nil {
		return "", fmt.Errorf("unresolved 无法编码：%v", err)
	}
	return canonical.Object([]canonical.Field{
		{Key: "definition_hash", Value: definitionHash},
		{Key: "dual_run_id", Value: dualRunID},
		{Key: "period_start", Value: periodStart},
		{Key: "period_end", Value: periodEnd},
		{Key: "dimensions", Value: dimensions},
		{Key: "coverage", Value: coverage},
		{Key: "unresolved", Value: unresolved},
	}), nil
}

// canonicalDimensions 编码五维数组：按 name 升序排副本（书写顺序不改变指纹）。
func canonicalDimensions(dimensions []Dimension) (string, error) {
	sorted := make([]Dimension, len(dimensions))
	copy(sorted, dimensions)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Name < sorted[j].Name })
	objects := make([]string, len(sorted))
	for i, dimension := range sorted {
		encoded, err := dimension.canonicalBytes()
		if err != nil {
			return "", err
		}
		objects[i] = encoded
	}
	return canonical.ObjectArray(objects), nil
}

// canonicalMetrics 编码指标对数组：按 name 升序排副本（书写顺序不改变指纹）。
func canonicalMetrics(metrics []MetricPair) (string, error) {
	sorted := make([]MetricPair, len(metrics))
	copy(sorted, metrics)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Name < sorted[j].Name })
	objects := make([]string, len(sorted))
	for i, metric := range sorted {
		encoded, err := metric.canonicalBytes()
		if err != nil {
			return "", err
		}
		objects[i] = encoded
	}
	return canonical.ObjectArray(objects), nil
}

// canonicalOptionalNumber 编码可空数值：`nil` 写 JSON `null`（缺输入是显式事实），
// 有值时按 canonical 数字。
func canonicalOptionalNumber(value *float64) (string, error) {
	if value == nil {
		return "null", nil
	}
	return canonical.Number(*value)
}

// hasMetric 报告该维的 metrics 里是否有此指标名。
func hasMetric(dimension Dimension, name string) bool {
	for _, metric := range dimension.Metrics {
		if metric.Name == name {
			return true
		}
	}
	return false
}

// isMetricName 报告指标名是否只含小写字母 / 数字 / 下划线且非空。
func isMetricName(name string) bool {
	if name == "" {
		return false
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_' {
			continue
		}
		return false
	}
	return true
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
