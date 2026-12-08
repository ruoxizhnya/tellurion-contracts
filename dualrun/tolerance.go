package dualrun

// tolerance.go 是容差表的形状（`dual_run_tolerance/v1`，V3 M3 T1a）。
//
// 容差表是双跑的**可复核前提**：差异「在声明容差内」才有意义，而声明必须在
// 注册之前冻结、改动必换 `content_hash`（设计 D-3）。本文件只判形状：
// 五维每维至少一条、数值口径、键唯一；**不判**某个指标该给多大的容差 ——
// 那是研究裁决，不是契约。
//
// canonical 字段序 = 结构体声明序（不含 `content_hash` 自身）；
// `items` 编码前按 `(dimension, metric)` 升序排**副本** —— 条目是集合语义，
// 书写顺序不得改变同一张容差表的指纹，也不得改写调用方切片。

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/ruoxizhnya/tellurion-contracts/canonical"
)

// toleranceDomain 是容差表 `content_hash` 的域标签（逐字节冻结）。
const toleranceDomain = "tellurion.dualrun.tolerance/v1"

// ToleranceVersion 是容差表的形状版本（本包只收 `v1`；换形状 = 升版本，不得就地改）。
const ToleranceVersion = "v1"

// Dimension 是容差 / 监控的维度（五值闭集，`string` 底层）。
//
// 双跑（M3a）与五维监控（M3b）共用同一张词表：两个阶段各写一份维度名，
// 汇总时就会出现「同一维两种叫法」。
type Dimension string

const (
	// DimensionReturns：收益维（收益率、超额、回撤等）。
	DimensionReturns Dimension = "returns"
	// DimensionExposure：暴露维（行业 / 风格 / 仓位暴露）。
	DimensionExposure Dimension = "exposure"
	// DimensionFills：成交维（成交笔数、成交率、冲击）。
	DimensionFills Dimension = "fills"
	// DimensionRisk：风险维（波动、VaR、集中度、风控拒单）。
	DimensionRisk Dimension = "risk"
	// DimensionStability：稳定性维（连续运行、数据缺口、重复运行一致性）。
	DimensionStability Dimension = "stability"
)

// Valid 报告维度是否在五值闭集内（零值 `""` → false）。
func (d Dimension) Valid() bool {
	switch d {
	case DimensionReturns, DimensionExposure, DimensionFills, DimensionRisk, DimensionStability:
		return true
	default:
		return false
	}
}

// dimensionOrder 是五维的冻结顺序（只用于「缺哪一维」的点名与遍历，不用于编码排序：
// 编码按 `(dimension, metric)` 字符串升序）。
var dimensionOrder = []Dimension{
	DimensionReturns,
	DimensionExposure,
	DimensionFills,
	DimensionRisk,
	DimensionStability,
}

// dimensionNames 把五维渲染成 `a / b / c` 的点名串。
func dimensionNames() string {
	parts := make([]string, len(dimensionOrder))
	for i, d := range dimensionOrder {
		parts[i] = string(d)
	}
	return strings.Join(parts, " / ")
}

// ToleranceItem 是容差表的一条：某个维度某个指标的绝对/相对容差与最小样本。
//
// `abs_tolerance` 与 `rel_tolerance` 都 ≥ 0 且**不能同时为 0**（同时为 0 等于
// 「要求逐位相等」，那不是容差而是没有容差）；`min_samples` ≥ 1（样本不足时
// 结论只能是 `unavailable`，不许拿 0 条样本判一致）。
type ToleranceItem struct {
	// Dimension 是指标所属维度（五值闭集）。
	Dimension Dimension `json:"dimension"`
	// Metric 是指标名（非空；同一维度内不得重复）。
	Metric string `json:"metric"`
	// AbsTolerance 是绝对容差（≥ 0）。
	AbsTolerance float64 `json:"abs_tolerance"`
	// RelTolerance 是相对容差（≥ 0）。
	RelTolerance float64 `json:"rel_tolerance"`
	// MinSamples 是判定所需的最小样本数（≥ 1）。
	MinSamples int `json:"min_samples"`
}

