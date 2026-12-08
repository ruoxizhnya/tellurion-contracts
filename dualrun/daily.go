package dualrun

// daily.go 是双跑日账的形状（`DailyRecord`，`run.dual_run_days` 的 wire 形状，append-only）。
//
// 一行 = 一个交易日两条链各自的当日事实 + 当日差异结论。三条机械判据（设计 §4.1 / §6）：
//
//  1. **任一链 `status != ok` ⇒ 结论必须是 `unavailable`**：候选链失败或旧链读不到时，
//     拿「部分数据」判一致正是双跑最危险的失真；这条判据放在行级，因为它要同时看到两条链。
//  2. **`ok` 链必须带净值**（`equity` 非 null），非 `ok` 链**不得**带净值 —— 「缺输入」
//     用 `null` 表达，不折成 0（0 是真实的净值，会被当成可比较的当日结果）。
//  3. **`ok` 链必须带 `run_id`**：`ok` 的一天一定对应某次真实运行；非 `ok` 链允许空
//     （例如数据缺口导致当日根本没开跑），但必须写 `reason`。
//
// `(dual_run_id, trading_day)` 唯一、重复触发幂等返回既有行，**不在本包**：那是 orchestration
// 的存储约束（T2）。本文件只判形状。
//
// canonical 字段序 = 结构体声明序；`decision_ids` 编码前排**副本**（集合语义）。
// 域标签 `tellurion.dualrun.daily/v1`；本对象**不自带 hash 字段**，指纹由
// `ComputeHash` 派生（调用方按需落账）。

import (
	"fmt"
	"strings"

	"github.com/ruoxizhnya/tellurion-contracts/canonical"
)

// dailyDomain 是日账行指纹的域标签（逐字节冻结）。
const dailyDomain = "tellurion.dualrun.daily/v1"

// ChainStatus 是一条链当日的可用状态（三值闭集，`string` 底层）。
type ChainStatus string

const (
	// ChainStatusOK：当日正常运行并产出结果。
	ChainStatusOK ChainStatus = "ok"
	// ChainStatusFailed：当日运行失败（旧链失败不影响候选链的记录，反之亦然）。
	ChainStatusFailed ChainStatus = "failed"
	// ChainStatusUnavailable：当日输入读不到 / 链未开跑（**不得**降级为 `failed` 或 `ok`）。
	ChainStatusUnavailable ChainStatus = "unavailable"
)

// Valid 报告状态是否在三值闭集内（零值 `""` → false）。
func (s ChainStatus) Valid() bool {
	switch s {
	case ChainStatusOK, ChainStatusFailed, ChainStatusUnavailable:
		return true
	default:
		return false
	}
}

// ChainDay 是双跑里**一条链**的当日事实。
type ChainDay struct {
	// ChainID 是链标识（必填；候选链 / 权威链各自独立账户与独立调度）。
	ChainID string `json:"chain_id"`
	// RunID 是当日运行标识（`status=ok` 必填；非 ok 链允许空 —— 当日可能没开跑）。
	RunID string `json:"run_id"`
	// DecisionIDs 是当日决策号（可空；去重，书写顺序不改变指纹）。
	DecisionIDs []string `json:"decision_ids"`
	// Equity 是当日净值（`status=ok` 必须非 null；非 ok 链必须为 null，
	// **不得**用 0 冒充「读不到」）。
	Equity *float64 `json:"equity"`
	// FillCount 是当日成交笔数（>= 0；0 表示当日没有成交，是合法的空行）。
	FillCount int `json:"fill_count"`
	// Status 是当日状态（ok / failed / unavailable）。
	Status ChainStatus `json:"status"`
	// Reason 是状态原因（非 ok 必填）。
	Reason string `json:"reason"`
}

// Validate 校验一条链的当日事实：身份 → 状态 → 净值 / 成交计数 → 原因 → 决策号集合。
func (c ChainDay) Validate() error {
	if strings.TrimSpace(c.ChainID) == "" {
		return fmt.Errorf("chain_id 必填（日账必须说明是哪条链）")
	}
	if !c.Status.Valid() {
		return fmt.Errorf("status %q 不在三值内（ok / failed / unavailable）", c.Status)
	}
	if c.Status == ChainStatusOK {
		if strings.TrimSpace(c.RunID) == "" {
			return fmt.Errorf("status=ok 时 run_id 必填（ok 的一天必须对应某次真实运行）")
		}
		if c.Equity == nil {
			return fmt.Errorf("status=ok 时 equity 必填（当日净值缺失就不是 ok；读不到请判 unavailable 并把 equity 置 null）")
		}
	} else {
		if c.Equity != nil {
			return fmt.Errorf("status=%s 时 equity 必须为 null（不得用 0 或上一日净值冒充「读不到」）", c.Status)
		}
		if strings.TrimSpace(c.Reason) == "" {
			return fmt.Errorf("status=%s 时 reason 必填（非 ok 必须说明为什么，否则审计只看到「它不好」）", c.Status)
		}
	}
	if c.Equity != nil {
		if err := validateNumber("equity", *c.Equity); err != nil {
			return err
		}
	}
	if c.FillCount < 0 {
		return fmt.Errorf("fill_count 不能为负，得到 %d", c.FillCount)
	}
	seen := make(map[string]bool, len(c.DecisionIDs))
	for i, decisionID := range c.DecisionIDs {
		if strings.TrimSpace(decisionID) == "" {
			return fmt.Errorf("decision_ids[%d] 是空白（决策号必须点名）", i)
		}
		if seen[decisionID] {
			return fmt.Errorf("decision_ids 里 %q 重复（同一决策只能记一次）", decisionID)
		}
		seen[decisionID] = true
	}
	return nil
}

