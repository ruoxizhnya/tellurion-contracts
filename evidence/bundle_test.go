package evidence

// bundle 的判据（V3 M2 T1a，`v0.27.0`）。
//
// 这里钉三件最容易悄悄失真的事：
//   - **7 类必须齐全**：缺类/重复/空 items 必须红，并点名是哪一类；
//   - **run 级 Pack 不得放宽**：bundle 专有类进 run 包必须被点名拒绝（兼容护栏）；
//   - **coverage 是 items 的函数**：状态互借（有 unavailable 却写 complete 等）必须红。
//
// golden 向量的期望 hex 是**手工 canonical 字符串**算出来的定值：测试里同时写死
// canonical 串与 hex，先用 `canonical.Hash` 从写死的串复算（独立路径，不经过被测
// 函数），再要求被测函数返回同一个值 —— 谁改了字段序 / 少了键 / 加了自引用，
// 这里都会红。

import (
	"strings"
	"testing"

	"github.com/ruoxizhnya/tellurion-contracts/canonical"
)

const (
	goldenProtocolRef = "orchestration.research/protocol/m2-t1a/v1"
	goldenDefA        = "1111111111111111111111111111111111111111111111111111111111111111"
	goldenDefB        = "2222222222222222222222222222222222222222222222222222222222222222"
)

func presentItem(class Class, ref, hash string) PackItem {
	return PackItem{Class: class, Status: StatusPresent, Ref: ref, Hash: hash}
}

func absentItem(class Class, reason string) PackItem {
	return PackItem{Class: class, Status: StatusAbsent, Reason: reason}
}

// bundleAllPresent 是「最小合法 bundle」：7 类全 present、7 类以下计数全 0。
func bundleAllPresent() Bundle {
	hash := func(c string) string { return strings.Repeat(c, 64) }
	return Bundle{
		EvidenceID:     "87ee5afac410f918d25eecce2ba18555",
		ContentHash:    "8f89e0c3d90146ffb21d7a697bc2a25ff1aca14fa1fff04c199ff6702cb21386",
		StrategyRef:    "strategy.momentum/v1",
		DefinitionHash: goldenDefA,
		ProtocolRef:    goldenProtocolRef,
		Items: []PackItem{
			presentItem(ClassStrategyIdentity, "core://run_provenance/m2-t1a-0001", hash("e")),
			presentItem(ClassShadowComparison, "report://analytics/m2/shadow#1", hash("d")),
			presentItem(ClassOOSConclusion, "report://analytics/m2/oos#1", hash("c")),
			presentItem(ClassBatchEventDiff, "report://analytics/m2/batch-event-diff#1", hash("a")),
			presentItem(ClassInvestmentValidation, "report://analytics/m2/investment-validation#1", hash("b")),
			presentItem(ClassTechnicalValidation, "report://analytics/m2/technical-validation#1", hash("f")),
			presentItem(ClassTrialCounts, "core://research_trials/e-v44-2", hash("0")),
		},
		Counts: TrialCounts{
			SourceRef:    "core://research_trials/e-v44-2",
			Attempts:     12,
			Failed:       2,
			Inconclusive: 1,
			Amendments:   1,
		},
		Coverage: CoverageComplete,
	}
}

// bundleWithAbsent 是「含 absent 的 bundle」：两条 absent，coverage=incomplete。
func bundleWithAbsent() Bundle {
	hash := func(c string) string { return strings.Repeat(c, 64) }
	return Bundle{
		EvidenceID:     "bd29c667280b3ce7f6d2956faf635cbf",
		ContentHash:    "761d4613312711eaf1f5a572e503f5c90b885cd8de97364710f85f2ece9b9da7",
		StrategyRef:    "strategy.momentum/v2",
		DefinitionHash: goldenDefB,
		ProtocolRef:    goldenProtocolRef,
		Items: []PackItem{
			presentItem(ClassStrategyIdentity, "core://run_provenance/m2-t1a-0002", hash("e")),
			presentItem(ClassShadowComparison, "report://analytics/m2/shadow#2", hash("d")),
			presentItem(ClassOOSConclusion, "report://analytics/m2/oos#2", hash("c")),
			presentItem(ClassBatchEventDiff, "report://analytics/m2/batch-event-diff#2", hash("a")),
			absentItem(ClassInvestmentValidation, "投资验证报告尚未产出"),
			absentItem(ClassTechnicalValidation, "技术验证报告尚未产出"),
			presentItem(ClassTrialCounts, "core://research_trials/e-v44-3", hash("0")),
		},
		Counts: TrialCounts{
			SourceRef: "core://research_trials/e-v44-3",
			Attempts:  5,
			Failed:    1,
			Uncovered: 1,
		},
		Coverage: CoverageIncomplete,
	}
}