// Validate 校验一条容差项：维度词表、指标名、数值口径与最小样本。
func (t ToleranceItem) Validate() error {
	if !t.Dimension.Valid() {
		return fmt.Errorf("items.dimension %q 不在五维内（%s）", t.Dimension, dimensionNames())
	}
	if strings.TrimSpace(t.Metric) == "" {
		return fmt.Errorf("items[dimension=%s].metric 必填（容差必须点名到指标）", t.Dimension)
	}
	if err := validateNumber("items[dimension="+string(t.Dimension)+",metric="+t.Metric+"].abs_tolerance", t.AbsTolerance); err != nil {
		return err
	}
	if err := validateNumber("items[dimension="+string(t.Dimension)+",metric="+t.Metric+"].rel_tolerance", t.RelTolerance); err != nil {
		return err
	}
	if t.AbsTolerance < 0 {
		return fmt.Errorf("items[dimension=%s,metric=%s].abs_tolerance 不能为负，得到 %v", t.Dimension, t.Metric, t.AbsTolerance)
	}
	if t.RelTolerance < 0 {
		return fmt.Errorf("items[dimension=%s,metric=%s].rel_tolerance 不能为负，得到 %v", t.Dimension, t.Metric, t.RelTolerance)
	}
	if t.AbsTolerance == 0 && t.RelTolerance == 0 {
		return fmt.Errorf("items[dimension=%s,metric=%s] 的 abs_tolerance 与 rel_tolerance 不能同时为 0（那不是容差，是要求逐位相等）", t.Dimension, t.Metric)
	}
	if t.MinSamples < 1 {
		return fmt.Errorf("items[dimension=%s,metric=%s].min_samples 必须 >= 1，得到 %d（样本不足只能判 unavailable，不得判一致）", t.Dimension, t.Metric, t.MinSamples)
	}
	return nil
}

// canonicalBytes 编码一条容差项（字段序 = 结构体声明序，整数不带小数位）。
func (t ToleranceItem) canonicalBytes() (string, error) {
	dimension, err := canonical.String(string(t.Dimension))
	if err != nil {
		return "", fmt.Errorf("items.dimension 无法编码：%v", err)
	}
	metric, err := canonical.String(t.Metric)
	if err != nil {
		return "", fmt.Errorf("items[dimension=%s].metric 无法编码：%v", t.Dimension, err)
	}
	absTolerance, err := canonical.Number(t.AbsTolerance)
	if err != nil {
		return "", fmt.Errorf("items[dimension=%s,metric=%s].abs_tolerance 无法编码：%v", t.Dimension, t.Metric, err)
	}
	relTolerance, err := canonical.Number(t.RelTolerance)
	if err != nil {
		return "", fmt.Errorf("items[dimension=%s,metric=%s].rel_tolerance 无法编码：%v", t.Dimension, t.Metric, err)
	}
	return canonical.Object([]canonical.Field{
		{Key: "dimension", Value: dimension},
		{Key: "metric", Value: metric},
		{Key: "abs_tolerance", Value: absTolerance},
		{Key: "rel_tolerance", Value: relTolerance},
		{Key: "min_samples", Value: canonicalInt(t.MinSamples)},
	}), nil
}

// Tolerance 是一张冻结的容差表（`dual_run_tolerance/v1` 的 wire 形状）。
//
// 五维**每维至少一条**：缺维不是「该维不比较」，而是表本身不完整 ——
// 那样「没查」会与「查了没超差」混成同一个结论。
type Tolerance struct {
	// ToleranceID 是容差表标识（必填；`Spec.tolerance_ref` 引用它 + `content_hash`）。
	ToleranceID string `json:"tolerance_id"`
	// Version 是形状版本（本包只收 `v1`）。
	Version string `json:"version"`
	// Items 是逐指标容差（≥1 条，五维覆盖齐全，`(dimension, metric)` 不重复）。
	Items []ToleranceItem `json:"items"`
	// ContentHash 是内容指纹（64 位小写 hex），必须等于 `ComputeContentHash()`。
	ContentHash string `json:"content_hash"`
}

