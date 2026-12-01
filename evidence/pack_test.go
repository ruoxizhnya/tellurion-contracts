package evidence

// 证据包三态的判据（2026-12-01，B2）。
//
// 这里钉的是三态**不能互相冒充**：
//   - 空 items 不能代表「没有」（那正是要排除的 200 + 空数组）；
//   - `absent` / `unavailable` 不得携带 ref/hash（半读的坐标不是证据）；
//   - `present` 不得带 reason（状态与理由互斥）；
//   - 两类状态必须有各自的 reason，否则调用方分不清「没证据」与「读不到」。

import (
	"strings"
	"testing"
)

func TestPackPresentRequiresCoordinates(t *testing.T) {
	item := PackItem{
		Class:  ClassShadowComparison,
		Status: StatusPresent,
		Ref:    "analytics://shadow-reports/reg-1",
		Hash:   strings.Repeat("a", 64),
	}
	if err := item.Validate(); err != nil {
		t.Fatalf("带坐标与指纹的 present 不应被拒：%v", err)
	}

	noHash := item
	noHash.Hash = ""
	if err := noHash.Validate(); err == nil || !strings.Contains(err.Error(), "ref 与 hash") {
		t.Fatalf("present 缺 hash 必须拒绝，实际 %v", err)
	}

	bareRef := item
	bareRef.Ref = "shadow-reports/reg-1"
	if err := bareRef.Validate(); err == nil || !strings.Contains(err.Error(), "可寻址坐标") {
		t.Fatalf("present 的裸 ref 必须拒绝，实际 %v", err)
	}

	withReason := item
	withReason.Reason = "顺便说一句"
	if err := withReason.Validate(); err == nil || !strings.Contains(err.Error(), "不得带 reason") {
		t.Fatalf("present 带 reason 必须拒绝，实际 %v", err)
	}
}

func TestPackAbsentAndUnavailableAreDistinct(t *testing.T) {
	absent := PackItem{Class: ClassOOSConclusion, Status: StatusAbsent, Reason: "账本中该 run 没有 oos 行"}
	if err := absent.Validate(); err != nil {
		t.Fatalf("合格的 absent 不应被拒：%v", err)
	}
	unavailable := PackItem{Class: ClassOOSConclusion, Status: StatusUnavailable, Reason: "账本连接失败"}
	if err := unavailable.Validate(); err != nil {
		t.Fatalf("合格的 unavailable 不应被拒：%v", err)
	}

	// absent 不得带坐标：带了就会被下游当成 present 读。
	absentWithRef := absent
	absentWithRef.Ref = "core://walkforward/report-1"
	if err := absentWithRef.Validate(); err == nil || !strings.Contains(err.Error(), "absent 却带") {
		t.Fatalf("absent 带 ref 必须拒绝，实际 %v", err)
	}
	absentNoReason := PackItem{Class: ClassOOSConclusion, Status: StatusAbsent}
	if err := absentNoReason.Validate(); err == nil || !strings.Contains(err.Error(), "absent 必须写明 reason") {
		t.Fatalf("absent 缺 reason 必须拒绝，实际 %v", err)
	}

	// unavailable 同样不得带半读的坐标，且必须说明读不到什么。
	unavailableWithRef := unavailable
	unavailableWithRef.Ref = "core://walkforward/report-1"
	if err := unavailableWithRef.Validate(); err == nil || !strings.Contains(err.Error(), "unavailable 却带") {
		t.Fatalf("unavailable 带 ref 必须拒绝，实际 %v", err)
	}
	unavailableNoReason := PackItem{Class: ClassOOSConclusion, Status: StatusUnavailable}
	if err := unavailableNoReason.Validate(); err == nil || !strings.Contains(err.Error(), "unavailable 必须写明 reason") {
		t.Fatalf("unavailable 缺 reason 必须拒绝，实际 %v", err)
	}
}

func TestPackRejectsEmptyAndUnknown(t *testing.T) {
	ok := Pack{
		RunID: "run-1",
		Items: []PackItem{
			{Class: ClassShadowComparison, Status: StatusAbsent, Reason: "账本无该类证据"},
			{Class: ClassOOSConclusion, Status: StatusUnavailable, Reason: "账本连接失败"},
		},
	}
	if err := ok.Validate(); err != nil {
		t.Fatalf("合格证据包不应被拒：%v", err)
	}

	if err := (Pack{RunID: "run-1"}).Validate(); err == nil || !strings.Contains(err.Error(), "不得为空") {
		t.Fatalf("空 items 必须拒绝（200 + 空数组不是三态），实际 %v", err)
	}
	if err := (Pack{Items: ok.Items}).Validate(); err == nil || !strings.Contains(err.Error(), "run_id") {
		t.Fatalf("缺 run_id 必须拒绝，实际 %v", err)
	}

	duplicate := Pack{RunID: "run-1", Items: []PackItem{ok.Items[0], ok.Items[0]}}
	if err := duplicate.Validate(); err == nil || !strings.Contains(err.Error(), "重复") {
		t.Fatalf("同类重复必须拒绝，实际 %v", err)
	}

	unknownStatus := Pack{RunID: "run-1", Items: []PackItem{{Class: ClassOOSConclusion, Status: "missing", Reason: "x"}}}
	if err := unknownStatus.Validate(); err == nil || !strings.Contains(err.Error(), "三态") {
		t.Fatalf("三态之外的 status 必须拒绝，实际 %v", err)
	}

	unknownClass := Pack{RunID: "run-1", Items: []PackItem{{Class: "oos", Status: StatusAbsent, Reason: "x"}}}
	if err := unknownClass.Validate(); err == nil || !strings.Contains(err.Error(), "冻结词表") {
		t.Fatalf("冻结词表之外的 class 必须拒绝，实际 %v", err)
	}
}

