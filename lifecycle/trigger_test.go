package lifecycle

// 再验证触发事件的判据（V3 M3 T11，设计 §4.3 规则 6 / §5 / §8.4）。
//
// 这里钉四件事：
//   - **八类 kind 闭集**与**三值 state 闭集**（未知值即拒）；
//   - **只写事件**：`Trigger` 形状上没有 `to`，`Validate` 也不接受任何目标态；
//   - **三态耦合**：`state=unavailable` 必带 `reason`，不得当 `not_fired`；
//   - **指纹**：`trigger_hash` 必须等于复算值（golden 用手写 canonical 串独立对拍）。

import (
	"strings"
	"testing"

	"github.com/ruoxizhnya/tellurion-contracts/canonical"
)

// goldenTrigger 是 golden 夹具（`snapshot_changed` 命中）。
func goldenTrigger() Trigger {
	return Trigger{
		TriggerID:      "00112233445566778899aabbccddeeff",
		DefinitionHash: strings.Repeat("b", 64),
		Kind:           TriggerSnapshotChanged,
		State:          TriggerFired,
		SourceRef:      "report://analytics/m3/monitor/snapshot#3",
		ObservedAt:     "2026-12-08T04:00:00Z",
		Reason:         "underlying dataset snapshot replaced",
	}
}

// sealedTrigger 返回一份按内容重新封存的触发事件（负例统一走这里，避免指纹漂移掩盖真实原因）。
func sealedTrigger(t *testing.T, mutate func(*Trigger)) Trigger {
	t.Helper()
	trigger := goldenTrigger()
	if mutate != nil {
		mutate(&trigger)
	}
	hash, err := trigger.ComputeHash()
	if err != nil {
		t.Fatalf("ComputeHash 失败：%v", err)
	}
	trigger.TriggerHash = hash
	return trigger
}

func TestTriggerKindIsValidAcceptsEightKinds(t *testing.T) {
	kinds := []TriggerKind{
		TriggerSnapshotChanged,
		TriggerLabelChanged,
		TriggerDefinitionChanged,
		TriggerExecutionSemanticsChanged,
		TriggerDriftDetected,
		TriggerCostCapacityInvalid,
		TriggerDependencyUpgraded,
		TriggerDormantRestart,
	}
	if len(kinds) != 8 {
		t.Fatalf("触发类型必须恰好 8 类，得到 %d", len(kinds))
	}
	for _, kind := range kinds {
		if !kind.IsValid() {
			t.Fatalf("%q 必须是合法触发类型", kind)
		}
	}
	for _, kind := range []TriggerKind{"", "snapshot", "drift", "fired", "SNAPSHOT_CHANGED"} {
		if kind.IsValid() {
			t.Fatalf("%q 不在八类内，不得判合法", kind)
		}
	}
}

func TestTriggerStatusIsValid(t *testing.T) {
	for _, status := range []TriggerStatus{TriggerFired, TriggerNotFired, TriggerUnavailable} {
		if !status.IsValid() {
			t.Fatalf("%q 必须是合法触发状态", status)
		}
	}
	for _, status := range []TriggerStatus{"", "yes", "failed", "not-fired", "ok"} {
		if status.IsValid() {
			t.Fatalf("%q 不在三值内，不得判合法", status)
		}
	}
}

func TestTriggerValidateAcceptsGolden(t *testing.T) {
	if err := sealedTrigger(t, nil).Validate(); err != nil {
		t.Fatalf("填齐的触发事件不应被拒：%v", err)
	}
}

// TestTriggerValidateAcceptsEachKind 八类都要有正例（词表不是「只登记一个」）。
func TestTriggerValidateAcceptsEachKind(t *testing.T) {
	for _, kind := range []TriggerKind{
		TriggerSnapshotChanged,
		TriggerLabelChanged,
		TriggerDefinitionChanged,
		TriggerExecutionSemanticsChanged,
		TriggerDriftDetected,
		TriggerCostCapacityInvalid,
		TriggerDependencyUpgraded,
		TriggerDormantRestart,
	} {
		t.Run(string(kind), func(t *testing.T) {
			if err := sealedTrigger(t, func(tr *Trigger) { tr.Kind = kind }).Validate(); err != nil {
				t.Fatalf("%q 不应被拒：%v", kind, err)
			}
		})
	}
}

func TestTriggerValidateAcceptsNotFiredWithoutReason(t *testing.T) {
	trigger := sealedTrigger(t, func(tr *Trigger) {
		tr.State = TriggerNotFired
		tr.Reason = ""
	})
	if err := trigger.Validate(); err != nil {
		t.Fatalf("not_fired 不强制 reason，不应被拒：%v", err)
	}
}

func TestTriggerValidateAcceptsUnavailableWithReason(t *testing.T) {
	trigger := sealedTrigger(t, func(tr *Trigger) {
		tr.State = TriggerUnavailable
		tr.Reason = "drift source report is not published yet"
	})
	if err := trigger.Validate(); err != nil {
		t.Fatalf("unavailable 带 reason 时不应被拒：%v", err)
	}
}

