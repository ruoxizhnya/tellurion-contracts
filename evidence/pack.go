package evidence

// 证据包读面的三态（2026-12-01，B2）。
//
// 读面要同时区分三种**真实情形**，三者不能共用一个形状：
//   - `present`：账本里有这类证据，且坐标与指纹都读得出来；
//   - `absent`：查询成功，但账本里确实没有这类证据（一个可观测事实）；
//   - `unavailable`：账本里有 / 可能有，但这次读不到（连不上、行存在但坐标残缺）。
//
// 为什么不允许「200 + 空数组」表示「没有」：空数组同时可以解释成「没证据」
// 「读不到」「读面忘了查」，调用方无法据此决定是补做、重试还是拒晋级。
// 因此包里**每一类都必须带上自己的状态**，`Pack.Validate` 也拒绝空 items。
//
// 注意：本包只定形状与判定，不决定 HTTP 状态码。口径是「有任何一类
// `unavailable` ⇒ 整个请求 503 并逐类说明读不到什么」，由读面（orchestration）
// 与消费方（core，B3）各自落实——契约不能收 HTTP 语义，但把三态钉死在这里，
// 谁把 `unavailable` 降级成 200 或把 `absent` 渲染成 `unavailable` 都会在本层被挡住。

import (
	"fmt"
	"strings"
)

// Status 是一类证据的读取结论。
type Status string

const (
	// StatusPresent：读到了（ref + hash 必须齐全）。
	StatusPresent Status = "present"
	// StatusAbsent：查到了、没有（必须有 reason 说明「为什么算没有」）。
	StatusAbsent Status = "absent"
	// StatusUnavailable：读不到（必须有 reason 说明读不到什么）。
	StatusUnavailable Status = "unavailable"
)

// Valid 报告状态是否在三值之内（零值 `""` → false）。
func (s Status) Valid() bool {
	return s == StatusPresent || s == StatusAbsent || s == StatusUnavailable
}

// Class 是证据类别（冻结词表；`v0.27.0` 起 8 值闭集）。
//
// 8 个值分两层，**不得混用**（V3 M2 T1a）：
//
//   - **run 级四类**（E-V43-1 原口径）：`strategy_identity` / `shadow_comparison` /
//     `oos_conclusion` / `v1_elements` —— `Pack` 只收这四类；
//   - **bundle 类目**：上述前三类 + `batch_event_diff` / `investment_validation` /
//     `technical_validation` / `trial_counts` —— `Bundle` 收且只收这 7 类
//     （见 `BundleClasses()`；`v1_elements` 不进策略级聚合）。
//
// 后四个类目是 bundle 专有：run 级 `Pack.Validate` 收到它们**必须报错并点名**，
// 否则「run 级证据包」会被悄悄放宽成「策略级聚合」，既有的 run 包语义随之作废。
type Class string

const (
	// ClassStrategyIdentity：策略身份（core 的 run_provenance）。
	ClassStrategyIdentity Class = "strategy_identity"
	// ClassShadowComparison：影子对照结论（账本 kind=shadow_comparison）。
	ClassShadowComparison Class = "shadow_comparison"
	// ClassOOSConclusion：样本外结论（账本 kind=oos；类名与 kind 名不同是历史口径）。
	ClassOOSConclusion Class = "oos_conclusion"
	// ClassV1Elements：V1 五要素（文件报告；run 级专用，不进 bundle）。
	ClassV1Elements Class = "v1_elements"
	// ClassBatchEventDiff：Batch/Event 差异归因结论（analytics 产出，bundle 专有）。
	ClassBatchEventDiff Class = "batch_event_diff"
	// ClassInvestmentValidation：投资验证报告（analytics 产出，bundle 专有）。
	ClassInvestmentValidation Class = "investment_validation"
	// ClassTechnicalValidation：技术验证报告（analytics 产出，bundle 专有）。
	ClassTechnicalValidation Class = "technical_validation"
	// ClassTrialCounts：试验/修订计数快照（orchestration 产出，bundle 专有）。
	ClassTrialCounts Class = "trial_counts"
)

