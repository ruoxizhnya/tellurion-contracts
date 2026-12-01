// Package evidence 是 V2 晋级证据的跨仓形状：两类**结论证据**的载荷 + 证据包读面的三态。
//
// 为什么这些形状住在这里（2026-12-01，`CONTRACTS-V2-V43-EVIDENCE-PACK`）：
// `shadow_comparison` 的生产者是 `tellurion-analytics`（影子对照报告），入账校验在
// `tellurion-orchestration`；`oos` 的入账口在 orchestration，消费方是 core。此前两边
// **各写一份键名与校验**（analytics 的构造器 + orch 的 validate*），改一边另一边不会红，
// 只能靠事后对账——这正是 ADR 0007「两套真相」那条否决理由。形状收进本包后，
// 生产者构造与入账校验引用同一份 `Validate`。
//
// 三条纪律（与 orchestr/analytics 的既有口径逐字一致）：
//  1. `report_ref` 必须是**可寻址坐标**（`scheme://...`），裸字符串不算坐标；
//  2. `report_hash` 是报告规范 JSON 的 sha256 —— 坐标说「在哪」，hash 说「是哪一份」；
//  3. `complete` / `completed` 必须为 true：半成品不得作为结论证据入账
//     （对照跑了一半就留一条「完成」的账，会让闸门把半成品当结论读）。
//
// 本包零 I/O、零时钟、零存储：只有字段、词表与纯函数校验（ADR 0004）。
package evidence

import (
	"fmt"
	"strings"
)

// 影子对照的口径词表（与 strategy / core 的 `basis` 取值同词）。
const (
	// BasisOutOfSample 是样本外对照（默认用法）。
	BasisOutOfSample = "out_of_sample"
	// BasisInSample 是样本内对照：可入账，但闸门不得据此晋级。
	BasisInSample = "in_sample"
)

// ShadowComparisonPayload 是 `kind=shadow_comparison` 的载荷（证据账本一行）。
//
// 字段与 `tellurion-orchestration:internal/queue/evidence.go` 的校验键一一对应；
// `candidate_run_id` 必须等于证据主体 run（`Validate` 的第一个参数）。
type ShadowComparisonPayload struct {
	CandidateRunID      string `json:"candidate_run_id"`
	BaselineRunID       string `json:"baseline_run_id"`
	BaselineRunSpecHash string `json:"baseline_run_spec_hash"`
	ShadowSpecHash      string `json:"shadow_spec_hash"`
	// CandidateVersionHash / BaselineVersionHash 是**策略身份**版本（不是 run spec 指纹）。
	//
	// B4（2026-12-01）新增：闸门要拿「对照双方各自是哪一版策略」去和登记身份比对，
	// run id / run_spec_hash 都答不了这个问题 —— 同一版策略可以有多条 run。缺了它，
	// 闸门只能报「缺候选版本」或以默认值猜，两种都不能作为晋级依据。
	CandidateVersionHash string `json:"candidate_version_hash"`
	BaselineVersionHash  string `json:"baseline_version_hash"`
	ReportRef            string `json:"report_ref"`
	ReportHash           string `json:"report_hash"`
	Basis                string `json:"basis"`
	Complete             bool   `json:"complete"`
	// MetricsTotal / MetricsFailed 是「几条指标参与判定 / 几条没过」。
	// 只要聚合布尔（constraints_ok）无法区分「1 条没过」与「全部没过」。
	MetricsTotal  int `json:"metrics_total"`
	MetricsFailed int `json:"metrics_failed"`
}

// Validate 校验影子对照结论的必填坐标（`runID` = 证据主体 run）。
//
// 缺一项即拒绝：只存 `report_ref` 字符串等于把证据变回「一个据说存在的东西」。
func (p ShadowComparisonPayload) Validate(runID string) error {
	if err := validateSubjectRun("candidate_run_id", p.CandidateRunID, runID); err != nil {
		return err
	}
	for _, field := range []struct{ name, value string }{
		{"baseline_run_id", p.BaselineRunID},
		{"baseline_run_spec_hash", p.BaselineRunSpecHash},
		{"shadow_spec_hash", p.ShadowSpecHash},
		{"candidate_version_hash", p.CandidateVersionHash},
		{"baseline_version_hash", p.BaselineVersionHash},
		{"report_ref", p.ReportRef},
		{"report_hash", p.ReportHash},
		{"basis", p.Basis},
	} {
		if strings.TrimSpace(field.value) == "" {
			return fmt.Errorf("%s 必填（影子对照结论不能只留一个 ref）", field.name)
		}
	}
	if err := validateAddressableRef("report_ref", p.ReportRef); err != nil {
		return err
	}
	if p.Basis != BasisOutOfSample && p.Basis != BasisInSample {
		return fmt.Errorf("basis 只能是 %s 或 %s，得到 %q", BasisOutOfSample, BasisInSample, p.Basis)
	}
	if !p.Complete {
		return fmt.Errorf("complete=false 的影子对照不得作为证据入账（半成品不能冒充结论）")
	}
	if p.MetricsTotal <= 0 {
		return fmt.Errorf("metrics_total 必须 > 0，得到 %d", p.MetricsTotal)
	}
	if p.MetricsFailed < 0 || p.MetricsFailed > p.MetricsTotal {
		return fmt.Errorf("metrics_failed 必须落在 [0, metrics_total=%d]，得到 %d", p.MetricsTotal, p.MetricsFailed)
	}
	return nil
}

