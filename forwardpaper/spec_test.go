package forwardpaper

// 前瞻 Paper 形状的判据（V3 M2 T1b，`v0.28.0`）。
//
// 这里钉四件最容易悄悄失真的事：
//   - **spec 指纹是集合语义**：停止条件按 kind 升序编码，书写顺序不改变 hash，
//     且编码不改调用方切片；
//   - **阈值量纲**：比率类 ∈ (0,1]、天数类 ≥ 1 且整数、`manual` 必须为 0；
//   - **日期与时刻**：`YYYY-MM-DD` 窗口 `start <= end`、`registered_at` UTC 秒级 `Z`；
//   - **终结必须留原因**：`stopped` / `completed` / `aborted` 的 error_code /
//     error_message 至少一个非空。
//
// golden 的期望 hex 用手工 canonical 字符串独立复算，不经过被测函数。

import (
	"math"
	"strings"
	"testing"

	"github.com/ruoxizhnya/tellurion-contracts/canonical"
)

// goldenSpec 是一份最小合法预注册（停止条件故意写成 max_drawdown 在前，
// 期望 canonical 里 data_gap_days 在前 —— 书写顺序不得改变指纹）。
func goldenSpec() Spec {
	return Spec{
		PaperID:        "fp-m2-t1b-0001",
		DefinitionHash: strings.Repeat("7", 64),
		ProtocolRef:    "orchestration.research/protocol/m2-t1b/v1",
		AccountID:      "paper-acct-0001",
		UniverseRef:    "universe://csi300/pit-v1",
		StartDate:      "2026-12-08",
		EndDate:        "2027-03-31",
		CalendarRef:    "calendar://csi/ashare-v1",
		CostModelRef:   "fees://ashare/default-v1",
		RiskPolicyRef:  "risk://policy/default-v1",
		BaselineRef:    "strategy://baseline/equal-weight-v1",
		StopConditions: []StopCondition{
			{Kind: StopMaxDrawdown, Threshold: 0.2, Note: "回撤 20%"},
			{Kind: StopDataGapDays, Threshold: 5},
		},
		RegisteredBy: "carol.ops",
		RegisteredAt: "2026-12-07T09:00:00Z",
		SpecHash:     "8a4117309df00f7a67883ea1fc2c8cd59cc7bfedc2264dc943a424117513543e",
	}
}

// TestSpecGolden 用手写 canonical 串核对 spec_hash（字段序 = 声明序、停止条件按 kind 升序）。
func TestSpecGolden(t *testing.T) {
	const wantCanonical = `{"paper_id":"fp-m2-t1b-0001","definition_hash":"7777777777777777777777777777777777777777777777777777777777777777","protocol_ref":"orchestration.research/protocol/m2-t1b/v1","account_id":"paper-acct-0001","universe_ref":"universe://csi300/pit-v1","start_date":"2026-12-08","end_date":"2027-03-31","calendar_ref":"calendar://csi/ashare-v1","cost_model_ref":"fees://ashare/default-v1","risk_policy_ref":"risk://policy/default-v1","baseline_ref":"strategy://baseline/equal-weight-v1","stop_conditions":[{"kind":"data_gap_days","threshold":5,"note":""},{"kind":"max_drawdown","threshold":0.2,"note":"回撤 20%"}],"registered_by":"carol.ops","registered_at":"2026-12-07T09:00:00Z"}`
	const wantHash = "8a4117309df00f7a67883ea1fc2c8cd59cc7bfedc2264dc943a424117513543e"

	if got := canonical.Hash(specDomain, []byte(wantCanonical)); got != wantHash {
		t.Fatalf("手工 canonical 串与期望 spec_hash 对不上：%q", got)
	}
	spec := goldenSpec()
	if err := spec.Validate(); err != nil {
		t.Fatalf("合法 spec 必须通过：%v", err)
	}
	got, err := spec.ComputeSpecHash()
	if err != nil {
		t.Fatalf("ComputeSpecHash 失败：%v", err)
	}
	if got != wantHash {
		t.Fatalf("spec_hash 漂移：got %q want %q", got, wantHash)
	}
}

