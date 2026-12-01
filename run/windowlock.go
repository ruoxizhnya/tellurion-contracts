package run

// V-27.P3 · 测试窗锁的契约面：签发 / 复判的请求与回执。
//
// 为什么住 `run` 包：锁不是一份独立契约，而是 walkforward 父作业同一条 wire 的
// 上下行两半 —— 上行必须带隔离带（`purge_embargo`：缺了就没有样本外证据），下行要
// 把签出的锁连同 `oos_status` / `oos_valid` 一起交回。放同一包，形状才能一起评审、
// 一起发版；拆成两个包只会让「提交时没带隔离带、回执却说已锁定」变成两份各自合法
// 的形状。
//
// 谁签发：core 的**算法面**端点（切窗、锁档、复判都在 core 的 walkforward 包里，
// 复用那里唯一的 `LockTestWindows` / `(*OOSLock).Verify`）。契约层**只收形状与必填
// 判据**：不切窗、不解析默认值、不算 digest、不判某折是否泄漏 —— 把算法搬进来就是
// 在零 I/O 包里养一份必然漂移的第二实现，而漂移的那一份没有调用方会发现（ADR-0004）。

import (
	"fmt"

	"github.com/ruoxizhnya/tellurion-contracts/domain"
)

// PurgeEmbargoSpec 是训练段与测试段之间的泄漏隔离带（V-27.P2）。
//
// 与 core `pkg/backtest/walkforward.PurgeEmbargoSpec` 同名、同义、同字节：本包是
// 唯一共享定义，签发方与调用方都从这里取形状，不再各写一份手抄副本。
//
// **零值不是「未配置」**：运行路径上零值曾表示「历史相邻切分」（能跑），但锁声称的
// 是「能当样本外证据」，两者不是一件事。因此凡是走本包载荷的路径，隔离带必须显式
// 给出且两项合计 ≥1（见 `WindowLockRequest.Validate` / `ParentWalkForwardRequest.Validate`）。
type PurgeEmbargoSpec struct {
	// PurgeDays 从训练段尾部切除的交易日数（重叠标签的保护区）。
	PurgeDays int `json:"purge_days"`
	// EmbargoDays 训练结束到测试开始之间额外空出的交易日数。
	EmbargoDays int `json:"embargo_days"`
}

// Gap 返回训练与测试之间应当空出的交易日总数。
func (s PurgeEmbargoSpec) Gap() int { return s.PurgeDays + s.EmbargoDays }

// Validate 校验隔离带取值：负数没有语义，「两项皆 0」等于没有隔离带 —— 两者都拒。
//
// 合计 0 不是「填了零」而是「把『我要隔离』写成了『我不要隔离』」：静默接受它，
// 就等于给一份没有隔离带的计划签发样本外凭证（设计 §2.2 V-27.P2 的失败条件）。
// 报错文案把两项分别点名，避免调用方只看到「非法」而不知道该改哪一个。
func (s PurgeEmbargoSpec) Validate() error {
	if s.PurgeDays < 0 {
		return fmt.Errorf("purge_days 不能为负：%d", s.PurgeDays)
	}
	if s.EmbargoDays < 0 {
		return fmt.Errorf("embargo_days 不能为负：%d", s.EmbargoDays)
	}
	if s.Gap() < 1 {
		return fmt.Errorf("purge/embargo 合计必须 ≥1 个交易日，得到 %d+%d=0 —— 没有隔离带的计划不能当样本外证据（V-27.P2）",
			s.PurgeDays, s.EmbargoDays)
	}
	return nil
}

// LockedFold 是锁定下来的一折。
//
// 日期一律用 `2006-01-02`（便于跨语言比对与人工复核；时间戳精度在这里没有意义，
// 折边界就是交易日）。
type LockedFold struct {
	Fold       int    `json:"fold"`
	TrainStart string `json:"train_start"`
	TrainEnd   string `json:"train_end"`
	TestStart  string `json:"test_start"`
	TestEnd    string `json:"test_end"`
}

// WindowParams 是**解析后**的切窗生效值（默认值已折进来）。
//
// 与 `ParentWindows` / `domain.WalkForwardParams` 的 `*int` 形态刻意不同：那两份是
// **请求**（nil = 未提供，按默认），这一份是**锁档**。锁档里不存在「未提供」——
// 「锁定用默认」与「锁定用显式 250」本来就是同一份口径，指纹也该相同。
type WindowParams struct {
	TrainDays    int `json:"train_days"`
	TestDays     int `json:"test_days"`
	StepDays     int `json:"step_days"`
	MinTrainDays int `json:"min_train_days"`
}

