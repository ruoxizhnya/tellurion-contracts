package model

// validate.go 是五个形状的机械判据（设计 §5 / §6）。每条都**逐项点名**，不存在
// 「默认允许」；错误文本里说清「缺什么 / 该是什么」，让审计只读错误就能定位。
//
// 本文件只判形状与自洽：制品该不该上线、评估该不该晋级、回退该不该发生，都归各 owner
// （strategy / orchestration / analytics / core）。契约层不持状态、不读时钟、不读库。

import (
	"fmt"
	"strings"

	"github.com/ruoxizhnya/tellurion-contracts/canonical"
)

// Validate 校验一份制品引用：身份 → 定义绑定 → 族类 → 三个坐标 → 格式 → 训练时刻 →
// 扩展键 → 制品身份复算。
func (r ModelArtifactRef) Validate() error {
	if err := validateLowerHex("artifact_id", r.ArtifactID, 32); err != nil {
		return err
	}
	if err := validateLowerHex("definition_hash", r.DefinitionHash, 64); err != nil {
		return err
	}
	if !r.ModelFamily.Valid() {
		return fmt.Errorf("model_family %q 不在五族内（%s）", r.ModelFamily, familyNames())
	}
	if err := validateAddressable("code_ref", r.CodeRef); err != nil {
		return err
	}
	if err := validateAddressable("weights_ref", r.WeightsRef); err != nil {
		return err
	}
	if err := validateFormat("format", r.Format); err != nil {
		return err
	}
	if err := validateAddressable("train_data_ref", r.TrainDataRef); err != nil {
		return err
	}
	if err := validateTimestamp("trained_at", r.TrainedAt); err != nil {
		return err
	}
	if err := validateExtension("extension", r.Extension); err != nil {
		return err
	}

	if err := validateLowerHex("artifact_hash", r.ArtifactHash, 64); err != nil {
		return err
	}
	want, err := r.ComputeArtifactHash()
	if err != nil {
		return fmt.Errorf("artifact_hash 无法复算：%v", err)
	}
	if r.ArtifactHash != want {
		return fmt.Errorf("artifact_hash=%q 与复算值 %q 不一致（制品身份必须由内容派生，不得自报）", r.ArtifactHash, want)
	}
	return nil
}

// Validate 校验一份校准记录：身份 → 被校准制品 → 方法 → 参数键 → 校准指纹复算。
func (c CalibrationRecord) Validate() error {
	if err := validateLowerHex("calibration_id", c.CalibrationID, 32); err != nil {
		return err
	}
	if err := validateLowerHex("artifact_hash", c.ArtifactHash, 64); err != nil {
		return err
	}
	if !c.Method.Valid() {
		return fmt.Errorf("method %q 不在三值内（%s）", c.Method, calibrationMethodNames())
	}
	if err := validateExtension("params", c.Params); err != nil {
		return err
	}

	if err := validateLowerHex("calibration_hash", c.CalibrationHash, 64); err != nil {
		return err
	}
	want, err := c.ComputeCalibrationHash()
	if err != nil {
		return fmt.Errorf("calibration_hash 无法复算：%v", err)
	}
	if c.CalibrationHash != want {
		return fmt.Errorf("calibration_hash=%q 与复算值 %q 不一致（校准指纹必须由内容派生，不得自报）", c.CalibrationHash, want)
	}
	return nil
}

// Validate 校验一份服务配置：制品 → 校准 → 回退策略坐标 → 服务身份复算。
//
// `determinism_seed` 没有显式判据：它是 int64 必填字段，0 也是合法的显式 seed
// （「无 seed 不得上线」由调用方在构造期保证，形状层面无法区分「没填」与「填 0」）。
func (s ServingConfig) Validate() error {
	if err := validateLowerHex("artifact_hash", s.ArtifactHash, 64); err != nil {
		return err
	}
	if err := validateLowerHex("calibration_id", s.CalibrationID, 32); err != nil {
		return err
	}
	if err := validateFallbackPolicyRef("fallback_policy_ref", s.FallbackPolicyRef); err != nil {
		return err
	}

	if err := validateLowerHex("serving_id", s.ServingID, 64); err != nil {
		return err
	}
	want, err := s.ComputeServingID()
	if err != nil {
		return fmt.Errorf("serving_id 无法复算：%v", err)
	}
	if s.ServingID != want {
		return fmt.Errorf("serving_id=%q 与复算值 %q 不一致（服务身份必须由内容派生，不得自报）", s.ServingID, want)
	}
	return nil
}

