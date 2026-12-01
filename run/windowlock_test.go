package run_test

// V-27.P3 契约腿的判据：测试窗锁的载荷形状与必填判据。
//
// 这里钉的**不是算法**（切窗、锁档、复判都在 core 的 walkforward 包里，本仓不实现）：
// 钉的是「请求能不能表达隔离带」「缺了会不会被拒」「回执的键名能不能被对端读出来」。
// 三条各自对应一次真实事故的可能形态：没有隔离带的 WFA 报告被当成样本外证据、
// 静默补默认值把「没填」变成「填了」、snake_case 键写错导致对端整段丢弃。

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/ruoxizhnya/tellurion-contracts/domain"
	run "github.com/ruoxizhnya/tellurion-contracts/run"
)

// TestPurgeEmbargoSpec_FourStates 钉住隔离带的四态：合法 / 两项皆 0 / 单项负数 / 单项为 0。
func TestPurgeEmbargoSpec_FourStates(t *testing.T) {
	if got := (run.PurgeEmbargoSpec{PurgeDays: 2, EmbargoDays: 3}).Gap(); got != 5 {
		t.Fatalf("Gap() 必须是 purge+embargo，得到 %d", got)
	}

	ok := []run.PurgeEmbargoSpec{
		{PurgeDays: 2, EmbargoDays: 2},
		{PurgeDays: 1, EmbargoDays: 0},
		{PurgeDays: 0, EmbargoDays: 1},
	}
	for _, s := range ok {
		if err := s.Validate(); err != nil {
			t.Errorf("%+v 应合法，得到 %v", s, err)
		}
	}

	bad := map[string]run.PurgeEmbargoSpec{
		"两项皆 0（等于没有隔离带）": {},
		"purge 为负":         {PurgeDays: -1, EmbargoDays: 2},
		"embargo 为负":       {PurgeDays: 2, EmbargoDays: -1},
		"两项皆负":            {PurgeDays: -2, EmbargoDays: -3},
	}
	for name, s := range bad {
		if err := s.Validate(); err == nil {
			t.Errorf("%s 必须拒（%+v）", name, s)
		}
	}
}

// TestWindowLockRequest_Validate 表驱动钉住签发 / 复判请求的必填判据。
func TestWindowLockRequest_Validate(t *testing.T) {
	days := []string{"2026-01-02", "2026-01-05", "2026-01-06"}
	gap := &run.PurgeEmbargoSpec{PurgeDays: 2, EmbargoDays: 2}

	valid := run.WindowLockRequest{TradingDays: days, PurgeEmbargo: gap}
	if err := valid.Validate(); err != nil {
		t.Fatalf("完整请求应合法，得到 %v", err)
	}

	// 复判用法：带既有锁同样要过（锁的形状本身不在这里复算，复算是签发方的算法）。
	rejudge := valid
	rejudge.TestWindowLock = &run.OOSLock{
		Params: run.WindowParams{TrainDays: 60, TestDays: 20, StepDays: 20, MinTrainDays: 40},
		Gap:    *gap,
		Folds:  []run.LockedFold{{Fold: 1, TrainStart: "2025-01-02", TrainEnd: "2025-03-31", TestStart: "2025-04-08", TestEnd: "2025-05-06"}},
		Digest: "deadbeef",
	}
	if err := rejudge.Validate(); err != nil {
		t.Fatalf("带既有锁的复判请求应合法，得到 %v", err)
	}

	tests := []struct {
		name string
		in   run.WindowLockRequest
		want string
	}{
		{
			name: "交易日历为空",
			in:   run.WindowLockRequest{PurgeEmbargo: gap},
			want: "trading_days",
		},
		{
			name: "隔离带缺失（nil）",
			in:   run.WindowLockRequest{TradingDays: days},
			want: "purge_embargo 必填",
		},
		{
			name: "隔离带两项皆 0",
			in:   run.WindowLockRequest{TradingDays: days, PurgeEmbargo: &run.PurgeEmbargoSpec{}},
			want: "purge_embargo 非法",
		},
		{
			name: "隔离带为负",
			in:   run.WindowLockRequest{TradingDays: days, PurgeEmbargo: &run.PurgeEmbargoSpec{PurgeDays: -1, EmbargoDays: 2}},
			want: "purge_embargo 非法",
		},
		{
			name: "切窗参数显式 0",
			in: run.WindowLockRequest{
				TradingDays:       days,
				PurgeEmbargo:      gap,
				WalkForwardParams: domain.WalkForwardParams{TrainDays: intPtr(0)},
			},
			want: "train_days",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.in.Validate()
			if err == nil {
				t.Fatalf("必须拒，得到 nil")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("错误必须点名 %q，得到 %q", tc.want, err.Error())
			}
		})
	}
}

