package dualrun

// 严格解码的判据（V3 M3 T1a，设计 §5）。
//
// 这些用例都从**合法 wire 报文**出发，只改一处：证明拒绝来自我们想要的判据，
// 而不是夹具本身不合法。
//
//   - 未知键 ⇒ `ErrUnknownField`（并点名键名）；
//   - 尾部多余内容 / 非对象 ⇒ `ErrInvalidPayload`；
//   - 未知枚举 / 链路状态与结论不符 / hash 不复算 ⇒ 解码后的 `Validate` 点名。

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestParseAcceptsGoldenPayloads(t *testing.T) {
	spec := sealedSpec(t)
	rawSpec, err := json.Marshal(spec)
	if err != nil {
		t.Fatalf("marshal spec：%v", err)
	}
	if _, err := ParseSpec(rawSpec); err != nil {
		t.Fatalf("合法 spec 不应被拒：%v", err)
	}

	tol := sealedTolerance(t)
	rawTol, err := json.Marshal(tol)
	if err != nil {
		t.Fatalf("marshal tolerance：%v", err)
	}
	if _, err := ParseTolerance(rawTol); err != nil {
		t.Fatalf("合法容差表不应被拒：%v", err)
	}

	sw := sealedSwitch(t)
	rawSwitch, err := json.Marshal(sw)
	if err != nil {
		t.Fatalf("marshal switch：%v", err)
	}
	if _, err := ParseAuthoritySwitch(rawSwitch); err != nil {
		t.Fatalf("合法切换记录不应被拒：%v", err)
	}

	daily := goldenDaily()
	rawDaily, err := json.Marshal(daily)
	if err != nil {
		t.Fatalf("marshal daily：%v", err)
	}
	if _, err := ParseDailyRecord(rawDaily); err != nil {
		t.Fatalf("合法日账不应被拒：%v", err)
	}
}

func TestParseRejectsUnknownField(t *testing.T) {
	const unknownKey = "unexpected_wire_field"
	objects := []struct {
		name  string
		build func(t *testing.T) []byte
		parse func([]byte) error
	}{
		{"Spec", func(t *testing.T) []byte { return mustMarshal(t, sealedSpec(t)) }, func(raw []byte) error { _, err := ParseSpec(raw); return err }},
		{"Tolerance", func(t *testing.T) []byte { return mustMarshal(t, sealedTolerance(t)) }, func(raw []byte) error { _, err := ParseTolerance(raw); return err }},
		{"DailyRecord", func(t *testing.T) []byte { return mustMarshal(t, goldenDaily()) }, func(raw []byte) error { _, err := ParseDailyRecord(raw); return err }},
		{"AuthoritySwitch", func(t *testing.T) []byte { return mustMarshal(t, sealedSwitch(t)) }, func(raw []byte) error { _, err := ParseAuthoritySwitch(raw); return err }},
	}
	for _, obj := range objects {
		t.Run(obj.name, func(t *testing.T) {
			raw := []byte(strings.Replace(string(obj.build(t)), "{", `{"`+unknownKey+`":1,`, 1))
			err := obj.parse(raw)
			if !errors.Is(err, ErrUnknownField) {
				t.Fatalf("未知键必须 ErrUnknownField，got %v", err)
			}
			if !strings.Contains(err.Error(), unknownKey) {
				t.Errorf("错误里必须点名未知键 %q：%v", unknownKey, err)
			}
		})
	}
}

func TestParseRejectsTrailingContent(t *testing.T) {
	raw := mustMarshal(t, sealedSpec(t))
	if _, err := ParseSpec(append(raw, []byte(`{}`)...)); !errors.Is(err, ErrInvalidPayload) {
		t.Fatalf("尾部多余内容必须 ErrInvalidPayload，got %v", err)
	}
}

func TestParseRejectsNonObject(t *testing.T) {
	for name, parse := range map[string]func([]byte) error{
		"Spec":            func(raw []byte) error { _, err := ParseSpec(raw); return err },
		"Tolerance":       func(raw []byte) error { _, err := ParseTolerance(raw); return err },
		"DailyRecord":     func(raw []byte) error { _, err := ParseDailyRecord(raw); return err },
		"AuthoritySwitch": func(raw []byte) error { _, err := ParseAuthoritySwitch(raw); return err },
	} {
		t.Run(name, func(t *testing.T) {
			if err := parse([]byte(`[]`)); !errors.Is(err, ErrInvalidPayload) {
				t.Fatalf("数组报文必须 ErrInvalidPayload，got %v", err)
			}
		})
	}
}

