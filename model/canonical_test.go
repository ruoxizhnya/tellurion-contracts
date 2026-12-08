package model

// canonical_test.go 判两件事（设计 §6）：派生身份可复算、且**书写顺序不改变指纹**；
// 同时用 golden 常量把五条 canonical 字段序逐字节冻结（字段序变了就是换 hash 语义）。

import (
	"testing"
)

// TestExtensionOrderIndependent 证明扩展 / 参数表的键书写顺序不改变指纹。
func TestExtensionOrderIndependent(t *testing.T) {
	base := sealedArtifact(t)

	first := base
	first.Extension = Extension{"a": "1", "b": "2"}
	first.ArtifactHash = mustHash(t, first.ComputeArtifactHash)

	second := base
	second.Extension = Extension{"b": "2", "a": "1"}
	second.ArtifactHash = mustHash(t, second.ComputeArtifactHash)

	if first.ArtifactHash != second.ArtifactHash {
		t.Fatalf("扩展键书写顺序改变了制品身份：%s != %s", first.ArtifactHash, second.ArtifactHash)
	}
}

// TestOOSMetricsOrderIndependent 证明 OOS 指标书写顺序不改变评估指纹。
func TestOOSMetricsOrderIndependent(t *testing.T) {
	base := sealedEvaluation(t)

	first := base
	first.OOSMetrics = []OOSMetric{{Name: "max_drawdown", Value: 0.1}, {Name: "sharpe", Value: 1.25}}
	first.ContentHash = mustHash(t, first.ComputeContentHash)

	second := base
	second.OOSMetrics = []OOSMetric{{Name: "sharpe", Value: 1.25}, {Name: "max_drawdown", Value: 0.1}}
	second.ContentHash = mustHash(t, second.ComputeContentHash)

	if first.ContentHash != second.ContentHash {
		t.Fatalf("OOS 指标书写顺序改变了评估指纹：%s != %s", first.ContentHash, second.ContentHash)
	}
}

// TestGoldenHashes 把五条 canonical 字段序逐字节冻结。
//
// 这些值由本包实现实算得出（不是外部抄写）；字段序 / 域标签 / 编码口径任一变化都会让它红。
func TestGoldenHashes(t *testing.T) {
	cases := []struct {
		name string
		got  string
		want string
	}{
		{"artifact_hash", sealedArtifact(t).ArtifactHash, "a873ef542b55ed6ed3bb8284202c0ab3f197cdf6f29a8408188f609e5655d707"},
		{"calibration_hash", sealedCalibration(t).CalibrationHash, "bcfd4f3221f8d392b9e5da6e73ca7701fa7b304d9ced8aedfa25cb50369b5959"},
		{"serving_id", sealedServing(t).ServingID, "7f0da66c7667a9a6d006d3787a18967288abb2b668396f0f003a1c500498ef86"},
		{"evaluation content_hash", sealedEvaluation(t).ContentHash, "702d2fb85778504759ba223a3b1a69b192512ec42fd968ce5acbb7a358157d32"},
		{"fallback content_hash", sealedFallback(t).ContentHash, "fabc59dfa850cfeb0bb5c8066ebab80c202bc3f28804d9290dba35bf45e01985"},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s golden 不符：got %q want %q", c.name, c.got, c.want)
		}
	}
}
