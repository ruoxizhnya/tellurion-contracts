package shadow

// V-25.P2 · 影子对照的「同口径」锁（v0.23.0 自 core `pkg/backtest/walkforward` 下沉）。
//
// 影子对照要回答的是「候选策略比基线好多少」，这个 Δ 只有在两侧**评估口径完全
// 一致**时才归因于策略本身。设计 §2.2 V-25.P2 把口径钉成五项：时间窗、标的池、
// 成本、撮合、换手；这五项任一被改，Δ 就不再有意义，本次影子任务必须失败。
//
// 为什么算法住 contracts 而不是留在任一服务仓：
//   - 这个指纹有**三个跨仓消费方**——orchestration 搬运、core 闸门校验、
//     analytics 装证据。任一仓私有一份实现就是两套真相：同一个 run 在两个仓
//     算出两个 hex，「同口径」的判据立刻失去唯一含义。
//   - 依赖方向也不允许别的选法：core 不会被 orchestration/analytics import
//     （两仓的 go.mod 只有 contracts/kit），所以唯一能被三方共用的落点是契约。
//
// 与其它锁的分工：
//   - `walkforward.OOSLock`（V-27.P3）锁的是滚动前向测试的折边界；
//   - 本锁锁的是两次 run 之间的评估口径——它**不**比较策略身份与策略参数：
//     影子对照的候选与基线本就该有不同策略版本/参数，那不是「口径漂移」。
//
// 口径字段只认这五项，不把 run_spec_hash 当判据：hash 里含策略制品与参数，
// 拿它判「同口径」会把合法的影子对照全部判红（候选策略必然不同 hash）。
//
// **编码逐字节冻结（v1）**：`Spec.Hash` 是五项渲染串的直接 sha256，**不带域标签**。
// 这一条与 `engine.Canonical` 的域标签纪律刻意不同：换手门接线前 core 已用同一
// 编码产出过锁档（`2779306d…` 向量），加域标签 = 所有既存指纹作废，那必须升
// `v2` 并双跑过渡，不能就地改。

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	engine "github.com/ruoxizhnya/tellurion-contracts/engine"
)

// TurnoverState 是换手项的表态（**必须显式**，零值不构成表态）。
//
// 为什么不用 `*float64` 的三态：`nil` 同时被读成「未配置」与「未接入」正是这一轮
// 要消灭的歧义。回测路径上「本部署没有换手门」是一个**事实**，不是缺失值，
// 必须能被指名道姓地记下来，而不是靠一个指针的 nil 让读者自行解释。
type TurnoverState string

const (
	// TurnoverAttached 表示本部署的回测路径**接了**换手门，且给出上限值。
	TurnoverAttached TurnoverState = "attached"
	// TurnoverNotAttached 表示本部署的回测路径**未接**换手门。
	//
	// 它是显式状态而不是「没有值」：锁档要能回答「这次对照是在没有换手约束的
	// 口径下比的」，而不是让读者把缺失当成「不限」。未接入**不折成** 0/Inf，
	// 那样会让「没有这道门」与「门开到无限」变成同一个指纹。
	TurnoverNotAttached TurnoverState = "not_attached"
)

// Turnover 是换手项的值对象。
//
// 四态（前三态合法）：
//   - `State=attached` + `Cap>0` 有限值 ⇒ 生效上限；
//   - `State=not_attached` + `Cap=nil` ⇒ 本部署未接换手门（显式）；
//   - `State=attached` + `Cap` 为 0 / 负数 / NaN / Inf ⇒ **非法**（0 不是「不限」）；
//   - 零值（`State=""`）或两者自相矛盾 ⇒ **未表态**，拒绝锁定。
type Turnover struct {
	State TurnoverState `json:"state"`
	// Cap 只在 attached 时非 nil；not_attached 时带值 = 自相矛盾。
	Cap *float64 `json:"cap,omitempty"`
}

// AttachedTurnover 构造「已接入 + 上限」的换手项。
//
// 传非法值不在这里拒：非法与否由 Lock 统一判定并点名，构造器不制造半态对象，
// 也不静默钳制（把 0 钳成某个默认上限就是替调用方编一个不存在的门）。
func AttachedTurnover(cap float64) Turnover {
	v := cap
	return Turnover{State: TurnoverAttached, Cap: &v}
}