// OOSLock 是签发方产出的测试窗锁定档：切窗参数 + 隔离带 + 折清单 + 指纹。
//
// 四样东西缺一不可，理由各不相同：参数与隔离带决定窗口怎么切；折清单是**当时的
// 实际切法**（重算只是复核手段）；`Digest` 用来发现「锁被就地改写」—— 改了折日期
// 却没重算指纹同样拒绝，不靠调用方自觉。
//
// 契约层**不复算** `Digest`：复算是签发方 `Verify` 的事，两侧必须是同一份算法；
// 在这里再造一份，就会在算法变更时留下一把「契约说自洽、签发方说被改写」的锁。
type OOSLock struct {
	Params WindowParams     `json:"walk_forward_params"`
	Gap    PurgeEmbargoSpec `json:"purge_embargo"`
	Folds  []LockedFold     `json:"folds"`
	Digest string           `json:"digest"`
}

// WindowLockRequest 是「按窗口计划签发 / 复判测试窗锁」的请求。
//
// 两种用法靠 `TestWindowLock` 区分：
//   - 空：签发新锁（按 `TradingDays` + `WalkForwardParams` + `PurgeEmbargo` 切窗并锁档）；
//   - 非空：复判既有锁（用同一份日历与参数重算，与锁档逐折比对；不一致即拒绝）。
//
// 复判时 `PurgeEmbargo` 仍然必填 —— 不给本次生效的隔离带，就等于放弃判据、把
// 「锁里写的什么」当成「本次用的什么」。
type WindowLockRequest struct {
	// TradingDays 是交易日历（`YYYY-MM-DD`，严格递增）。调用方传入，签发方不自造。
	TradingDays []string `json:"trading_days"`
	// WalkForwardParams 是切窗请求参数；nil 字段 = 按默认。
	WalkForwardParams domain.WalkForwardParams `json:"walk_forward_params"`
	// PurgeEmbargo 是本次生效的泄漏隔离带。**必填**（nil 即拒），且合计 ≥1。
	PurgeEmbargo *PurgeEmbargoSpec `json:"purge_embargo"`
	// TestWindowLock 是待复判的既有锁；省略 = 签发新锁。
	TestWindowLock *OOSLock `json:"test_window_lock,omitempty"`
}

// Validate 校验签发 / 复判请求：日历非空、切窗参数按 AD-5 口径、隔离带必填且合法。
//
// 切窗参数的关系式（`min_train_days <= train_days`）与默认值合并仍归签发方：那里有
// 唯一的 `ResolveWindowParams`，契约层替它猜就会产出第二套口径。
func (r WindowLockRequest) Validate() error {
	if len(r.TradingDays) == 0 {
		return fmt.Errorf("trading_days 不能为空：没有交易日历就切不出任何折，空计划锁下来毫无约束力")
	}
	if err := r.WalkForwardParams.Validate(); err != nil {
		return err
	}
	if r.PurgeEmbargo == nil {
		return fmt.Errorf("purge_embargo 必填：签发 / 复判测试窗锁必须带隔离带（purge/embargo 合计 ≥1），未提供即拒")
	}
	if err := r.PurgeEmbargo.Validate(); err != nil {
		return fmt.Errorf("purge_embargo 非法：%w", err)
	}
	return nil
}

// WindowLockResponse 是签发 / 复判的回执。
//
// `OOSStatus` 取 `locked`（签发方已为该身份签发并复判测试窗锁）或 `unlocked`
// （没有锁，例如批量侧），`OOSValid` 是复判结论。只有 `locked` + `true` 的报告
// 才可以当作样本外证据；两个字段都**不由调用方自评**，一律由签发方写入。
//
// `IssuedAt` 是 RFC3339 时刻（签发/复判发生的时刻，供审计对齐）。
type WindowLockResponse struct {
	TestWindowLock OOSLock `json:"test_window_lock"`
	OOSStatus      string  `json:"oos_status"`
	OOSValid       bool    `json:"oos_valid"`
	IssuedAt       string  `json:"issued_at"`
}
