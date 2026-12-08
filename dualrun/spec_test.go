package dualrun

// 双跑预注册 spec 的判据（V3 M3 T1a）。
//
// 这里钉三件事：
//   - **预注册必须填齐**：两链定义身份 / 冻结点 / 口径锁 / 窗口 / 七个引用 / 注册人与时刻，
//     缺一项就拒（空串不是「未指定」，是「没填」）；
//   - **格式即契约**：32 / 64 位小写 hex、`YYYY-MM-DD`、RFC3339 UTC 秒级 `Z`；
//   - **指纹由内容派生**：`spec_hash` 必须等于复算值，且 canonical 字段序固定
//     （golden 用**手写 canonical 串**独立对拍，不靠实现自证）。

import (
	"strings"
	"testing"

	"github.com/ruoxizhnya/tellurion-contracts/canonical"
)

// goldenSpec 是一份填齐的预注册（全 ASCII，便于手工拼 canonical 串）。
func goldenSpec() Spec {
	return Spec{
		DualRunID:               "0123456789abcdef0123456789abcdef",
		CandidateDefinitionHash: strings.Repeat("a", 64),
		CandidatePaperID:        "paper-candidate-1",
		AuthorityDefinitionHash: strings.Repeat("b", 64),
		AuthorityFreezeID:       "f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0",
		WindowStart:             "2026-12-01",
		WindowEnd:               "2026-12-31",
		CalendarRef:             "calendar://cn-a-share/2026",
		UniverseRef:             "universe://csi300/2026-12-01",
		CostModelRef:            "cost://a-share/default",
		RiskPolicyRef:           "risk://policy/v1",
		BaselineRef:             "baseline://csi300/equal-weight",
		ToleranceRef:            "tolerance://dual-run/v1",
		ShadowSpecHash:          strings.Repeat("c", 64),
		RegisteredBy:            "human:ruoxi",
		RegisteredAt:            "2026-12-08T02:00:00Z",
	}
}

// sealedSpec 返回一份 `spec_hash` 已按内容派生的预注册。
func sealedSpec(t *testing.T) Spec {
	t.Helper()
	s := goldenSpec()
	hash, err := s.ComputeSpecHash()
	if err != nil {
		t.Fatalf("ComputeSpecHash 失败：%v", err)
	}
	s.SpecHash = hash
	return s
}

func TestSpecValidateAcceptsFilledPreregistration(t *testing.T) {
	if err := sealedSpec(t).Validate(); err != nil {
		t.Fatalf("填齐的预注册不应被拒：%v", err)
	}
}

