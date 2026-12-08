// Package lifecycle 是退役生命周期状态机的**纯形状**（V3 M3 T11）。
//
// 本包只回答五个形状问题（设计 `v3-0-m3-implementation-design.md` §4.3 / §5 / §6 / §8.3 / §8.4）：
//
//  1. **有哪些状态**：`State` 八值闭集 + `IsValid` / `IsTerminal`；
//  2. **哪些迁移合法**：§8.3 的 18 条边（`AllowedTransitions` / `IsAllowedTransition`）；
//  3. **一次迁移长什么样**：`Transition`（from / to / 原因 / 证据 / 批准人 / 回退锚 / 冻结点）；
//  4. **一次再验证触发长什么样**：`Trigger`（八类 kind + 三态 state + 观测源）；
//  5. **两个指纹怎么算**：`Transition.ComputeHash` 与 `Trigger.ComputeHash`。
//
// **本包不做状态机执行**（ADR-0004）：当前态由 strategy 从最新迁移行派生（设计 §4.3 规则 2），
// 「`from` 是否真的等于当前态」「`rollback_to` 是否真的在历史上出现过」需要读迁移账 ——
// 那是 strategy T12 的职责。本包只判**形状 + 边**：一处状态都存不住，也就不可能替 owner
// 决定「该不该迁移」。同理，再验证触发只产事件，`Trigger` 形状上**没有 `to`**：从形状上
// 排除「触发即迁移」（设计 §4.3 规则 6）。
//
// canonical 字节规则只有一份，住在 `canonical/`；本包只决定字段序与域标签：
//
//	transition_hash = lower_hex(sha256("tellurion.lifecycle.transition/v1" + "\n" + canonical))
//	trigger_hash    = lower_hex(sha256("tellurion.lifecycle.trigger/v1" + "\n" + canonical))
//
// canonical 字段序 = 结构体声明序（两个对象**都不含自己的 hash 字段**，避免自引用）；
// 集合字段（`evidence_refs`）编码前先排**副本**并按升序去重 —— 书写顺序不得改变同一个
// 事实的指纹。本包零 I/O、零时钟、零存储：`decided_at` / `observed_at` 由调用方给。
package lifecycle

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// agentIdentityPrefix 是 agent 身份前缀：agent 只能提出 / 挑战，不得批准（设计 §6 / §8.3）。
const agentIdentityPrefix = "agent:"

// timestampLayout 是时刻的规范写法（RFC3339、UTC、秒级、`Z` 结尾）。
const timestampLayout = time.RFC3339

// State 是退役生命周期的状态（`string` 底层，八值闭集）。
//
// 八值就是设计 §8.3 的全部状态；新增一个状态 = 改设计 + 改这张表 + 改边表，不是
// 「顺手加个字符串」。零值 `""` 不是合法状态（`IsValid` 返回 false），不得用空串兜底。
type State string

const (
	// StateActive 是正常在役状态（唯一可以产出新决策的状态）。
	StateActive State = "active"
	// StateWatch 是观察态（监控 / 漂移证据提示可疑，但仍在役）。
	StateWatch State = "watch"
	// StateReduced 是降权态（风险 / 暴露越界后减小仓位，仍在役）。
	StateReduced State = "reduced"
	// StateSuspended 是暂停态（越界 / 熔断后停止产出，等再验证）。
	StateSuspended State = "suspended"
	// StateRevalidating 是再验证进行中（已由触发事件唤起，尚无结论）。
	StateRevalidating State = "revalidating"
	// StateReactivated 是再验证通过、等待显式确认回到在役。
	StateReactivated State = "reactivated"
	// StateRetired 是终态：正式退役（永久可读，无出边）。
	StateRetired State = "retired"
	// StateSuperseded 是终态：被新定义取代（永久可读，无出边）。
	StateSuperseded State = "superseded"
)

// stateNames 把八态渲染成点名串（错误信息里点全，避免只说「不在闭集内」）。
func stateNames() string {
	return "active / watch / reduced / suspended / revalidating / reactivated / retired / superseded"
}

// IsValid 报告状态是否在八值闭集内（零值 `""` → false）。
func (s State) IsValid() bool {
	switch s {
	case StateActive, StateWatch, StateReduced, StateSuspended,
		StateRevalidating, StateReactivated, StateRetired, StateSuperseded:
		return true
	default:
		return false
	}
}

// IsTerminal 报告状态是否是终态（`retired` / `superseded`）。
//
// 终态无出边（§8.3 最后一行）；非法状态同样按「不可再迁出」处理（返回 false 的
// 是 `IsValid`，本函数只回答终态语义，不替调用方判断合法性）。
func (s State) IsTerminal() bool {
	switch s {
	case StateRetired, StateSuperseded:
		return true
	default:
		return false
	}
}

// legalEdge 是边表的一项（`from → to`）。
type legalEdge struct {
	from State
	to   State
}

