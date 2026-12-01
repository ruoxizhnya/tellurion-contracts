package domain

import (
	"fmt"
	"time"
)

type BacktestResult struct {
	StartDate    time.Time `json:"start_date"`
	EndDate      time.Time `json:"end_date"`
	TotalReturn  float64   `json:"total_return"`
	AnnualReturn float64   `json:"annual_return"`
	SharpeRatio  float64   `json:"sharpe_ratio"`
	SortinoRatio float64   `json:"sortino_ratio"`
	MaxDrawdown  float64   `json:"max_drawdown"`
	// MaxDrawdownDate 是最大回撤谷底日。**可缺失**：nil = 没有回撤（或未计算），
	// 不再是 0001-01-01（AD-8，CONTRACTS-REQ-02）——零时刻既不是合法交易日，
	// 也会被导出侧当成真实日期渲染。
	MaxDrawdownDate *time.Time       `json:"max_drawdown_date,omitempty"`
	WinRate         float64          `json:"win_rate"`
	TotalTrades     int              `json:"total_trades"`
	WinTrades       int              `json:"win_trades"`
	LoseTrades      int              `json:"lose_trades"`
	AvgHoldingDays  float64          `json:"avg_holding_days"`
	CalmarRatio     float64          `json:"calmar_ratio"`
	PortfolioValues []PortfolioValue `json:"portfolio_values"`
	Trades          []Trade          `json:"trades"`

	// UniverseMaxSize 是整轮回测里「任一个交易日的 eligibleUniverse 规模」
	// 的最大值（OBS-01）。**指针是必要的**：nil = 未评估/未知（生产者没填），
	// 0 = 明确为空 —— 两者语义完全不同。
	//
	// 审查发现（2026-10-09）：把「未知」编码成 0，会让任何没填该字段的结果
	// （batch / walkforward / metrics 等其它 BacktestResult 生产路径）被误判
	// 为「空票池」而一票否决 —— 这是 fail-loud 机制最不能容忍的假阳性
	// （假红灯会训练人忽略红灯）。故：nil ⇒ 不下判断；0 ⇒ 无效运行。
	//
	// 引擎在日循环里记录它；其它消费方（验证器 / 报告层）只读，不重算。
	UniverseMaxSize *int `json:"universe_max_size,omitempty"`

	// InvalidReasons 是「无效运行」裁定结果的 Code 列表（OBS-01），由引擎
	// 用 contracts.CheckValidity 计算后挂上。空 = 有效运行。消费方读它，
	// 而不是各自重算 —— 单一实现，避免口径漂移。
	InvalidReasons []string `json:"invalid_reasons,omitempty"`
}

type PortfolioValue struct {
	Date       time.Time `json:"date"`
	TotalValue float64   `json:"total_value"`
	Cash       float64   `json:"cash"`
	Positions  float64   `json:"positions"`
}

type Trade struct {
	ID          string    `json:"id"`
	Symbol      string    `json:"symbol"`
	Direction   Direction `json:"direction"`
	Quantity    float64   `json:"quantity"`
	Price       float64   `json:"price"`
	Commission  float64   `json:"commission"`
	TransferFee float64   `json:"transfer_fee"`
	StampTax    float64   `json:"stamp_tax"`
	Timestamp   time.Time `json:"timestamp"`
	PendingQty  float64   `json:"pending_qty"`
	FilledQty   float64   `json:"filled_qty"`
}

// CT-06-B (2026-11-10): BacktestParams 只有 core 一个使用方，已迁回
// `tellurion:pkg/domain`；本包只在 engine 的注释里提到它，不再导出。

// WalkForwardParams 是 walk-forward 的切窗参数。
//
// **json tag 是契约的一部分**（2026-12-01 补）：线上口径（`tellurion:docs/openapi.yaml`
// 的 `walk_forward_params`、前端与 agent 都这么发）是 snake_case。此前四个字段没有 tag，
// `encoding/json` 只做字段名的大小写不敏感匹配、不认下划线 ⇒ `{"train_days":60}` 会被
// **整段静默丢弃**并按 250/60/60 跑；`DisallowUnknownFields` 也挡不住（它只拒结构体里
// 完全没有的键，不拒「有键但匹配不上字段」）。core 侧曾用显式 DTO 绕开它，现在契约自己修。
//
// 不加 `omitempty`：这四个键**始终在报文里**（显式 `null` 才是「未提供」），
// 避免「键缺失」与「值为 null」再分叉一套口径。
//
// **AD-5 裁决（CONTRACTS-REQ-02，v0.17.0）**：四个字段改成 `*int`。
//   - `nil` = 未提供 ⇒ 引擎按默认窗口口径（250/60/60）；
//   - 显式 `0` 或负数 ⇒ **非法**（窗口 0 没有意义），`Validate` 拒；
//   - 旧说法「0 = 未提供、按默认」**已废止** —— 它会把用户显式写的 0 吞成默认，
//     与 walk-forward 窗口失效是同一类静默兜底。
type WalkForwardParams struct {
	TrainDays    *int `json:"train_days"`
	TestDays     *int `json:"test_days"`
	StepDays     *int `json:"step_days"`
	MinTrainDays *int `json:"min_train_days"`
}

