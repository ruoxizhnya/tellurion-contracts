package model

// wire_test.go 是严格解码的判据（V3 M4 T1，设计 §6）。
//
// 都从**合法 wire 报文**出发，只改一处：证明拒绝来自我们想要的判据，而不是夹具本身不合法。
//   - 未知键 ⇒ `ErrUnknownField`（并点名键名）；
//   - 尾部多余内容 / 非对象 / 空报文 ⇒ `ErrInvalidPayload`；
//   - 未知枚举 / 缺派生身份 / 未知族 ⇒ 解码后的 `Validate` 点名。

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func mustMarshal(t *testing.T, v any) []byte {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal：%v", err)
	}
	return raw
}

// TestParseAcceptsGoldenShapes 证明五份合法报文都能严格解码。
func TestParseAcceptsGoldenShapes(t *testing.T) {
	if _, err := ParseModelArtifactRef(mustMarshal(t, sealedArtifact(t))); err != nil {
		t.Fatalf("合法制品引用不应被拒：%v", err)
	}
	if _, err := ParseCalibrationRecord(mustMarshal(t, sealedCalibration(t))); err != nil {
		t.Fatalf("合法校准记录不应被拒：%v", err)
	}
	if _, err := ParseServingConfig(mustMarshal(t, sealedServing(t))); err != nil {
		t.Fatalf("合法服务配置不应被拒：%v", err)
	}
	if _, err := ParseModelEvaluation(mustMarshal(t, sealedEvaluation(t))); err != nil {
		t.Fatalf("合法评估结论不应被拒：%v", err)
	}
	if _, err := ParseFallbackPolicy(mustMarshal(t, sealedFallback(t))); err != nil {
		t.Fatalf("合法回退策略不应被拒：%v", err)
	}
}

// TestParseRejectsUnknownField 证明未登记字段一律拒（五个入口各一条）。
func TestParseRejectsUnknownField(t *testing.T) {
	const unknownKey = "unexpected_wire_field"
	parsers := []struct {
		name string
		raw  []byte
		call func([]byte) error
	}{
		{"制品", mustMarshal(t, sealedArtifact(t)), func(b []byte) error { _, e := ParseModelArtifactRef(b); return e }},
		{"校准", mustMarshal(t, sealedCalibration(t)), func(b []byte) error { _, e := ParseCalibrationRecord(b); return e }},
		{"服务", mustMarshal(t, sealedServing(t)), func(b []byte) error { _, e := ParseServingConfig(b); return e }},
		{"评估", mustMarshal(t, sealedEvaluation(t)), func(b []byte) error { _, e := ParseModelEvaluation(b); return e }},
		{"回退", mustMarshal(t, sealedFallback(t)), func(b []byte) error { _, e := ParseFallbackPolicy(b); return e }},
	}
	for _, p := range parsers {
		t.Run(p.name, func(t *testing.T) {
			patched := []byte(strings.Replace(string(p.raw), "{", `{"`+unknownKey+`":1,`, 1))
			err := p.call(patched)
			if !errors.Is(err, ErrUnknownField) {
				t.Fatalf("未知键必须 ErrUnknownField，got %v", err)
			}
			if !strings.Contains(err.Error(), unknownKey) {
				t.Errorf("错误里必须点名未知键 %q：%v", unknownKey, err)
			}
		})
	}
}

// TestParseRejectsTrailingContent 证明尾部多余内容被拒。
func TestParseRejectsTrailingContent(t *testing.T) {
	raw := append(mustMarshal(t, sealedArtifact(t)), []byte(`{}`)...)
	if _, err := ParseModelArtifactRef(raw); !errors.Is(err, ErrInvalidPayload) {
		t.Fatalf("尾部多余内容必须 ErrInvalidPayload，got %v", err)
	}
}

// TestParseRejectsNonObjectAndEmpty 证明非对象 / 空报文被拒。
func TestParseRejectsNonObjectAndEmpty(t *testing.T) {
	for name, payload := range map[string][]byte{
		"数组报文": []byte(`[]`),
		"空报文":  {},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseModelArtifactRef(payload); !errors.Is(err, ErrInvalidPayload) {
				t.Fatalf("%s必须 ErrInvalidPayload，got %v", name, err)
			}
		})
	}
}

// TestParseRejectsUnknownFamily 证明未知族类经解码后仍被 `Validate` 拒。
func TestParseRejectsUnknownFamily(t *testing.T) {
	raw := strings.Replace(string(mustMarshal(t, sealedArtifact(t))), `"model_family":"gbdt"`, `"model_family":"xgboost"`, 1)
	if _, err := ParseModelArtifactRef([]byte(raw)); err == nil || !strings.Contains(err.Error(), "五族内") {
		t.Fatalf("未知 model_family 必须被拒并点名五族，got %v", err)
	}
}