// TestComputeSpecHashSortsCopy 钉「排序副本、不改原切片」。
func TestComputeSpecHashSortsCopy(t *testing.T) {
	spec := goldenSpec()
	firstBefore := spec.StopConditions[0].Kind
	if _, err := spec.ComputeSpecHash(); err != nil {
		t.Fatalf("ComputeSpecHash 失败：%v", err)
	}
	if spec.StopConditions[0].Kind != firstBefore {
		t.Fatalf("编码不得改调用方切片：第一项 %q → %q", firstBefore, spec.StopConditions[0].Kind)
	}

	// 换书写顺序，指纹必须不变（集合语义）。
	swapped := goldenSpec()
	swapped.StopConditions = []StopCondition{swapped.StopConditions[1], swapped.StopConditions[0]}
	got, err := swapped.ComputeSpecHash()
	if err != nil {
		t.Fatalf("ComputeSpecHash 失败：%v", err)
	}
	if got != spec.SpecHash {
		t.Fatalf("停止条件书写顺序不得改变指纹：got %q want %q", got, spec.SpecHash)
	}
}

// TestStopConditionValidateThresholds 钉六类阈值量纲。
func TestStopConditionValidateThresholds(t *testing.T) {
	tests := []struct {
		name string
		cond StopCondition
		want string // 空串 = 合法
	}{
		{"max_drawdown_合法", StopCondition{Kind: StopMaxDrawdown, Threshold: 1}, ""},
		{"max_drawdown_零", StopCondition{Kind: StopMaxDrawdown, Threshold: 0}, "(0,1]"},
		{"max_drawdown_越界", StopCondition{Kind: StopMaxDrawdown, Threshold: 1.5}, "(0,1]"},
		{"max_drawdown_负", StopCondition{Kind: StopMaxDrawdown, Threshold: -0.1}, "(0,1]"},
		{"tracking_error_零", StopCondition{Kind: StopTrackingError, Threshold: 0}, "(0,1]"},
		{"cost_drift_越界", StopCondition{Kind: StopCostDrift, Threshold: 2}, "(0,1]"},
		{"data_gap_days_合法", StopCondition{Kind: StopDataGapDays, Threshold: 7}, ""},
		{"data_gap_days_小数", StopCondition{Kind: StopDataGapDays, Threshold: 1.5}, "整数"},
		{"data_gap_days_零", StopCondition{Kind: StopDataGapDays, Threshold: 0}, ">= 1"},
		{"max_calendar_days_合法", StopCondition{Kind: StopMaxCalendarDays, Threshold: 90}, ""},
		{"max_calendar_days_小数", StopCondition{Kind: StopMaxCalendarDays, Threshold: 0.5}, ">= 1"},
		{"manual_零", StopCondition{Kind: StopManual, Threshold: 0}, ""},
		{"manual_非零", StopCondition{Kind: StopManual, Threshold: 0.5}, "必须为 0"},
		{"NaN", StopCondition{Kind: StopMaxDrawdown, Threshold: math.NaN()}, "有限数"},
		{"Inf", StopCondition{Kind: StopDataGapDays, Threshold: math.Inf(1)}, "有限数"},
		{"未知类别", StopCondition{Kind: "volatility_target", Threshold: 0.1}, "不在六值内"},
		{"空类别", StopCondition{Kind: "", Threshold: 0}, "不在六值内"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cond.Validate()
			if tt.want == "" {
				if err != nil {
					t.Fatalf("应合法，实际：%v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("%s 必须拒绝", tt.name)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("错误必须点名 %q，实际：%v", tt.want, err)
			}
		})
	}
}

// TestSpecValidateRejectsBadShape 钉 spec 的身份 / 窗口 / 停止条件 / 指纹。
func TestSpecValidateRejectsBadShape(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Spec)
		want   string
	}{
		{"paper_id_空", func(s *Spec) { s.PaperID = " " }, "paper_id 必填"},
		{"protocol_ref_空", func(s *Spec) { s.ProtocolRef = "" }, "protocol_ref 必填"},
		{"account_id_空", func(s *Spec) { s.AccountID = "" }, "account_id 必填"},
		{"baseline_ref_空", func(s *Spec) { s.BaselineRef = "" }, "baseline_ref 必填"},
		{"registered_by_空", func(s *Spec) { s.RegisteredBy = "" }, "registered_by 必填"},
		{"definition_hash_短", func(s *Spec) { s.DefinitionHash = strings.Repeat("7", 63) }, "64 位"},
		{"start_格式", func(s *Spec) { s.StartDate = "2026/12/08" }, "YYYY-MM-DD"},
		{"start_晚于end", func(s *Spec) { s.StartDate = "2027-04-01" }, "晚于"},
		{"registered_at_偏移", func(s *Spec) { s.RegisteredAt = "2026-12-07T17:00:00+08:00" }, "Z 结尾"},
		{"registered_at_小数秒", func(s *Spec) { s.RegisteredAt = "2026-12-07T09:00:00.123Z" }, "秒级"},
		{"无停止条件", func(s *Spec) { s.StopConditions = nil }, "至少需要一项"},
		{"停止条件重复", func(s *Spec) {
			s.StopConditions = append(s.StopConditions, StopCondition{Kind: StopMaxDrawdown, Threshold: 0.3})
		}, "重复"},
		{"停止条件越界", func(s *Spec) {
			s.StopConditions[0].Threshold = 0
		}, "(0,1]"},
		{"spec_hash_空", func(s *Spec) { s.SpecHash = "" }, "spec_hash 必填"},
		{"spec_hash_不匹配", func(s *Spec) { s.SpecHash = strings.Repeat("0", 64) }, "不一致"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec := goldenSpec()
			tt.mutate(&spec)
			err := spec.Validate()
			if err == nil {
				t.Fatalf("%s 必须拒绝", tt.name)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("错误必须点名 %q，实际：%v", tt.want, err)
			}
		})
	}
}

