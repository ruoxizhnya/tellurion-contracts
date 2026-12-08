package lifecycle

// 迁移记录的判据（V3 M3 T11，设计 §4.3 规则 1~5 / §5 / §8.3）。
//
// 这里钉四件事：
//   - **边**：只放行 §8.3 的边（跳级、终态出边在 `Validate` 层同样被拒）；
//   - **身份与坐标**：32 / 64 位小写 hex、证据坐标必须 `scheme://` 且不重复；
//   - **强制项**：`reason` / `actor` / `approver` 必填、agent 不得批准、退役 / 取代必带
//     `freeze_id`、`rollback_to` 不得落在终态；
//   - **指纹**：`transition_hash` 必须等于复算值（golden 用手写 canonical 串独立对拍）。

import (
	"strings"
	"testing"

	"github.com/ruoxizhnya/tellurion-contracts/canonical"
)

// goldenTransition 是 golden 夹具（active → watch，无冻结点、无回退锚）。
func goldenTransition() Transition {
	return Transition{
		TransitionID:   "0123456789abcdef0123456789abcdef",
		DefinitionHash: strings.Repeat("a", 64),
		From:           StateActive,
		To:             StateWatch,
		Reason:         "monitor drift exceeded declared tolerance",
		EvidenceRefs: []string{
			"report://analytics/m3/monitor/drift#7",
			"run://m3/actual-vs-expected/2026-12-07",
		},
		Actor:     "human:ruoxi",
		Approver:  "human:reviewer",
		DecidedAt: "2026-12-08T04:00:00Z",
	}
}

// sealedTransition 返回一份按内容重新封存（`transition_hash` 已派生）的迁移记录。
//
// 负例统一走这里：**先改内容再封存**，这样「被拒」只能来自被测判据，而不是指纹漂移。
func sealedTransition(t *testing.T, mutate func(*Transition)) Transition {
	t.Helper()
	transition := goldenTransition()
	if mutate != nil {
		mutate(&transition)
	}
	hash, err := transition.ComputeHash()
	if err != nil {
		t.Fatalf("ComputeHash 失败：%v", err)
	}
	transition.TransitionHash = hash
	return transition
}

func TestTransitionValidateAcceptsGolden(t *testing.T) {
	if err := sealedTransition(t, nil).Validate(); err != nil {
		t.Fatalf("填齐的迁移记录不应被拒：%v", err)
	}
}

// TestTransitionValidateAcceptsCoveredShapes 每条可空 / 条件必填分支的正例。
func TestTransitionValidateAcceptsCoveredShapes(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*Transition)
	}{
		{"退役带冻结点（active → retired）", func(tr *Transition) {
			tr.From = StateActive
			tr.To = StateRetired
			tr.FreezeID = "f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0"
		}},
		{"被取代带新定义冻结点 + 回退锚（revalidating → superseded）", func(tr *Transition) {
			tr.From = StateRevalidating
			tr.To = StateSuperseded
			tr.FreezeID = "f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0"
			tr.RollbackTo = string(StateWatch)
			tr.EvidenceRefs = append(tr.EvidenceRefs, "strategy-definition://strategy/definitions/abc#v3")
		}},
		{"恢复边带非终态回退锚（reduced → active）", func(tr *Transition) {
			tr.From = StateReduced
			tr.To = StateActive
			tr.RollbackTo = string(StateWatch)
		}},
		{"证据坐标顺序颠倒（指纹与书写顺序无关）", func(tr *Transition) {
			tr.EvidenceRefs = []string{tr.EvidenceRefs[1], tr.EvidenceRefs[0]}
		}},
		{"显式确认回到在役（reactivated → active）", func(tr *Transition) {
			tr.From = StateReactivated
			tr.To = StateActive
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := sealedTransition(t, tc.mutate).Validate(); err != nil {
				t.Fatalf("%s：不应被拒：%v", tc.name, err)
			}
		})
	}
}

