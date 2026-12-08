package dualrun

// diff.go 是双跑日结论的形状（`DiffConclusion`，V3 M3 T1a，设计 §4.1）。
//
// 结论四值是**闭集**，且每一值的耦合都被 `Validate` 钉住：
//
//   - `consistent`：差异在声明容差内 —— 不得带 `exceed_items`（既超差又一致是自相矛盾）；
//   - `inconsistent_attributed`：超差但已归因 —— `attributed_to` 必须非空（四类闭集）；
//   - `inconclusive`：超差且无法归因 —— 必须写 `reason`，不得宣称一致；
//   - `unavailable`：任一链不可用 / 读不到输入 —— 必须写 `reason`，且不得带归因
//     （「读不到」不是「归因到某类差异」）。
//
// 「任一链 `status != ok` ⇒ 结论必须是 `unavailable`」是**日账行级**判据（`DailyRecord.Validate`）：
// 单条结论看不到两条链的状态，把这条规则放在这里是看不出违反的。
//
// 本文件只判形状：**不判**某条超差是否真的能被某类归因解释，也不判结论是否允许切换 ——
// 那是 core T3 与人类批准（`AuthoritySwitch`）的职责。

import (
	"fmt"
	"sort"
	"strings"

	"github.com/ruoxizhnya/tellurion-contracts/canonical"
)

// Conclusion 是双跑日结论（四值闭集，`string` 底层）。
//
// 只有 `consistent` 与 `inconsistent_attributed` 可进入切换候选；
// `inconclusive` / `unavailable` 不得切换（准入判定归 T2）。
type Conclusion string

const (
	// ConclusionConsistent：差异在声明容差内（不得带超差条目）。
	ConclusionConsistent Conclusion = "consistent"
	// ConclusionInconsistentAttributed：超差但有归因（`attributed_to` 必须非空）。
	ConclusionInconsistentAttributed Conclusion = "inconsistent_attributed"
	// ConclusionInconclusive：超差且无法归因（必须写原因，不得判一致）。
	ConclusionInconclusive Conclusion = "inconclusive"
	// ConclusionUnavailable：任一链不可用或输入读不到（必须写原因）。
	ConclusionUnavailable Conclusion = "unavailable"
)

// Valid 报告结论是否在四值闭集内（零值 `""` → false）。
func (c Conclusion) Valid() bool {
	switch c {
	case ConclusionConsistent, ConclusionInconsistentAttributed, ConclusionInconclusive, ConclusionUnavailable:
		return true
	default:
		return false
	}
}

// Attribution 是差异归因（四值闭集，`string` 底层；词表沿用 M1 的四类）。
type Attribution string

const (
	// AttributionCost：成本口径差异（费率 / 滑点 / 冲击）。
	AttributionCost Attribution = "cost"
	// AttributionTiming：时点差异（成交时点 / 信号生效时点）。
	AttributionTiming Attribution = "timing"
	// AttributionConstraint：约束差异（风控 / 涨跌停 / 流动性限制）。
	AttributionConstraint Attribution = "constraint"
	// AttributionApproximation：近似差异（实现近似 / 数值口径）。
	AttributionApproximation Attribution = "approximation"
)

// Valid 报告归因是否在四值闭集内（零值 `""` → false）。
func (a Attribution) Valid() bool {
	switch a {
	case AttributionCost, AttributionTiming, AttributionConstraint, AttributionApproximation:
		return true
	default:
		return false
	}
}

// attributionNames 把四类归因渲染成 `a / b / c / d` 的点名串。
func attributionNames() string {
	return "cost / timing / constraint / approximation"
}

// ExceedItem 是一条超出容差的指标（`actual` / `expected` / `delta` 都必须是可编码的有限数）。
type ExceedItem struct {
	// Dimension 是指标所属维度（五值闭集，与容差表同一词表）。
	Dimension Dimension `json:"dimension"`
	// Metric 是指标名（非空）。
	Metric string `json:"metric"`
	// Actual 是候选链实际值。
	Actual float64 `json:"actual"`
	// Expected 是权威链（或预期）值。
	Expected float64 `json:"expected"`
	// Delta 是差异值（`actual - expected`；本包不重算，只要求可编码）。
	Delta float64 `json:"delta"`
}