// Valid 报告类别是否在冻结词表内（8 值；零值 `""` → false）。
//
// 注意：`Valid()` 收 8 值，但「哪一层收哪些类」由 `Pack.Validate` 与
// `Bundle.Validate` 分别判定 —— 词表合法 ≠ 这一层收它。
func (c Class) Valid() bool {
	switch c {
	case ClassStrategyIdentity, ClassShadowComparison, ClassOOSConclusion, ClassV1Elements:
		return true
	case ClassBatchEventDiff, ClassInvestmentValidation, ClassTechnicalValidation, ClassTrialCounts:
		return true
	default:
		return false
	}
}

// PackItem 是证据包里的一类证据及其读取结论。
//
// 字段按状态互斥：
//   - `present`：`ref`（`scheme://...`）与 `hash` 必填，`reason` 必须为空；
//   - `absent` / `unavailable`：`ref` / `hash` **必须为空**（半读的坐标不是坐标），
//     `reason` 必填。
//
// B4（2026-12-01）起 `present` 还要带上**结论本体**（`shadow` / `oos`）：
// 只有坐标的证据喂不动闸门 —— `ref` 说「报告在哪」，结论才说「做完没有、几条没过、
// 通过没有、是哪一版策略」。校验见 `ValidateConclusion`。
type PackItem struct {
	Class  Class  `json:"class"`
	Status Status `json:"status"`
	Ref    string `json:"ref,omitempty"`
	Hash   string `json:"hash,omitempty"`
	Reason string `json:"reason,omitempty"`
	// Shadow 仅 `class=shadow_comparison` 且 `status=present` 时出现。
	Shadow *ShadowComparisonPayload `json:"shadow,omitempty"`
	// OOS 仅 `class=oos_conclusion` 且 `status=present` 时出现。
	OOS *OOSPayload `json:"oos,omitempty"`
}

// Validate 校验单类证据的三态自洽（状态与字段互斥）。
func (i PackItem) Validate() error {
	if !i.Class.Valid() {
		return fmt.Errorf("class %q 不在冻结词表内（strategy_identity / shadow_comparison / oos_conclusion / v1_elements / batch_event_diff / investment_validation / technical_validation / trial_counts）", i.Class)
	}
	if !i.Status.Valid() {
		return fmt.Errorf("class %s 的 status %q 不在三态内（present / absent / unavailable）", i.Class, i.Status)
	}
	ref := strings.TrimSpace(i.Ref)
	hash := strings.TrimSpace(i.Hash)
	reason := strings.TrimSpace(i.Reason)
	switch i.Status {
	case StatusPresent:
		if ref == "" || hash == "" {
			return fmt.Errorf("class %s 报 present 必须同时给出 ref 与 hash（只有坐标没有指纹不算读到了）", i.Class)
		}
		if !strings.Contains(ref, "://") {
			return fmt.Errorf("class %s 的 ref 必须是可寻址坐标（scheme://...），得到 %q", i.Class, i.Ref)
		}
		if reason != "" {
			return fmt.Errorf("class %s 报 present 时不得带 reason %q（状态与理由互斥，否则三态会互相污染）", i.Class, i.Reason)
		}
	case StatusAbsent:
		if ref != "" || hash != "" {
			return fmt.Errorf("class %s 报 absent 却带 ref/hash（没有证据就不得给出坐标，否则会被当成 present 读）", i.Class)
		}
		if reason == "" {
			return fmt.Errorf("class %s 报 absent 必须写明 reason（为什么判定为「确实没有」）", i.Class)
		}
	case StatusUnavailable:
		if ref != "" || hash != "" {
			return fmt.Errorf("class %s 报 unavailable 却带 ref/hash（半读到的坐标不得冒充证据）", i.Class)
		}
		if reason == "" {
			return fmt.Errorf("class %s 报 unavailable 必须写明 reason（读不到什么）", i.Class)
		}
	}
	if i.Shadow != nil && i.OOS != nil {
		return fmt.Errorf("class %s 同时带了 shadow 与 oos 结论（一条证据只能是一类，混装会让人挑着信）", i.Class)
	}
	if i.Status != StatusPresent && (i.Shadow != nil || i.OOS != nil) {
		return fmt.Errorf("class %s 报 %s 却带结论本体（没有证据就不得给出结论）", i.Class, i.Status)
	}
	return nil
}

