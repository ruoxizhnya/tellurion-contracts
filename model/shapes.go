package model

// shapes.go 定义五个纯形状（设计 §5）。字段一经实现即冻结；确需新字段 ⇒ 升 `v2` 并作废
// 对应版本。每个对象都**不含自己的派生字段**进 canonical（避免自引用），`Validate`
// 复算比对（见 `validate.go`）。

// ModelArtifactRef 是一次模型制品的引用与身份（绑定的策略定义 / 制品本体 / 族类 / 坐标）。
//
// `definition_hash` 与 `artifact_hash` 语义分离（设计 D-2 / §4.0）：前者是被绑定的策略定义
// 身份（strategy 产出），后者是本制品记录的派生身份；两者**不许混同**。制品字节本身由
// `weights_ref` / `code_ref` / `train_data_ref` 三个坐标寻址。
type ModelArtifactRef struct {
	// ArtifactID 是制品记录标识（32 位小写 hex，调用方给定）。
	ArtifactID string `json:"artifact_id"`
	// DefinitionHash 是绑定的策略定义身份（64 位小写 hex）。
	DefinitionHash string `json:"definition_hash"`
	// ArtifactHash 是派生身份（64 位小写 hex），必须等于 `ComputeArtifactHash()`。
	ArtifactHash string `json:"artifact_hash"`
	// ModelFamily 是模型族类（五值闭集）。
	ModelFamily Family `json:"model_family"`
	// CodeRef 是训练 / 推理代码坐标（`scheme://`）。
	CodeRef string `json:"code_ref"`
	// WeightsRef 是权重 / 参数坐标（`scheme://`）。
	WeightsRef string `json:"weights_ref"`
	// Format 是制品格式（非空小写 token；**不得**含 `plugin`）。
	Format string `json:"format"`
	// TrainDataRef 是训练数据快照坐标（引用 data PIT 快照，`scheme://`）。
	TrainDataRef string `json:"train_data_ref"`
	// TrainedAt 是训练时刻（RFC3339 UTC 秒级，`Z` 结尾）。
	TrainedAt string `json:"trained_at"`
	// Extension 是族内扩展（可选；空 / nil 编码为 `{}`）。
	Extension Extension `json:"extension"`
}

// CalibrationRecord 是一次校准（方法 + 确定性参数 + 校准指纹）。
//
// `artifact_hash` 指向被校准的制品（引用的坐标，进 canonical）；`calibration_hash` 是派生
// 指纹（不含自身）。
type CalibrationRecord struct {
	// CalibrationID 是校准记录标识（32 位小写 hex，调用方给定）。
	CalibrationID string `json:"calibration_id"`
	// ArtifactHash 是被校准制品的身份（64 位小写 hex）。
	ArtifactHash string `json:"artifact_hash"`
	// Method 是校准方法（三值闭集）。
	Method CalibrationMethod `json:"method"`
	// Params 是确定性校准参数（字符串键值表；空 / nil 编码为 `{}`）。
	Params Extension `json:"params"`
	// CalibrationHash 是派生指纹（64 位小写 hex），必须等于 `ComputeCalibrationHash()`。
	CalibrationHash string `json:"calibration_hash"`
}

// ServingConfig 是一次上线服务配置（制品 + 校准 + 回退策略 + 确定性 seed）。
//
// `determinism_seed` 必填（无 seed 不得上线）；`fallback_policy_ref` 必须指向一个
// `FallbackPolicy` 的 `policy_id + content_hash`（坐标形状 `model-fallback://<32hex>/<64hex>`）。
type ServingConfig struct {
	// ServingID 是派生身份（64 位小写 hex），必须等于 `ComputeServingID()`。
	ServingID string `json:"serving_id"`
	// ArtifactHash 是上线制品的身份（64 位小写 hex）。
	ArtifactHash string `json:"artifact_hash"`
	// CalibrationID 是采用的校准记录标识（32 位小写 hex）。
	CalibrationID string `json:"calibration_id"`
	// FallbackPolicyRef 是回退策略坐标（`model-fallback://<policy_id>/<content_hash>`）。
	FallbackPolicyRef string `json:"fallback_policy_ref"`
	// DeterminismSeed 是推理确定性 seed（必填；0 是合法的显式 seed）。
	DeterminismSeed int64 `json:"determinism_seed"`
}

// ModelEvaluation 是一条模型评估结论（预注册协议 + 基线 + OOS 指标 + 扣费后增量 + 裁决）。
//
// `baseline_ref` / `protocol_ref` 必填且可寻址：没有预注册协议不得评估（设计 §5.4 规则 1）。
// `net_of_cost_increment` 是相对基线的**扣费后**增量（`passed` 必填、`unavailable` 必须为 null）。
type ModelEvaluation struct {
	// EvalID 是评估记录标识（32 位小写 hex，调用方给定）。
	EvalID string `json:"eval_id"`
	// ArtifactHash 是被评估制品的身份（64 位小写 hex）。
	ArtifactHash string `json:"artifact_hash"`
	// BaselineRef 是基线坐标（`scheme://`）。
	BaselineRef string `json:"baseline_ref"`
	// ProtocolRef 是预注册协议坐标（`scheme://`）。
	ProtocolRef string `json:"protocol_ref"`
	// OOSMetrics 是样本外指标（按 name 升序且不重复；空集写成 `[]`）。
	OOSMetrics []OOSMetric `json:"oos_metrics"`
	// NetOfCostIncrement 是相对基线的扣费后增量（null = 未判定，不折 0）。
	NetOfCostIncrement *float64 `json:"net_of_cost_increment"`
	// Verdict 是四值裁决。
	Verdict Verdict `json:"verdict"`
	// Reason 是裁决理由（`inconclusive` / `unavailable` 必填）。
	Reason string `json:"reason"`
	// ContentHash 是派生指纹（64 位小写 hex），必须等于 `ComputeContentHash()`。
	ContentHash string `json:"content_hash"`
}

// FallbackPolicy 是一份回退策略（三个触发点各自的确定性去向）。
//
// 三个 `on_*` 字段取值见 `FallbackBaseline` / `FallbackReject` /
// `FallbackLastKnownGoodPrefix`；**不得**用「保持当前输出」这类静默降级（设计 D-5），
// 因此空值一律拒绝（「默认基线」= 显式写 `baseline`，不留第二种空串编码）。
type FallbackPolicy struct {
	// PolicyID 是策略记录标识（32 位小写 hex，调用方给定）。
	PolicyID string `json:"policy_id"`
	// OnUnavailable 是模型不可用时的去向。
	OnUnavailable string `json:"on_unavailable"`
	// OnDrift 是校准 / 特征漂移超阈值时的去向。
	OnDrift string `json:"on_drift"`
	// OnRetrainFail 是再训练失败时的去向。
	OnRetrainFail string `json:"on_retrain_fail"`
	// ContentHash 是派生指纹（64 位小写 hex），必须等于 `ComputeContentHash()`。
	ContentHash string `json:"content_hash"`
}