// NotAttachedTurnover 构造「本部署未接换手门」的显式状态。
func NotAttachedTurnover() Turnover { return Turnover{State: TurnoverNotAttached} }

// clone 存值副本：口径「发出后改不动」必须由本包保证，不能靠调用方之后
// 不再改自己那份指针（那会让锁档在不知不觉中跟着漂）。
func (t Turnover) clone() Turnover {
	out := Turnover{State: t.State}
	if t.Cap != nil {
		v := *t.Cap
		out.Cap = &v
	}
	return out
}

// rendered 校验换手项并渲染成参与指纹的稳定文本。
func (t Turnover) rendered() (string, error) {
	switch t.State {
	case TurnoverAttached:
		if t.Cap == nil {
			return "", fmt.Errorf("换手项声明为「已接入」但没有上限值 —— 未给出不等于「不限」，拒绝锁定")
		}
		v := *t.Cap
		if math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
			return "", fmt.Errorf("换手上限必须为正有限值，得到 %v —— 0 / 负数都不是「不限」（AD-10）", v)
		}
		return fmt.Sprintf("%g", v), nil
	case TurnoverNotAttached:
		if t.Cap != nil {
			return "", fmt.Errorf("换手项同时声明了「未接入」与上限 %v —— 自相矛盾，拒绝锁定", *t.Cap)
		}
		return "未接入", nil
	default:
		return "", fmt.Errorf("换手项未表态（state=%q）—— 必须显式声明「已接入（带上限）」或「未接入」；空值 / nil 不构成口径",
			string(t.State))
	}
}

// Caliber 是影子对照的评估口径输入。
//
// RunSpec 用 contracts.RunSpecInput（core 唯一的 run 口径载体）；换手上限不在
// run_spec 里，由 Turnover 单独显式给出。
type Caliber struct {
	RunSpec  engine.RunSpecInput
	Turnover Turnover
}

// Spec 是锁定的五项口径（值语义，发出后改不动）。
type Spec struct {
	TimeWindow string   `json:"time_window"`
	Universe   string   `json:"universe"`
	Cost       string   `json:"cost"`
	Matching   string   `json:"matching"`
	Turnover   Turnover `json:"turnover"`
	// Hash 是上面五项内容指纹，用于快速判等与留痕（不替代逐项点名）。
	Hash string `json:"hash"`
}

// Lock 把一次 run 的口径锁成 Spec。
//
// 拒绝三种「锁了也没意义」的输入：时间窗缺失、标的池为空（那不是「口径相同」，
// 而是「口径未定义」）、换手项未表态。
func Lock(c Caliber) (Spec, error) {
	spec := Spec{
		TimeWindow: caliberTimeWindow(c.RunSpec.Start, c.RunSpec.End),
		Universe:   caliberUniverse(c.RunSpec),
		Cost:       caliberCost(c.RunSpec),
		Matching:   caliberMatching(c.RunSpec),
		Turnover:   c.Turnover.clone(),
	}
	if spec.TimeWindow == "" {
		return Spec{}, fmt.Errorf("影子对照口径缺时间窗（start/end 未设置）—— 口径未定义，拒绝锁定")
	}
	if spec.Universe == "" {
		return Spec{}, fmt.Errorf("影子对照口径缺标的池（stock_pool/universe/index_code 全空）—— 口径未定义，拒绝锁定")
	}
	if _, err := spec.Turnover.rendered(); err != nil {
		return Spec{}, err
	}
	hash, err := spec.computeHash()
	if err != nil {
		return Spec{}, err
	}
	spec.Hash = hash
	return spec, nil
}