// ValidateConclusion 校验 `present` 条目携带的结论本体（`runID` = 证据主体 run）。
//
// 规则（B4）：
//   - `present` 的 `shadow_comparison` / `oos_conclusion` **必须**带对应结论，
//     且结论过各自的 `Validate(runID)`；缺一项即报错并点名（不留给消费方补默认值）；
//   - 结论里的 `report_ref` / `report_hash` 必须与条目的 `ref` / `hash` 一致：
//     坐标与结论各说各的报告，等于「用 A 的结论配 B 的坐标」；
//   - 其余类别（`strategy_identity` / `v1_elements`）与其余状态不得带结论。
func (i PackItem) ValidateConclusion(runID string) error {
	if i.Status != StatusPresent {
		if i.Shadow != nil || i.OOS != nil {
			return fmt.Errorf("class %s 报 %s 却带结论本体", i.Class, i.Status)
		}
		return nil
	}
	switch i.Class {
	case ClassShadowComparison:
		if i.Shadow == nil {
			return fmt.Errorf("class %s 报 present 必须携带 shadow 结论（只有坐标不是结论）", i.Class)
		}
		if err := i.Shadow.Validate(runID); err != nil {
			return fmt.Errorf("shadow 结论不完整：%v", err)
		}
		if i.Shadow.ReportRef != i.Ref || i.Shadow.ReportHash != i.Hash {
			return fmt.Errorf("shadow 结论的报告坐标与该条目的 ref/hash 不一致（ref=%q hash=%q）", i.Ref, i.Hash)
		}
	case ClassOOSConclusion:
		if i.OOS == nil {
			return fmt.Errorf("class %s 报 present 必须携带 oos 结论（只有坐标不是结论）", i.Class)
		}
		if err := i.OOS.Validate(runID); err != nil {
			return fmt.Errorf("oos 结论不完整：%v", err)
		}
		if i.OOS.ReportRef != i.Ref || i.OOS.ReportHash != i.Hash {
			return fmt.Errorf("oos 结论的报告坐标与该条目的 ref/hash 不一致（ref=%q hash=%q）", i.Ref, i.Hash)
		}
	default:
		if i.Shadow != nil || i.OOS != nil {
			return fmt.Errorf("class %s 不得携带 shadow/oos 结论本体", i.Class)
		}
	}
	return nil
}

// Pack 是证据包读面的响应体：一次读取的**逐类**结论。
//
// `items` 必须非空：空 items 正是「200 + 空数组表示没有」那个要排除的形状。
// 包不强制覆盖全部四类——读面分阶段接线（B2 只有账本拥有的两类），覆盖哪些类
// 由生产者决定并在 `reason` / 文档里写清；但**列出的每一类都必须带状态**。
type Pack struct {
	RunID string     `json:"run_id"`
	Items []PackItem `json:"items"`
}

// Validate 校验证据包：主体非空、items 非空、类别不重复、每类三态自洽。
//
// **兼容约束（`v0.27.0`）**：`Pack` 是 **run 级**读面，只接受原四类。bundle 专有类
// （`batch_event_diff` / `investment_validation` / `technical_validation` /
// `trial_counts`）即使词表合法，也必须在这里被点名拒绝 —— 策略级聚合走 `Bundle`。
func (p Pack) Validate() error {
	if strings.TrimSpace(p.RunID) == "" {
		return fmt.Errorf("run_id 必填（证据包必须指明是谁的证据）")
	}
	if len(p.Items) == 0 {
		return fmt.Errorf("items 不得为空：没有证据也要逐类给出 absent，空数组无法区分「没有」与「读不到」")
	}
	seen := make(map[Class]bool, len(p.Items))
	for _, item := range p.Items {
		if isBundleOnlyClass(item.Class) {
			return fmt.Errorf("class %s 是 bundle 专有类目，run 级证据包 Pack 只接受原四类（strategy_identity / shadow_comparison / oos_conclusion / v1_elements），策略级聚合请用 Bundle", item.Class)
		}
		if seen[item.Class] {
			return fmt.Errorf("class %s 重复出现（同一类只能有一个结论，两条会让人挑着信）", item.Class)
		}
		seen[item.Class] = true
		if err := item.Validate(); err != nil {
			return err
		}
		if err := item.ValidateConclusion(p.RunID); err != nil {
			return err
		}
	}
	return nil
}
