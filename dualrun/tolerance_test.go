package dualrun

// 容差表的判据（V3 M3 T1a）。
//
// 这里钉三件事：
//   - **五维每维至少一条**：缺维不是「该维不比较」，是表本身不完整；
//   - **数值口径**：`abs` / `rel` 均 ≥ 0 且不能同时为 0、`min_samples` ≥ 1、≤6 位小数；
//   - **集合语义**：`(dimension, metric)` 不重复，编码按 `(dimension, metric)` 升序排**副本**
//     —— 书写顺序不同但指纹相同，且不改调用方切片。

import (
	"math"
	"strings"
	"testing"

	"github.com/ruoxizhnya/tellurion-contracts/canonical"
)

// goldenToleranceItems 故意按**非升序**书写（returns / stability / risk / exposure / fills）：
// 指纹必须与书写顺序无关。
func goldenToleranceItems() []ToleranceItem {
	return []ToleranceItem{
		{Dimension: DimensionReturns, Metric: "annual_return", AbsTolerance: 0.005, RelTolerance: 0.05, MinSamples: 20},
		{Dimension: DimensionStability, Metric: "duplicate_run_consistency", AbsTolerance: 0, RelTolerance: 0.001, MinSamples: 5},
		{Dimension: DimensionRisk, Metric: "max_drawdown", AbsTolerance: 0.003, RelTolerance: 0.1, MinSamples: 20},
		{Dimension: DimensionExposure, Metric: "industry_l1_max_weight", AbsTolerance: 0, RelTolerance: 0.02, MinSamples: 20},
		{Dimension: DimensionFills, Metric: "fill_rate", AbsTolerance: 0.01, RelTolerance: 0, MinSamples: 10},
	}
}

func goldenTolerance() Tolerance {
	return Tolerance{
		ToleranceID: "tol-dual-run-1",
		Version:     ToleranceVersion,
		Items:       goldenToleranceItems(),
	}
}

// sealedTolerance 返回一份 `content_hash` 已按内容派生的容差表。
func sealedTolerance(t *testing.T) Tolerance {
	t.Helper()
	tol := goldenTolerance()
	hash, err := tol.ComputeContentHash()
	if err != nil {
		t.Fatalf("ComputeContentHash 失败：%v", err)
	}
	tol.ContentHash = hash
	return tol
}

func TestToleranceValidateAcceptsFiveDimensions(t *testing.T) {
	if err := sealedTolerance(t).Validate(); err != nil {
		t.Fatalf("五维齐全的容差表不应被拒：%v", err)
	}
	// 同一 metric 名出现在不同维度是合法的（键是 (dimension, metric)）。
	tol := sealedTolerance(t)
	tol.Items = append(tol.Items, ToleranceItem{
		Dimension: DimensionRisk, Metric: "annual_return", AbsTolerance: 0.01, RelTolerance: 0, MinSamples: 5,
	})
	hash, err := tol.ComputeContentHash()
	if err != nil {
		t.Fatalf("ComputeContentHash 失败：%v", err)
	}
	tol.ContentHash = hash
	if err := tol.Validate(); err != nil {
		t.Fatalf("不同维度下的同名指标应合法：%v", err)
	}
}