// Verify 用候选口径重算并逐项比对；不一致时点名差异项。
//
// 这是「口径变更任务失败」的执行点：错误里必须写清是哪一项漂了、从什么变成
// 什么，否则执行侧只看到「不一致」，无从判断是 bug 还是有人改了配置。
func (s Spec) Verify(c Caliber) error {
	if s.Hash == "" {
		return fmt.Errorf("影子对照口径锁为空（未锁定的基线不能当同口径证明）")
	}
	want, err := s.computeHash()
	if err != nil {
		return fmt.Errorf("影子对照口径锁不合法：%w", err)
	}
	if s.Hash != want {
		return fmt.Errorf("影子对照口径锁在锁档后被改写（Hash 不符：记录 %q，实际 %q）—— 本次任务拒绝", s.Hash, want)
	}

	got, err := Lock(c)
	if err != nil {
		return fmt.Errorf("影子对照口径不可用：%w", err)
	}

	var diffs []string
	if got.TimeWindow != s.TimeWindow {
		diffs = append(diffs, "时间窗 "+s.TimeWindow+" → "+got.TimeWindow)
	}
	if got.Universe != s.Universe {
		diffs = append(diffs, "标的池 "+s.Universe+" → "+got.Universe)
	}
	if got.Cost != s.Cost {
		diffs = append(diffs, "成本 "+s.Cost+" → "+got.Cost)
	}
	if got.Matching != s.Matching {
		diffs = append(diffs, "撮合 "+s.Matching+" → "+got.Matching)
	}
	if !s.Turnover.equal(got.Turnover) {
		diffs = append(diffs, "换手上限 "+s.Turnover.describe()+" → "+got.Turnover.describe())
	}
	if len(diffs) > 0 {
		return fmt.Errorf("影子对照口径在锁定后被改动，本次任务失败 —— %s", strings.Join(diffs, "；"))
	}
	return nil
}

// equal 逐值比较换手项（未接入只与未接入相等；上限按值比较）。
func (t Turnover) equal(o Turnover) bool {
	if t.State != o.State {
		return false
	}
	if t.Cap == nil || o.Cap == nil {
		return t.Cap == nil && o.Cap == nil
	}
	return *t.Cap == *o.Cap
}

// describe 是差异点名用的人读文本（未接入不渲染成 0）。
func (t Turnover) describe() string {
	if t.State == TurnoverNotAttached {
		return "未接入"
	}
	if t.Cap == nil {
		return "未表态"
	}
	return fmt.Sprintf("%g", *t.Cap)
}

// computeHash 是五项口径的内容指纹（v1 编码，逐字节冻结）。
func (s Spec) computeHash() (string, error) {
	turnover, err := s.Turnover.rendered()
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "window:%s;universe:%s;cost:%s;matching:%s;turnover:%s;",
		s.TimeWindow, s.Universe, s.Cost, s.Matching, turnover)
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:]), nil
}

// caliberTimeWindow 把区间压成可比的字符串；两端都为零值时返回空串（视为未定义）。
func caliberTimeWindow(start, end time.Time) string {
	if start.IsZero() && end.IsZero() {
		return ""
	}
	return formatCaliberDate(start) + "~" + formatCaliberDate(end)
}

func formatCaliberDate(t time.Time) string {
	if t.IsZero() {
		return "zero"
	}
	return t.UTC().Format("2006-01-02")
}

// caliberUniverse 把票池压成「排序去重后的集合」+ 指数口径。
//
// 排序是刻意的：同一批票换个顺序仍是同口径，不能让请求顺序造成假红。
func caliberUniverse(in engine.RunSpecInput) string {
	pool := make([]string, 0, len(in.StockPool)+len(in.Universe))
	pool = append(pool, in.StockPool...)
	pool = append(pool, in.Universe...)

	seen := make(map[string]bool, len(pool))
	uniq := make([]string, 0, len(pool))
	for _, s := range pool {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		uniq = append(uniq, s)
	}
	if len(uniq) == 0 && in.IndexCode == "" {
		return ""
	}
	sort.Strings(uniq)
	return fmt.Sprintf("index=%s;pool=%s", in.IndexCode, strings.Join(uniq, ","))
}

// caliberCost 把成本口径压成字符串：费率项按名字排序 + 滑点 + 成本模型。
func caliberCost(in engine.RunSpecInput) string {
	keys := make([]string, 0, len(in.Fees))
	for k := range in.Fees {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	pairs := make([]string, 0, len(keys))
	for _, k := range keys {
		pairs = append(pairs, fmt.Sprintf("%s=%g", k, in.Fees[k]))
	}
	return fmt.Sprintf("model=%s;slippage=%g;fees={%s}", in.CostModel, in.Slippage, strings.Join(pairs, ","))
}

// caliberMatching 把撮合口径压成字符串（成交时点 + 涨跌停规则 + 交收 + 最小单位）。
func caliberMatching(in engine.RunSpecInput) string {
	return fmt.Sprintf("fill_timing=%s;price_limit=%s;t_plus=%s;lot=%d",
		in.FillTiming, in.PriceLimitRule, in.TPlus, in.LotSize)
}
