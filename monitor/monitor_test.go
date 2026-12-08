package monitor

// 五维快照的判据（V3 M3 T7）。
//
// 这里钉四件事：
//   - **恰好五维、按名升序**：缺维是组装腿 bug，直接拒（不是 `absent`）；
//   - **三态由字段表达**：`present` 必带两侧坐标与 hash，`absent` / `unavailable` 必须空 metrics
//     且写 reason —— 缺输入不得用 0 / 单侧值 / `false` 达到「一致」；
//   - **指纹由内容派生**：两个派生字段必须等于复算值，且 canonical 字段序固定
//     （golden 用**手写 canonical 串**独立对拍，不靠实现自证）；
//   - **书写顺序不改变指纹**：dimensions / metrics / unresolved 编码前排副本。

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/ruoxizhnya/tellurion-contracts/canonical"
)

// number 是 *float64 的取值助手（三态字段必须显式给指针，避免 0 冒充缺失）。
func number(v float64) *float64 { return &v }

// goldenSnapshot 返回一份五维填齐的快照。
//
// 维度按 name 升序书写（`Validate` 要求）；`returns` 的 metrics **故意非升序书写**
// （max_drawdown 在前），用来证明 canonical 排副本。
func goldenSnapshot() ActualVsExpected {
	return ActualVsExpected{
		DefinitionHash: strings.Repeat("a", 64),
		DualRunID:      "0123456789abcdef0123456789abcdef",
		PeriodStart:    "2026-12-01",
		PeriodEnd:      "2026-12-31",
		Dimensions: []Dimension{
			{
				Name:         "exposure",
				Status:       DimensionPresent,
				ActualRef:    "ledger://paper-candidate/exposure",
				ActualHash:   strings.Repeat("b", 64),
				ExpectedRef:  "forwardpaper://authority/exposure",
				ExpectedHash: strings.Repeat("c", 64),
				Metrics: []MetricPair{
					{Name: "industry_te", Actual: number(0.3), Expected: number(0.3), Delta: number(0), ToleranceStatus: ToleranceWithin},
				},
			},
			{
				Name:         "fills",
				Status:       DimensionPresent,
				ActualRef:    "ledger://paper-candidate/fills",
				ActualHash:   strings.Repeat("b", 64),
				ExpectedRef:  "forwardpaper://authority/fills",
				ExpectedHash: strings.Repeat("c", 64),
				Metrics: []MetricPair{
					{Name: "fill_rate", Actual: number(0.98), Expected: number(0.99), Delta: number(-0.01), ToleranceStatus: ToleranceWithin},
				},
			},
			{
				Name:         "returns",
				Status:       DimensionPresent,
				ActualRef:    "ledger://paper-candidate/returns",
				ActualHash:   strings.Repeat("b", 64),
				ExpectedRef:  "forwardpaper://authority/returns",
				ExpectedHash: strings.Repeat("c", 64),
				Metrics: []MetricPair{
					{Name: "max_drawdown", Actual: number(-0.05), Expected: number(-0.04), Delta: number(-0.01), ToleranceStatus: ToleranceExceeded},
					{Name: "annual_return", Actual: number(0.12), Expected: number(0.1), Delta: number(0.02), ToleranceStatus: ToleranceWithin},
				},
			},
			{
				Name:         "risk",
				Status:       DimensionPresent,
				ActualRef:    "ledger://paper-candidate/risk",
				ActualHash:   strings.Repeat("b", 64),
				ExpectedRef:  "forwardpaper://authority/risk",
				ExpectedHash: strings.Repeat("c", 64),
				Metrics: []MetricPair{
					{Name: "var_95", Actual: number(0.02), Expected: number(0.025), Delta: number(-0.005), ToleranceStatus: ToleranceWithin},
				},
			},
			{
				Name:         "stability",
				Status:       DimensionPresent,
				ActualRef:    "ledger://paper-candidate/stability",
				ActualHash:   strings.Repeat("b", 64),
				ExpectedRef:  "forwardpaper://authority/stability",
				ExpectedHash: strings.Repeat("c", 64),
				Metrics: []MetricPair{
					{Name: "run_streak_days", Actual: number(21), Expected: number(21), Delta: number(0), ToleranceStatus: ToleranceWithin},
				},
			},
		},
		Coverage:   CoverageComplete,
		Unresolved: []string{},
	}
}

// sealedSnapshot 返回一份两个派生字段已按内容复算的快照。
func sealedSnapshot(t *testing.T) ActualVsExpected {
	t.Helper()
	return reseal(t, goldenSnapshot())
}

