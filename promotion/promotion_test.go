package promotion

// 晋级阶梯与迁移行的判据（V3 M2 T1a，`v0.27.0`）。
//
// 这里钉两件事：
//   - **阶梯只有 8 级、只能走一步**：未知阶段一律拒，`Next` / `Prev` 不得跨级；
//   - **迁移行只判形状**：`From == To`、缺 actor/reason、时间不是 UTC 秒级 `Z`、
//     `evidence_refs` 未去重升序 —— 逐条红并点名。
//
// 准入（哪一级需要哪些证据、谁批准）**不在本包**：那是 orchestration 的迁移账本，
// 测试也不在这里模拟门禁。

import (
	"strings"
	"testing"

	"github.com/ruoxizhnya/tellurion-contracts/canonical"
)

const (
	goldenDef      = "3333333333333333333333333333333333333333333333333333333333333333"
	goldenEvidence = "87ee5afac410f918d25eecce2ba18555"
	goldenEvHash   = "8f89e0c3d90146ffb21d7a697bc2a25ff1aca14fa1fff04c199ff6702cb21386"
)

func goldenTransition() Transition {
	return Transition{
		DefinitionHash: goldenDef,
		From:           StageDraft,
		To:             StageResearchReady,
		Actor:          "human:ruoxi",
		Reason:         "协议冻结完成，提交研究就绪",
		EvidenceID:     goldenEvidence,
		EvidenceHash:   goldenEvHash,
		EvidenceRefs:   []string{"report://analytics/m2/oos#1", "report://analytics/m2/shadow#1"},
		DecidedAt:      "2026-12-07T09:30:00Z",
	}
}

func TestStagesOrderAndCopy(t *testing.T) {
	want := []Stage{
		StageDraft,
		StageResearchReady,
		StageEventValidated,
		StageIndependentlyChallenged,
		StageShadow,
		StageForwardPaper,
		StageChampionCandidate,
		StageFrozenChampion,
	}
	got := Stages()
	if len(got) != len(want) {
		t.Fatalf("Stages() 应有 %d 级，得到 %d：%v", len(want), len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("Stages()[%d] = %q，期望 %q（顺序是阶梯本身）", i, got[i], want[i])
		}
	}
	got[0] = "rewritten"
	if again := Stages(); again[0] != StageDraft {
		t.Fatalf("Stages() 返回的不是拷贝：阶梯被调用方改写")
	}
}

func TestStageRankAndValid(t *testing.T) {
	for i, stage := range Stages() {
		if !stage.Valid() {
			t.Errorf("%q 应合法", stage)
		}
		if rank := stage.Rank(); rank != i {
			t.Errorf("%q 的 Rank() = %d，期望 %d", stage, rank, i)
		}
	}
	for _, bad := range []Stage{"", "draft_v2", "promoted", "champion"} {
		if bad.Valid() {
			t.Errorf("未知阶段 %q 不得合法", bad)
		}
		if rank := bad.Rank(); rank != -1 {
			t.Errorf("未知阶段 %q 的 Rank() 必须是 -1，得到 %d", bad, rank)
		}
	}
	for _, dir := range []func(Stage) (Stage, bool){Next, Prev} {
		if _, ok := dir("mystery"); ok {
			t.Error("未知阶段不得有相邻级")
		}
	}
}

func TestNextPrevAreAdjacent(t *testing.T) {
	stages := Stages()
	for i := 0; i < len(stages)-1; i++ {
		next, ok := Next(stages[i])
		if !ok || next != stages[i+1] {
			t.Fatalf("Next(%q) = (%q, %v)，期望 (%q, true) —— 只允许相邻一步", stages[i], next, ok, stages[i+1])
		}
	}
	if _, ok := Next(StageFrozenChampion); ok {
		t.Fatal("终态不得有下一级")
	}
	if _, ok := Prev(StageDraft); ok {
		t.Fatal("首级不得有上一级")
	}
	for i := 1; i < len(stages); i++ {
		prev, ok := Prev(stages[i])
		if !ok || prev != stages[i-1] {
			t.Fatalf("Prev(%q) = (%q, %v)，期望 (%q, true)", stages[i], prev, ok, stages[i-1])
		}
	}
	// 往返恒等：Next 再 Prev 必须回到原点（相邻性没有被「跳一格」破坏）。
	for _, stage := range stages[:len(stages)-1] {
		next, _ := Next(stage)
		if prev, ok := Prev(next); !ok || prev != stage {
			t.Fatalf("Prev(Next(%q)) = (%q, %v)，期望回到 %q", stage, prev, ok, stage)
		}
	}
}

