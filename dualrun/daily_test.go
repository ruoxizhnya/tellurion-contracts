package dualrun

// 日账行与差异结论的判据（V3 M3 T1a）。
//
// 这里钉四件事：
//   - **链状态决定结论**：任一链 `status != ok` ⇒ `diff.conclusion` 必须是 `unavailable`，
//     不得判一致（这条只有行级才看得出违反）；
//   - **缺输入不折 0**：非 ok 链的 `equity` 必须为 null，ok 链必须带净值与 `run_id`；
//   - **结论与字段耦合**：`consistent` 不带超差条目、`inconsistent_attributed` 必带归因、
//     `inconclusive` / `unavailable` 必写原因；
//   - **指纹与书写顺序无关**：决策号 / 超差条目 / 归因排副本后编码。

import (
	"math"
	"strings"
	"testing"

	"github.com/ruoxizhnya/tellurion-contracts/canonical"
)

func floatPtr(v float64) *float64 { return &v }

// goldenDaily 是一行填齐的日账（两链 ok、结论超差但有归因；集合字段故意非升序书写）。
func goldenDaily() DailyRecord {
	return DailyRecord{
		DualRunID:  "0123456789abcdef0123456789abcdef",
		TradingDay: "2026-12-02",
		Candidate: ChainDay{
			ChainID:     "candidate",
			RunID:       "run-c1",
			DecisionIDs: []string{"d-2", "d-1"},
			Equity:      floatPtr(1000000.5),
			FillCount:   3,
			Status:      ChainStatusOK,
		},
		Authority: ChainDay{
			ChainID:     "authority",
			RunID:       "run-a1",
			DecisionIDs: []string{"d-9"},
			Equity:      floatPtr(1000200),
			FillCount:   2,
			Status:      ChainStatusOK,
		},
		Diff: DiffConclusion{
			Conclusion: ConclusionInconsistentAttributed,
			ExceedItems: []ExceedItem{
				{Dimension: DimensionReturns, Metric: "annual_return", Actual: 0.051, Expected: 0.05, Delta: 0.001},
			},
			AttributedTo: []Attribution{AttributionTiming, AttributionCost},
			Reason:       "timing difference on fills",
		},
	}
}

func TestDailyRecordValidateAcceptsGolden(t *testing.T) {
	if err := goldenDaily().Validate(); err != nil {
		t.Fatalf("填齐的日账不应被拒：%v", err)
	}
}

func TestDailyRecordValidateRejects(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(*DailyRecord)
		wantSub string
	}{
		{"双跑号位数不足", func(r *DailyRecord) { r.DualRunID = strings.Repeat("0", 31) }, "dual_run_id"},
		{"交易日非日期", func(r *DailyRecord) { r.TradingDay = "2026/12/02" }, "trading_day"},
		{"候选链缺 chain_id", func(r *DailyRecord) { r.Candidate.ChainID = "" }, "chain_id"},
		{"ok 链缺 run_id", func(r *DailyRecord) { r.Candidate.RunID = "" }, "run_id"},
		{"ok 链缺净值", func(r *DailyRecord) { r.Candidate.Equity = nil }, "equity"},
		{"ok 链净值为非有限数", func(r *DailyRecord) { r.Candidate.Equity = floatPtr(math.NaN()) }, "有限数"},
		{"ok 链净值超 6 位小数", func(r *DailyRecord) { r.Candidate.Equity = floatPtr(1.0000001) }, "6 位小数"},
		{"成交笔数为负", func(r *DailyRecord) { r.Authority.FillCount = -1 }, "fill_count"},
		{"未知链状态", func(r *DailyRecord) { r.Authority.Status = "done" }, "三值内"},
		{"失败链不能带净值", func(r *DailyRecord) {
			r.Authority.Status = ChainStatusFailed
			r.Authority.Reason = "broker timeout"
		}, "equity 必须为 null"},
		{"失败链必须写原因", func(r *DailyRecord) {
			r.Authority.Status = ChainStatusFailed
			r.Authority.Equity = nil
		}, "reason"},
		{"不可用链必须写原因", func(r *DailyRecord) {
			r.Candidate.Status = ChainStatusUnavailable
			r.Candidate.Equity = nil
			r.Diff = DiffConclusion{Conclusion: ConclusionUnavailable, Reason: "candidate input missing"}
		}, "reason"},
		{"决策号为空", func(r *DailyRecord) { r.Candidate.DecisionIDs = []string{"d-1", " "} }, "decision_ids"},
		{"决策号重复", func(r *DailyRecord) { r.Candidate.DecisionIDs = []string{"d-1", "d-1"} }, "重复"},
		{
			"结论未知枚举",
			func(r *DailyRecord) { r.Diff.Conclusion = "ok" },
			"四值内",
		},
		{
			"结论与链状态不符",
			func(r *DailyRecord) {
				r.Candidate.Status = ChainStatusFailed
				r.Candidate.Equity = nil
				r.Candidate.Reason = "run crashed"
				r.Diff = DiffConclusion{Conclusion: ConclusionConsistent}
			},
			"必须是 unavailable",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := goldenDaily()
			tc.mutate(&r)
			err := r.Validate()
			if err == nil {
				t.Fatalf("%s：必须拒绝", tc.name)
			}
			if !strings.Contains(err.Error(), tc.wantSub) {
				t.Fatalf("%s：错误必须点名 %q，实际：%v", tc.name, tc.wantSub, err)
			}
		})
	}
}

