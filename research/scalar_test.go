package research

import (
	"encoding/json"
	"errors"
	"testing"
)

// 数字纪律（设计 §3.2.4）：十进制定点、最多 6 位小数、去尾 0、无前导 0、
// 无 +、无 -0、无科学计数法；超出精度拒绝而不四舍五入。
func TestDecimalNormalization(t *testing.T) {
	ok := map[string]string{
		"0.00030":  "0.0003",
		"0.0003":   "0.0003",
		"0":        "0",
		"00":       "0",
		"00.5":     "0.5",
		"50000000": "50000000",
		"1.0":      "1",
		"1.234560": "1.23456",
		"1.234567": "1.234567",
		"-1.25":    "-1.25",
	}
	for raw, want := range ok {
		got, err := normalizeDecimalText(raw)
		if err != nil {
			t.Errorf("normalizeDecimalText(%q) 应合法：%v", raw, err)
			continue
		}
		if got != want {
			t.Errorf("normalizeDecimalText(%q) = %q，期望 %q", raw, got, want)
		}
	}

	bad := []string{
		"0.0000001", // 7 位小数
		"1.2345678", // 7 位小数
		"1e-7",
		"1E6",
		"+1",
		"-0",
		"-0.0",
		"abc",
		"1.2.3",
		"",
	}
	for _, raw := range bad {
		if _, err := normalizeDecimalText(raw); !errors.Is(err, ErrInvalidSpec) {
			t.Errorf("normalizeDecimalText(%q) 必须 ErrInvalidSpec，got %v", raw, err)
		}
	}
}

// JSON 解码路径同样归一并拒绝越界：`0.00030` 与 `0.0003` 必须同 canonical。
func TestScalarJSONNormalization(t *testing.T) {
	var a, b Scalar
	if err := json.Unmarshal([]byte(`0.00030`), &a); err != nil {
		t.Fatalf("解码 0.00030：%v", err)
	}
	if err := json.Unmarshal([]byte(`0.0003`), &b); err != nil {
		t.Fatalf("解码 0.0003：%v", err)
	}
	ca, err := a.canonical()
	if err != nil {
		t.Fatalf("canonical a：%v", err)
	}
	cb, err := b.canonical()
	if err != nil {
		t.Fatalf("canonical b：%v", err)
	}
	if ca != cb || ca != "0.0003" {
		t.Errorf("0.00030 与 0.0003 应归一成同一字节：%q vs %q", ca, cb)
	}

	var tooPrecise Scalar
	if err := json.Unmarshal([]byte(`0.0000001`), &tooPrecise); !errors.Is(err, ErrInvalidSpec) {
		t.Errorf("7 位小数必须 ErrInvalidSpec，got %v", err)
	}

	for _, bad := range []string{`null`, `[]`, `{}`, `"` + `` + `"`} {
		var s Scalar
		if err := json.Unmarshal([]byte(bad), &s); !errors.Is(err, ErrInvalidSpec) {
			t.Errorf("标量 %s 必须 ErrInvalidSpec，got %v", bad, err)
		}
	}
}

func TestScalarKindsAndCanonical(t *testing.T) {
	str, err := NewStringScalar("daily")
	if err != nil {
		t.Fatalf("NewStringScalar：%v", err)
	}
	num, err := NewNumberScalar(1.0)
	if err != nil {
		t.Fatalf("NewNumberScalar：%v", err)
	}
	boolean := NewBoolScalar(true)

	want := map[string]string{"string": `"daily"`, "number": `1`, "bool": `true`}
	for _, s := range []Scalar{str, num, boolean} {
		canonical, err := s.canonical()
		if err != nil {
			t.Fatalf("%s canonical：%v", s.Kind(), err)
		}
		if canonical != want[s.Kind()] {
			t.Errorf("%s canonical = %q，期望 %q", s.Kind(), canonical, want[s.Kind()])
		}
	}

	var zero Scalar
	if err := zero.Valid(); !errors.Is(err, ErrInvalidSpec) {
		t.Errorf("零值标量必须非法，got %v", err)
	}
	if _, err := NewStringScalar(""); !errors.Is(err, ErrInvalidSpec) {
		t.Errorf("空串标量必须非法，got %v", err)
	}
	if _, err := NewNumberScalar(0.0000001); !errors.Is(err, ErrInvalidSpec) {
		t.Errorf("越界精度必须非法，got %v", err)
	}
}

// `parameter_space` 的值必须是标量：数字 / 字符串 / 布尔都合法，且参与 hash。
func TestScalarMapInProtocol(t *testing.T) {
	p := validProtocol(t)
	p.ParameterSpace = map[string]Scalar{
		"lookback_days": mustScalarNumber(t, 10),
		"flag":          NewBoolScalar(false),
		"mode":          mustScalarString(t, "daily"),
	}
	h, err := p.Hash()
	if err != nil {
		t.Fatalf("Hash：%v", err)
	}
	p.ContentHash = h
	if err := p.Validate(); err != nil {
		t.Fatalf("标量参数空间应合法：%v", err)
	}

	canonical, err := p.CanonicalBytes()
	if err != nil {
		t.Fatalf("CanonicalBytes：%v", err)
	}
	if !containsSubstring(canonical, `"parameter_space":{"flag":false,"lookback_days":10,"mode":"daily"}`) {
		t.Errorf("parameter_space 未按键升序编码：%s", canonical)
	}
}

// 冻结字段不参与 hash：content_hash 自身显然不参与；frozen_at 在协议里也不参与。
func TestHashExclusions(t *testing.T) {
	spec := validResearchSpec(t)
	changed := spec
	changed.ContentHash = "not-the-real-hash"
	hs, err := spec.Hash()
	if err != nil {
		t.Fatalf("spec.Hash：%v", err)
	}
	hc, err := changed.Hash()
	if err != nil {
		t.Fatalf("changed.Hash：%v", err)
	}
	if hs != hc {
		t.Errorf("content_hash 字段不应参与 hash：%s != %s", hs, hc)
	}
}