// TestRunRecordValidate 钉日循环一行的形状与「终结必须留原因」。
func TestRunRecordValidate(t *testing.T) {
	valid := []RunRecord{
		{PaperID: "fp-m2-t1b-0001", TradingDay: "2026-12-08", State: StateRunning, Filled: 0},
		{PaperID: "fp-m2-t1b-0001", TradingDay: "2026-12-08", State: StateRegistered},
		{PaperID: "fp-m2-t1b-0001", TradingDay: "2026-12-08", State: StateCompleted, Filled: 3, ErrorCode: ""},
	}
	// completed 没有原因必须红；补上原因后合法。
	valid[2].ErrorMessage = "按预注册条件完成"
	for _, r := range valid {
		if err := r.Validate(); err != nil {
			t.Fatalf("合法运行行必须通过：%+v → %v", r, err)
		}
	}
	stopped := RunRecord{PaperID: "fp-m2-t1b-0001", TradingDay: "2026-12-08", State: StateStopped, ErrorCode: "stop_condition"}
	if err := stopped.Validate(); err != nil {
		t.Fatalf("stopped 只带停止原因必须合法：%v", err)
	}

	tests := []struct {
		name string
		rec  RunRecord
		want string
	}{
		{"paper_id_空", RunRecord{TradingDay: "2026-12-08", State: StateRunning}, "paper_id 必填"},
		{"trading_day_格式", RunRecord{PaperID: "p", TradingDay: "20261208", State: StateRunning}, "YYYY-MM-DD"},
		{"trading_day_空", RunRecord{PaperID: "p", State: StateRunning}, "trading_day 必填"},
		{"state_未知", RunRecord{PaperID: "p", TradingDay: "2026-12-08", State: "paused"}, "五值内"},
		{"filled_负", RunRecord{PaperID: "p", TradingDay: "2026-12-08", State: StateRunning, Filled: -1}, "不能为负"},
		{"completed_无原因", RunRecord{PaperID: "p", TradingDay: "2026-12-08", State: StateCompleted}, "至少一个非空"},
		{"aborted_无原因", RunRecord{PaperID: "p", TradingDay: "2026-12-08", State: StateAborted}, "至少一个非空"},
		{"stopped_无原因", RunRecord{PaperID: "p", TradingDay: "2026-12-08", State: StateStopped}, "至少一个非空"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.rec.Validate()
			if err == nil {
				t.Fatalf("%s 必须拒绝", tt.name)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("错误必须点名 %q，实际：%v", tt.want, err)
			}
		})
	}
}