// Validate 校验切窗参数：未提供（nil）合法，提供了就必须 > 0。
// 关系式（min_train_days <= train_days 等）由引擎按默认合并后再校验，不在这里替它猜。
func (p WalkForwardParams) Validate() error {
	for _, f := range []struct {
		name string
		v    *int
	}{
		{"train_days", p.TrainDays},
		{"test_days", p.TestDays},
		{"step_days", p.StepDays},
		{"min_train_days", p.MinTrainDays},
	} {
		if f.v != nil && *f.v <= 0 {
			return fmt.Errorf("walk_forward_params.%s 必须是正整数（显式 0 非法；不填请省略或传 null），得到 %d", f.name, *f.v)
		}
	}
	return nil
}

type WalkForwardResult struct {
	WindowIndex     int             `json:"window_index"`
	TrainStart      string          `json:"train_start"`
	TrainEnd        string          `json:"train_end"`
	TestStart       string          `json:"test_start"`
	TestEnd         string          `json:"test_end"`
	TrainResult     *BacktestResult `json:"train_result,omitempty"`
	TestResult      *BacktestResult `json:"test_result,omitempty"`
	TrainSharpe     float64         `json:"train_sharpe"`
	TestSharpe      float64         `json:"test_sharpe"`
	TestReturn      float64         `json:"test_return"`
	TestMaxDrawdown float64         `json:"test_max_drawdown"`
	// OOSvsTrain 是两段独立回测的 Sharpe 之比（test/train）。
	//
	// REV-20 名实相符：当前实现没有参数优化步骤（两段同策略同参数），
	// 这个比值**不是** out-of-sample/in-sample 的过拟合度量，只反映「B 段
	// 行情相对 A 段的衰减程度」。字段名与 json tag 是历史遗留（改了会破坏
	// API 兼容），真实参数优化引擎落地后另行评估语义与改名。
	OOSvsTrain float64 `json:"oos_vs_train"`

	// UndefinedMetrics 列出本窗口里「没有取值」的指标及原因（导出时这些字段写
	// null、字段本身保留）。见 walkforward_json.go 的裁决说明。
	UndefinedMetrics []UndefinedMetric `json:"undefined_metrics,omitempty"`
}

type WalkForwardReport struct {
	StrategyID     string               `json:"strategy_id"`
	Universe       string               `json:"universe"`
	Windows        []*WalkForwardResult `json:"windows"`
	AvgTestSharpe  float64              `json:"avg_test_sharpe"`
	AvgTestReturn  float64              `json:"avg_test_return"`
	AvgTestMaxDD   float64              `json:"avg_test_max_drawdown"`
	AvgDegradation float64              `json:"avg_degradation"`
	PassRate       float64              `json:"pass_rate"`
	OverallPass    bool                 `json:"overall_pass"`

	StdTestSharpe  float64 `json:"std_test_sharpe"`
	StdDegradation float64 `json:"std_degradation"`

	// OverfitScore / ProbNoOverfit 是分段衰减的启发式分数（0~1）。
	//
	// REV-20 名实相符：没有参数优化步骤就没有 in-sample 拟合，这两个名字
	// 是历史遗留（json tag 不动）；当前语义 = 「B 段相对 A 段衰减程度」的
	// 分档映射，详见 walkforward.detectOverfitting 的注释。
	OverfitScore   float64 `json:"overfit_score"`
	ProbNoOverfit  float64 `json:"prob_no_overfit"`
	StabilityScore float64 `json:"stability_score"`

	// UndefinedMetrics 列出报告级聚合指标里「没有取值」的项及原因（导出时这些
	// 字段写 null、字段本身保留）。见 walkforward_json.go 的裁决说明。
	UndefinedMetrics []UndefinedMetric `json:"undefined_metrics,omitempty"`
}