// reseal 按内容复算并写回 `snapshot_id` / `content_hash`。
func reseal(t *testing.T, snapshot ActualVsExpected) ActualVsExpected {
	t.Helper()
	id, err := snapshot.ComputeSnapshotID()
	if err != nil {
		t.Fatalf("ComputeSnapshotID 失败：%v", err)
	}
	hash, err := snapshot.ComputeContentHash()
	if err != nil {
		t.Fatalf("ComputeContentHash 失败：%v", err)
	}
	snapshot.SnapshotID = id
	snapshot.ContentHash = hash
	return snapshot
}

func TestActualVsExpectedValidateAcceptsGolden(t *testing.T) {
	if err := sealedSnapshot(t).Validate(); err != nil {
		t.Fatalf("填齐的五维快照不应被拒：%v", err)
	}
}

// TestActualVsExpectedGolden 用**手工 canonical 串**钉死快照身份与指纹
// （期望 hex 由 sha256(tag+"\n"+串) 独立复算，不调用被测函数生成）。
func TestActualVsExpectedGolden(t *testing.T) {
	const wantCanonical = `{"definition_hash":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","dual_run_id":"0123456789abcdef0123456789abcdef","period_start":"2026-12-01","period_end":"2026-12-31","dimensions":[{"name":"exposure","status":"present","actual_ref":"ledger://paper-candidate/exposure","actual_hash":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","expected_ref":"forwardpaper://authority/exposure","expected_hash":"cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc","metrics":[{"name":"industry_te","actual":0.3,"expected":0.3,"delta":0,"tolerance_status":"within"}],"reason":""},{"name":"fills","status":"present","actual_ref":"ledger://paper-candidate/fills","actual_hash":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","expected_ref":"forwardpaper://authority/fills","expected_hash":"cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc","metrics":[{"name":"fill_rate","actual":0.98,"expected":0.99,"delta":-0.01,"tolerance_status":"within"}],"reason":""},{"name":"returns","status":"present","actual_ref":"ledger://paper-candidate/returns","actual_hash":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","expected_ref":"forwardpaper://authority/returns","expected_hash":"cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc","metrics":[{"name":"annual_return","actual":0.12,"expected":0.1,"delta":0.02,"tolerance_status":"within"},{"name":"max_drawdown","actual":-0.05,"expected":-0.04,"delta":-0.01,"tolerance_status":"exceeded"}],"reason":""},{"name":"risk","status":"present","actual_ref":"ledger://paper-candidate/risk","actual_hash":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","expected_ref":"forwardpaper://authority/risk","expected_hash":"cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc","metrics":[{"name":"var_95","actual":0.02,"expected":0.025,"delta":-0.005,"tolerance_status":"within"}],"reason":""},{"name":"stability","status":"present","actual_ref":"ledger://paper-candidate/stability","actual_hash":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","expected_ref":"forwardpaper://authority/stability","expected_hash":"cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc","metrics":[{"name":"run_streak_days","actual":21,"expected":21,"delta":0,"tolerance_status":"within"}],"reason":""}],"coverage":"complete","unresolved":[]}`
	const wantSnapshotID = "2bd52728199a17bc2432a34e60933e69"
	const wantContentHash = "817412fe57d3be8b26e6d2c8efd133005addbaafd1499d3a4a3d748cd653df5c"

	if got := canonical.Hash(snapshotIDDomain, []byte(wantCanonical))[:snapshotIDLength]; got != wantSnapshotID {
		t.Fatalf("手写 canonical 串与期望 snapshot_id 对不上（向量本身错了）：%q", got)
	}
	if got := canonical.Hash(contentHashDomain, []byte(wantCanonical)); got != wantContentHash {
		t.Fatalf("手写 canonical 串与期望 content_hash 对不上（向量本身错了）：%q", got)
	}

	snapshot := goldenSnapshot()
	gotID, err := snapshot.ComputeSnapshotID()
	if err != nil {
		t.Fatalf("ComputeSnapshotID 失败：%v", err)
	}
	if gotID != wantSnapshotID {
		t.Fatalf("快照身份漂移：\n got: %s\nwant: %s", gotID, wantSnapshotID)
	}
	if len(gotID) != snapshotIDLength {
		t.Fatalf("snapshot_id 必须是 %d 位小写 hex，得到 %d 位", snapshotIDLength, len(gotID))
	}
	gotHash, err := snapshot.ComputeContentHash()
	if err != nil {
		t.Fatalf("ComputeContentHash 失败：%v", err)
	}
	if gotHash != wantContentHash {
		t.Fatalf("快照指纹漂移：\n got: %s\nwant: %s", gotHash, wantContentHash)
	}
	if len(gotHash) != 64 {
		t.Fatalf("content_hash 必须是 64 位小写 hex，得到 %d 位", len(gotHash))
	}
}