// Validate 校验一条超差项：维度词表、指标名、三个数值的 canonical 口径。
func (e ExceedItem) Validate() error {
	if !e.Dimension.Valid() {
		return fmt.Errorf("exceed_items.dimension %q 不在五维内（%s）", e.Dimension, dimensionNames())
	}
	if strings.TrimSpace(e.Metric) == "" {
		return fmt.Errorf("exceed_items[dimension=%s].metric 必填（超差必须点名到指标）", e.Dimension)
	}
	prefix := "exceed_items[dimension=" + string(e.Dimension) + ",metric=" + e.Metric + "]"
	if err := validateNumber(prefix+".actual", e.Actual); err != nil {
		return err
	}
	if err := validateNumber(prefix+".expected", e.Expected); err != nil {
		return err
	}
	return validateNumber(prefix+".delta", e.Delta)
}

// canonicalBytes 编码一条超差项（字段序 = 结构体声明序）。
func (e ExceedItem) canonicalBytes() (string, error) {
	dimension, err := canonical.String(string(e.Dimension))
	if err != nil {
		return "", fmt.Errorf("exceed_items.dimension 无法编码：%v", err)
	}
	metric, err := canonical.String(e.Metric)
	if err != nil {
		return "", fmt.Errorf("exceed_items[dimension=%s].metric 无法编码：%v", e.Dimension, err)
	}
	actual, err := canonical.Number(e.Actual)
	if err != nil {
		return "", fmt.Errorf("exceed_items[dimension=%s,metric=%s].actual 无法编码：%v", e.Dimension, e.Metric, err)
	}
	expected, err := canonical.Number(e.Expected)
	if err != nil {
		return "", fmt.Errorf("exceed_items[dimension=%s,metric=%s].expected 无法编码：%v", e.Dimension, e.Metric, err)
	}
	delta, err := canonical.Number(e.Delta)
	if err != nil {
		return "", fmt.Errorf("exceed_items[dimension=%s,metric=%s].delta 无法编码：%v", e.Dimension, e.Metric, err)
	}
	return canonical.Object([]canonical.Field{
		{Key: "dimension", Value: dimension},
		{Key: "metric", Value: metric},
		{Key: "actual", Value: actual},
		{Key: "expected", Value: expected},
		{Key: "delta", Value: delta},
	}), nil
}

// DiffConclusion 是双跑日的差异结论（`run.run_evidence` kind `dual_run_diff` 的载荷核心）。
type DiffConclusion struct {
	// Conclusion 是四值结论。
	Conclusion Conclusion `json:"conclusion"`
	// ExceedItems 是超出容差的指标（可空；`consistent` 必须为空）。
	ExceedItems []ExceedItem `json:"exceed_items"`
	// AttributedTo 是归因（四类闭集，去重；仅 `inconsistent_attributed` 可非空）。
	AttributedTo []Attribution `json:"attributed_to"`
	// Reason 是人读原因（`inconclusive` / `unavailable` 必填）。
	Reason string `json:"reason"`
}

