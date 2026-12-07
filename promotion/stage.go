// Package promotion 是策略晋级阶梯的**纯形状**（V3 M2 T1a，`v0.27.0`）。
//
// 本包只回答三个形状问题（设计 `v3-0-m2-implementation-design.md` §3.2）：
//
//  1. **阶梯有几级、顺序是什么**：8 级固定序（`Stages()` / `Rank()` / `Next()` / `Prev()`）；
//     只允许相邻前进一步/回退一步，跳级与多级回退无从表达。
//  2. **一条迁移行长什么样**：`Transition`（from / to / actor / reason / 证据坐标 / 时刻）。
//  3. **迁移行的内容指纹怎么算**：域标签 `tellurion.promotion.transition/v1` + canonical。
//
// **本包刻意不实现准入（门禁）**：哪一级需要哪些证据、谁有权批准、回退要不要审计，
// 全部归 orchestration 的迁移账本（T3）。在这里实现准入 = 把业务规则搬进契约仓，
// 也让「契约能过 ⟹ 可晋级」这个假判据成立。`Validate` 只判形状自洽，
// **不**判 `from → to` 是否被许可 —— 相邻性由 `Next` / `Prev` 表达给调用方用。
//
// 本包零 I/O、零时钟、零存储（ADR-0004）：`DecidedAt` 由调用方给，包不读时钟。

package promotion

// LadderVersion 是阶梯口径的版本标识，固定写进迁移账本的主键
// `(definition_hash, ladder_version)`。
//
// 换阶梯（加级、改序、改语义）= 新版本号 + 新账本行；不得就地改这个字面量，
// 否则历史迁移行会与新的阶梯语义对不上。
const LadderVersion = "promotion-ladder/v1"

// Stage 是策略晋级阶段（8 级闭集，`string` 底层）。
type Stage string

const (
	// StageDraft：草稿（还没进入研究协议）。
	StageDraft Stage = "draft"
	// StageResearchReady：研究就绪（定义 + 冻结协议 + 快照/Universe/Label 引用齐全）。
	StageResearchReady Stage = "research_ready"
	// StageEventValidated：事件口径已验证（装配层同版本 + 进程内双入口一致）。
	StageEventValidated Stage = "event_validated"
	// StageIndependentlyChallenged：已被独立挑战（投资/技术两条复核链均有结论）。
	StageIndependentlyChallenged Stage = "independently_challenged"
	// StageShadow：影子对照（与基线同窗对照完成）。
	StageShadow Stage = "shadow"
	// StageForwardPaper：前瞻 Paper（已注册 FP spec 并按日循环）。
	StageForwardPaper Stage = "forward_paper"
	// StageChampionCandidate：冠军候选（FP 完成或按预注册条件停止 + 样本外结论通过）。
	StageChampionCandidate Stage = "champion_candidate"
	// StageFrozenChampion：冻结冠军（终态，只能由孤儿候选进入，见 orchestration T3）。
	StageFrozenChampion Stage = "frozen_champion"
)

// stageOrder 是 8 级的固定顺序（阶梯本身，不排序）。
var stageOrder = []Stage{
	StageDraft,
	StageResearchReady,
	StageEventValidated,
	StageIndependentlyChallenged,
	StageShadow,
	StageForwardPaper,
	StageChampionCandidate,
	StageFrozenChampion,
}

// Stages 返回 8 级固定顺序的**拷贝**（改副本不会污染本包的阶梯）。
func Stages() []Stage {
	out := make([]Stage, len(stageOrder))
	copy(out, stageOrder)
	return out
}

// Valid 报告阶段是否在 8 级闭集内（零值 `""` → false）。
func (s Stage) Valid() bool {
	return s.Rank() >= 0
}

// Rank 返回阶段在阶梯上的序号（`draft` = 0 … `frozen_champion` = 7）；非法返回 -1。
func (s Stage) Rank() int {
	for i, stage := range stageOrder {
		if s == stage {
			return i
		}
	}
	return -1
}

// Next 返回相邻的下一级；已是终态或阶段非法时返回 `("", false)`。
//
// 只走一步：跳级不在类型能表达的范围里，调用方要跨级必须自己说明理由，
// 而不是让本函数替它跨。
func Next(s Stage) (Stage, bool) {
	rank := s.Rank()
	if rank < 0 || rank+1 >= len(stageOrder) {
		return "", false
	}
	return stageOrder[rank+1], true
}

// Prev 返回相邻的上一级；已是最初一级或阶段非法时返回 `("", false)`。
func Prev(s Stage) (Stage, bool) {
	rank := s.Rank()
	if rank <= 0 {
		return "", false
	}
	return stageOrder[rank-1], true
}
