package evidence

// 两类结论证据载荷的判据（2026-12-01，B2 的 contracts 收口腿）。
//
// 钉住「半成品不能冒充结论」与「坐标必须可寻址」这两条 —— 它们此前分别由
// analytics 的构造器与 orchestration 的 validate* 各实现一份，现在只有这一份。

import (
	"strings"
	"testing"
)

func validShadowPayload() ShadowComparisonPayload {
	return ShadowComparisonPayload{
		CandidateRunID:       "run-candidate",
		BaselineRunID:        "run-baseline",
		BaselineRunSpecHash:  "sha256:baseline",
		ShadowSpecHash:       "sha256:shadow-spec",
		CandidateVersionHash: "sha256:candidate-version",
		BaselineVersionHash:  "sha256:baseline-version",
		ReportRef:            "analytics://shadow-reports/reg-1",
		ReportHash:           strings.Repeat("a", 64),
		Basis:                BasisOutOfSample,
		Complete:             true,
		MetricsTotal:         5,
		MetricsFailed:        1,
	}
}

func TestShadowComparisonPayloadValidate(t *testing.T) {
	if err := validShadowPayload().Validate("run-candidate"); err != nil {
		t.Fatalf("合格载荷不应被拒：%v", err)
	}

	tests := []struct {
		name   string
		mutate func(*ShadowComparisonPayload)
		want   string
	}{
		{"complete=false", func(p *ShadowComparisonPayload) { p.Complete = false }, "complete=false"},
		{"裸 report_ref", func(p *ShadowComparisonPayload) { p.ReportRef = "shadow-reports/reg-1" }, "可寻址坐标"},
		{"缺 report_hash", func(p *ShadowComparisonPayload) { p.ReportHash = "" }, "report_hash"},
		{"metrics_total=0", func(p *ShadowComparisonPayload) { p.MetricsTotal = 0 }, "metrics_total"},
		{"metrics_failed 越界", func(p *ShadowComparisonPayload) { p.MetricsFailed = 6 }, "metrics_failed"},
		{"basis 词表外", func(p *ShadowComparisonPayload) { p.Basis = "mixed" }, "basis"},
		{"候选 run 缺", func(p *ShadowComparisonPayload) { p.CandidateRunID = "" }, "candidate_run_id"},
		{"缺候选版本", func(p *ShadowComparisonPayload) { p.CandidateVersionHash = "" }, "candidate_version_hash"},
		{"缺基线版本", func(p *ShadowComparisonPayload) { p.BaselineVersionHash = "" }, "baseline_version_hash"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := validShadowPayload()
			tc.mutate(&p)
			err := p.Validate("run-candidate")
			if err == nil {
				t.Fatalf("%s 应被拒绝", tc.name)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("错误应点名 %q，实际 %v", tc.want, err)
			}
		})
	}

	// 载荷里写别人的 run_id：不是格式错，而是这条证据指向另一条链路。
	p := validShadowPayload()
	p.CandidateRunID = "run-other"
	if err := p.Validate("run-candidate"); err == nil || !strings.Contains(err.Error(), "不一致") {
		t.Fatalf("候选 run 与主体不一致必须拒绝，实际 %v", err)
	}
	// 空主体无从比对：不许「跳过自洽检查」。
	if err := validShadowPayload().Validate(""); err == nil || !strings.Contains(err.Error(), "证据主体") {
		t.Fatalf("空 runID 必须拒绝，实际 %v", err)
	}
}

func validOOSPayload() OOSPayload {
	return OOSPayload{
		CandidateRunID:       "run-candidate",
		CandidateVersionHash: "sha256:candidate-version",
		Basis:                BasisOutOfSample,
		ReportRef:            "core://walkforward/report-1",
		ReportHash:           strings.Repeat("b", 64),
		Completed:            true,
		Passed:               false,
		Windows:              8,
		IsolationGapDays:     8,
		TrainDays:            250,
		TestDays:             60,
		StepDays:             60,
	}
}

func TestOOSPayloadValidate(t *testing.T) {
	if err := validOOSPayload().Validate("run-candidate"); err != nil {
		t.Fatalf("合格载荷不应被拒：%v", err)
	}
	// completed=true / passed=false 是合格的失败证据，不得被拒。
	failedButComplete := validOOSPayload()
	failedButComplete.Passed = false
	if err := failedButComplete.Validate("run-candidate"); err != nil {
		t.Fatalf("完成的失败证据不应被拒：%v", err)
	}

	tests := []struct {
		name   string
		mutate func(*OOSPayload)
		want   string
	}{
		{"completed=false", func(p *OOSPayload) { p.Completed = false }, "completed=false"},
		{"windows=0", func(p *OOSPayload) { p.Windows = 0 }, "windows"},
		{"隔离带为 0", func(p *OOSPayload) { p.IsolationGapDays = 0 }, "isolation_gap_days"},
		{"train_days 为负", func(p *OOSPayload) { p.TrainDays = -1 }, "train_days"},
		{"test_days 为 0", func(p *OOSPayload) { p.TestDays = 0 }, "test_days"},
		{"step_days 为 0", func(p *OOSPayload) { p.StepDays = 0 }, "step_days"},
		{"缺 report_hash", func(p *OOSPayload) { p.ReportHash = "" }, "report_hash"},
		{"裸 ref", func(p *OOSPayload) { p.ReportRef = "walkforward/report-1" }, "可寻址坐标"},
		{"缺候选版本", func(p *OOSPayload) { p.CandidateVersionHash = "" }, "candidate_version_hash"},
		{"basis 缺", func(p *OOSPayload) { p.Basis = "" }, "basis"},
		{"basis 词表外", func(p *OOSPayload) { p.Basis = "mixed" }, "basis"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := validOOSPayload()
			tc.mutate(&p)
			if err := p.Validate("run-candidate"); err == nil {
				t.Fatalf("%s 应被拒绝", tc.name)
			} else if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("错误应点名 %q，实际 %v", tc.want, err)
			}
		})
	}
}