// Validate 校验容差表：标识 → 版本 → 条目（逐条、键唯一、五维齐全）→ 复算指纹。
func (t Tolerance) Validate() error {
	if strings.TrimSpace(t.ToleranceID) == "" {
		return fmt.Errorf("tolerance_id 必填（容差表必须有可引用的身份）")
	}
	if t.Version != ToleranceVersion {
		return fmt.Errorf("version=%q 不是 %q（未知版本一律拒，不得按 v1 解释）", t.Version, ToleranceVersion)
	}
	if len(t.Items) == 0 {
		return fmt.Errorf("items 至少需要一项（空容差表不是「零容差」，而是没有声明）")
	}

	type key struct {
		dimension Dimension
		metric    string
	}
	seen := make(map[key]bool, len(t.Items))
	covered := make(map[Dimension]bool, len(dimensionOrder))
	for i, item := range t.Items {
		if err := item.Validate(); err != nil {
			return fmt.Errorf("items[%d]：%v", i, err)
		}
		k := key{dimension: item.Dimension, metric: item.Metric}
		if seen[k] {
			return fmt.Errorf("items[dimension=%s,metric=%s] 重复（同一指标的容差只能有一条，两个阈值无法裁决）", item.Dimension, item.Metric)
		}
		seen[k] = true
		covered[item.Dimension] = true
	}

	var missing []string
	for _, dimension := range dimensionOrder {
		if !covered[dimension] {
			missing = append(missing, string(dimension))
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("items 缺少维度 %s（五维每维至少一条，缺维即拒：没查与没超差不得混成一个结论）", strings.Join(missing, "、"))
	}

	if err := validateLowerHex("content_hash", t.ContentHash, 64); err != nil {
		return err
	}
	want, err := t.ComputeContentHash()
	if err != nil {
		return fmt.Errorf("content_hash 无法复算：%v", err)
	}
	if t.ContentHash != want {
		return fmt.Errorf("content_hash=%q 与复算值 %q 不一致（容差表指纹必须由内容派生，不得自报）", t.ContentHash, want)
	}
	return nil
}

// ComputeContentHash 用内容派生容差表指纹（64 位小写 hex）。
//
// canonical 字段序 = 结构体声明序（不含 `content_hash` 自身）：
// `tolerance_id, version, items`；`items` 先按 `(dimension, metric)` 字符串升序
// 排**副本**再编码（集合语义，不改调用方切片）。
func (t Tolerance) ComputeContentHash() (string, error) {
	toleranceID, err := canonical.String(t.ToleranceID)
	if err != nil {
		return "", fmt.Errorf("tolerance_id 无法编码：%v", err)
	}
	version, err := canonical.String(t.Version)
	if err != nil {
		return "", fmt.Errorf("version 无法编码：%v", err)
	}
	items, err := canonicalToleranceItems(t.Items)
	if err != nil {
		return "", err
	}
	body := canonical.Object([]canonical.Field{
		{Key: "tolerance_id", Value: toleranceID},
		{Key: "version", Value: version},
		{Key: "items", Value: items},
	})
	return canonical.Hash(toleranceDomain, []byte(body)), nil
}

// canonicalToleranceItems 编码容差条目数组：按 `(dimension, metric)` 升序排副本。
func canonicalToleranceItems(items []ToleranceItem) (string, error) {
	sorted := make([]ToleranceItem, len(items))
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

// canonicalInt 把整数写成 canonical 数字（不带小数位）。
func canonicalInt(v int) string {
	return strconv.FormatInt(int64(v), 10)
}