// TestDailyRecordChainStatusForcesUnavailable 单独钉「链不可用 ⇒ 结论必须 unavailable」
// 的正反两侧：可用的一天可以判一致，不可用的一天一票否决。
func TestDailyRecordChainStatusForcesUnavailable(t *testing.T) {
	ok := goldenDaily()
	ok.Diff = DiffConclusion{Conclusion: ConclusionConsistent}
	if err := ok.Validate(); err != nil {
		t.Fatalf("两链 ok 且无超差时应判一致：%v", err)
	}

	candidateFailed := goldenDaily()
	candidateFailed.Candidate = ChainDay{
		ChainID: "candidate", Status: ChainStatusFailed, Reason: "run crashed",
	}
	candidateFailed.Diff = DiffConclusion{Conclusion: ConclusionUnavailable, Reason: "candidate chain failed"}
	if err := candidateFailed.Validate(); err != nil {
		t.Fatalf("候选链失败 + 结论 unavailable 应合法（旧链不受影响）：%v", err)
	}

	authorityUnavailable := goldenDaily()
	authorityUnavailable.Authority = ChainDay{
		ChainID: "authority", Status: ChainStatusUnavailable, Reason: "authority data gap",
	}
	authorityUnavailable.Diff = DiffConclusion{Conclusion: ConclusionUnavailable, Reason: "authority data gap"}
	if err := authorityUnavailable.Validate(); err != nil {
		t.Fatalf("权威链不可用 + 结论 unavailable 应合法：%v", err)
	}

	authorityUnavailable.Diff = DiffConclusion{
		Conclusion:   ConclusionInconsistentAttributed,
		ExceedItems:  []ExceedItem{{Dimension: DimensionFills, Metric: "fill_rate", Actual: 0.5, Expected: 0.6, Delta: -0.1}},
		AttributedTo: []Attribution{AttributionConstraint},
	}
	if err := authorityUnavailable.Validate(); err == nil {
		t.Fatal("权威链不可用时即便结论「超差且已归因」也必须被拒（不得用部分数据下结论）")
	} else if !strings.Contains(err.Error(), "必须是 unavailable") {
		t.Fatalf("错误必须点名结论耦合，实际：%v", err)
	}
}

func TestDiffConclusionValidateRejects(t *testing.T) {
	cases := []struct {
		name    string
		diff    DiffConclusion
		wantSub string
	}{
		{"未知结论枚举", DiffConclusion{Conclusion: "within_tolerance"}, "四值内"},
		{"超差归因缺失", DiffConclusion{Conclusion: ConclusionInconsistentAttributed}, "attributed_to"},
		{"无法归因缺原因", DiffConclusion{Conclusion: ConclusionInconclusive}, "reason"},
		{"不可用缺原因", DiffConclusion{Conclusion: ConclusionUnavailable}, "reason"},
		{
			"一致却带超差条目",
			DiffConclusion{Conclusion: ConclusionConsistent, ExceedItems: []ExceedItem{
				{Dimension: DimensionReturns, Metric: "annual_return", Actual: 0.06, Expected: 0.05, Delta: 0.01},
			}},
			"exceed_items",
		},
		{
			"一致却带归因",
			DiffConclusion{Conclusion: ConclusionConsistent, AttributedTo: []Attribution{AttributionCost}},
			"attributed_to",
		},
		{
			"无法归因却带归因",
			DiffConclusion{Conclusion: ConclusionInconclusive, Reason: "unexplained", AttributedTo: []Attribution{AttributionCost}},
			"attributed_to",
		},
		{
			"不可用却带归因",
			DiffConclusion{Conclusion: ConclusionUnavailable, Reason: "no input", AttributedTo: []Attribution{AttributionTiming}},
			"attributed_to",
		},
		{
			"未知归因",
			DiffConclusion{Conclusion: ConclusionInconsistentAttributed, AttributedTo: []Attribution{"alpha"}},
			"四类内",
		},
		{
			"归因重复",
			DiffConclusion{Conclusion: ConclusionInconsistentAttributed, AttributedTo: []Attribution{AttributionCost, AttributionCost}},
			"重复",
		},
		{
			"超差条目重复",
			DiffConclusion{Conclusion: ConclusionInconsistentAttributed, AttributedTo: []Attribution{AttributionCost}, ExceedItems: []ExceedItem{
				{Dimension: DimensionReturns, Metric: "annual_return", Actual: 0.06, Expected: 0.05, Delta: 0.01},
				{Dimension: DimensionReturns, Metric: "annual_return", Actual: 0.07, Expected: 0.05, Delta: 0.02},
			}},
			"重复",
		},
		{
			"超差条目未知维度",
			DiffConclusion{Conclusion: ConclusionInconclusive, Reason: "unknown dim", ExceedItems: []ExceedItem{
				{Dimension: "alpha", Metric: "x", Actual: 1, Expected: 0, Delta: 1},
			}},
			"五维内",
		},
		{
			"超差条目数值非有限",
			DiffConclusion{Conclusion: ConclusionInconclusive, Reason: "nan", ExceedItems: []ExceedItem{
				{Dimension: DimensionReturns, Metric: "annual_return", Actual: math.NaN(), Expected: 0.05, Delta: 0.01},
			}},
			"有限数",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.diff.Validate()
			if err == nil {
				t.Fatalf("%s：必须拒绝", tc.name)
			}
			if !strings.Contains(err.Error(), tc.wantSub) {
				t.Fatalf("%s：错误必须点名 %q，实际：%v", tc.name, tc.wantSub, err)
			}
		})
	}
}

