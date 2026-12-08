// Package model 是可选模型与 challenger 的**纯形状**（V3 M4 T1）。
//
// 本包只回答五个形状问题（设计 `v3-0-m4-implementation-design.md` §5 / §6）：
//
//  1. **模型制品长什么样**：`ModelArtifactRef`（绑定的定义身份 / 制品身份 / 族类 /
//     代码与权重坐标 / 训练数据快照 / 格式 / 训练时刻 / 族内扩展）；
//  2. **校准长什么样**：`CalibrationRecord`（方法闭集 + 确定性参数 + 校准指纹）；
//  3. **服务配置长什么样**：`ServingConfig`（制品 + 校准 + 回退策略坐标 + 确定性 seed）；
//  4. **评估结论长什么样**：`ModelEvaluation`（预注册协议 / 基线 / OOS 指标 /
//     扣费后增量 / 四值裁决）；
//  5. **回退策略长什么样**：`FallbackPolicy`（三个触发点各自指向确定性基线 / 拒绝 /
//     带版本锚的最近良好版本）。
//
// **本包不做训练、不做推理、不做评估、不读库、不读时钟、不持状态**（ADR-053 /
// ADR-0004）：制品字节与权重的存储归 strategy、预注册与计数归 orchestration、
// 扣费后增量与漂移报告归 analytics、确定性基线与推理宿主归 core。契约层只冻结
// 形状 + `Validate` + canonical；一处状态都存不住，也就不可能替 owner 决定
// 「该不该上线 / 该不该回退」。
//
// canonical 字节规则只有一份，住在 `canonical/`；本包只决定字段序与域标签：
//
//	artifact_hash    = lower_hex(sha256("tellurion.model.artifact/v1"    + "\n" + canonical))
//	calibration_hash = lower_hex(sha256("tellurion.model.calibration/v1" + "\n" + canonical))
//	serving_id       = lower_hex(sha256("tellurion.model.serving/v1"     + "\n" + canonical))
//	content_hash     = lower_hex(sha256("tellurion.model.evaluation/v1"  + "\n" + canonical))
//	content_hash     = lower_hex(sha256("tellurion.model.fallback/v1"    + "\n" + canonical))
//
// canonical 字段序 = 结构体声明序（每个对象**都不含自己的派生字段**，避免自引用）；
// 集合 / 映射字段（`oos_metrics` / `extension` / `params`）编码前先排**副本** ——
// 书写顺序不得改变同一份事实的指纹。**不预造族内字段**：GBDT 的树 / 权重、
// 生成式的抽取器、路由的隐私参数等一律留在 `extension`（严格解码由族内代码负责）。
package model

// 域标签（逐字节冻结：换标签 = 换 hash 语义）。owner 见设计 §6：
// artifact / calibration / serving / fallback 归 strategy，evaluation 归 orchestration。
const (
	artifactDomain    = "tellurion.model.artifact/v1"
	calibrationDomain = "tellurion.model.calibration/v1"
	servingDomain     = "tellurion.model.serving/v1"
	evaluationDomain  = "tellurion.model.evaluation/v1"
	fallbackDomain    = "tellurion.model.fallback/v1"
)

// fallbackPolicyRefScheme 是 `ServingConfig.fallback_policy_ref` 的坐标 scheme。
const fallbackPolicyRefScheme = "model-fallback"

// Family 是模型族类（`string` 底层，五值闭集）。
//
// 五值就是设计 §1.1 的四个工作族 + challenger 路由；新增一个族 = 改设计 + 改这张表 +
// 改族内解码，不是「顺手加个字符串」。零值 `""` 不是合法族类（`Valid` 返回 false）。
type Family string

const (
	// FamilyGBDT 是梯度提升树（逐项进入，标签 / 训练 / 校准 / 制品 / 回退完整）。
	FamilyGBDT Family = "gbdt"
	// FamilyDL 是深度学习（同上）。
	FamilyDL Family = "dl"
	// FamilyGenerativeFeature 是生成式特征（PIT 隔离复用既有 PIT）。
	FamilyGenerativeFeature Family = "generative_feature"
	// FamilyRouter 是离散路由 / challenger。
	FamilyRouter Family = "router"
	// FamilyDistilled 是蒸馏产物（仅以成本 / 隐私 / 延迟 / 稳定性收益立项）。
	FamilyDistilled Family = "distilled"
)

// familyNames 把五族渲染成点名串（错误信息里点全）。
func familyNames() string {
	return "gbdt / dl / generative_feature / router / distilled"
}

