package review

// 复核声明的判据（V3 M2 T1b，`v0.28.0`）。
//
// 这里钉四件最容易悄悄失真的事：
//   - **身份由内容派生**：`review_id` 必须等于手工 canonical 串的 hash 前 32 位；
//   - **词表闭集**：链 / 角色 / 决策各两个、四个取值，拼错必须红；
//   - **决策 ↔ 证据耦合**：approved / rejected 缺报告、challenged 缺挑战坐标、
//     incomplete 缺理由，各自必须点名拒绝；
//   - **时刻口径**：非 UTC、带偏移、带小数秒一律拒。
//
// golden 的期望 hex 用手工 canonical 字符串独立复算（`canonical.Hash` 的输入是
// 测试里写死的串，不经过被测函数），再要求被测函数返回同一个值。

import (
	"strings"
	"testing"

	"github.com/ruoxizhnya/tellurion-contracts/canonical"
)

const (
	goldenDefInvestment = "3333333333333333333333333333333333333333333333333333333333333333"
	goldenEvidenceID    = "44444444444444444444444444444444"
)

// approvedAttestation 是「投资链通过」的最小合法声明（golden A）。
func approvedAttestation() Attestation {
	return Attestation{
		ReviewID:       "8927cfa36e2f986ff371b9891de74d2b",
		Chain:          ChainInvestment,
		DefinitionHash: goldenDefInvestment,
		EvidenceID:     goldenEvidenceID,
		Reviewer:       "alice.reviewer",
		Role:           RoleReviewer,
		Decision:       DecisionApproved,
		Reason:         "",
		ReportRef:      "report://analytics/m2/investment#1",
		ReportHash:     strings.Repeat("d", 64),
		DecidedAt:      "2026-12-07T00:00:00Z",
	}
}

// challengedAttestation 是「技术链挑战」的合法声明（golden B）。
func challengedAttestation() Attestation {
	return Attestation{
		ReviewID:       "aa67f2684053bb772b33dc8809272862",
		Chain:          ChainTechnical,
		DefinitionHash: strings.Repeat("5", 64),
		EvidenceID:     strings.Repeat("6", 32),
		Reviewer:       "bob.approver",
		Role:           RoleApprover,
		Decision:       DecisionChallenged,
		Reason:         "技术复核提出数据口径挑战",
		ChallengeRefs: []string{
			"report://analytics/m2/challenge#1",
			"report://analytics/m2/challenge#2",
		},
		DecidedAt: "2026-12-07T01:02:03Z",
	}
}

// TestAttestationGolden 用手写 canonical 串核对两条声明的身份（字段序字母序）。
func TestAttestationGolden(t *testing.T) {
	t.Run("approved", func(t *testing.T) {
		const wantCanonical = `{"chain":"investment","decision":"approved","decided_at":"2026-12-07T00:00:00Z","definition_hash":"3333333333333333333333333333333333333333333333333333333333333333","evidence_id":"44444444444444444444444444444444","reviewer":"alice.reviewer","role":"reviewer"}`
		const wantFull = "8927cfa36e2f986ff371b9891de74d2b171c6591140ba2818357d470487bee6c"
		assertReviewGolden(t, approvedAttestation(), wantCanonical, wantFull)
	})
	t.Run("challenged", func(t *testing.T) {
		const wantCanonical = `{"chain":"technical","decision":"challenged","decided_at":"2026-12-07T01:02:03Z","definition_hash":"5555555555555555555555555555555555555555555555555555555555555555","evidence_id":"66666666666666666666666666666666","reviewer":"bob.approver","role":"approver"}`
		const wantFull = "aa67f2684053bb772b33dc88092728628c0a2767b8a1a67e4ea4cf01e2b06f88"
		assertReviewGolden(t, challengedAttestation(), wantCanonical, wantFull)
	})
}

func assertReviewGolden(t *testing.T, a Attestation, wantCanonical, wantFull string) {
	t.Helper()
	if got := canonical.Hash(attestationIDDomain, []byte(wantCanonical)); got != wantFull {
		t.Fatalf("手工 canonical 串与期望 hash 对不上：%q", got)
	}
	if err := a.Validate(); err != nil {
		t.Fatalf("合法声明必须通过：%v", err)
	}
	got, err := a.ComputeReviewID()
	if err != nil {
		t.Fatalf("Attestation.ComputeReviewID 失败：%v", err)
	}
	if want := wantFull[:32]; got != want {
		t.Fatalf("review_id 漂移：got %q want %q", got, want)
	}
	got, err = ComputeReviewID(a.Chain, a.DefinitionHash, a.EvidenceID, a.Reviewer, a.Role, a.Decision, a.DecidedAt)
	if err != nil {
		t.Fatalf("ComputeReviewID 失败：%v", err)
	}
	if want := wantFull[:32]; got != want {
		t.Fatalf("包级 ComputeReviewID 漂移：got %q want %q", got, want)
	}
}

