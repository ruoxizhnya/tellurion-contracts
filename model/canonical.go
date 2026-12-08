package model

// canonical.go 是五个形状的 canonical 编码与派生身份（设计 §6）。
//
// 口径与 `canonical/` 一致（**唯一一份**字节规则，不新造）：
//
//	hash = lower_hex(sha256(domain_tag + "\n" + canonical_bytes))
//
// canonical 字段序 = 结构体声明序，但**排除对象自己的派生字段**（artifact_hash /
// calibration_hash / serving_id / content_hash 不入自身 canonical，避免自引用）。
// 集合 / 映射字段编码前排**副本**：`oos_metrics` 按 name 升序、`extension` / `params`
// 按键名升序 —— 书写顺序不得改变同一份事实的指纹。
//
// 数字 ≤6 位小数（`canonical.Number`）；时间 UTC 秒级、`Z` 结尾；包内零 I/O、零时钟、零存储。

import (
	"fmt"
	"sort"
	"strconv"
	"time"

	"github.com/ruoxizhnya/tellurion-contracts/canonical"
)

// timestampLayout 是时刻的规范写法（RFC3339、UTC、秒级、`Z` 结尾）。
const timestampLayout = time.RFC3339

// parseTimestamp 解析规范时刻（不做规范化，`validateTimestamp` 负责写法判据）。
func parseTimestamp(value string) (time.Time, error) {
	return time.Parse(timestampLayout, value)
}

// ComputeArtifactHash 用内容派生制品身份（域标签 `tellurion.model.artifact/v1`）。
//
// canonical 字段序 = 声明序（**不含** `artifact_hash` 自身）：
// `artifact_id, definition_hash, model_family, code_ref, weights_ref, format,
// train_data_ref, trained_at, extension`；`extension` 按键名升序排副本。
func (r ModelArtifactRef) ComputeArtifactHash() (string, error) {
	fields := make([]canonical.Field, 0, 9)
	for _, part := range []struct{ key, value string }{
		{"artifact_id", r.ArtifactID},
		{"definition_hash", r.DefinitionHash},
		{"model_family", string(r.ModelFamily)},
		{"code_ref", r.CodeRef},
		{"weights_ref", r.WeightsRef},
		{"format", r.Format},
		{"train_data_ref", r.TrainDataRef},
		{"trained_at", r.TrainedAt},
	} {
		encoded, err := canonical.String(part.value)
		if err != nil {
			return "", fmt.Errorf("%s 无法编码：%v", part.key, err)
		}
		fields = append(fields, canonical.Field{Key: part.key, Value: encoded})
	}
	extension, err := canonicalExtension(r.Extension)
	if err != nil {
		return "", err
	}
	fields = append(fields, canonical.Field{Key: "extension", Value: extension})
	return canonical.Hash(artifactDomain, []byte(canonical.Object(fields))), nil
}

// ComputeCalibrationHash 用内容派生校准指纹（域标签 `tellurion.model.calibration/v1`）。
//
// canonical 字段序 = 声明序（**不含** `calibration_hash` 自身）：
// `calibration_id, artifact_hash, method, params`；`params` 按键名升序排副本。
func (c CalibrationRecord) ComputeCalibrationHash() (string, error) {
	fields := make([]canonical.Field, 0, 4)
	for _, part := range []struct{ key, value string }{
		{"calibration_id", c.CalibrationID},
		{"artifact_hash", c.ArtifactHash},
		{"method", string(c.Method)},
	} {
		encoded, err := canonical.String(part.value)
		if err != nil {
			return "", fmt.Errorf("%s 无法编码：%v", part.key, err)
		}
		fields = append(fields, canonical.Field{Key: part.key, Value: encoded})
	}
	params, err := canonicalExtension(c.Params)
	if err != nil {
		return "", err
	}
	fields = append(fields, canonical.Field{Key: "params", Value: params})
	return canonical.Hash(calibrationDomain, []byte(canonical.Object(fields))), nil
}

// ComputeServingID 用内容派生服务身份（域标签 `tellurion.model.serving/v1`）。
//
// canonical 字段序 = 声明序（**不含** `serving_id` 自身）：
// `artifact_hash, calibration_id, fallback_policy_ref, determinism_seed`。
func (s ServingConfig) ComputeServingID() (string, error) {
	fields := make([]canonical.Field, 0, 4)
	for _, part := range []struct{ key, value string }{
		{"artifact_hash", s.ArtifactHash},
		{"calibration_id", s.CalibrationID},
		{"fallback_policy_ref", s.FallbackPolicyRef},
	} {
		encoded, err := canonical.String(part.value)
		if err != nil {
			return "", fmt.Errorf("%s 无法编码：%v", part.key, err)
		}
		fields = append(fields, canonical.Field{Key: part.key, Value: encoded})
	}
	fields = append(fields, canonical.Field{Key: "determinism_seed", Value: strconv.FormatInt(s.DeterminismSeed, 10)})
	return canonical.Hash(servingDomain, []byte(canonical.Object(fields))), nil
}