// Validate 校验一条评估结论：身份 → 制品 → 预注册协议 / 基线 → OOS 指标 → 裁决与数值耦合 →
// 理由 → 评估指纹复算。
func (e ModelEvaluation) Validate() error {
	if err := validateLowerHex("eval_id", e.EvalID, 32); err != nil {
		return err
	}
	if err := validateLowerHex("artifact_hash", e.ArtifactHash, 64); err != nil {
		return err
	}
	if err := validateAddressable("baseline_ref", e.BaselineRef); err != nil {
		return err
	}
	if err := validateAddressable("protocol_ref", e.ProtocolRef); err != nil {
		return err
	}
	if e.OOSMetrics == nil {
		return fmt.Errorf("oos_metrics 必须写成空数组 []（nil 在 wire 上是 null，对端会把「空」读成「没上报」）")
	}
	seen := make(map[string]bool, len(e.OOSMetrics))
	for i, metric := range e.OOSMetrics {
		if !isMetricName(metric.Name) {
			return fmt.Errorf("oos_metrics[%d].name=%q 必须非空、且只含小写字母 / 数字 / 下划线", i, metric.Name)
		}
		if i > 0 && e.OOSMetrics[i-1].Name >= metric.Name {
			return fmt.Errorf("oos_metrics 必须按 name 升序且不重复：第 %d 条 %q 不小于第 %d 条 %q",
				i-1, e.OOSMetrics[i-1].Name, i, metric.Name)
		}
		if seen[metric.Name] {
			return fmt.Errorf("oos_metrics[%d].name=%q 重复（同一指标只能有一条）", i, metric.Name)
		}
		seen[metric.Name] = true
		if err := validateNumber(fmt.Sprintf("oos_metrics[name=%s].value", metric.Name), metric.Value); err != nil {
			return err
		}
	}

	if !e.Verdict.Valid() {
		return fmt.Errorf("verdict %q 不在四值内（%s）", e.Verdict, verdictNames())
	}

	if e.NetOfCostIncrement != nil {
		if err := validateNumber("net_of_cost_increment", *e.NetOfCostIncrement); err != nil {
			return err
		}
	}

	reason := strings.TrimSpace(e.Reason)
	switch e.Verdict {
	case VerdictPassed:
		if e.NetOfCostIncrement == nil {
			return fmt.Errorf("verdict=passed 时 net_of_cost_increment 必填（通过必须有相对基线的扣费后增量）")
		}
		if len(e.OOSMetrics) == 0 {
			return fmt.Errorf("verdict=passed 时 oos_metrics 至少需要 1 条（通过必须有样本外指标支撑）")
		}
		if reason == "" {
			return fmt.Errorf("verdict=passed 时 reason 必填（通过也要写下依据，否则审计只看到「它过了」）")
		}
	case VerdictUnavailable:
		if reason == "" {
			return fmt.Errorf("verdict=unavailable 时 reason 必填（读不到必须说明为什么，不得折成 failed）")
		}
		if e.NetOfCostIncrement != nil {
			return fmt.Errorf("verdict=unavailable 时 net_of_cost_increment 必须为 null（读不到不得带任何数值）")
		}
		if len(e.OOSMetrics) != 0 {
			return fmt.Errorf("verdict=unavailable 时 oos_metrics 必须为空（读不到不得带任何数值）")
		}
	case VerdictInconclusive:
		if reason == "" {
			return fmt.Errorf("verdict=inconclusive 时 reason 必填（无法判定必须写清缺什么，不得折成 failed / absent）")
		}
	}

	if err := validateLowerHex("content_hash", e.ContentHash, 64); err != nil {
		return err
	}
	want, err := e.ComputeContentHash()
	if err != nil {
		return fmt.Errorf("content_hash 无法复算：%v", err)
	}
	if e.ContentHash != want {
		return fmt.Errorf("content_hash=%q 与复算值 %q 不一致（评估指纹必须由内容派生，不得自报）", e.ContentHash, want)
	}
	return nil
}

// Validate 校验一份回退策略：身份 → 三个触发点去向 → 回退指纹复算。
func (p FallbackPolicy) Validate() error {
	if err := validateLowerHex("policy_id", p.PolicyID, 32); err != nil {
		return err
	}
	for _, field := range []struct {
		name  string
		value string
	}{
		{"on_unavailable", p.OnUnavailable},
		{"on_drift", p.OnDrift},
		{"on_retrain_fail", p.OnRetrainFail},
	} {
		if err := validateFallbackAction(field.name, field.value); err != nil {
			return err
		}
	}

	if err := validateLowerHex("content_hash", p.ContentHash, 64); err != nil {
		return err
	}
	want, err := p.ComputeContentHash()
	if err != nil {
		return fmt.Errorf("content_hash 无法复算：%v", err)
	}
	if p.ContentHash != want {
		return fmt.Errorf("content_hash=%q 与复算值 %q 不一致（回退策略指纹必须由内容派生，不得自报）", p.ContentHash, want)
	}
	return nil
}