func TestSpecValidateRejects(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(*Spec)
		wantSub string
	}{
		{"缺候选 paper 身份", func(s *Spec) { s.CandidatePaperID = "" }, "candidate_paper_id"},
		{"缺日历引用", func(s *Spec) { s.CalendarRef = "  " }, "calendar_ref"},
		{"缺股票池引用", func(s *Spec) { s.UniverseRef = "" }, "universe_ref"},
		{"缺成本口径", func(s *Spec) { s.CostModelRef = "" }, "cost_model_ref"},
		{"缺风险策略", func(s *Spec) { s.RiskPolicyRef = "" }, "risk_policy_ref"},
		{"缺基线", func(s *Spec) { s.BaselineRef = "" }, "baseline_ref"},
		{"缺容差表引用", func(s *Spec) { s.ToleranceRef = "" }, "tolerance_ref"},
		{"缺注册人", func(s *Spec) { s.RegisteredBy = "" }, "registered_by"},
		{"双跑号位数不足", func(s *Spec) { s.DualRunID = strings.Repeat("0", 31) }, "dual_run_id"},
		{"双跑号大写", func(s *Spec) { s.DualRunID = "0123456789ABCDEF0123456789ABCDEF" }, "小写 hex"},
		{"候选定义 hash 位数不足", func(s *Spec) { s.CandidateDefinitionHash = strings.Repeat("a", 63) }, "candidate_definition_hash"},
		{"权威定义 hash 位数不足", func(s *Spec) { s.AuthorityDefinitionHash = strings.Repeat("b", 63) }, "authority_definition_hash"},
		{"缺冻结点", func(s *Spec) { s.AuthorityFreezeID = "" }, "authority_freeze_id"},
		{"冻结点位数不足", func(s *Spec) { s.AuthorityFreezeID = strings.Repeat("f", 31) }, "authority_freeze_id"},
		{"口径锁位数不足", func(s *Spec) { s.ShadowSpecHash = strings.Repeat("c", 63) }, "shadow_spec_hash"},
		{"窗口反向", func(s *Spec) { s.WindowStart = "2026-12-31"; s.WindowEnd = "2026-12-01" }, "window_start"},
		{"窗口非日期", func(s *Spec) { s.WindowStart = "2026/12/01" }, "window_start"},
		{"窗口带时区", func(s *Spec) { s.WindowEnd = "2026-12-31T00:00:00Z" }, "window_end"},
		{"注册时刻带偏移", func(s *Spec) { s.RegisteredAt = "2026-12-08T10:00:00+08:00" }, "Z 结尾"},
		{"注册时刻带小数秒", func(s *Spec) { s.RegisteredAt = "2026-12-08T02:00:00.500Z" }, "秒级"},
		{"注册时刻非 RFC3339", func(s *Spec) { s.RegisteredAt = "2026-12-08 02:00:00" }, "RFC3339"},
		{"缺 spec_hash", func(s *Spec) { s.SpecHash = "" }, "spec_hash"},
		{"spec_hash 位数不足", func(s *Spec) { s.SpecHash = strings.Repeat("d", 63) }, "spec_hash"},
		{
			"改内容不换 hash",
			func(s *Spec) { s.RegisteredBy = "human:someone-else" },
			"不一致",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := sealedSpec(t)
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

func TestSpecHashChangesWhenContentChanges(t *testing.T) {
	base := goldenSpec()
	baseHash, err := base.ComputeSpecHash()
	if err != nil {
		t.Fatalf("ComputeSpecHash 失败：%v", err)
	}
	changed := base
	changed.BaselineRef = "baseline://csi500/equal-weight"
	changedHash, err := changed.ComputeSpecHash()
	if err != nil {
		t.Fatalf("ComputeSpecHash 失败：%v", err)
	}
	if baseHash == changedHash {
		t.Fatal("基线引用变了但 spec_hash 没变：指纹没有覆盖该字段")
	}
}

// TestSpecGolden 用**手工 canonical 串**钉死预注册指纹（期望 hex 由 sha256(tag+"\n"+串) 独立复算）。
func TestSpecGolden(t *testing.T) {
	const wantCanonical = `{"dual_run_id":"0123456789abcdef0123456789abcdef","candidate_definition_hash":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","candidate_paper_id":"paper-candidate-1","authority_definition_hash":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","authority_freeze_id":"f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0f0","window_start":"2026-12-01","window_end":"2026-12-31","calendar_ref":"calendar://cn-a-share/2026","universe_ref":"universe://csi300/2026-12-01","cost_model_ref":"cost://a-share/default","risk_policy_ref":"risk://policy/v1","baseline_ref":"baseline://csi300/equal-weight","tolerance_ref":"tolerance://dual-run/v1","shadow_spec_hash":"cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc","registered_by":"human:ruoxi","registered_at":"2026-12-08T02:00:00Z"}`
	const wantHash = "4ddd59fe080e47522b774dca0d4ac5a9be4baa3a7747c8a4b841047f9b8029bd"

	if got := canonical.Hash(specDomain, []byte(wantCanonical)); got != wantHash {
		t.Fatalf("手写 canonical 串与期望 hash 对不上（向量本身错了）：%q", got)
	}
	got, err := goldenSpec().ComputeSpecHash()
	if err != nil {
		t.Fatalf("ComputeSpecHash 失败：%v", err)
	}
	if got != wantHash {
		t.Fatalf("预注册指纹漂移：\n got: %s\nwant: %s\ncanonical: %s", got, wantHash, wantCanonical)
	}
	if len(got) != 64 {
		t.Fatalf("预注册指纹必须是 64 位小写 hex，得到 %d 位", len(got))
	}
}