func TestTransitionValidateRejects(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(*Transition)
		wantSub string
	}{
		{"迁移号位数不足", func(tr *Transition) { tr.TransitionID = strings.Repeat("0", 31) }, "transition_id"},
		{"迁移号大写", func(tr *Transition) { tr.TransitionID = strings.Repeat("A", 32) }, "小写 hex"},
		{"缺迁移号", func(tr *Transition) { tr.TransitionID = "" }, "transition_id"},
		{"定义 hash 位数不足", func(tr *Transition) { tr.DefinitionHash = strings.Repeat("a", 63) }, "definition_hash"},
		{"定义 hash 大写", func(tr *Transition) { tr.DefinitionHash = strings.Repeat("A", 64) }, "小写 hex"},
		{"起点不在八态内", func(tr *Transition) { tr.From = State("running") }, "不在八态内"},
		{"终点不在八态内", func(tr *Transition) { tr.To = State("paused") }, "不在八态内"},
		{"跳级被拒（suspended → active）", func(tr *Transition) {
			tr.From = StateSuspended
			tr.To = StateActive
		}, "边表"},
		{"同态自环被拒（watch → watch）", func(tr *Transition) {
			tr.From = StateWatch
			tr.To = StateWatch
		}, "边表"},
		{"终态出边被拒（retired → active）", func(tr *Transition) {
			tr.From = StateRetired
			tr.To = StateActive
		}, "边表"},
		{"缺 reason", func(tr *Transition) { tr.Reason = "  " }, "reason"},
		{"缺 actor", func(tr *Transition) { tr.Actor = "" }, "actor"},
		{"缺 approver", func(tr *Transition) { tr.Approver = "  " }, "approver"},
		{"agent 批准", func(tr *Transition) { tr.Approver = "agent:copilot-session-7" }, "agent 身份"},
		{"证据为空", func(tr *Transition) { tr.EvidenceRefs = nil }, "evidence_refs"},
		{"证据坐标不可寻址", func(tr *Transition) {
			tr.EvidenceRefs = []string{"analytics/m3/drift#7"}
		}, "可寻址坐标"},
		{"证据坐标缺 scheme", func(tr *Transition) {
			tr.EvidenceRefs = []string{"://analytics/m3/drift#7"}
		}, "scheme 为空"},
		{"证据坐标 scheme 之后为空", func(tr *Transition) {
			tr.EvidenceRefs = []string{"report://"}
		}, "之后为空"},
		{"证据坐标 scheme 非法", func(tr *Transition) {
			tr.EvidenceRefs = []string{"Report+1://analytics/m3/drift#7"}
		}, "scheme"},
		{"证据坐标重复", func(tr *Transition) {
			tr.EvidenceRefs = []string{"report://a", "report://a"}
		}, "重复"},
		{"退役缺冻结点", func(tr *Transition) {
			tr.To = StateRetired
			tr.FreezeID = ""
		}, "freeze_id 必填"},
		{"取代缺冻结点", func(tr *Transition) {
			tr.To = StateSuperseded
		}, "freeze_id 必填"},
		{"冻结点位数不足", func(tr *Transition) {
			tr.To = StateRetired
			tr.FreezeID = strings.Repeat("0", 31)
		}, "freeze_id"},
		{"回退锚是终态", func(tr *Transition) {
			tr.RollbackTo = string(StateSuperseded)
		}, "终态"},
		{"回退锚不在八态内", func(tr *Transition) {
			tr.RollbackTo = "paused"
		}, "rollback_to"},
		{"裁决时刻带偏移", func(tr *Transition) { tr.DecidedAt = "2026-12-08T12:00:00+08:00" }, "Z 结尾"},
		{"裁决时刻带小数秒", func(tr *Transition) { tr.DecidedAt = "2026-12-08T04:00:00.250Z" }, "秒级"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := sealedTransition(t, tc.mutate).Validate()
			if err == nil {
				t.Fatalf("%s：必须拒绝", tc.name)
			}
			if !strings.Contains(err.Error(), tc.wantSub) {
				t.Fatalf("%s：错误必须点名 %q，实际：%v", tc.name, tc.wantSub, err)
			}
		})
	}
}

// TestTransitionValidateRejectsBadHashFormat 钉住指纹字段自身的格式（空 / 位数不足 / 大写）。
//
// 这几条不能走 `sealedTransition`（那里会重新封存指纹），必须在封存之后改指纹。
func TestTransitionValidateRejectsBadHashFormat(t *testing.T) {
	cases := []struct {
		name string
		hash func() string
	}{
		{"缺 transition_hash", func() string { return "" }},
		{"transition_hash 位数不足", func() string { return strings.Repeat("1", 63) }},
		{"transition_hash 大写", func() string { return strings.Repeat("1", 63) + "A" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			transition := sealedTransition(t, nil)
			transition.TransitionHash = tc.hash()
			err := transition.Validate()
			if err == nil {
				t.Fatalf("%s：必须拒绝", tc.name)
			}
			if !strings.Contains(err.Error(), "transition_hash") {
				t.Fatalf("%s：错误必须点名 transition_hash，实际：%v", tc.name, err)
			}
		})
	}
}