// Valid 报告族类是否在五值闭集内（零值 `""` → false）。
func (f Family) Valid() bool {
	switch f {
	case FamilyGBDT, FamilyDL, FamilyGenerativeFeature, FamilyRouter, FamilyDistilled:
		return true
	default:
		return false
	}
}

// CalibrationMethod 是校准方法（`string` 底层，三值闭集）。
type CalibrationMethod string

const (
	// CalibrationMethodPlatt 是 Platt 缩放（sigmoid 拟合）。
	CalibrationMethodPlatt CalibrationMethod = "platt"
	// CalibrationMethodIsotonic 是等渗回归。
	CalibrationMethodIsotonic CalibrationMethod = "isotonic"
	// CalibrationMethodNone 是显式「不校准」（不是缺失：无校准也是一次声明）。
	CalibrationMethodNone CalibrationMethod = "none"
)

// calibrationMethodNames 把三值渲染成点名串。
func calibrationMethodNames() string {
	return "platt / isotonic / none"
}

// Valid 报告校准方法是否在三值闭集内（零值 `""` → false）。
func (m CalibrationMethod) Valid() bool {
	switch m {
	case CalibrationMethodPlatt, CalibrationMethodIsotonic, CalibrationMethodNone:
		return true
	default:
		return false
	}
}

// Verdict 是模型评估的结论（`string` 底层，四值闭集）。
//
// 四值互斥：`failed` 是合法结论（不是缺证据），`inconclusive` 不得折成 `failed` 或
// `absent`，`unavailable` 不得带任何数值（设计 §5.4 / §8.2）。
type Verdict string

const (
	// VerdictPassed 是「通过」：必须带相对基线的扣费后增量与非空 OOS 指标。
	VerdictPassed Verdict = "passed"
	// VerdictFailed 是「未通过」：合法结论，不是缺证据。
	VerdictFailed Verdict = "failed"
	// VerdictInconclusive 是「无法判定」：必须写 reason，不得折成 failed / absent。
	VerdictInconclusive Verdict = "inconclusive"
	// VerdictUnavailable 是「输入读不到」：不得带任何数值（不得折成 failed）。
	VerdictUnavailable Verdict = "unavailable"
)

// verdictNames 把四值渲染成点名串。
func verdictNames() string {
	return "passed / failed / inconclusive / unavailable"
}

// Valid 报告裁决是否在四值闭集内（零值 `""` → false）。
func (v Verdict) Valid() bool {
	switch v {
	case VerdictPassed, VerdictFailed, VerdictInconclusive, VerdictUnavailable:
		return true
	default:
		return false
	}
}

// 回退动作（设计 §5.5）：三个 `on_*` 字段的取值口径。
//
//   - `FallbackBaseline`：回确定性基线（**唯一推荐默认**）；
//   - `FallbackReject`：直接拒绝（fail-closed）；
//   - `FallbackLastKnownGoodPrefix + <64 位 artifact_hash>`：回到带版本锚的最近良好版本。
//
// 取值必须是这三者之一，**不得**用「保持当前输出」这类静默降级（设计 D-5）。
const (
	// FallbackBaseline 表示回确定性基线。
	FallbackBaseline = "baseline"
	// FallbackReject 表示拒绝（不产出）。
	FallbackReject = "reject"
	// FallbackLastKnownGoodPrefix 是「最近良好版本」前缀，其后必须紧跟一个 64 位小写 hex
	// 制品身份（版本锚；`last_known_good` 不得无锚）。
	FallbackLastKnownGoodPrefix = "last_known_good:"
)

// OOSMetric 是一个样本外指标点（`name` + `value`）。
//
// 只有存在时才带值：`unavailable` 的评估不得带任何 `oos_metrics`（整段为空数组），
// 缺输入不得用 0 顶替（与 monitor 的 `MetricPair` 同口径，但这里没有「预期侧」——
// 相对基线的比较由 analytics 的扣费后增量报告承担）。
type OOSMetric struct {
	// Name 是指标名（非空，只含小写字母 / 数字 / 下划线）。
	Name string `json:"name"`
	// Value 是指标取值（≤6 位小数的有限数）。
	Value float64 `json:"value"`
}

// Extension 是族内扩展（严格的字符串键值表；键只允许 `[a-z0-9_]`）。
//
// 复杂族内参数由族代码自行 JSON 编码成字符串塞进来 —— 契约层不预造族内字段，
// 也不让扩展把 canonical 变成「随结构体猜的字节」。
type Extension map[string]string