// TestParentWalkForwardRequest_Validate 钉住父作业载荷的隔离带必填（v0.24.0 的语义变更）。
func TestParentWalkForwardRequest_Validate(t *testing.T) {
	base := run.ParentWalkForwardRequest{
		TradingDays:  []string{"2026-01-02"},
		Windows:      run.ParentWindows{TrainDays: intPtr(60), TestDays: intPtr(20)},
		PurgeEmbargo: &run.PurgeEmbargoSpec{PurgeDays: 2, EmbargoDays: 2},
	}
	if err := base.Validate(); err != nil {
		t.Fatalf("带隔离带的载荷应合法，得到 %v", err)
	}

	tests := []struct {
		name string
		in   run.ParentWalkForwardRequest
		want string
	}{
		{
			name: "缺隔离带",
			in:   run.ParentWalkForwardRequest{Windows: base.Windows},
			want: "purge_embargo 必填",
		},
		{
			name: "隔离带两项皆 0",
			in:   run.ParentWalkForwardRequest{Windows: base.Windows, PurgeEmbargo: &run.PurgeEmbargoSpec{}},
			want: "purge_embargo 非法",
		},
		{
			name: "切窗参数显式 0（AD-5 口径不变）",
			in: run.ParentWalkForwardRequest{
				Windows:      run.ParentWindows{TestDays: intPtr(0)},
				PurgeEmbargo: base.PurgeEmbargo,
			},
			want: "test_days",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.in.Validate()
			if err == nil {
				t.Fatalf("必须拒，得到 nil")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("错误必须点名 %q，得到 %q", tc.want, err.Error())
			}
		})
	}
}

// TestParentWalkForwardRequest_LegacyBytesUnchanged 钉住 v0.23.0 报文字节不变：
// 不带隔离带时 `purge_embargo` 键**不出现**（omitempty），旧调用方零改动。
func TestParentWalkForwardRequest_LegacyBytesUnchanged(t *testing.T) {
	req := run.ParentWalkForwardRequest{
		BaseRunSpec: json.RawMessage(`{"run_id":"run-02"}`),
		Windows:     run.ParentWindows{TrainDays: intPtr(60), TestDays: intPtr(20), StepDays: intPtr(20), MinTrainDays: intPtr(40)},
		TradingDays: []string{"2026-01-02", "2026-01-05"},
	}
	want := `{"base_run_spec":{"run_id":"run-02"},"windows":{"train_days":60,"test_days":20,"step_days":20,"min_train_days":40},"trading_days":["2026-01-02","2026-01-05"]}`
	if got := mustJSON(t, req); got != want {
		t.Fatalf("不带隔离带的报文必须与 v0.23.0 逐字节一致:\n got: %s\nwant: %s", got, want)
	}

	req.PurgeEmbargo = &run.PurgeEmbargoSpec{PurgeDays: 2, EmbargoDays: 2}
	wantWithGap := `{"base_run_spec":{"run_id":"run-02"},"windows":{"train_days":60,"test_days":20,"step_days":20,"min_train_days":40},"trading_days":["2026-01-02","2026-01-05"],"purge_embargo":{"purge_days":2,"embargo_days":2}}`
	if got := mustJSON(t, req); got != wantWithGap {
		t.Fatalf("带隔离带的报文键名/顺序不符:\n got: %s\nwant: %s", got, wantWithGap)
	}
}