func TestBundleClassesOrder(t *testing.T) {
	want := []Class{
		ClassStrategyIdentity,
		ClassShadowComparison,
		ClassOOSConclusion,
		ClassBatchEventDiff,
		ClassInvestmentValidation,
		ClassTechnicalValidation,
		ClassTrialCounts,
	}
	got := BundleClasses()
	if len(got) != len(want) {
		t.Fatalf("BundleClasses() 应有 %d 类，得到 %d 类：%v", len(want), len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("BundleClasses()[%d] = %q，期望 %q（顺序是契约的一部分）", i, got[i], want[i])
		}
	}
	// 返回的是拷贝：调用方改它不得污染冻结顺序。
	got[0] = ClassV1Elements
	if again := BundleClasses(); again[0] != ClassStrategyIdentity {
		t.Fatalf("BundleClasses() 返回的不是拷贝：冻结顺序被调用方改写")
	}
}

func TestClassValidAcceptsEight(t *testing.T) {
	all := append(BundleClasses(), ClassV1Elements)
	if len(all) != 8 {
		t.Fatalf("8 类闭集应有 8 个值，得到 %d", len(all))
	}
	for _, class := range all {
		if !class.Valid() {
			t.Errorf("class %q 应在 8 值闭集内", class)
		}
	}
	for _, bad := range []Class{"", "unknown_class", "Batch_Event_Diff"} {
		if bad.Valid() {
			t.Errorf("class %q 不应合法", bad)
		}
	}
}

func TestBundleValidateHappy(t *testing.T) {
	for name, bundle := range map[string]Bundle{
		"all_present": bundleAllPresent(),
		"with_absent": bundleWithAbsent(),
	} {
		if err := bundle.Validate(); err != nil {
			t.Fatalf("%s：合法 bundle 不应被拒：%v", name, err)
		}
	}
}

func TestBundleValidateMissingClass(t *testing.T) {
	// 夹具刻意做成「除缺类外全部自洽」：content_hash 用写死的 6 条 canonical 串
	// 独立算（不经过被测函数）。这样去掉缺类检查后 `Validate` 会返回 nil，
	// 本用例才会因为「缺类没被拒」红 —— 而不是被 content_hash 那条腿顺手挡住。
	const sixItemCanonical = `{"definition_hash":"1111111111111111111111111111111111111111111111111111111111111111","protocol_ref":"orchestration.research/protocol/m2-t1a/v1","counts":{"source_ref":"core://research_trials/e-v44-2","attempts":12,"failed":2,"inconclusive":1,"environment_failed":0,"uncovered":0,"amendments":1},"items":[{"class":"batch_event_diff","status":"present","ref":"report://analytics/m2/batch-event-diff#1","hash":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","reason":""},{"class":"investment_validation","status":"present","ref":"report://analytics/m2/investment-validation#1","hash":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","reason":""},{"class":"oos_conclusion","status":"present","ref":"report://analytics/m2/oos#1","hash":"cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc","reason":""},{"class":"shadow_comparison","status":"present","ref":"report://analytics/m2/shadow#1","hash":"dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd","reason":""},{"class":"strategy_identity","status":"present","ref":"core://run_provenance/m2-t1a-0001","hash":"eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee","reason":""},{"class":"technical_validation","status":"present","ref":"report://analytics/m2/technical-validation#1","hash":"ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff","reason":""}]}`

	bundle := bundleAllPresent()
	var kept []PackItem
	for _, item := range bundle.Items {
		if item.Class == ClassTrialCounts {
			continue
		}
		kept = append(kept, item)
	}
	bundle.Items = kept
	bundle.ContentHash = canonical.Hash("tellurion.evidence.bundle_content/v1", []byte(sixItemCanonical))
	if got, _ := bundle.ComputeContentHash(); got != bundle.ContentHash {
		t.Fatalf("夹具不自洽：6 条 items 的复算值 %q 与写死串不符", got)
	}
	err := bundle.Validate()
	if err == nil {
		t.Fatal("缺类必须拒绝")
	}
	if !strings.Contains(err.Error(), "缺少类目") || !strings.Contains(err.Error(), "trial_counts") {
		t.Fatalf("错误必须点名缺失的类 trial_counts，实际：%v", err)
	}
}