// canonicalBytes 编码一条链的当日事实（字段序 = 结构体声明序；`decision_ids` 排副本）。
func (c ChainDay) canonicalBytes() (string, error) {
	chainID, err := canonical.String(c.ChainID)
	if err != nil {
		return "", fmt.Errorf("chain_id 无法编码：%v", err)
	}
	runID, err := canonical.String(c.RunID)
	if err != nil {
		return "", fmt.Errorf("chain_id=%s.run_id 无法编码：%v", c.ChainID, err)
	}
	decisionIDs, err := canonical.StringArray(canonical.SortStrings(c.DecisionIDs))
	if err != nil {
		return "", fmt.Errorf("chain_id=%s.decision_ids 无法编码：%v", c.ChainID, err)
	}
	equity, err := canonicalEquity(c.Equity)
	if err != nil {
		return "", fmt.Errorf("chain_id=%s.equity 无法编码：%v", c.ChainID, err)
	}
	status, err := canonical.String(string(c.Status))
	if err != nil {
		return "", fmt.Errorf("chain_id=%s.status 无法编码：%v", c.ChainID, err)
	}
	reason, err := canonical.String(c.Reason)
	if err != nil {
		return "", fmt.Errorf("chain_id=%s.reason 无法编码：%v", c.ChainID, err)
	}
	return canonical.Object([]canonical.Field{
		{Key: "chain_id", Value: chainID},
		{Key: "run_id", Value: runID},
		{Key: "decision_ids", Value: decisionIDs},
		{Key: "equity", Value: equity},
		{Key: "fill_count", Value: canonicalInt(c.FillCount)},
		{Key: "status", Value: status},
		{Key: "reason", Value: reason},
	}), nil
}

// canonicalEquity 编码净值：`nil` 写 JSON `null`（缺输入是显式事实），有值时按 canonical 数字。
func canonicalEquity(equity *float64) (string, error) {
	if equity == nil {
		return "null", nil
	}
	return canonical.Number(*equity)
}

// DailyRecord 是双跑的一个交易日（`(dual_run_id, trading_day)` 唯一）。
type DailyRecord struct {
	// DualRunID 是所属双跑标识（32 位小写 hex）。
	DualRunID string `json:"dual_run_id"`
	// TradingDay 是交易日（`YYYY-MM-DD`）。
	TradingDay string `json:"trading_day"`
	// Candidate 是候选链当日事实。
	Candidate ChainDay `json:"candidate"`
	// Authority 是当前权威链当日事实。
	Authority ChainDay `json:"authority"`
	// Diff 是当日差异结论（链状态耦合见 `Validate`）。
	Diff DiffConclusion `json:"diff"`
}

// Validate 校验日账一行：所属双跑 → 交易日 → 两条链 → 结论 → 链状态与结论的耦合。
func (r DailyRecord) Validate() error {
	if err := validateLowerHex("dual_run_id", r.DualRunID, 32); err != nil {
		return err
	}
	if _, err := parseDate("trading_day", r.TradingDay); err != nil {
		return err
	}
	if err := r.Candidate.Validate(); err != nil {
		return fmt.Errorf("candidate：%v", err)
	}
	if err := r.Authority.Validate(); err != nil {
		return fmt.Errorf("authority：%v", err)
	}
	if err := r.Diff.Validate(); err != nil {
		return err
	}
	if r.Candidate.Status != ChainStatusOK || r.Authority.Status != ChainStatusOK {
		if r.Diff.Conclusion != ConclusionUnavailable {
			return fmt.Errorf(
				"candidate.status=%s、authority.status=%s 时 diff.conclusion 必须是 unavailable，得到 %q（任一链不可用不得判一致）",
				r.Candidate.Status, r.Authority.Status, r.Diff.Conclusion,
			)
		}
	}
	return nil
}

// ComputeHash 派生日账行的内容指纹（64 位小写 hex）。
//
// canonical 字段序 = 结构体声明序：`dual_run_id, trading_day, candidate, authority, diff`；
// 两条链的字段序 `chain_id, run_id, decision_ids, equity, fill_count, status, reason`；
// 结论的字段序见 `DiffConclusion.canonicalBytes`。日账行**不含**自引用 hash 字段，
// 因此本函数没有「与自报值比对」这一步 —— 指纹本身就是从内容导出的。
func (r DailyRecord) ComputeHash() (string, error) {
	dualRunID, err := canonical.String(r.DualRunID)
	if err != nil {
		return "", fmt.Errorf("dual_run_id 无法编码：%v", err)
	}
	tradingDay, err := canonical.String(r.TradingDay)
	if err != nil {
		return "", fmt.Errorf("trading_day 无法编码：%v", err)
	}
	candidate, err := r.Candidate.canonicalBytes()
	if err != nil {
		return "", err
	}
	authority, err := r.Authority.canonicalBytes()
	if err != nil {
		return "", err
	}
	diff, err := r.Diff.canonicalBytes()
	if err != nil {
		return "", err
	}
	body := canonical.Object([]canonical.Field{
		{Key: "dual_run_id", Value: dualRunID},
		{Key: "trading_day", Value: tradingDay},
		{Key: "candidate", Value: candidate},
		{Key: "authority", Value: authority},
		{Key: "diff", Value: diff},
	})
	return canonical.Hash(dailyDomain, []byte(body)), nil
}