func TestTriggerValidateRejects(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(*Trigger)
		wantSub string
	}{
		{"触发号位数不足", func(tr *Trigger) { tr.TriggerID = strings.Repeat("0", 31) }, "trigger_id"},
		{"触发号大写", func(tr *Trigger) { tr.TriggerID = strings.Repeat("A", 32) }, "小写 hex"},
		{"定义 hash 位数不足", func(tr *Trigger) { tr.DefinitionHash = strings.Repeat("b", 63) }, "definition_hash"},
		{"未知触发类型", func(tr *Trigger) { tr.Kind = TriggerKind("model_swapped") }, "八类触发"},
		{"缺触发类型", func(tr *Trigger) { tr.Kind = "" }, "八类触发"},
		{"未知触发状态", func(tr *Trigger) { tr.State = TriggerStatus("triggered") }, "三值内"},
		{"缺触发状态", func(tr *Trigger) { tr.State = "" }, "三值内"},
		{"观测源不可寻址", func(tr *Trigger) { tr.SourceRef = "analytics/m3/monitor#3" }, "可寻址坐标"},
		{"观测源为空", func(tr *Trigger) { tr.SourceRef = "" }, "source_ref"},
		{"观测源 scheme 之后为空", func(tr *Trigger) { tr.SourceRef = "report://" }, "之后为空"},
		{"观测时刻带偏移", func(tr *Trigger) { tr.ObservedAt = "2026-12-08T12:00:00+08:00" }, "Z 结尾"},
		{"观测时刻带小数秒", func(tr *Trigger) { tr.ObservedAt = "2026-12-08T04:00:00.001Z" }, "秒级"},
		{"unavailable 缺 reason", func(tr *Trigger) {
			tr.State = TriggerUnavailable
			tr.Reason = "   "
		}, "reason 必填"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := sealedTrigger(t, tc.mutate).Validate()
			if err == nil {
				t.Fatalf("%s：必须拒绝", tc.name)
			}
			if !strings.Contains(err.Error(), tc.wantSub) {
				t.Fatalf("%s：错误必须点名 %q，实际：%v", tc.name, tc.wantSub, err)
			}
		})
	}
}

// TestTriggerValidateRejectsBadHashFormat 钉住指纹字段自身的格式（空 / 位数不足 / 大写）。
//
// 这几条不能走 `sealedTrigger`（那里会重新封存指纹），必须在封存之后改指纹。
func TestTriggerValidateRejectsBadHashFormat(t *testing.T) {
	cases := []struct {
		name string
		hash func() string
	}{
		{"缺 trigger_hash", func() string { return "" }},
		{"trigger_hash 位数不足", func() string { return strings.Repeat("2", 62) }},
		{"trigger_hash 大写", func() string { return strings.Repeat("2", 63) + "B" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			trigger := sealedTrigger(t, nil)
			trigger.TriggerHash = tc.hash()
			err := trigger.Validate()
			if err == nil {
				t.Fatalf("%s：必须拒绝", tc.name)
			}
			if !strings.Contains(err.Error(), "trigger_hash") {
				t.Fatalf("%s：错误必须点名 trigger_hash，实际：%v", tc.name, err)
			}
		})
	}
}

// TestTriggerValidateRejectsHashDrift 证明「改了字节却没换 hash」会被抓。
func TestTriggerValidateRejectsHashDrift(t *testing.T) {
	drifted := sealedTrigger(t, nil)
	drifted.Reason = "another reason"
	err := drifted.Validate()
	if err == nil || !strings.Contains(err.Error(), "不一致") {
		t.Fatalf("内容改动但指纹未换必须被拒并点名不一致，got %v", err)
	}
}

// TestTriggerGolden 用**手工 canonical 串**钉死触发指纹。
func TestTriggerGolden(t *testing.T) {
	const wantCanonical = `{"trigger_id":"00112233445566778899aabbccddeeff","definition_hash":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","kind":"snapshot_changed","state":"fired","source_ref":"report://analytics/m3/monitor/snapshot#3","observed_at":"2026-12-08T04:00:00Z","reason":"underlying dataset snapshot replaced"}`
	const wantHash = "dac895e8da284319064ca521ad03c4f4f666c99020dc286b00ec2e28ab6ee7ec"

	if got := canonical.Hash(triggerDomain, []byte(wantCanonical)); got != wantHash {
		t.Fatalf("手写 canonical 串与期望 hash 对不上（向量本身错了）：%q", got)
	}
	got, err := goldenTrigger().ComputeHash()
	if err != nil {
		t.Fatalf("ComputeHash 失败：%v", err)
	}
	if got != wantHash {
		t.Fatalf("触发指纹漂移：\n got: %s\nwant: %s\ncanonical: %s", got, wantHash, wantCanonical)
	}
}

// TestTriggerHashIsSensitiveToEveryField 改任一字段都要换指纹。
func TestTriggerHashIsSensitiveToEveryField(t *testing.T) {
	base, err := goldenTrigger().ComputeHash()
	if err != nil {
		t.Fatalf("ComputeHash 失败：%v", err)
	}
	mutations := []struct {
		name   string
		mutate func(*Trigger)
	}{
		{"trigger_id", func(tr *Trigger) { tr.TriggerID = "ffffffffffffffffffffffffffffffff" }},
		{"definition_hash", func(tr *Trigger) { tr.DefinitionHash = strings.Repeat("c", 64) }},
		{"kind", func(tr *Trigger) { tr.Kind = TriggerDriftDetected }},
		{"state", func(tr *Trigger) { tr.State = TriggerNotFired }},
		{"source_ref", func(tr *Trigger) { tr.SourceRef = "report://analytics/m3/monitor/snapshot#4" }},
		{"observed_at", func(tr *Trigger) { tr.ObservedAt = "2026-12-08T04:00:01Z" }},
		{"reason 改一个字节", func(tr *Trigger) { tr.Reason += "!" }},
	}
	for _, tc := range mutations {
		t.Run(tc.name, func(t *testing.T) {
			trigger := goldenTrigger()
			tc.mutate(&trigger)
			got, err := trigger.ComputeHash()
			if err != nil {
				t.Fatalf("ComputeHash 失败：%v", err)
			}
			if got == base {
				t.Fatalf("改动 %s 后指纹未变（%s）—— 改了字节必须换 hash", tc.name, got)
			}
		})
	}
}