// TestAttestationValidateRejectsInvalidEnums 钉三个词表的闭集。
func TestAttestationValidateRejectsInvalidEnums(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Attestation)
		want   string
	}{
		{"非法链", func(a *Attestation) { a.Chain = "fundamental" }, "chain"},
		{"空链", func(a *Attestation) { a.Chain = "" }, "chain"},
		{"非法角色", func(a *Attestation) { a.Role = "admin" }, "role"},
		{"空角色", func(a *Attestation) { a.Role = "" }, "role"},
		{"非法决策", func(a *Attestation) { a.Decision = "passed" }, "decision"},
		{"空决策", func(a *Attestation) { a.Decision = "" }, "decision"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := approvedAttestation()
			tt.mutate(&a)
			err := a.Validate()
			if err == nil {
				t.Fatalf("%s 必须拒绝", tt.name)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("错误必须点名 %q，实际：%v", tt.want, err)
			}
		})
	}
}

// TestAttestationValidateRejectsMissingReport 钉 approved / rejected 的报告坐标必填。
func TestAttestationValidateRejectsMissingReport(t *testing.T) {
	t.Run("approved_缺report_ref", func(t *testing.T) {
		a := approvedAttestation()
		a.ReportRef = ""
		err := a.Validate()
		if err == nil || !strings.Contains(err.Error(), "report_ref 必填") {
			t.Fatalf("approved 缺 report_ref 必须点名拒绝，实际：%v", err)
		}
	})
	t.Run("approved_缺report_hash", func(t *testing.T) {
		a := approvedAttestation()
		a.ReportHash = ""
		err := a.Validate()
		if err == nil || !strings.Contains(err.Error(), "report_hash") {
			t.Fatalf("approved 缺 report_hash 必须点名拒绝，实际：%v", err)
		}
	})
	t.Run("approved_裸report_ref", func(t *testing.T) {
		a := approvedAttestation()
		a.ReportRef = "reports/m2/investment.md"
		err := a.Validate()
		if err == nil || !strings.Contains(err.Error(), "://") {
			t.Fatalf("report_ref 必须是 scheme:// 坐标，实际：%v", err)
		}
	})
	t.Run("rejected_缺report", func(t *testing.T) {
		a := approvedAttestation()
		a.Decision = DecisionRejected
		a.Reason = "样本外不达标"
		a.ReportRef = ""
		a.ReportHash = ""
		err := a.Validate()
		if err == nil || !strings.Contains(err.Error(), "report_ref 必填") {
			t.Fatalf("rejected 缺报告必须拒绝，实际：%v", err)
		}
	})
}

// TestAttestationValidateDecisionCoupling 钉理由与挑战坐标的按决策规则。
func TestAttestationValidateDecisionCoupling(t *testing.T) {
	t.Run("rejected_空理由", func(t *testing.T) {
		a := approvedAttestation()
		a.Decision = DecisionRejected
		a.Reason = "   "
		err := a.Validate()
		if err == nil || !strings.Contains(err.Error(), "reason 必填") {
			t.Fatalf("rejected 空理由必须拒绝，实际：%v", err)
		}
	})
	t.Run("challenged_空refs", func(t *testing.T) {
		a := challengedAttestation()
		a.ChallengeRefs = nil
		err := a.Validate()
		if err == nil || !strings.Contains(err.Error(), "challenge_refs 至少需要一项") {
			t.Fatalf("challenged 空挑战坐标必须拒绝，实际：%v", err)
		}
	})
	t.Run("challenged_裸ref", func(t *testing.T) {
		a := challengedAttestation()
		a.ChallengeRefs = []string{"plain/path"}
		err := a.Validate()
		if err == nil || !strings.Contains(err.Error(), "://") {
			t.Fatalf("挑战坐标必须是 scheme://，实际：%v", err)
		}
	})
	t.Run("challenged_未升序", func(t *testing.T) {
		a := challengedAttestation()
		a.ChallengeRefs = []string{"report://b#1", "report://a#1"}
		err := a.Validate()
		if err == nil || !strings.Contains(err.Error(), "去重且升序") {
			t.Fatalf("挑战坐标必须去重升序，实际：%v", err)
		}
	})
	t.Run("challenged_重复", func(t *testing.T) {
		a := challengedAttestation()
		a.ChallengeRefs = []string{"report://a#1", "report://a#1"}
		err := a.Validate()
		if err == nil || !strings.Contains(err.Error(), "去重且升序") {
			t.Fatalf("重复挑战坐标必须拒绝，实际：%v", err)
		}
	})
	t.Run("approved_夹带challenge_refs", func(t *testing.T) {
		a := approvedAttestation()
		a.ChallengeRefs = []string{"report://a#1"}
		err := a.Validate()
		if err == nil || !strings.Contains(err.Error(), "只属于 challenged") {
			t.Fatalf("approved 夹带挑战坐标必须拒绝，实际：%v", err)
		}
	})
	t.Run("incomplete_空理由", func(t *testing.T) {
		a := approvedAttestation()
		a.Decision = DecisionIncomplete
		a.ReportRef = ""
		a.ReportHash = ""
		a.Reason = ""
		err := a.Validate()
		if err == nil || !strings.Contains(err.Error(), "reason 必填") {
			t.Fatalf("incomplete 空理由必须拒绝，实际：%v", err)
		}
	})
	t.Run("incomplete_可空报告", func(t *testing.T) {
		a := approvedAttestation()
		a.Decision = DecisionIncomplete
		a.Reason = "技术复核尚缺数据源核对"
		a.ReportRef = ""
		a.ReportHash = ""
		id, err := ComputeReviewID(a.Chain, a.DefinitionHash, a.EvidenceID, a.Reviewer, a.Role, a.Decision, a.DecidedAt)
		if err != nil {
			t.Fatalf("复算 identity 失败：%v", err)
		}
		a.ReviewID = id
		if err := a.Validate(); err != nil {
			t.Fatalf("incomplete 允许空报告坐标：%v", err)
		}
	})
}