// TestDimensionsOrderDoesNotChangeHash 证明「同一份内容换书写顺序」不产生第二个 hash，
// 同时证明 `Validate` 仍要求书写序（固定书写序才能让人眼 diff 可读）。
func TestDimensionsOrderDoesNotChangeHash(t *testing.T) {
	base := sealedSnapshot(t)
	baseID, err := base.ComputeSnapshotID()
	if err != nil {
		t.Fatalf("ComputeSnapshotID 失败：%v", err)
	}
	baseHash, err := base.ComputeContentHash()
	if err != nil {
		t.Fatalf("ComputeContentHash 失败：%v", err)
	}

	shuffled := goldenSnapshot()
	shuffled.Dimensions = []Dimension{
		shuffled.Dimensions[4], // stability
		shuffled.Dimensions[3], // risk
		shuffled.Dimensions[2], // returns
		shuffled.Dimensions[1], // fills
		shuffled.Dimensions[0], // exposure
	}
	for i := range shuffled.Dimensions {
		metrics := shuffled.Dimensions[i].Metrics
		reversed := make([]MetricPair, len(metrics))
		for j := range metrics {
			reversed[len(metrics)-1-j] = metrics[j]
		}
		shuffled.Dimensions[i].Metrics = reversed
	}
	shuffled = reseal(t, shuffled)

	shuffledID, err := shuffled.ComputeSnapshotID()
	if err != nil {
		t.Fatalf("ComputeSnapshotID 失败：%v", err)
	}
	if shuffledID != baseID {
		t.Fatalf("维度书写顺序变了但 snapshot_id 变了：\n got: %s\nwant: %s", shuffledID, baseID)
	}
	shuffledHash, err := shuffled.ComputeContentHash()
	if err != nil {
		t.Fatalf("ComputeContentHash 失败：%v", err)
	}
	if shuffledHash != baseHash {
		t.Fatalf("维度 / 指标书写顺序变了但 content_hash 变了：\n got: %s\nwant: %s", shuffledHash, baseHash)
	}
	if err := base.Validate(); err != nil {
		t.Fatalf("升序书写的快照不应被拒：%v", err)
	}
	if err := shuffled.Validate(); err == nil || !strings.Contains(err.Error(), "升序") {
		t.Fatalf("非升序书写的快照必须被 Validate 拒并点名升序，got %v", err)
	}
}