// TestPackPresentMustCarryConclusion 钉住 B4：present 只带坐标不带结论 = 喂不动闸门。
//
// 三类改坏都在这里红：包里漏结论、结论缺字段（点名）、坐标与结论各说各的报告。
func TestPackPresentMustCarryConclusion(t *testing.T) {
	shadow := validShadowPayload()
	full := Pack{
		RunID: "run-candidate",
		Items: []PackItem{{
			Class:  ClassShadowComparison,
			Status: StatusPresent,
			Ref:    shadow.ReportRef,
			Hash:   shadow.ReportHash,
			Shadow: &shadow,
		}},
	}
	if err := full.Validate(); err != nil {
		t.Fatalf("带完整结论的 present 不应被拒：%v", err)
	}

	noConclusion := full
	noConclusion.Items = append([]PackItem(nil), full.Items...)
	noConclusion.Items[0].Shadow = nil
	if err := noConclusion.Validate(); err == nil || !strings.Contains(err.Error(), "必须携带 shadow 结论") {
		t.Fatalf("present 缺结论必须拒绝，实际 %v", err)
	}

	incomplete := full
	incomplete.Items = append([]PackItem(nil), full.Items...)
	broken := validShadowPayload()
	broken.CandidateVersionHash = ""
	incomplete.Items[0].Shadow = &broken
	if err := incomplete.Validate(); err == nil || !strings.Contains(err.Error(), "candidate_version_hash") {
		t.Fatalf("结论缺候选版本必须拒绝并点名，实际 %v", err)
	}

	wrongRef := full
	wrongRef.Items = append([]PackItem(nil), full.Items...)
	wrongRef.Items[0].Ref = "analytics://shadow-reports/reg-2"
	if err := wrongRef.Validate(); err == nil || !strings.Contains(err.Error(), "不一致") {
		t.Fatalf("坐标与结论不一致必须拒绝，实际 %v", err)
	}

	oos := validOOSPayload()
	oosItem := Pack{RunID: "run-candidate", Items: []PackItem{{
		Class:  ClassOOSConclusion,
		Status: StatusPresent,
		Ref:    oos.ReportRef,
		Hash:   oos.ReportHash,
		OOS:    &oos,
	}}}
	if err := oosItem.Validate(); err != nil {
		t.Fatalf("带完整 oos 结论的 present 不应被拒：%v", err)
	}
	oosItem.Items[0].OOS = nil
	if err := oosItem.Validate(); err == nil || !strings.Contains(err.Error(), "必须携带 oos 结论") {
		t.Fatalf("present 缺 oos 结论必须拒绝，实际 %v", err)
	}

	// absent / unavailable 带结论 = 「没有证据却给出结论」，必须拒。
	absentWithConclusion := PackItem{
		Class:  ClassShadowComparison,
		Status: StatusAbsent,
		Reason: "账本无该类证据",
		Shadow: &shadow,
	}
	if err := absentWithConclusion.Validate(); err == nil || !strings.Contains(err.Error(), "却带结论本体") {
		t.Fatalf("absent 带结论必须拒绝，实际 %v", err)
	}

	// identity 是坐标类，不得夹带 shadow/oos 结论。
	identityWithConclusion := PackItem{
		Class:  ClassStrategyIdentity,
		Status: StatusPresent,
		Ref:    "core://run-provenance/run-candidate",
		Hash:   strings.Repeat("c", 64),
		Shadow: &shadow,
	}
	if err := identityWithConclusion.ValidateConclusion("run-candidate"); err == nil || !strings.Contains(err.Error(), "不得携带") {
		t.Fatalf("identity 夹带结论必须拒绝，实际 %v", err)
	}
}

func TestStatusAndClassValid(t *testing.T) {
	for _, s := range []Status{StatusPresent, StatusAbsent, StatusUnavailable} {
		if !s.Valid() {
			t.Fatalf("%q 应在三态内", s)
		}
	}
	if Status("").Valid() || Status("ok").Valid() {
		t.Fatal("空值与三态之外的值必须是 false")
	}
	for _, c := range []Class{ClassStrategyIdentity, ClassShadowComparison, ClassOOSConclusion, ClassV1Elements} {
		if !c.Valid() {
			t.Fatalf("%q 应在冻结词表内", c)
		}
	}
	if Class("").Valid() || Class("oos").Valid() {
		t.Fatal("空值与词表之外的 class 必须是 false")
	}
}