// TestTransitionValidateRejectsHashDrift 证明「改了字节却没换 hash」会被抓。
func TestTransitionValidateRejectsHashDrift(t *testing.T) {
	drifted := sealedTransition(t, nil)
	drifted.Reason = "totally different reason"
	err := drifted.Validate()
	if err == nil || !strings.Contains(err.Error(), "不一致") {
		t.Fatalf("内容改动但指纹未换必须被拒并点名不一致，got %v", err)
	}
}

// TestTransitionGolden 用**手工 canonical 串**钉死迁移指纹。
func TestTransitionGolden(t *testing.T) {
	const wantCanonical = `{"transition_id":"0123456789abcdef0123456789abcdef","definition_hash":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","from":"active","to":"watch","reason":"monitor drift exceeded declared tolerance","evidence_refs":["report://analytics/m3/monitor/drift#7","run://m3/actual-vs-expected/2026-12-07"],"actor":"human:ruoxi","approver":"human:reviewer","rollback_to":"","freeze_id":"","decided_at":"2026-12-08T04:00:00Z"}`
	const wantHash = "1f713969367f3876506c548db7ee28f9d1bd060ef298e0e5e9ed4e52c2882e06"

	if got := canonical.Hash(transitionDomain, []byte(wantCanonical)); got != wantHash {
		t.Fatalf("手写 canonical 串与期望 hash 对不上（向量本身错了）：%q", got)
	}
	got, err := goldenTransition().ComputeHash()
	if err != nil {
		t.Fatalf("ComputeHash 失败：%v", err)
	}
	if got != wantHash {
		t.Fatalf("迁移指纹漂移：\n got: %s\nwant: %s\ncanonical: %s", got, wantHash, wantCanonical)
	}
}

// TestTransitionHashIsSensitiveToEveryField 改任一字段都要换指纹。
func TestTransitionHashIsSensitiveToEveryField(t *testing.T) {
	base, err := goldenTransition().ComputeHash()
	if err != nil {
		t.Fatalf("ComputeHash 失败：%v", err)
	}
	mutations := []struct {
		name   string
		mutate func(*Transition)
	}{
		{"transition_id", func(tr *Transition) { tr.TransitionID = "ffffffffffffffffffffffffffffffff" }},
		{"definition_hash", func(tr *Transition) { tr.DefinitionHash = strings.Repeat("c", 64) }},
		{"from", func(tr *Transition) { tr.From = StateWatch }},
		{"to", func(tr *Transition) { tr.To = StateReduced }},
		{"reason 改一个字节", func(tr *Transition) { tr.Reason += "." }},
		{"evidence_refs 增一条", func(tr *Transition) {
			tr.EvidenceRefs = append(tr.EvidenceRefs, "report://extra")
		}},
		{"actor", func(tr *Transition) { tr.Actor = "human:someone-else" }},
		{"approver", func(tr *Transition) { tr.Approver = "human:someone-else" }},
		{"rollback_to", func(tr *Transition) { tr.RollbackTo = string(StateWatch) }},
		{"freeze_id", func(tr *Transition) { tr.FreezeID = "f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0" }},
		{"decided_at", func(tr *Transition) { tr.DecidedAt = "2026-12-08T04:00:01Z" }},
	}
	for _, tc := range mutations {
		t.Run(tc.name, func(t *testing.T) {
			transition := goldenTransition()
			tc.mutate(&transition)
			got, err := transition.ComputeHash()
			if err != nil {
				t.Fatalf("ComputeHash 失败：%v", err)
			}
			if got == base {
				t.Fatalf("改动 %s 后指纹未变（%s）—— 改了字节必须换 hash", tc.name, got)
			}
		})
	}
}

// TestTransitionHashIgnoresEvidenceOrder 集合顺序不改变指纹（canonical 排副本）。
func TestTransitionHashIgnoresEvidenceOrder(t *testing.T) {
	forward := goldenTransition()
	backward := goldenTransition()
	backward.EvidenceRefs = []string{forward.EvidenceRefs[1], forward.EvidenceRefs[0]}

	forwardHash, err := forward.ComputeHash()
	if err != nil {
		t.Fatalf("ComputeHash 失败：%v", err)
	}
	backwardHash, err := backward.ComputeHash()
	if err != nil {
		t.Fatalf("ComputeHash 失败：%v", err)
	}
	if forwardHash != backwardHash {
		t.Fatalf("evidence_refs 书写顺序不应改变指纹：%s vs %s", forwardHash, backwardHash)
	}
	if forward.EvidenceRefs[0] != "report://analytics/m3/monitor/drift#7" {
		t.Fatal("ComputeHash 不得改写调用方切片")
	}
}
