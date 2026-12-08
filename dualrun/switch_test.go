package dualrun

// 权威切换记录的判据（V3 M3 T1a）。
//
// 这里钉四件事：
//   - **身份与坐标格式**：32 / 64 位小写 hex、`diff_ref` 必须 `scheme://`；
//   - **回退锚点**：`rollback_to` 必须就是旧链的 `from_freeze_id`；
//   - **批准人**：不得为空、不得是 `agent:` 身份（agent 只能提出 / 挑战）；
//   - **指纹**：`switch_hash` 必须等于复算值（golden 用手写 canonical 串独立对拍）。

import (
	"strings"
	"testing"

	"github.com/ruoxizhnya/tellurion-contracts/canonical"
)

const goldenFreezeID = "f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0"

func goldenSwitch() AuthoritySwitch {
	return AuthoritySwitch{
		SwitchID:            "00112233445566778899aabbccddeeff",
		FromDefinitionHash:  strings.Repeat("b", 64),
		ToDefinitionHash:    strings.Repeat("a", 64),
		FromFreezeID:        goldenFreezeID,
		DualRunID:           "0123456789abcdef0123456789abcdef",
		DiffRef:             "report://analytics/m3/dual-run/diff#1",
		DiffHash:            strings.Repeat("d", 64),
		CandidateEvidenceID: "87ee5afac410f918d25eecce2ba18555",
		Approver:            "human:ruoxi",
		DecidedAt:           "2026-12-08T03:00:00Z",
		RollbackTo:          goldenFreezeID,
		Reason:              "dual run within tolerance after attribution",
	}
}

// sealedSwitch 返回一份 `switch_hash` 已按内容派生的切换记录。
func sealedSwitch(t *testing.T) AuthoritySwitch {
	t.Helper()
	s := goldenSwitch()
	hash, err := s.ComputeSwitchHash()
	if err != nil {
		t.Fatalf("ComputeSwitchHash 失败：%v", err)
	}
	s.SwitchHash = hash
	return s
}

func TestAuthoritySwitchValidateAcceptsGolden(t *testing.T) {
	if err := sealedSwitch(t).Validate(); err != nil {
		t.Fatalf("填齐的切换记录不应被拒：%v", err)
	}
}

func TestAuthoritySwitchValidateRejects(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(*AuthoritySwitch)
		wantSub string
	}{
		{"切换号位数不足", func(s *AuthoritySwitch) { s.SwitchID = strings.Repeat("0", 31) }, "switch_id"},
		{"旧定义 hash 位数不足", func(s *AuthoritySwitch) { s.FromDefinitionHash = strings.Repeat("b", 63) }, "from_definition_hash"},
		{"新定义 hash 大写", func(s *AuthoritySwitch) { s.ToDefinitionHash = strings.Repeat("A", 64) }, "小写 hex"},
		{"新旧定义相同", func(s *AuthoritySwitch) { s.ToDefinitionHash = s.FromDefinitionHash }, "相同"},
		{"缺冻结点", func(s *AuthoritySwitch) { s.FromFreezeID = "" }, "from_freeze_id"},
		{"双跑号位数不足", func(s *AuthoritySwitch) { s.DualRunID = strings.Repeat("0", 30) }, "dual_run_id"},
		{"差异报告坐标不可寻址", func(s *AuthoritySwitch) { s.DiffRef = "analytics/m3/diff#1" }, "可寻址坐标"},
		{"差异报告坐标为空", func(s *AuthoritySwitch) { s.DiffRef = "" }, "diff_ref"},
		{"差异报告 hash 位数不足", func(s *AuthoritySwitch) { s.DiffHash = strings.Repeat("d", 63) }, "diff_hash"},
		{"证据号位数不足", func(s *AuthoritySwitch) { s.CandidateEvidenceID = strings.Repeat("8", 31) }, "candidate_evidence_id"},
		{"缺批准人", func(s *AuthoritySwitch) { s.Approver = "  " }, "approver"},
		{"agent 批准", func(s *AuthoritySwitch) { s.Approver = "agent:copilot-session-7" }, "agent 身份"},
		{"批准时刻带偏移", func(s *AuthoritySwitch) { s.DecidedAt = "2026-12-08T11:00:00+08:00" }, "Z 结尾"},
		{"批准时刻带小数秒", func(s *AuthoritySwitch) { s.DecidedAt = "2026-12-08T03:00:00.250Z" }, "秒级"},
		{"回退锚点不是旧冻结点", func(s *AuthoritySwitch) {
			s.RollbackTo = strings.Repeat("1", 32)
		}, "rollback_to"},
		{"回退锚点为空", func(s *AuthoritySwitch) { s.RollbackTo = "" }, "rollback_to"},
		{"缺理由", func(s *AuthoritySwitch) { s.Reason = "" }, "reason"},
		{"缺 switch_hash", func(s *AuthoritySwitch) { s.SwitchHash = "" }, "switch_hash"},
		{
			"改内容不换 hash",
			func(s *AuthoritySwitch) { s.Approver = "human:someone-else" },
			"不一致",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := sealedSwitch(t)
			tc.mutate(&s)
			err := s.Validate()
			if err == nil {
				t.Fatalf("%s：必须拒绝", tc.name)
			}
			if !strings.Contains(err.Error(), tc.wantSub) {
				t.Fatalf("%s：错误必须点名 %q，实际：%v", tc.name, tc.wantSub, err)
			}
		})
	}
}

// TestAuthoritySwitchGolden 用**手工 canonical 串**钉死切换记录指纹。
func TestAuthoritySwitchGolden(t *testing.T) {
	const wantCanonical = `{"switch_id":"00112233445566778899aabbccddeeff","from_definition_hash":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","to_definition_hash":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","from_freeze_id":"f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0","dual_run_id":"0123456789abcdef0123456789abcdef","diff_ref":"report://analytics/m3/dual-run/diff#1","diff_hash":"dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd","candidate_evidence_id":"87ee5afac410f918d25eecce2ba18555","approver":"human:ruoxi","decided_at":"2026-12-08T03:00:00Z","rollback_to":"f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0","reason":"dual run within tolerance after attribution"}`
	const wantHash = "016ba23da1bfe00f4c07fa9eb0f3ff96d2810ed1e33fbf5a7b80de9e10098140"

	if got := canonical.Hash(authoritySwitchDomain, []byte(wantCanonical)); got != wantHash {
		t.Fatalf("手写 canonical 串与期望 hash 对不上（向量本身错了）：%q", got)
	}
	got, err := goldenSwitch().ComputeSwitchHash()
	if err != nil {
		t.Fatalf("ComputeSwitchHash 失败：%v", err)
	}
	if got != wantHash {
		t.Fatalf("切换记录指纹漂移：\n got: %s\nwant: %s\ncanonical: %s", got, wantHash, wantCanonical)
	}
}