func TestToleranceValidateRejects(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(*Tolerance)
		wantSub string
	}{
		{"缺维度 stability", func(tol *Tolerance) {
			tol.Items = []ToleranceItem{tol.Items[0], tol.Items[2], tol.Items[3], tol.Items[4]}
		}, "缺少维度 stability"},
		{"缺维度 fills", func(tol *Tolerance) {
			tol.Items = tol.Items[:4] // 去掉 fills
		}, "缺少维度 fills"},
		{"未知维度", func(tol *Tolerance) {
			tol.Items = append(tol.Items, ToleranceItem{Dimension: "alpha", Metric: "x", AbsTolerance: 0.1, MinSamples: 5})
		}, "五维内"},
		{"指标名为空", func(tol *Tolerance) { tol.Items[0].Metric = "  " }, "metric"},
		{"abs 与 rel 同时为 0", func(tol *Tolerance) {
			tol.Items[0].AbsTolerance = 0
			tol.Items[0].RelTolerance = 0
		}, "同时为 0"},
		{"abs 为负", func(tol *Tolerance) { tol.Items[0].AbsTolerance = -0.01 }, "不能为负"},
		{"rel 为负", func(tol *Tolerance) { tol.Items[0].RelTolerance = -0.01 }, "不能为负"},
		{"min_samples 为 0", func(tol *Tolerance) { tol.Items[0].MinSamples = 0 }, "min_samples"},
		{"abs 超过 6 位小数", func(tol *Tolerance) { tol.Items[0].AbsTolerance = 0.0000001 }, "6 位小数"},
		{"abs 非有限", func(tol *Tolerance) { tol.Items[0].AbsTolerance = math.Inf(1) }, "有限数"},
		{"同一键重复", func(tol *Tolerance) {
			tol.Items = append(tol.Items, tol.Items[0])
		}, "重复"},
		{"版本不是 v1", func(tol *Tolerance) { tol.Version = "v2" }, "version"},
		{"缺 tolerance_id", func(tol *Tolerance) { tol.ToleranceID = "" }, "tolerance_id"},
		{"items 为空", func(tol *Tolerance) { tol.Items = nil }, "items"},
		{"缺 content_hash", func(tol *Tolerance) { tol.ContentHash = "" }, "content_hash"},
		{
			"改容差不换 hash",
			func(tol *Tolerance) { tol.Items[0].AbsTolerance = 0.5 },
			"不一致",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tol := sealedTolerance(t)
			tc.mutate(&tol)
			err := tol.Validate()
			if err == nil {
				t.Fatalf("%s：必须拒绝", tc.name)
			}
			if !strings.Contains(err.Error(), tc.wantSub) {
				t.Fatalf("%s：错误必须点名 %q，实际：%v", tc.name, tc.wantSub, err)
			}
		})
	}
}

// TestToleranceItemsOrderIndependent 证明指纹是集合的指纹：条目顺序不同、hash 相同，
// 且原切片顺序不被修改。
func TestToleranceItemsOrderIndependent(t *testing.T) {
	base := sealedTolerance(t)

	reordered := goldenTolerance()
	reordered.Items = make([]ToleranceItem, len(base.Items))
	for i := range base.Items {
		reordered.Items[len(base.Items)-1-i] = base.Items[i]
	}
	if reordered.Items[0] == base.Items[0] {
		t.Fatal("夹具没有真的换序")
	}
	hash, err := reordered.ComputeContentHash()
	if err != nil {
		t.Fatalf("ComputeContentHash 失败：%v", err)
	}
	if hash != base.ContentHash {
		t.Fatalf("条目顺序改变导致指纹漂移：\n got: %s\nwant: %s", hash, base.ContentHash)
	}
	if reordered.Items[0] != base.Items[len(base.Items)-1] {
		t.Fatal("ComputeContentHash 改写了调用方切片（必须排副本）")
	}
}

// TestToleranceGolden 用**手工 canonical 串**钉死容差表指纹（条目按 (dimension, metric) 升序）。
func TestToleranceGolden(t *testing.T) {
	const wantCanonical = `{"tolerance_id":"tol-dual-run-1","version":"v1","items":[{"dimension":"exposure","metric":"industry_l1_max_weight","abs_tolerance":0,"rel_tolerance":0.02,"min_samples":20},{"dimension":"fills","metric":"fill_rate","abs_tolerance":0.01,"rel_tolerance":0,"min_samples":10},{"dimension":"returns","metric":"annual_return","abs_tolerance":0.005,"rel_tolerance":0.05,"min_samples":20},{"dimension":"risk","metric":"max_drawdown","abs_tolerance":0.003,"rel_tolerance":0.1,"min_samples":20},{"dimension":"stability","metric":"duplicate_run_consistency","abs_tolerance":0,"rel_tolerance":0.001,"min_samples":5}]}`
	const wantHash = "c6ab991e909f2b669e8083e9d3069a997d5615ba2e30514ef525802997750104"

	if got := canonical.Hash(toleranceDomain, []byte(wantCanonical)); got != wantHash {
		t.Fatalf("手写 canonical 串与期望 hash 对不上（向量本身错了）：%q", got)
	}
	got, err := goldenTolerance().ComputeContentHash()
	if err != nil {
		t.Fatalf("ComputeContentHash 失败：%v", err)
	}
	if got != wantHash {
		t.Fatalf("容差表指纹漂移：\n got: %s\nwant: %s\ncanonical: %s", got, wantHash, wantCanonical)
	}
}