// ComputeContentHash 用内容派生评估指纹（域标签 `tellurion.model.evaluation/v1`）。
//
// canonical 字段序 = 声明序（**不含** `content_hash` 自身）：
// `eval_id, artifact_hash, baseline_ref, protocol_ref, oos_metrics,
// net_of_cost_increment, verdict, reason`；`oos_metrics` 按 name 升序排副本。
func (e ModelEvaluation) ComputeContentHash() (string, error) {
	fields := make([]canonical.Field, 0, 8)
	for _, part := range []struct{ key, value string }{
		{"eval_id", e.EvalID},
		{"artifact_hash", e.ArtifactHash},
		{"baseline_ref", e.BaselineRef},
		{"protocol_ref", e.ProtocolRef},
	} {
		encoded, err := canonical.String(part.value)
		if err != nil {
			return "", fmt.Errorf("%s 无法编码：%v", part.key, err)
		}
		fields = append(fields, canonical.Field{Key: part.key, Value: encoded})
	}
	metrics, err := canonicalOOSMetrics(e.OOSMetrics)
	if err != nil {
		return "", err
	}
	fields = append(fields, canonical.Field{Key: "oos_metrics", Value: metrics})
	net, err := canonicalOptionalNumber(e.NetOfCostIncrement)
	if err != nil {
		return "", fmt.Errorf("net_of_cost_increment 无法编码：%v", err)
	}
	fields = append(fields, canonical.Field{Key: "net_of_cost_increment", Value: net})
	verdict, err := canonical.String(string(e.Verdict))
	if err != nil {
		return "", fmt.Errorf("verdict 无法编码：%v", err)
	}
	fields = append(fields, canonical.Field{Key: "verdict", Value: verdict})
	reason, err := canonical.String(e.Reason)
	if err != nil {
		return "", fmt.Errorf("reason 无法编码：%v", err)
	}
	fields = append(fields, canonical.Field{Key: "reason", Value: reason})
	return canonical.Hash(evaluationDomain, []byte(canonical.Object(fields))), nil
}

// ComputeContentHash 用内容派生回退策略指纹（域标签 `tellurion.model.fallback/v1`）。
//
// canonical 字段序 = 声明序（**不含** `content_hash` 自身）：
// `policy_id, on_unavailable, on_drift, on_retrain_fail`。
func (p FallbackPolicy) ComputeContentHash() (string, error) {
	fields := make([]canonical.Field, 0, 4)
	for _, part := range []struct{ key, value string }{
		{"policy_id", p.PolicyID},
		{"on_unavailable", p.OnUnavailable},
		{"on_drift", p.OnDrift},
		{"on_retrain_fail", p.OnRetrainFail},
	} {
		encoded, err := canonical.String(part.value)
		if err != nil {
			return "", fmt.Errorf("%s 无法编码：%v", part.key, err)
		}
		fields = append(fields, canonical.Field{Key: part.key, Value: encoded})
	}
	return canonical.Hash(fallbackDomain, []byte(canonical.Object(fields))), nil
}

// canonicalExtension 编码扩展 / 参数表：按键名升序排副本，值按 canonical 字符串。
func canonicalExtension(ext Extension) (string, error) {
	keys := make([]string, 0, len(ext))
	for key := range ext {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	fields := make([]canonical.Field, 0, len(keys))
	for _, key := range keys {
		encoded, err := canonical.String(ext[key])
		if err != nil {
			return "", fmt.Errorf("键 %s 的值无法编码：%v", key, err)
		}
		fields = append(fields, canonical.Field{Key: key, Value: encoded})
	}
	return canonical.Object(fields), nil
}

// canonicalOOSMetrics 编码 OOS 指标数组：按 name 升序排副本（书写顺序不改变指纹）。
func canonicalOOSMetrics(metrics []OOSMetric) (string, error) {
	sorted := make([]OOSMetric, len(metrics))
	copy(sorted, metrics)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Name < sorted[j].Name })
	objects := make([]string, len(sorted))
	for i, metric := range sorted {
		name, err := canonical.String(metric.Name)
		if err != nil {
			return "", fmt.Errorf("oos_metrics[%d].name 无法编码：%v", i, err)
		}
		value, err := canonical.Number(metric.Value)
		if err != nil {
			return "", fmt.Errorf("oos_metrics[name=%s].value 无法编码：%v", metric.Name, err)
		}
		objects[i] = canonical.Object([]canonical.Field{
			{Key: "name", Value: name},
			{Key: "value", Value: value},
		})
	}
	return canonical.ObjectArray(objects), nil
}

// canonicalOptionalNumber 编码可空数值：`nil` 写 JSON `null`（缺输入是显式事实）。
func canonicalOptionalNumber(value *float64) (string, error) {
	if value == nil {
		return "null", nil
	}
	return canonical.Number(*value)
}