// OOSPayload 是 `kind=oos` 的载荷（样本外结论）。
//
// 「完成」与「通过」是两个字段：`completed=true / passed=false` 是一条合格的**失败**证据；
// `completed=false` 才是半成品。
type OOSPayload struct {
	CandidateRunID string `json:"candidate_run_id"`
	// CandidateVersionHash 是该结论对应的**策略身份**版本（B4 新增，理由同影子对照）。
	CandidateVersionHash string `json:"candidate_version_hash"`
	// Basis 是评估口径：只有 `out_of_sample` 能作为晋级依据，`in_sample` 可入账但会被闸门拒。
	Basis      string `json:"basis"`
	ReportRef  string `json:"report_ref"`
	ReportHash string `json:"report_hash"`
	Completed  bool   `json:"completed"`
	Passed     bool   `json:"passed"`
	// 折数与窗口参数必须为正：没有隔离带的样本外结论不是结论
	// （与 core 的 gap=0 禁锁同一条口径）。
	Windows          int `json:"windows"`
	IsolationGapDays int `json:"isolation_gap_days"`
	TrainDays        int `json:"train_days"`
	TestDays         int `json:"test_days"`
	StepDays         int `json:"step_days"`
}

// Validate 校验样本外结论的必填坐标（`runID` = 证据主体 run）。
func (p OOSPayload) Validate(runID string) error {
	if err := validateSubjectRun("candidate_run_id", p.CandidateRunID, runID); err != nil {
		return err
	}
	for _, field := range []struct{ name, value string }{
		{"candidate_version_hash", p.CandidateVersionHash},
		{"basis", p.Basis},
		{"report_ref", p.ReportRef},
		{"report_hash", p.ReportHash},
	} {
		if strings.TrimSpace(field.value) == "" {
			return fmt.Errorf("%s 必填（样本外结论必须可寻址、可比对、有口径）", field.name)
		}
	}
	if p.Basis != BasisOutOfSample && p.Basis != BasisInSample {
		return fmt.Errorf("basis 只能是 %s 或 %s，得到 %q", BasisOutOfSample, BasisInSample, p.Basis)
	}
	if err := validateAddressableRef("report_ref", p.ReportRef); err != nil {
		return err
	}
	if !p.Completed {
		return fmt.Errorf("completed=false 的样本外报告不得作为证据入账（半成品不能冒充结论）")
	}
	for _, field := range []struct {
		name  string
		value int
	}{
		{"windows", p.Windows},
		{"isolation_gap_days", p.IsolationGapDays},
		{"train_days", p.TrainDays},
		{"test_days", p.TestDays},
		{"step_days", p.StepDays},
	} {
		if field.value <= 0 {
			return fmt.Errorf("%s 必须 > 0，得到 %d", field.name, field.value)
		}
	}
	return nil
}

// validateSubjectRun 钉住「载荷里的候选 run 必须就是证据主体」。
//
// 这不是格式校验而是自洽校验：写了别人的 run_id，这条证据就指向另一条链路，
// 闸门按它取报告会取到不相干的一份。
func validateSubjectRun(field, got, runID string) error {
	if strings.TrimSpace(got) == "" {
		return fmt.Errorf("%s 必填", field)
	}
	if strings.TrimSpace(runID) == "" {
		return fmt.Errorf("校验 %s 需要证据主体 run_id（空值无从比对）", field)
	}
	if got != runID {
		return fmt.Errorf("%s %q 与证据主体 run_id %q 不一致", field, got, runID)
	}
	return nil
}

// validateAddressableRef 要求坐标是「可寻址」的：带 scheme 的 URI，而不是裸字符串。
func validateAddressableRef(field, ref string) error {
	if !strings.Contains(ref, "://") {
		return fmt.Errorf("%s 必须是可寻址坐标（scheme://...），得到 %q", field, ref)
	}
	return nil
}
