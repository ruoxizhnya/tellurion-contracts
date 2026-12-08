package model

// model_test.go 是五个纯形状的行为判据（V3 M4 T1，设计 §5 / §6）。
//
// 夹具都先构造「合法形状」再只改一处：证明拒绝来自我们想要的判据，而不是夹具本身不合法。
// 派生身份一律用 `Compute*` 回填（seal），所以任何「改了字节却没换 hash」都会在
// `Validate` 复算处被点红。

import (
	"strings"
	"testing"
)

// hexN 构造 n 位、由同一字符重复组成的小写 hex（夹具用，合法字符集）。
func hexN(n int, ch string) string {
	return strings.Repeat(ch, n)
}

// ptrFloat 返回 float64 指针（可空数值夹具）。
func ptrFloat(v float64) *float64 { return &v }

// mustHash 断言派生身份可复算。
func mustHash(t *testing.T, compute func() (string, error)) string {
	t.Helper()
	h, err := compute()
	if err != nil {
		t.Fatalf("派生身份无法复算：%v", err)
	}
	return h
}

// sealedArtifact 构造一份合法制品引用并回填 `artifact_hash`。
func sealedArtifact(t *testing.T) ModelArtifactRef {
	t.Helper()
	r := ModelArtifactRef{
		ArtifactID:     hexN(32, "1"),
		DefinitionHash: hexN(64, "a"),
		ModelFamily:    FamilyGBDT,
		CodeRef:        "git://example/train.py",
		WeightsRef:     "s3://bucket/weights.bin",
		Format:         "onnx",
		TrainDataRef:   "data://snapshot/2026-12-01",
		TrainedAt:      "2026-12-01T00:00:00Z",
		Extension:      Extension{"max_depth": "6"},
	}
	r.ArtifactHash = mustHash(t, r.ComputeArtifactHash)
	return r
}

// sealedCalibration 构造一份合法校准记录并回填 `calibration_hash`。
func sealedCalibration(t *testing.T) CalibrationRecord {
	t.Helper()
	c := CalibrationRecord{
		CalibrationID: hexN(32, "2"),
		ArtifactHash:  sealedArtifact(t).ArtifactHash,
		Method:        CalibrationMethodPlatt,
		Params:        Extension{"alpha": "1", "beta": "2"},
	}
	c.CalibrationHash = mustHash(t, c.ComputeCalibrationHash)
	return c
}

// sealedFallback 构造一份合法回退策略并回填 `content_hash`。
func sealedFallback(t *testing.T) FallbackPolicy {
	t.Helper()
	p := FallbackPolicy{
		PolicyID:      hexN(32, "3"),
		OnUnavailable: FallbackBaseline,
		OnDrift:       FallbackReject,
		OnRetrainFail: FallbackLastKnownGoodPrefix + sealedArtifact(t).ArtifactHash,
	}
	p.ContentHash = mustHash(t, p.ComputeContentHash)
	return p
}

// sealedServing 构造一份合法服务配置并回填 `serving_id`。
func sealedServing(t *testing.T) ServingConfig {
	t.Helper()
	p := sealedFallback(t)
	s := ServingConfig{
		ArtifactHash:      sealedArtifact(t).ArtifactHash,
		CalibrationID:     sealedCalibration(t).CalibrationID,
		FallbackPolicyRef: "model-fallback://" + p.PolicyID + "/" + p.ContentHash,
		DeterminismSeed:   42,
	}
	s.ServingID = mustHash(t, s.ComputeServingID)
	return s
}

// sealedEvaluation 构造一条合法评估结论并回填 `content_hash`。
func sealedEvaluation(t *testing.T) ModelEvaluation {
	t.Helper()
	e := ModelEvaluation{
		EvalID:             hexN(32, "4"),
		ArtifactHash:       sealedArtifact(t).ArtifactHash,
		BaselineRef:        "baseline://deterministic/v1",
		ProtocolRef:        "protocol://research/abc",
		OOSMetrics:         []OOSMetric{{Name: "max_drawdown", Value: 0.1}, {Name: "sharpe", Value: 1.25}},
		NetOfCostIncrement: ptrFloat(0.03),
		Verdict:            VerdictPassed,
		Reason:             "out-of-sample net-of-cost increment positive",
	}
	e.ContentHash = mustHash(t, e.ComputeContentHash)
	return e
}