func TestBundleValidateDuplicateClass(t *testing.T) {
	bundle := bundleAllPresent()
	dup := presentItem(ClassShadowComparison, "report://analytics/m2/shadow#dup", strings.Repeat("9", 64))
	bundle.Items = append(bundle.Items, dup)
	err := bundle.Validate()
	if err == nil {
		t.Fatal("同类重复必须拒绝")
	}
	if !strings.Contains(err.Error(), "重复") || !strings.Contains(err.Error(), "shadow_comparison") {
		t.Fatalf("错误必须点名重复的类 shadow_comparison，实际：%v", err)
	}
}

func TestBundleValidateEmptyItems(t *testing.T) {
	bundle := bundleAllPresent()
	bundle.Items = nil
	err := bundle.Validate()
	if err == nil || !strings.Contains(err.Error(), "items 不得为空") {
		t.Fatalf("空 items 必须拒绝，实际：%v", err)
	}
}

func TestBundleRejectsV1Elements(t *testing.T) {
	bundle := bundleAllPresent()
	bundle.Items[0] = presentItem(ClassV1Elements, "report://core/v1-elements#1", strings.Repeat("e", 64))
	err := bundle.Validate()
	if err == nil {
		t.Fatal("v1_elements 不属于 bundle 类目，必须拒绝")
	}
	if !strings.Contains(err.Error(), "v1_elements") {
		t.Fatalf("错误必须点名 v1_elements，实际：%v", err)
	}
}

func TestBundleRejectsUnknownClass(t *testing.T) {
	bundle := bundleAllPresent()
	bundle.Items[0] = presentItem(Class("mystery_evidence"), "report://core/x#1", strings.Repeat("e", 64))
	err := bundle.Validate()
	if err == nil {
		t.Fatal("未知类目必须拒绝")
	}
	if !strings.Contains(err.Error(), "mystery_evidence") || !strings.Contains(err.Error(), "冻结词表") {
		t.Fatalf("错误必须点名未知类目并指向词表，实际：%v", err)
	}
}

// TestPackRejectsBundleOnlyClasses 是**兼容护栏**：run 级 Pack 只收原四类。
func TestPackRejectsBundleOnlyClasses(t *testing.T) {
	for _, class := range []Class{
		ClassBatchEventDiff,
		ClassInvestmentValidation,
		ClassTechnicalValidation,
		ClassTrialCounts,
	} {
		pack := Pack{
			RunID: "run-m2-t1a",
			Items: []PackItem{
				presentItem(ClassStrategyIdentity, "core://run_provenance/m2-t1a-0001", strings.Repeat("e", 64)),
				presentItem(class, "report://analytics/m2/x#1", strings.Repeat("a", 64)),
			},
		}
		err := pack.Validate()
		if err == nil {
			t.Fatalf("Pack 收到 bundle 专有类 %q 必须拒绝", class)
		}
		if !strings.Contains(err.Error(), string(class)) || !strings.Contains(err.Error(), "bundle 专有") {
			t.Fatalf("Pack 的错误必须点名 %q 并说明是 bundle 专有类，实际：%v", class, err)
		}
	}
	// 原四类仍必须放行（不得顺手收紧 run 包语义）；present 的
	// shadow_comparison / oos_conclusion 仍要求结论本体，这里用无需结论的两类。
	pack := Pack{
		RunID: "run-m2-t1a",
		Items: []PackItem{
			presentItem(ClassV1Elements, "report://core/v1-elements#1", strings.Repeat("a", 64)),
			presentItem(ClassStrategyIdentity, "core://run_provenance/m2-t1a-0001", strings.Repeat("e", 64)),
		},
	}
	if err := pack.Validate(); err != nil {
		t.Fatalf("run 级四类必须继续放行：%v", err)
	}
}