// TestWindowLockJSON_WireKeys 钉住签发请求与回执的键名（对端按 snake_case 解码，
// 键写错就整段静默丢弃）。
func TestWindowLockJSON_WireKeys(t *testing.T) {
	req := run.WindowLockRequest{
		TradingDays:       []string{"2026-01-02"},
		WalkForwardParams: domain.WalkForwardParams{TrainDays: intPtr(60), TestDays: intPtr(20)},
		PurgeEmbargo:      &run.PurgeEmbargoSpec{PurgeDays: 2, EmbargoDays: 2},
	}
	want := `{"trading_days":["2026-01-02"],"walk_forward_params":{"train_days":60,"test_days":20,"step_days":null,"min_train_days":null},"purge_embargo":{"purge_days":2,"embargo_days":2}}`
	if got := mustJSON(t, req); got != want {
		t.Fatalf("签发请求字节不符（test_window_lock 缺省时整个键不出现）:\n got: %s\nwant: %s", got, want)
	}

	req.TestWindowLock = &run.OOSLock{
		Params: run.WindowParams{TrainDays: 60, TestDays: 20, StepDays: 20, MinTrainDays: 40},
		Gap:    run.PurgeEmbargoSpec{PurgeDays: 2, EmbargoDays: 2},
		Folds:  []run.LockedFold{{Fold: 1, TrainStart: "2025-01-02", TrainEnd: "2025-03-31", TestStart: "2025-04-08", TestEnd: "2025-05-06"}},
		Digest: "d1",
	}
	wantWithLock := `{"trading_days":["2026-01-02"],"walk_forward_params":{"train_days":60,"test_days":20,"step_days":null,"min_train_days":null},"purge_embargo":{"purge_days":2,"embargo_days":2},"test_window_lock":{"walk_forward_params":{"train_days":60,"test_days":20,"step_days":20,"min_train_days":40},"purge_embargo":{"purge_days":2,"embargo_days":2},"folds":[{"fold":1,"train_start":"2025-01-02","train_end":"2025-03-31","test_start":"2025-04-08","test_end":"2025-05-06"}],"digest":"d1"}}`
	if got := mustJSON(t, req); got != wantWithLock {
		t.Fatalf("复判请求字节不符:\n got: %s\nwant: %s", got, wantWithLock)
	}

	resp := run.WindowLockResponse{
		TestWindowLock: run.OOSLock{
			Params: run.WindowParams{TrainDays: 60, TestDays: 20, StepDays: 20, MinTrainDays: 40},
			Gap:    run.PurgeEmbargoSpec{PurgeDays: 2, EmbargoDays: 2},
			Folds:  []run.LockedFold{{Fold: 1, TrainStart: "2025-01-02", TrainEnd: "2025-03-31", TestStart: "2025-04-08", TestEnd: "2025-05-06"}},
			Digest: "d1",
		},
		OOSStatus: "locked",
		OOSValid:  true,
		IssuedAt:  "2026-12-01T00:00:00Z",
	}
	wantResp := `{"test_window_lock":{"walk_forward_params":{"train_days":60,"test_days":20,"step_days":20,"min_train_days":40},"purge_embargo":{"purge_days":2,"embargo_days":2},"folds":[{"fold":1,"train_start":"2025-01-02","train_end":"2025-03-31","test_start":"2025-04-08","test_end":"2025-05-06"}],"digest":"d1"},"oos_status":"locked","oos_valid":true,"issued_at":"2026-12-01T00:00:00Z"}`
	if got := mustJSON(t, resp); got != wantResp {
		t.Fatalf("回执字节不符:\n got: %s\nwant: %s", got, wantResp)
	}

	// 回读：JSON → 结构体 → JSON 必须稳定（键名一旦写错，往返会掉字段）。
	var back run.WindowLockResponse
	if err := json.Unmarshal([]byte(wantResp), &back); err != nil {
		t.Fatalf("回执无法解码：%v", err)
	}
	if got := mustJSON(t, back); got != wantResp {
		t.Fatalf("回执往返不稳定:\n got: %s\nwant: %s", got, wantResp)
	}
}