func TestActualVsExpectedValidateRejects(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(*ActualVsExpected)
		wantSub string
	}{
		// 1. 恰好五维 / 名字 / 升序。
		{"缺维四条", func(s *ActualVsExpected) { s.Dimensions = s.Dimensions[:4] }, "恰好 5 条"},
		{"维度名重复", func(s *ActualVsExpected) { s.Dimensions[1].Name = "exposure" }, "重复"},
		{"维度名未知", func(s *ActualVsExpected) { s.Dimensions[0].Name = "alpha" }, "不在五维内"},
		{"维度未按名升序", func(s *ActualVsExpected) {
			s.Dimensions[0], s.Dimensions[1] = s.Dimensions[1], s.Dimensions[0]
		}, "升序"},

		// 2. present 必须带齐两侧坐标 / hash / 指标对。
		{"present 坐标不可寻址", func(s *ActualVsExpected) { s.Dimensions[0].ActualRef = "ledger/paper" }, "scheme://"},
		{"present 缺 expected 坐标", func(s *ActualVsExpected) { s.Dimensions[0].ExpectedRef = "" }, "expected_ref"},
		{"present 实际侧 hash 位数不足", func(s *ActualVsExpected) { s.Dimensions[0].ActualHash = strings.Repeat("b", 63) }, "actual_hash"},
		{"present 预期侧 hash 大写", func(s *ActualVsExpected) { s.Dimensions[0].ExpectedHash = strings.Repeat("C", 64) }, "小写 hex"},
		{"present 无指标对", func(s *ActualVsExpected) { s.Dimensions[0].Metrics = []MetricPair{} }, "至少需要 1 条"},

		// 3. absent / unavailable：reason 必填、metrics 与坐标必须空。
		{"absent 缺 reason", func(s *ActualVsExpected) {
			s.Dimensions[0] = Dimension{Name: "exposure", Status: DimensionAbsent, Metrics: []MetricPair{}}
		}, "reason 必填"},
		{"absent 携带指标对", func(s *ActualVsExpected) {
			metrics := s.Dimensions[0].Metrics
			s.Dimensions[0] = Dimension{Name: "exposure", Status: DimensionAbsent, Metrics: metrics, Reason: "no exposure"}
		}, "metrics 必须为空"},
		{"absent 携带坐标", func(s *ActualVsExpected) {
			s.Dimensions[0] = Dimension{Name: "exposure", Status: DimensionAbsent, Metrics: []MetricPair{}, ActualRef: "ledger://x", Reason: "no exposure"}
		}, "actual_ref 必须为空"},
		{"unavailable 携带指标对", func(s *ActualVsExpected) {
			metrics := s.Dimensions[0].Metrics
			s.Dimensions[0] = Dimension{Name: "exposure", Status: DimensionUnavailable, Metrics: metrics, Reason: "input missing"}
		}, "metrics 必须为空"},
		{"metrics 写成 null", func(s *ActualVsExpected) { s.Dimensions[0].Metrics = nil }, "空数组"},

		// 4. 指标对三态与 delta 自洽。
		{"单侧取值却判 within", func(s *ActualVsExpected) {
			s.Dimensions[0].Metrics[0].Expected = nil
			s.Dimensions[0].Metrics[0].Delta = nil
		}, "必须是 unavailable"},
		{"单侧取值却带 delta", func(s *ActualVsExpected) {
			s.Dimensions[0].Metrics[0].Expected = nil
			s.Dimensions[0].Metrics[0].ToleranceStatus = ToleranceUnavailable
		}, "delta 必须为 null"},
		{"两侧都有值却缺 delta", func(s *ActualVsExpected) { s.Dimensions[0].Metrics[0].Delta = nil }, "delta 必填"},
		{"两侧都有值却判 unavailable", func(s *ActualVsExpected) {
			s.Dimensions[0].Metrics[0].ToleranceStatus = ToleranceUnavailable
		}, "不得是 unavailable"},
		{"delta 与两侧不一致", func(s *ActualVsExpected) { s.Dimensions[0].Metrics[0].Delta = number(0.5) }, "不一致"},
		{"未知容差状态", func(s *ActualVsExpected) { s.Dimensions[0].Metrics[0].ToleranceStatus = "ok" }, "不在三值内"},
		{"数值超过 6 位小数", func(s *ActualVsExpected) {
			s.Dimensions[0].Metrics[0].Actual = number(0.1234567)
			s.Dimensions[0].Metrics[0].Delta = number(0.1234567 - 0.3)
		}, "≤6 位小数"},
		{"单侧指标未登记进 unresolved", func(s *ActualVsExpected) {
			s.Dimensions[0].Metrics[0].Expected = nil
			s.Dimensions[0].Metrics[0].Delta = nil
			s.Dimensions[0].Metrics[0].ToleranceStatus = ToleranceUnavailable
		}, "unresolved"},

		// 5. coverage 与维度状态耦合。
		{"任一维 unavailable 却写 complete", func(s *ActualVsExpected) {
			s.Dimensions[0] = Dimension{Name: "exposure", Status: DimensionUnavailable, Metrics: []MetricPair{}, Reason: "input missing"}
		}, "coverage 必须是 unavailable"},
		{"存在未决项却写 complete", func(s *ActualVsExpected) {
			s.Unresolved = []string{"returns.annual_return"}
			s.Coverage = CoverageComplete
		}, "只有五维全 present"},
		{"未知 coverage", func(s *ActualVsExpected) { s.Coverage = "ok" }, "不在三值内"},

		// 6. unresolved 的形状与互证。
		{"unresolved 缺分隔符", func(s *ActualVsExpected) {
			s.Unresolved = []string{"returnsannualreturn"}
			s.Coverage = CoverageIncomplete
		}, "维度名.指标名"},
		{"unresolved 维度名未知", func(s *ActualVsExpected) {
			s.Unresolved = []string{"alpha.annual_return"}
			s.Coverage = CoverageIncomplete
		}, "不在五维内"},
		{"unresolved 指标名大写", func(s *ActualVsExpected) {
			s.Unresolved = []string{"returns.AnnualReturn"}
			s.Coverage = CoverageIncomplete
		}, "小写字母"},
		{"unresolved 未升序", func(s *ActualVsExpected) {
			s.Unresolved = []string{"risk.var_95", "returns.annual_return"}
			s.Coverage = CoverageIncomplete
		}, "升序"},
		{"unresolved 重复", func(s *ActualVsExpected) {
			s.Unresolved = []string{"returns.annual_return", "returns.annual_return"}
			s.Coverage = CoverageIncomplete
		}, "重复"},
		{"unresolved 指标不在该维 metrics 里", func(s *ActualVsExpected) {
			s.Unresolved = []string{"returns.no_such_metric"}
			s.Coverage = CoverageIncomplete
		}, "没有该指标"},
		{"unresolved 写成 null", func(s *ActualVsExpected) { s.Unresolved = nil }, "空数组"},

		// 7. 身份 / 周期 / 派生字段。
		{"定义 hash 位数不足", func(s *ActualVsExpected) { s.DefinitionHash = strings.Repeat("a", 63) }, "definition_hash"},
		{"双跑号位数不足", func(s *ActualVsExpected) { s.DualRunID = strings.Repeat("0", 31) }, "dual_run_id"},
		{"周期反向", func(s *ActualVsExpected) { s.PeriodStart = "2026-12-31"; s.PeriodEnd = "2026-12-01" }, "period_end"},
		{"周期非日期", func(s *ActualVsExpected) { s.PeriodStart = "2026/12/01" }, "YYYY-MM-DD"},
		{"snapshot_id 自报", func(s *ActualVsExpected) { s.SnapshotID = strings.Repeat("0", snapshotIDLength) }, "snapshot_id"},
		{"content_hash 自报", func(s *ActualVsExpected) { s.ContentHash = strings.Repeat("0", 64) }, "content_hash"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			snapshot := sealedSnapshot(t)
			tc.mutate(&snapshot)
			err := snapshot.Validate()
			if err == nil {
				t.Fatalf("%s：必须拒绝", tc.name)
			}
			if !strings.Contains(err.Error(), tc.wantSub) {
				t.Fatalf("%s：错误必须点名 %q，实际：%v", tc.name, tc.wantSub, err)
			}
		})
	}
}