// Validate 校验结论的形状与「结论 ↔ 超差 / 归因 / 原因」的耦合。
func (d DiffConclusion) Validate() error {
	if !d.Conclusion.Valid() {
		return fmt.Errorf("diff.conclusion %q 不在四值内（consistent / inconsistent_attributed / inconclusive / unavailable）", d.Conclusion)
	}

	type key struct {
		dimension Dimension
		metric    string
	}
	seenExceed := make(map[key]bool, len(d.ExceedItems))
	for i, item := range d.ExceedItems {
		if err := item.Validate(); err != nil {
			return fmt.Errorf("diff.exceed_items[%d]：%v", i, err)
		}
		k := key{dimension: item.Dimension, metric: item.Metric}
		if seenExceed[k] {
			return fmt.Errorf("diff.exceed_items[dimension=%s,metric=%s] 重复（同一指标只能有一条超差记录）", item.Dimension, item.Metric)
		}
		seenExceed[k] = true
	}

	seenAttribution := make(map[Attribution]bool, len(d.AttributedTo))
	for i, attribution := range d.AttributedTo {
		if !attribution.Valid() {
			return fmt.Errorf("diff.attributed_to[%d]=%q 不在四类内（%s）", i, attribution, attributionNames())
		}
		if seenAttribution[attribution] {
			return fmt.Errorf("diff.attributed_to 里 %q 重复（归因去重）", attribution)
		}
		seenAttribution[attribution] = true
	}

	switch d.Conclusion {
	case ConclusionConsistent:
		if len(d.ExceedItems) > 0 {
			return fmt.Errorf("diff.conclusion=consistent 不得带 exceed_items（既超差又一致是自相矛盾，超差请判 inconsistent_attributed 或 inconclusive）")
		}
		if len(d.AttributedTo) > 0 {
			return fmt.Errorf("diff.conclusion=consistent 不得带 attributed_to（没有超差就没有可归因的差异）")
		}
	case ConclusionInconsistentAttributed:
		if len(d.AttributedTo) == 0 {
			return fmt.Errorf("diff.conclusion=inconsistent_attributed 必须带 attributed_to（四类之一：%s；无法归因请判 inconclusive）", attributionNames())
		}
	case ConclusionInconclusive:
		if strings.TrimSpace(d.Reason) == "" {
			return fmt.Errorf("diff.conclusion=inconclusive 必须写 reason（超差且无法归因，不得静默判一致）")
		}
		if len(d.AttributedTo) > 0 {
			return fmt.Errorf("diff.conclusion=inconclusive 不得带 attributed_to（「无法归因」与「归因到某类」互斥）")
		}
	case ConclusionUnavailable:
		if strings.TrimSpace(d.Reason) == "" {
			return fmt.Errorf("diff.conclusion=unavailable 必须写 reason（读不到输入也是结论，必须说明为什么）")
		}
		if len(d.AttributedTo) > 0 {
			return fmt.Errorf("diff.conclusion=unavailable 不得带 attributed_to（读不到不是可归因的差异）")
		}
	}
	return nil
}

// canonicalBytes 编码结论（字段序 = 结构体声明序；超差条目与归因排副本）。
func (d DiffConclusion) canonicalBytes() (string, error) {
	conclusion, err := canonical.String(string(d.Conclusion))
	if err != nil {
		return "", fmt.Errorf("diff.conclusion 无法编码：%v", err)
	}
	exceedItems, err := canonicalExceedItems(d.ExceedItems)
	if err != nil {
		return "", err
	}
	attributedTo, err := canonicalAttributions(d.AttributedTo)
	if err != nil {
		return "", err
	}
	reason, err := canonical.String(d.Reason)
	if err != nil {
		return "", fmt.Errorf("diff.reason 无法编码：%v", err)
	}
	return canonical.Object([]canonical.Field{
		{Key: "conclusion", Value: conclusion},
		{Key: "exceed_items", Value: exceedItems},
		{Key: "attributed_to", Value: attributedTo},
		{Key: "reason", Value: reason},
	}), nil
}

// canonicalExceedItems 编码超差条目数组：按 `(dimension, metric)` 升序排副本。
func canonicalExceedItems(items []ExceedItem) (string, error) {
	sorted := make([]ExceedItem, len(items))
	copy(sorted, items)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Dimension != sorted[j].Dimension {
			return sorted[i].Dimension < sorted[j].Dimension
		}
		return sorted[i].Metric < sorted[j].Metric
	})
	objects := make([]string, len(sorted))
	for i, item := range sorted {
		encoded, err := item.canonicalBytes()
		if err != nil {
			return "", err
		}
		objects[i] = encoded
	}
	return canonical.ObjectArray(objects), nil
}

// canonicalAttributions 编码归因数组：升序排副本（书写顺序不改变指纹）。
func canonicalAttributions(attributions []Attribution) (string, error) {
	values := make([]string, len(attributions))
	for i, attribution := range attributions {
		values[i] = string(attribution)
	}
	return canonical.StringArray(canonical.SortStrings(values))
}