func TestBundleCoverageMustMatchItems(t *testing.T) {
	t.Run("unavailable_but_complete", func(t *testing.T) {
		bundle := bundleAllPresent()
		bundle.Items[5] = PackItem{Class: ClassTechnicalValidation, Status: StatusUnavailable, Reason: "analytics 端点连不上"}
		bundle.Coverage = CoverageComplete
		err := bundle.Validate()
		if err == nil || !strings.Contains(err.Error(), "不一致") {
			t.Fatalf("有 unavailable 却写 complete 必须红，实际：%v", err)
		}
		if !strings.Contains(err.Error(), "实际状态 unavailable") {
			t.Fatalf("错误必须指出实际状态 unavailable，实际：%v", err)
		}
	})
	t.Run("unavailable_but_incomplete", func(t *testing.T) {
		// `unavailable` 优先级最高：把它降级成 `incomplete`（多缺一类）同样算状态互借。
		bundle := bundleAllPresent()
		bundle.Items[5] = PackItem{Class: ClassTechnicalValidation, Status: StatusUnavailable, Reason: "analytics 端点连不上"}
		bundle.Coverage = CoverageIncomplete
		err := bundle.Validate()
		if err == nil || !strings.Contains(err.Error(), "不一致") {
			t.Fatalf("有 unavailable 却写 incomplete 必须红（unavailable 不得降级），实际：%v", err)
		}
		if !strings.Contains(err.Error(), "实际状态 unavailable") {
			t.Fatalf("错误必须指出实际状态 unavailable，实际：%v", err)
		}
	})
	t.Run("absent_but_complete", func(t *testing.T) {
		bundle := bundleWithAbsent()
		bundle.Coverage = CoverageComplete
		err := bundle.Validate()
		if err == nil || !strings.Contains(err.Error(), "不一致") {
			t.Fatalf("有 absent 却写 complete 必须红，实际：%v", err)
		}
	})
	t.Run("all_present_but_incomplete", func(t *testing.T) {
		bundle := bundleAllPresent()
		bundle.Coverage = CoverageIncomplete
		err := bundle.Validate()
		if err == nil || !strings.Contains(err.Error(), "不一致") {
			t.Fatalf("全 present 却写 incomplete 必须红，实际：%v", err)
		}
	})
	t.Run("invalid_coverage", func(t *testing.T) {
		bundle := bundleAllPresent()
		bundle.Coverage = "blocked"
		err := bundle.Validate()
		if err == nil || !strings.Contains(err.Error(), "coverage") {
			t.Fatalf("三值之外的 coverage 必须红，实际：%v", err)
		}
	})
}

func TestTrialCountsValidate(t *testing.T) {
	ok := TrialCounts{SourceRef: "core://research_trials/e-v44-2", Attempts: 4, Failed: 1, Inconclusive: 1, EnvironmentFailed: 1, Uncovered: 1}
	if err := ok.Validate(); err != nil {
		t.Fatalf("各项之和等于 attempts 是合法边界：%v", err)
	}
	if err := (TrialCounts{Attempts: 1}).Validate(); err == nil || !strings.Contains(err.Error(), "source_ref") {
		t.Fatalf("缺 source_ref 必须红，实际：%v", err)
	}
	if err := (TrialCounts{SourceRef: "x://1", Attempts: 1, Failed: -1}).Validate(); err == nil || !strings.Contains(err.Error(), "不能为负") {
		t.Fatalf("负数计数必须红，实际：%v", err)
	}
	if err := (TrialCounts{SourceRef: "x://1", Attempts: 1, Failed: 2}).Validate(); err == nil || !strings.Contains(err.Error(), "超过 attempts") {
		t.Fatalf("各项之和超过 attempts 必须红，实际：%v", err)
	}
}