// TestSealedFixturesValidate 证明五份合法夹具都能过 `Validate`（拒绝来自判据，不是夹具本身坏）。
func TestSealedFixturesValidate(t *testing.T) {
	if err := sealedArtifact(t).Validate(); err != nil {
		t.Fatalf("合法制品引用不应被拒：%v", err)
	}
	if err := sealedCalibration(t).Validate(); err != nil {
		t.Fatalf("合法校准记录不应被拒：%v", err)
	}
	if err := sealedFallback(t).Validate(); err != nil {
		t.Fatalf("合法回退策略不应被拒：%v", err)
	}
	if err := sealedServing(t).Validate(); err != nil {
		t.Fatalf("合法服务配置不应被拒：%v", err)
	}
	if err := sealedEvaluation(t).Validate(); err != nil {
		t.Fatalf("合法评估结论不应被拒：%v", err)
	}
}

// TestStaleHashRejected 证明「改了字节却没换 hash」会被复算处点红（每个形状各一条）。
func TestStaleHashRejected(t *testing.T) {
	t.Run("制品", func(t *testing.T) {
		r := sealedArtifact(t)
		r.WeightsRef = "s3://bucket/other.bin"
		if err := r.Validate(); err == nil || !strings.Contains(err.Error(), "artifact_hash") {
			t.Fatalf("改 weights_ref 不换 hash 必须被拒，got %v", err)
		}
	})
	t.Run("校准", func(t *testing.T) {
		c := sealedCalibration(t)
		c.Params = Extension{"alpha": "9"}
		if err := c.Validate(); err == nil || !strings.Contains(err.Error(), "calibration_hash") {
			t.Fatalf("改 params 不换 hash 必须被拒，got %v", err)
		}
	})
	t.Run("服务", func(t *testing.T) {
		s := sealedServing(t)
		s.DeterminismSeed = 7
		if err := s.Validate(); err == nil || !strings.Contains(err.Error(), "serving_id") {
			t.Fatalf("改 seed 不换 hash 必须被拒，got %v", err)
		}
	})
	t.Run("评估", func(t *testing.T) {
		e := sealedEvaluation(t)
		e.Reason = "changed"
		if err := e.Validate(); err == nil || !strings.Contains(err.Error(), "content_hash") {
			t.Fatalf("改 reason 不换 hash 必须被拒，got %v", err)
		}
	})
	t.Run("回退", func(t *testing.T) {
		p := sealedFallback(t)
		p.OnDrift = FallbackBaseline
		if err := p.Validate(); err == nil || !strings.Contains(err.Error(), "content_hash") {
			t.Fatalf("改 on_drift 不换 hash 必须被拒，got %v", err)
		}
	})
}

// TestUnknownFamilyRejected 证明未知族类被拒并点名五族。
func TestUnknownFamilyRejected(t *testing.T) {
	r := sealedArtifact(t)
	r.ModelFamily = Family("xgboost")
	if err := r.Validate(); err == nil || !strings.Contains(err.Error(), "五族内") {
		t.Fatalf("未知 model_family 必须被拒并点名五族，got %v", err)
	}
}

// TestPluginFormatRejected 证明格式不得走 plugin 加载（设计 §1.2 红线）。
func TestPluginFormatRejected(t *testing.T) {
	r := sealedArtifact(t)
	r.Format = "plugin"
	if err := r.Validate(); err == nil || !strings.Contains(err.Error(), "plugin") {
		t.Fatalf("format=plugin 必须被拒，got %v", err)
	}
}

