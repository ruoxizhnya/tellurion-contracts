package monitor

// 严格解码的判据（V3 M3 T7，设计 §5）。
//
// 这些用例都从**合法 wire 报文**出发，只改一处：证明拒绝来自我们想要的判据，
// 而不是夹具本身不合法。
//
//   - 未知键 ⇒ `ErrUnknownField`（并点名键名）；
//   - 尾部多余内容 / 非对象 / 空报文 ⇒ `ErrInvalidPayload`；
//   - 未知枚举 / 缺维 / `metrics:null` / hash 不复算 ⇒ 解码后的 `Validate` 点名。

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestParseAcceptsGoldenSnapshot(t *testing.T) {
	raw, err := json.Marshal(sealedSnapshot(t))
	if err != nil {
		t.Fatalf("marshal：%v", err)
	}
	if _, err := ParseActualVsExpected(raw); err != nil {
		t.Fatalf("合法快照不应被拒：%v", err)
	}
}

func TestParseRejectsUnknownField(t *testing.T) {
	const unknownKey = "unexpected_wire_field"
	raw := mustMarshal(t, sealedSnapshot(t))
	patched := []byte(strings.Replace(string(raw), "{", `{"`+unknownKey+`":1,`, 1))

	_, err := ParseActualVsExpected(patched)
	if !errors.Is(err, ErrUnknownField) {
		t.Fatalf("未知键必须 ErrUnknownField，got %v", err)
	}
	if !strings.Contains(err.Error(), unknownKey) {
		t.Errorf("错误里必须点名未知键 %q：%v", unknownKey, err)
	}
}

func TestParseRejectsTrailingContent(t *testing.T) {
	raw := mustMarshal(t, sealedSnapshot(t))
	if _, err := ParseActualVsExpected(append(raw, []byte(`{}`)...)); !errors.Is(err, ErrInvalidPayload) {
		t.Fatalf("尾部多余内容必须 ErrInvalidPayload，got %v", err)
	}
}

func TestParseRejectsNonObjectAndEmpty(t *testing.T) {
	for name, payload := range map[string][]byte{
		"数组报文": []byte(`[]`),
		"空报文":  {},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseActualVsExpected(payload); !errors.Is(err, ErrInvalidPayload) {
				t.Fatalf("%s必须 ErrInvalidPayload，got %v", name, err)
			}
		})
	}
}

func TestParseRejectsUnknownEnum(t *testing.T) {
	raw := strings.Replace(string(mustMarshal(t, sealedSnapshot(t))), `"coverage":"complete"`, `"coverage":"ok"`, 1)
	if _, err := ParseActualVsExpected([]byte(raw)); err == nil || !strings.Contains(err.Error(), "三值内") {
		t.Fatalf("未知 coverage 必须被拒并点名三值，got %v", err)
	}
}

// TestParseRejectsNullMetrics 证明 wire 上的 `null` 不等于「空集合」：
// 空 metrics 必须写成 `[]`，`null` 会被 Validate 点名拒绝。
func TestParseRejectsNullMetrics(t *testing.T) {
	snapshot := goldenSnapshot()
	snapshot.Dimensions[0].Metrics = nil
	sealed := reseal(t, snapshot)
	raw := mustMarshal(t, sealed)
	if !strings.Contains(string(raw), `"metrics":null`) {
		t.Fatalf("夹具必须产生 metrics=null：%s", raw)
	}
	if _, err := ParseActualVsExpected(raw); err == nil || !strings.Contains(err.Error(), "空数组") {
		t.Fatalf("metrics=null 必须被拒并点名空数组，got %v", err)
	}
}

func TestParseRejectsHashDrift(t *testing.T) {
	sealed := sealedSnapshot(t)
	drifted := sealed
	drifted.PeriodEnd = "2026-12-30" // 故意保留旧 snapshot_id / content_hash
	raw := mustMarshal(t, drifted)
	if _, err := ParseActualVsExpected(raw); err == nil || !strings.Contains(err.Error(), "不一致") {
		t.Fatalf("内容改动但派生字段未换必须被拒，got %v", err)
	}
}

func TestParseRejectsMissingDimension(t *testing.T) {
	shrunk := sealedSnapshot(t)
	shrunk.Dimensions = shrunk.Dimensions[:4]
	raw := mustMarshal(t, shrunk)
	if _, err := ParseActualVsExpected(raw); err == nil || !strings.Contains(err.Error(), "恰好 5 条") {
		t.Fatalf("缺维必须被拒并点名五条，got %v", err)
	}
}

func mustMarshal(t *testing.T, v any) []byte {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal %T：%v", v, err)
	}
	return raw
}