// TestUnresolvedOneSidedMetricAccepted 证明合法路径：单侧取值的指标登记进 unresolved 后，
// 快照可以成立（coverage=incomplete），而不是被「五维全 present」的耦合误伤。
func TestUnresolvedOneSidedMetricAccepted(t *testing.T) {
	snapshot := goldenSnapshot()
	snapshot.Dimensions[0].Metrics = append(snapshot.Dimensions[0].Metrics, MetricPair{
		Name:            "turnover",
		Actual:          number(0.5),
		ToleranceStatus: ToleranceUnavailable,
	})
	snapshot.Unresolved = []string{"exposure.turnover"}
	snapshot.Coverage = CoverageIncomplete

	sealed := reseal(t, snapshot)
	if err := sealed.Validate(); err != nil {
		t.Fatalf("单侧指标已登记 unresolved 的快照不应被拒：%v", err)
	}
}

// TestEmptyCollectionsEncodeAsArrays 钉住「空集合写成 [] 而不是 null」：
// 缺输入维没有 metrics、快照没有未决项时，wire 上必须是空数组。
func TestEmptyCollectionsEncodeAsArrays(t *testing.T) {
	snapshot := goldenSnapshot()
	snapshot.Dimensions[0] = Dimension{Name: "exposure", Status: DimensionUnavailable, Metrics: []MetricPair{}, Reason: "input missing"}
	snapshot.Dimensions[1] = Dimension{Name: "fills", Status: DimensionAbsent, Metrics: []MetricPair{}, Reason: "no fills"}
	snapshot.Coverage = CoverageUnavailable
	sealed := reseal(t, snapshot)

	if err := sealed.Validate(); err != nil {
		t.Fatalf("缺输入维为空的快照不应被拒：%v", err)
	}
	raw, err := json.Marshal(sealed)
	if err != nil {
		t.Fatalf("marshal：%v", err)
	}
	if strings.Contains(string(raw), `"metrics":null`) {
		t.Fatalf("空 metrics 必须编码为 []，wire 上出现 null：%s", raw)
	}
	if !strings.Contains(string(raw), `"name":"exposure","status":"unavailable","actual_ref":"","actual_hash":"","expected_ref":"","expected_hash":"","metrics":[]`) {
		t.Fatalf("unavailable 维的 metrics 必须编码为 []：%s", raw)
	}
	if !strings.Contains(string(raw), `"unresolved":[]`) {
		t.Fatalf("空 unresolved 必须编码为 []：%s", raw)
	}
}