func TestTransitionValidateHappy(t *testing.T) {
	if err := goldenTransition().Validate(); err != nil {
		t.Fatalf("合法迁移行不应被拒：%v", err)
	}
	// 回退同样是合法形状（回退要不要审计归 orchestration；这里只判形状）。
	back := goldenTransition()
	back.From = StageShadow
	back.To = StageForwardPaper
	back.Reason = "FP 中断回退"
	if err := back.Validate(); err != nil {
		t.Fatalf("相邻前进一步（含回退）应合法：%v", err)
	}
}

func TestTransitionValidateRed(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(*Transition)
		wantSub string
	}{
		{"unknown_from", func(tr *Transition) { tr.From = "promoted" }, "from"},
		{"unknown_to", func(tr *Transition) { tr.To = "shadow_v2" }, "to"},
		{"from_equals_to", func(tr *Transition) { tr.To = tr.From }, "from 与 to"},
		{"missing_actor", func(tr *Transition) { tr.Actor = "  " }, "actor"},
		{"missing_reason", func(tr *Transition) { tr.Reason = "" }, "reason"},
		{"definition_hash_short", func(tr *Transition) { tr.DefinitionHash = strings.Repeat("3", 63) }, "definition_hash"},
		{"evidence_id_short", func(tr *Transition) { tr.EvidenceID = strings.Repeat("4", 31) }, "evidence_id"},
		{"evidence_hash_uppercase", func(tr *Transition) { tr.EvidenceHash = strings.Repeat("A", 64) }, "小写 hex"},
		{"refs_empty", func(tr *Transition) { tr.EvidenceRefs = nil }, "evidence_refs"},
		{"refs_bare", func(tr *Transition) { tr.EvidenceRefs = []string{"shadow-report-1"} }, "可寻址坐标"},
		{"refs_unsorted", func(tr *Transition) {
			tr.EvidenceRefs = []string{"report://analytics/m2/shadow#1", "report://analytics/m2/oos#1"}
		}, "升序"},
		{"refs_duplicate", func(tr *Transition) {
			tr.EvidenceRefs = []string{"report://analytics/m2/oos#1", "report://analytics/m2/oos#1"}
		}, "升序"},
		{"decided_at_offset", func(tr *Transition) { tr.DecidedAt = "2026-12-07T17:30:00+08:00" }, "Z 结尾"},
		{"decided_at_fraction", func(tr *Transition) { tr.DecidedAt = "2026-12-07T09:30:00.500Z" }, "秒级"},
		{"decided_at_not_rfc3339", func(tr *Transition) { tr.DecidedAt = "2026-12-07 09:30:00" }, "RFC3339"},
		{"decided_at_empty", func(tr *Transition) { tr.DecidedAt = "" }, "decided_at"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tr := goldenTransition()
			tc.mutate(&tr)
			err := tr.Validate()
			if err == nil {
				t.Fatalf("%s：必须拒绝", tc.name)
			}
			if !strings.Contains(err.Error(), tc.wantSub) {
				t.Fatalf("%s：错误必须点名 %q，实际：%v", tc.name, tc.wantSub, err)
			}
		})
	}
}

// TestTransitionGolden 用**手工 canonical 串**钉死迁移行指纹。
func TestTransitionGolden(t *testing.T) {
	const wantCanonical = `{"definition_hash":"3333333333333333333333333333333333333333333333333333333333333333","from":"draft","to":"research_ready","actor":"human:ruoxi","reason":"协议冻结完成，提交研究就绪","evidence_id":"87ee5afac410f918d25eecce2ba18555","evidence_hash":"8f89e0c3d90146ffb21d7a697bc2a25ff1aca14fa1fff04c199ff6702cb21386","evidence_refs":["report://analytics/m2/oos#1","report://analytics/m2/shadow#1"],"decided_at":"2026-12-07T09:30:00Z"}`
	const wantHash = "d91c6ab7ff690480edd046cbe8b5ff720d54f00ecf6271eae9b5be26598b17ad"

	if got := canonical.Hash("tellurion.promotion.transition/v1", []byte(wantCanonical)); got != wantHash {
		t.Fatalf("手工 canonical 串与期望 content hash 对不上：%q", got)
	}
	got, err := goldenTransition().ContentHash()
	if err != nil {
		t.Fatalf("ContentHash 失败：%v", err)
	}
	if got != wantHash {
		t.Fatalf("迁移行指纹漂移：\n got: %s\nwant: %s\ncanonical: %s", got, wantHash, wantCanonical)
	}
	if len(got) != 64 {
		t.Fatalf("迁移行指纹必须是 64 位小写 hex，得到 %d 位", len(got))
	}
}

func TestLadderVersion(t *testing.T) {
	if LadderVersion != "promotion-ladder/v1" {
		t.Fatalf("LadderVersion 冻结为 promotion-ladder/v1，得到 %q", LadderVersion)
	}
}