// TestAttestationValidateRejectsBadFields 钉身份字段与时刻口径。
func TestAttestationValidateRejectsBadFields(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Attestation)
		want   string
	}{
		{"review_id_大写", func(a *Attestation) { a.ReviewID = strings.ToUpper(a.ReviewID) }, "小写 hex"},
		{"review_id_定长", func(a *Attestation) { a.ReviewID = a.ReviewID[:31] }, "32 位"},
		{"definition_hash_定长", func(a *Attestation) { a.DefinitionHash = strings.Repeat("3", 63) }, "64 位"},
		{"evidence_id_非hex", func(a *Attestation) { a.EvidenceID = strings.Repeat("z", 32) }, "小写 hex"},
		{"reviewer_空", func(a *Attestation) { a.Reviewer = "  " }, "reviewer 必填"},
		{"decided_at_偏移", func(a *Attestation) { a.DecidedAt = "2026-12-07T08:00:00+08:00" }, "Z 结尾"},
		{"decided_at_小数秒", func(a *Attestation) { a.DecidedAt = "2026-12-07T00:00:00.500Z" }, "秒级"},
		{"decided_at_非RFC3339", func(a *Attestation) { a.DecidedAt = "2026-12-07 00:00:00" }, "RFC3339"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := approvedAttestation()
			tt.mutate(&a)
			err := a.Validate()
			if err == nil {
				t.Fatalf("%s 必须拒绝", tt.name)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("错误必须点名 %q，实际：%v", tt.want, err)
			}
		})
	}
}

// TestAttestationValidateRejectsReviewIDMismatch 钉自报身份必须被复算值挡住。
func TestAttestationValidateRejectsReviewIDMismatch(t *testing.T) {
	a := approvedAttestation()
	a.ReviewID = strings.Repeat("0", 32)
	err := a.Validate()
	if err == nil || !strings.Contains(err.Error(), "不一致") {
		t.Fatalf("review_id 与复算值不一致必须拒绝，实际：%v", err)
	}
}

// TestComputeReviewIDRejectsInvalidInput 钉派生函数自身也 fail-closed。
func TestComputeReviewIDRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		chain Chain
		role  Role
		dec   Decision
		want  string
	}{
		{"非法链", "x", RoleReviewer, DecisionApproved, "chain"},
		{"非法角色", ChainInvestment, "x", DecisionApproved, "role"},
		{"非法决策", ChainInvestment, RoleReviewer, "x", "decision"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := ComputeReviewID(tt.chain, goldenDefInvestment, goldenEvidenceID, "alice", tt.role, tt.dec, "2026-12-07T00:00:00Z"); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("非法输入必须点名 %q，实际：%v", tt.want, err)
			}
		})
	}
	if _, err := ComputeReviewID(ChainInvestment, goldenDefInvestment, goldenEvidenceID, " ", RoleReviewer, DecisionApproved, "2026-12-07T00:00:00Z"); err == nil {
		t.Fatal("空 reviewer 必须拒绝")
	}
	if _, err := ComputeReviewID(ChainInvestment, goldenDefInvestment, goldenEvidenceID, "alice", RoleReviewer, DecisionApproved, "2026-12-07T00:00:00+00:00"); err == nil {
		t.Fatal("非 Z 结尾时刻必须拒绝")
	}
}