func TestParseRejectsUnknownEnum(t *testing.T) {
	t.Run("Tolerance 未知维度", func(t *testing.T) {
		raw := strings.Replace(string(mustMarshal(t, sealedTolerance(t))), `"dimension":"returns"`, `"dimension":"alpha"`, 1)
		if _, err := ParseTolerance([]byte(raw)); err == nil || !strings.Contains(err.Error(), "五维内") {
			t.Fatalf("未知 dimension 必须被拒并点名五维，got %v", err)
		}
	})
	t.Run("DailyRecord 未知链状态", func(t *testing.T) {
		raw := strings.Replace(string(mustMarshal(t, goldenDaily())), `"status":"ok"`, `"status":"done"`, 1)
		if _, err := ParseDailyRecord([]byte(raw)); err == nil || !strings.Contains(err.Error(), "三值内") {
			t.Fatalf("未知 status 必须被拒并点名三值，got %v", err)
		}
	})
	t.Run("DailyRecord 未知结论", func(t *testing.T) {
		raw := strings.Replace(string(mustMarshal(t, goldenDaily())), `"conclusion":"inconsistent_attributed"`, `"conclusion":"within_tolerance"`, 1)
		if _, err := ParseDailyRecord([]byte(raw)); err == nil || !strings.Contains(err.Error(), "四值内") {
			t.Fatalf("未知 conclusion 必须被拒并点名四值，got %v", err)
		}
	})
	t.Run("DailyRecord 未知归因", func(t *testing.T) {
		raw := strings.Replace(string(mustMarshal(t, goldenDaily())), `"attributed_to":["timing","cost"]`, `"attributed_to":["timing","alpha"]`, 1)
		if _, err := ParseDailyRecord([]byte(raw)); err == nil || !strings.Contains(err.Error(), "四类内") {
			t.Fatalf("未知归因必须被拒并点名四类，got %v", err)
		}
	})
}

func TestParseRejectsHashDrift(t *testing.T) {
	t.Run("Spec", func(t *testing.T) {
		spec := sealedSpec(t)
		drifted := spec
		drifted.BaselineRef = "baseline://csi500/equal-weight"
		raw := mustMarshal(t, drifted) // 故意保留旧 spec_hash
		if _, err := ParseSpec(raw); err == nil || !strings.Contains(err.Error(), "不一致") {
			t.Fatalf("内容改动但 spec_hash 未换必须被拒，got %v", err)
		}
	})
	t.Run("Tolerance", func(t *testing.T) {
		raw := strings.Replace(
			string(mustMarshal(t, sealedTolerance(t))),
			`"abs_tolerance":0.005`, `"abs_tolerance":0.5`, 1,
		)
		if _, err := ParseTolerance([]byte(raw)); err == nil || !strings.Contains(err.Error(), "不一致") {
			t.Fatalf("容差改值但 content_hash 未换必须被拒，got %v", err)
		}
	})
	t.Run("AuthoritySwitch", func(t *testing.T) {
		raw := strings.Replace(
			string(mustMarshal(t, sealedSwitch(t))),
			`"approver":"human:ruoxi"`, `"approver":"human:someone-else"`, 1,
		)
		if _, err := ParseAuthoritySwitch([]byte(raw)); err == nil || !strings.Contains(err.Error(), "不一致") {
			t.Fatalf("批准人改动但 switch_hash 未换必须被拒，got %v", err)
		}
	})
}

// TestParseKeepsNullEquity 证明「链不可用」在 wire 上是显式 `null`：解码后不是 0，
// 且非 ok 链不会因为缺净值被拒。
func TestParseKeepsNullEquity(t *testing.T) {
	record := goldenDaily()
	record.Candidate = ChainDay{ChainID: "candidate", Status: ChainStatusUnavailable, Reason: "input missing"}
	record.Diff = DiffConclusion{Conclusion: ConclusionUnavailable, Reason: "candidate input missing"}

	raw := mustMarshal(t, record)
	if !strings.Contains(string(raw), `"equity":null`) {
		t.Fatalf("不可用链的净值必须序列化为 null，得到 %s", raw)
	}
	parsed, err := ParseDailyRecord(raw)
	if err != nil {
		t.Fatalf("不可用链的日账不应被拒：%v", err)
	}
	if parsed.Candidate.Equity != nil {
		t.Fatalf("equity 必须是 nil（不折 0），得到 %v", *parsed.Candidate.Equity)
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