// transitionEdges 是设计 §8.3 冻结的全部合法边（**唯一真相，逐条对应，不得增删**）。
//
// 18 条 = 主链 `active → watch → reduced → suspended → revalidating → reactivated → active`
// （6 条）+ 再验证出口 `revalidating → retired / superseded`（2 条）+ 恢复
// `watch / reduced → active`（2 条）+ 人工裁决 `active / watch / reduced / suspended →
// retired / superseded`（8 条）。`retired` / `superseded` 没有出边。
//
// **跳级一律不在表里**：`suspended → active`、`active → suspended`、`active → reduced`、
// `watch → suspended` 之类都拒。回退也必须走合法边（§8.3 纪律最后一条），所以没有
// 「回到任意历史态」的捷径。
var transitionEdges = []legalEdge{
	// 主链：逐级收紧。
	{StateActive, StateWatch},
	{StateWatch, StateReduced},
	{StateReduced, StateSuspended},
	// 暂停后只能进再验证，不得直接恢复。
	{StateSuspended, StateRevalidating},
	// 再验证的三个出口。
	{StateRevalidating, StateReactivated},
	{StateRevalidating, StateRetired},
	{StateRevalidating, StateSuperseded},
	// 显式确认回到在役（`reactivated` 不得隐式跳过）。
	{StateReactivated, StateActive},
	// 恢复：watch / reduced 可以直接回在役（levels 向上不受限）。
	{StateWatch, StateActive},
	{StateReduced, StateActive},
	// 人工裁决：在役 / 观察 / 降权 / 暂停都可以直接退役或被取代。
	{StateActive, StateRetired},
	{StateActive, StateSuperseded},
	{StateWatch, StateRetired},
	{StateWatch, StateSuperseded},
	{StateReduced, StateRetired},
	{StateReduced, StateSuperseded},
	{StateSuspended, StateRetired},
	{StateSuspended, StateSuperseded},
}

// AllowedTransitions 返回从 `from` 出发的全部合法目标态（按字符串升序，返回新切片）。
//
// 返回的总是**拷贝**（调用方改它不会污染边表）；非法 `from`（含零值）返回空切片而不是
// nil —— 「没有出边」与「没问」在调用侧必须可区分。终态返回空切片。
func AllowedTransitions(from State) []State {
	out := make([]State, 0, 4)
	for _, edge := range transitionEdges {
		if edge.from == from {
			out = append(out, edge.to)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// IsAllowedTransition 报告 `from → to` 是否在 §8.3 的边表里。
//
// 同态自环、跳级、跨级、终态出边、任一非法状态一律 false（边表是唯一真相）。
func IsAllowedTransition(from, to State) bool {
	if !from.IsValid() || !to.IsValid() {
		return false
	}
	for _, edge := range transitionEdges {
		if edge.from == from && edge.to == to {
			return true
		}
	}
	return false
}

// validateState 校验状态在八值闭集内，并在错误里点名全部取值。
func validateState(field string, state State) error {
	if !state.IsValid() {
		return fmt.Errorf("%s=%q 不在八态内（%s）", field, state, stateNames())
	}
	return nil
}

// validateLowerHex 校验「小写 hex + 定长」的身份字段（32 / 64）。
func validateLowerHex(field, value string, length int) error {
	if value == "" {
		return fmt.Errorf("%s 必填（身份缺失即拒，不得用空串补）", field)
	}
	if len(value) != length {
		return fmt.Errorf("%s 必须是 %d 位小写 hex，得到 %d 位 %q", field, length, len(value), value)
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return fmt.Errorf("%s 必须是 %d 位小写 hex，第 %d 位 %q 不合法", field, length, i, string(c))
		}
	}
	return nil
}

// validateTimestamp 校验时刻是 RFC3339 UTC 秒级、`Z` 结尾（不接受时区偏移与小数秒）。
func validateTimestamp(field, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s 必填（必须有时刻）", field)
	}
	parsed, err := time.Parse(timestampLayout, value)
	if err != nil {
		return fmt.Errorf("%s=%q 不是 RFC3339 时间戳：%v", field, value, err)
	}
	if !strings.HasSuffix(value, "Z") {
		return fmt.Errorf("%s=%q 必须以 Z 结尾（UTC 口径，不得写时区偏移）", field, value)
	}
	if parsed.Nanosecond() != 0 {
		return fmt.Errorf("%s=%q 带小数秒：时刻必须秒级", field, value)
	}
	if parsed.Format(timestampLayout) != value {
		return fmt.Errorf("%s=%q 不是规范写法（秒级 UTC 应写成 %q）", field, value, parsed.Format(timestampLayout))
	}
	return nil
}

// validateAddressable 校验引用是可寻址坐标（`scheme://<位置>`）：
// scheme 非空且形如 `[a-z][a-z0-9+.-]*`，`://` 之后也必须非空。
//
// 只要求「能被定位」，不解析 host / path —— 坐标的语义归各 owner 仓。
func validateAddressable(field, value string) error {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return fmt.Errorf("%s 必填（坐标缺失即拒）", field)
	}
	scheme, rest, ok := strings.Cut(trimmed, "://")
	if !ok {
		return fmt.Errorf("%s=%q 必须是可寻址坐标（scheme://...）", field, value)
	}
	if scheme == "" {
		return fmt.Errorf("%s=%q 的 scheme 为空（`://` 之前必须有 scheme）", field, value)
	}
	if !isScheme(scheme) {
		return fmt.Errorf("%s=%q 的 scheme %q 不合法（只允许小写字母 / 数字 / + / - / .，且以字母开头）", field, value, scheme)
	}
	if rest == "" {
		return fmt.Errorf("%s=%q 的 `://` 之后为空（必须是 scheme://<位置>）", field, value)
	}
	return nil
}

// isScheme 报告 scheme 是否符合 RFC3986 的形状（`[A-Za-z][A-Za-z0-9+.-]*`，本仓只收小写）。
func isScheme(scheme string) bool {
	if scheme == "" {
		return false
	}
	for i := 0; i < len(scheme); i++ {
		c := scheme[i]
		switch {
		case c >= 'a' && c <= 'z':
		case i > 0 && c >= '0' && c <= '9':
		case i > 0 && (c == '+' || c == '-' || c == '.'):
		default:
			return false
		}
	}
	return true
}