// TestDailyRecordHashIsDeterministic 同一输入两次编码逐字相等；集合书写顺序不同但指纹相同，
// 且原切片顺序不被修改。
func TestDailyRecordHashIsDeterministic(t *testing.T) {
	first, err := goldenDaily().ComputeHash()
	if err != nil {
		t.Fatalf("ComputeHash 失败：%v", err)
	}
	second, err := goldenDaily().ComputeHash()
	if err != nil {
		t.Fatalf("ComputeHash 失败：%v", err)
	}
	if first != second {
		t.Fatalf("同一输入两次编码不相等：\n a: %s\n b: %s", first, second)
	}

	reordered := goldenDaily()
	reordered.Candidate.DecisionIDs = []string{"d-1", "d-2"}
	reordered.Diff.AttributedTo = []Attribution{AttributionCost, AttributionTiming}
	swapped, err := reordered.ComputeHash()
	if err != nil {
		t.Fatalf("ComputeHash 失败：%v", err)
	}
	if swapped != first {
		t.Fatalf("集合书写顺序改变导致指纹漂移：\n got: %s\nwant: %s", swapped, first)
	}
	if reordered.Diff.AttributedTo[0] != AttributionCost {
		t.Fatal("ComputeHash 改写了调用方切片（必须排副本）")
	}
	if reordered.Candidate.DecisionIDs[0] != "d-1" {
		t.Fatal("ComputeHash 改写了调用方切片（必须排副本）")
	}
}

// TestDailyRecordHashHandlesEmptyCollections 覆盖最常见的形态：两链 ok、结论 consistent，
// 超差条目与归因都为空（编码必须是 `[]`，不是 `null` 也不是报错）。
func TestDailyRecordHashHandlesEmptyCollections(t *testing.T) {
	consistent := goldenDaily()
	consistent.Candidate.DecisionIDs = nil
	consistent.Authority.DecisionIDs = nil
	consistent.Diff = DiffConclusion{Conclusion: ConclusionConsistent}
	if err := consistent.Validate(); err != nil {
		t.Fatalf("两链 ok 且判一致应合法：%v", err)
	}

	hash, err := consistent.ComputeHash()
	if err != nil {
		t.Fatalf("空集合不应导致指纹失败：%v", err)
	}
	if len(hash) != 64 {
		t.Fatalf("指纹必须是 64 位小写 hex，得到 %q", hash)
	}
	again, err := consistent.ComputeHash()
	if err != nil || again != hash {
		t.Fatalf("空集合指纹不稳定：\n a: %s\n b: %s（err=%v）", hash, again, err)
	}
}

// TestDailyRecordGolden 用**手工 canonical 串**钉死日账行指纹。
func TestDailyRecordGolden(t *testing.T) {
	const wantCanonical = `{"dual_run_id":"0123456789abcdef0123456789abcdef","trading_day":"2026-12-02","candidate":{"chain_id":"candidate","run_id":"run-c1","decision_ids":["d-1","d-2"],"equity":1000000.5,"fill_count":3,"status":"ok","reason":""},"authority":{"chain_id":"authority","run_id":"run-a1","decision_ids":["d-9"],"equity":1000200,"fill_count":2,"status":"ok","reason":""},"diff":{"conclusion":"inconsistent_attributed","exceed_items":[{"dimension":"returns","metric":"annual_return","actual":0.051,"expected":0.05,"delta":0.001}],"attributed_to":["cost","timing"],"reason":"timing difference on fills"}}`
	const wantHash = "88a8580c7ee1a87a1e4278d79a6786cc1d08879262bd1c7472f40ff495d40836"

	if got := canonical.Hash(dailyDomain, []byte(wantCanonical)); got != wantHash {
		t.Fatalf("手写 canonical 串与期望 hash 对不上（向量本身错了）：%q", got)
	}
	got, err := goldenDaily().ComputeHash()
	if err != nil {
		t.Fatalf("ComputeHash 失败：%v", err)
	}
	if got != wantHash {
		t.Fatalf("日账行指纹漂移：\n got: %s\nwant: %s\ncanonical: %s", got, wantHash, wantCanonical)
	}
}