func TestBundleValidateIdentityFields(t *testing.T) {
	base := bundleAllPresent()

	t.Run("missing_definition_hash", func(t *testing.T) {
		bundle := base
		bundle.DefinitionHash = ""
		if err := bundle.Validate(); err == nil || !strings.Contains(err.Error(), "definition_hash") {
			t.Fatalf("definition_hash 缺失必须红，实际：%v", err)
		}
	})
	t.Run("bad_definition_hash_case", func(t *testing.T) {
		bundle := base
		bundle.DefinitionHash = strings.Repeat("A", 64)
		if err := bundle.Validate(); err == nil || !strings.Contains(err.Error(), "小写 hex") {
			t.Fatalf("大写 hex 必须红，实际：%v", err)
		}
	})
	t.Run("missing_protocol_ref", func(t *testing.T) {
		bundle := base
		bundle.ProtocolRef = " "
		if err := bundle.Validate(); err == nil || !strings.Contains(err.Error(), "protocol_ref") {
			t.Fatalf("protocol_ref 空白必须红，实际：%v", err)
		}
	})
	t.Run("missing_strategy_ref", func(t *testing.T) {
		bundle := base
		bundle.StrategyRef = ""
		if err := bundle.Validate(); err == nil || !strings.Contains(err.Error(), "strategy_ref") {
			t.Fatalf("strategy_ref 缺失必须红，实际：%v", err)
		}
	})
	t.Run("evidence_id_not_derived", func(t *testing.T) {
		bundle := base
		bundle.EvidenceID = strings.Repeat("0", 32)
		if err := bundle.Validate(); err == nil || !strings.Contains(err.Error(), "evidence_id") {
			t.Fatalf("evidence_id 与派生值不符必须红，实际：%v", err)
		}
	})
	t.Run("content_hash_not_derived", func(t *testing.T) {
		bundle := base
		bundle.ContentHash = strings.Repeat("0", 64)
		if err := bundle.Validate(); err == nil || !strings.Contains(err.Error(), "content_hash") {
			t.Fatalf("content_hash 与复算值不符必须红，实际：%v", err)
		}
	})
	t.Run("unresolved_unsorted", func(t *testing.T) {
		bundle := base
		bundle.Unresolved = []string{"technical_validation", "investment_validation"}
		if err := bundle.Validate(); err == nil || !strings.Contains(err.Error(), "升序") {
			t.Fatalf("unresolved 未排序必须红，实际：%v", err)
		}
	})
	t.Run("unsresolved_duplicate", func(t *testing.T) {
		bundle := base
		bundle.Unresolved = []string{"oos_conclusion", "oos_conclusion"}
		if err := bundle.Validate(); err == nil || !strings.Contains(err.Error(), "升序") {
			t.Fatalf("unresolved 重复必须红，实际：%v", err)
		}
	})
	t.Run("unresolved_blank", func(t *testing.T) {
		bundle := base
		bundle.Unresolved = []string{""}
		if err := bundle.Validate(); err == nil || !strings.Contains(err.Error(), "空白") {
			t.Fatalf("unresolved 空白项必须红，实际：%v", err)
		}
	})
}