// validateFallbackAction 校验回退动作取值在闭集内（baseline / reject / last_known_good:<64hex>）。
func validateFallbackAction(field, value string) error {
	switch value {
	case FallbackBaseline, FallbackReject:
		return nil
	}
	if strings.HasPrefix(value, FallbackLastKnownGoodPrefix) {
		anchor := strings.TrimPrefix(value, FallbackLastKnownGoodPrefix)
		if err := validateLowerHex(field+" 的版本锚", anchor, 64); err != nil {
			return err
		}
		return nil
	}
	return fmt.Errorf("%s=%q 不在回退动作闭集内（%s / %s / %s<64位hex>；禁止静默保持当前输出）",
		field, value, FallbackBaseline, FallbackReject, FallbackLastKnownGoodPrefix)
}

// validateFallbackPolicyRef 校验回退策略坐标是 `model-fallback://<32hex policy_id>/<64hex content_hash>`。
func validateFallbackPolicyRef(field, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s 必填（服务配置必须引用回退策略：没有策略就没有确定性回退）", field)
	}
	prefix := fallbackPolicyRefScheme + "://"
	if !strings.HasPrefix(value, prefix) {
		return fmt.Errorf("%s=%q 必须形如 %s<policy_id>/<content_hash>", field, value, prefix)
	}
	rest := strings.TrimPrefix(value, prefix)
	policyID, hash, ok := strings.Cut(rest, "/")
	if !ok {
		return fmt.Errorf("%s=%q 缺少 content_hash（必须同时指向 policy_id 与 hash）", field, value)
	}
	if err := validateLowerHex(field+" 的 policy_id", policyID, 32); err != nil {
		return err
	}
	if err := validateLowerHex(field+" 的 content_hash", hash, 64); err != nil {
		return err
	}
	return nil
}

// validateExtension 校验扩展 / 参数表的键（非空且只含 `[a-z0-9_]`：canonical 键名口径）。
func validateExtension(field string, ext Extension) error {
	for key := range ext {
		if !isExtensionKey(key) {
			return fmt.Errorf("%s 的键 %q 不合法（必须非空、且只含小写字母 / 数字 / 下划线）", field, key)
		}
	}
	return nil
}

// isExtensionKey 报告扩展键是否符合 canonical 键名口径。
func isExtensionKey(key string) bool {
	if key == "" {
		return false
	}
	for i := 0; i < len(key); i++ {
		c := key[i]
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_' {
			continue
		}
		return false
	}
	return true
}

// validateFormat 校验制品格式：非空小写 token，且**不得**含 `plugin`（设计 §1.2 红线）。
func validateFormat(field, value string) error {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return fmt.Errorf("%s 必填（制品格式不能留空）", field)
	}
	if strings.Contains(trimmed, "plugin") {
		return fmt.Errorf("%s=%q 含 plugin：不得走插件加载（Windows 不支持 -buildmode=plugin，不可验证的路径不配当主链路）", field, value)
	}
	for i := 0; i < len(trimmed); i++ {
		c := trimmed[i]
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_' || c == '+' || c == '-' || c == '.' {
			continue
		}
		return fmt.Errorf("%s=%q 含非法字符 %q（只允许小写字母 / 数字 / _ / + / - / .）", field, value, string(c))
	}
	return nil
}

// isMetricName 报告指标名是否只含小写字母 / 数字 / 下划线且非空。
func isMetricName(name string) bool {
	if name == "" {
		return false
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_' {
			continue
		}
		return false
	}
	return true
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
	parsed, err := parseTimestamp(value)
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

// validateNumber 校验数值符合 canonical 数字口径（有限、≤6 位小数）。
func validateNumber(field string, value float64) error {
	if _, err := canonical.Number(value); err != nil {
		return fmt.Errorf("%s 必须是 ≤6 位小数的有限数（不四舍五入）：%v", field, err)
	}
	return nil
}

// validateAddressable 校验引用是可寻址坐标（`scheme://<位置>`）。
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

// isScheme 报告 scheme 是否符合 RFC3986 的形状（只收小写）。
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