// TestUnavailableCarriesNoNumbers 证明 `unavailable` 不得带任何数值（设计 §5.4 规则 2）。
func TestUnavailableCarriesNoNumbers(t *testing.T) {
	e := sealedEvaluation(t)
	e.Verdict = VerdictUnavailable
	e.Reason = "model artifacts unreachable"
	e.NetOfCostIncrement = ptrFloat(0.01)
	e.ContentHash = mustHash(t, e.ComputeContentHash)
	if err := e.Validate(); err == nil || !strings.Contains(err.Error(), "net_of_cost_increment 必须为 null") {
		t.Fatalf("unavailable 带增量必须被拒，got %v", err)
	}

	e.NetOfCostIncrement = nil
	e.OOSMetrics = []OOSMetric{{Name: "sharpe", Value: 1}}
	e.ContentHash = mustHash(t, e.ComputeContentHash)
	if err := e.Validate(); err == nil || !strings.Contains(err.Error(), "oos_metrics 必须为空") {
		t.Fatalf("unavailable 带 OOS 指标必须被拒，got %v", err)
	}
}

// TestPassedRequiresIncrementAndMetrics 证明 `passed` 必须带扣费后增量与非空 OOS 指标。
func TestPassedRequiresIncrementAndMetrics(t *testing.T) {
	e := sealedEvaluation(t)
	e.NetOfCostIncrement = nil
	e.ContentHash = mustHash(t, e.ComputeContentHash)
	if err := e.Validate(); err == nil || !strings.Contains(err.Error(), "net_of_cost_increment 必填") {
		t.Fatalf("passed 缺增量必须被拒，got %v", err)
	}

	e = sealedEvaluation(t)
	e.OOSMetrics = []OOSMetric{}
	e.ContentHash = mustHash(t, e.ComputeContentHash)
	if err := e.Validate(); err == nil || !strings.Contains(err.Error(), "oos_metrics 至少需要 1 条") {
		t.Fatalf("passed 缺 OOS 指标必须被拒，got %v", err)
	}
}

// TestInconclusiveRequiresReason 证明 `inconclusive` 不得折成 failed / absent。
func TestInconclusiveRequiresReason(t *testing.T) {
	e := sealedEvaluation(t)
	e.Verdict = VerdictInconclusive
	e.NetOfCostIncrement = nil
	e.OOSMetrics = []OOSMetric{}
	e.Reason = ""
	e.ContentHash = mustHash(t, e.ComputeContentHash)
	if err := e.Validate(); err == nil || !strings.Contains(err.Error(), "inconclusive 时 reason 必填") {
		t.Fatalf("inconclusive 缺 reason 必须被拒，got %v", err)
	}
}

// TestFallbackActionClosedSet 证明回退动作三选一，且 last_known_good 必须带版本锚。
func TestFallbackActionClosedSet(t *testing.T) {
	p := sealedFallback(t)
	p.OnUnavailable = "keep_last"
	p.ContentHash = mustHash(t, p.ComputeContentHash)
	if err := p.Validate(); err == nil || !strings.Contains(err.Error(), "回退动作闭集") {
		t.Fatalf("未知回退动作必须被拒，got %v", err)
	}

	p = sealedFallback(t)
	p.OnDrift = FallbackLastKnownGoodPrefix + "short"
	p.ContentHash = mustHash(t, p.ComputeContentHash)
	if err := p.Validate(); err == nil || !strings.Contains(err.Error(), "版本锚") {
		t.Fatalf("last_known_good 缺 64 位锚必须被拒，got %v", err)
	}
}

// TestServingRequiresFallbackRef 证明回退策略坐标必须同时指向 policy_id 与 hash。
func TestServingRequiresFallbackRef(t *testing.T) {
	s := sealedServing(t)
	s.FallbackPolicyRef = "model-fallback://" + hexN(32, "3")
	s.ServingID = mustHash(t, s.ComputeServingID)
	if err := s.Validate(); err == nil || !strings.Contains(err.Error(), "content_hash") {
		t.Fatalf("缺 content_hash 的回退坐标必须被拒，got %v", err)
	}
}

// TestExtensionKeysRestricted 证明扩展键只允许 canonical 口径 `[a-z0-9_]`。
func TestExtensionKeysRestricted(t *testing.T) {
	r := sealedArtifact(t)
	r.Extension = Extension{"Bad-Key": "1"}
	r.ArtifactHash = mustHash(t, r.ComputeArtifactHash)
	if err := r.Validate(); err == nil || !strings.Contains(err.Error(), "不合法") {
		t.Fatalf("非法扩展键必须被拒，got %v", err)
	}
}