// TestBundleGoldenVectors 用**手工 canonical 串**钉死两个 hash。
func TestBundleGoldenVectors(t *testing.T) {
	t.Run("all_present", func(t *testing.T) {
		const wantCanonical = `{"definition_hash":"1111111111111111111111111111111111111111111111111111111111111111","protocol_ref":"orchestration.research/protocol/m2-t1a/v1","counts":{"source_ref":"core://research_trials/e-v44-2","attempts":12,"failed":2,"inconclusive":1,"environment_failed":0,"uncovered":0,"amendments":1},"items":[{"class":"batch_event_diff","status":"present","ref":"report://analytics/m2/batch-event-diff#1","hash":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","reason":""},{"class":"investment_validation","status":"present","ref":"report://analytics/m2/investment-validation#1","hash":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","reason":""},{"class":"oos_conclusion","status":"present","ref":"report://analytics/m2/oos#1","hash":"cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc","reason":""},{"class":"shadow_comparison","status":"present","ref":"report://analytics/m2/shadow#1","hash":"dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd","reason":""},{"class":"strategy_identity","status":"present","ref":"core://run_provenance/m2-t1a-0001","hash":"eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee","reason":""},{"class":"technical_validation","status":"present","ref":"report://analytics/m2/technical-validation#1","hash":"ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff","reason":""},{"class":"trial_counts","status":"present","ref":"core://research_trials/e-v44-2","hash":"0000000000000000000000000000000000000000000000000000000000000000","reason":""}]}`
		const wantHash = "8f89e0c3d90146ffb21d7a697bc2a25ff1aca14fa1fff04c199ff6702cb21386"
		assertBundleGolden(t, bundleAllPresent(), wantCanonical, wantHash)
	})

	t.Run("with_absent", func(t *testing.T) {
		const wantCanonical = `{"definition_hash":"2222222222222222222222222222222222222222222222222222222222222222","protocol_ref":"orchestration.research/protocol/m2-t1a/v1","counts":{"source_ref":"core://research_trials/e-v44-3","attempts":5,"failed":1,"inconclusive":0,"environment_failed":0,"uncovered":1,"amendments":0},"items":[{"class":"batch_event_diff","status":"present","ref":"report://analytics/m2/batch-event-diff#2","hash":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","reason":""},{"class":"investment_validation","status":"absent","ref":"","hash":"","reason":"投资验证报告尚未产出"},{"class":"oos_conclusion","status":"present","ref":"report://analytics/m2/oos#2","hash":"cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc","reason":""},{"class":"shadow_comparison","status":"present","ref":"report://analytics/m2/shadow#2","hash":"dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd","reason":""},{"class":"strategy_identity","status":"present","ref":"core://run_provenance/m2-t1a-0002","hash":"eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee","reason":""},{"class":"technical_validation","status":"absent","ref":"","hash":"","reason":"技术验证报告尚未产出"},{"class":"trial_counts","status":"present","ref":"core://research_trials/e-v44-3","hash":"0000000000000000000000000000000000000000000000000000000000000000","reason":""}]}`
		const wantHash = "761d4613312711eaf1f5a572e503f5c90b885cd8de97364710f85f2ece9b9da7"
		assertBundleGolden(t, bundleWithAbsent(), wantCanonical, wantHash)
	})

	t.Run("evidence_id", func(t *testing.T) {
		const wantIDCanonical = `{"definition_hash":"1111111111111111111111111111111111111111111111111111111111111111","protocol_ref":"orchestration.research/protocol/m2-t1a/v1"}`
		const wantID = "87ee5afac410f918d25eecce2ba18555"
		// 期望值只来自写死的 canonical 串（独立路径），不调用被测函数。
		full := canonical.Hash("tellurion.evidence.bundle_id/v1", []byte(wantIDCanonical))
		if full[:32] != wantID {
			t.Fatalf("手工 canonical 串与期望 evidence_id 对不上：%q", full[:32])
		}
		got, err := ComputeEvidenceID(goldenDefA, goldenProtocolRef)
		if err != nil {
			t.Fatalf("ComputeEvidenceID 失败：%v", err)
		}
		if got != wantID {
			t.Fatalf("evidence_id 漂移：got %q want %q", got, wantID)
		}
		if len(got) != 32 {
			t.Fatalf("evidence_id 必须是 32 位小写 hex，得到 %d 位", len(got))
		}
	})
}

func assertBundleGolden(t *testing.T, bundle Bundle, wantCanonical, wantHash string) {
	t.Helper()
	if err := bundle.Validate(); err != nil {
		t.Fatalf("golden bundle 必须自洽：%v", err)
	}
	// 先证明「期望 hex 确实等于写死的 canonical 串的 hash」（独立路径）。
	if got := canonical.Hash("tellurion.evidence.bundle_content/v1", []byte(wantCanonical)); got != wantHash {
		t.Fatalf("手工 canonical 串与期望 content_hash 对不上：%q", got)
	}
	got, err := bundle.ComputeContentHash()
	if err != nil {
		t.Fatalf("ComputeContentHash 失败：%v", err)
	}
	if got != wantHash {
		t.Fatalf("content_hash 漂移：\n got: %s\nwant: %s\ncanonical: %s", got, wantHash, wantCanonical)
	}
	if bundle.ContentHash != wantHash {
		t.Fatalf("fixture 的 content_hash 字段与期望值不一致：%q", bundle.ContentHash)
	}
}
