package research

// scalar.go 是研究协议里的「标量值」：`strategy_params` / `parameter_space`
// 的冻结映射值必须是标量（字符串 / 数字 / 布尔），不接受嵌套对象或数组。
//
// 设计 §3.2.4 / §3.2.5 的数字纪律在这里执行一次：数字必须是十进制定点、
// 最多 6 位小数、去掉末尾 0、无前导 0（`0` 除外）、不允许 `+` / `-0` /
// 科学计数法；超出精度直接拒绝，**不四舍五入**。字符串按 JSON 标准转义。

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// scalarKind 是 Scalar 的取值种类（进程内字段，不进 wire）。
type scalarKind uint8

const (
	scalarString scalarKind = iota + 1
	scalarNumber
	scalarBool
)

// MaxDecimalPlaces 是数字标量的最大小数位数（设计 §3.2.4）。
const MaxDecimalPlaces = 6

// Scalar 是一个冻结的标量值：字符串 / 十进制数字 / 布尔。
//
// 零值不合法（未表态）。构造请用 NewStringScalar / NewNumberScalar /
// NewBoolScalar；解码走 UnmarshalJSON（同样执行十进制纪律）。
type Scalar struct {
	kind scalarKind
	text string
}

// NewStringScalar 构造字符串标量；空串非法（未提供请省略该键）。
func NewStringScalar(v string) (Scalar, error) {
	if v == "" {
		return Scalar{}, fmt.Errorf("%w: 字符串标量不能为空串", ErrInvalidSpec)
	}
	return Scalar{kind: scalarString, text: v}, nil
}

// NewNumberScalar 构造十进制数字标量；编码文本必须满足 §3.2.4 的小数纪律。
func NewNumberScalar(v float64) (Scalar, error) {
	text, err := canonicalNumber(v)
	if err != nil {
		return Scalar{}, err
	}
	return Scalar{kind: scalarNumber, text: text}, nil
}

// NewBoolScalar 构造布尔标量。
func NewBoolScalar(v bool) Scalar {
	return Scalar{kind: scalarBool, text: strconv.FormatBool(v)}
}

// Kind 报告标量种类：`string` / `number` / `bool`；零值返回空串。
func (s Scalar) Kind() string {
	switch s.kind {
	case scalarString:
		return "string"
	case scalarNumber:
		return "number"
	case scalarBool:
		return "bool"
	default:
		return ""
	}
}

// Text 返回标量的规范化文本：字符串原文、数字的定点文本、布尔的 true/false。
func (s Scalar) Text() string { return s.text }

// Valid 报告标量是否已构造且自洽。
func (s Scalar) Valid() error {
	switch s.kind {
	case scalarString:
		if s.text == "" {
			return fmt.Errorf("%w: 字符串标量不能为空串", ErrInvalidSpec)
		}
		return nil
	case scalarNumber:
		_, err := parseDecimalText(s.text)
		return err
	case scalarBool:
		if s.text != "true" && s.text != "false" {
			return fmt.Errorf("%w: 布尔标量必须是 true/false，得到 %q", ErrInvalidSpec, s.text)
		}
		return nil
	default:
		return fmt.Errorf("%w: 标量未表态（零值）", ErrInvalidSpec)
	}
}

// canonical 返回 canonical JSON 片段（不含多余空白）。
func (s Scalar) canonical() (string, error) {
	if err := s.Valid(); err != nil {
		return "", err
	}
	switch s.kind {
	case scalarString:
		return canonString(s.text)
	default:
		return s.text, nil
	}
}

// MarshalJSON 把标量序列化成它本身（字符串带引号、数字/布尔裸写）。
func (s Scalar) MarshalJSON() ([]byte, error) {
	canonical, err := s.canonical()
	if err != nil {
		return nil, err
	}
	return []byte(canonical), nil
}

// UnmarshalJSON 解码标量：只接受字符串 / 数字 / 布尔；null、数组、对象一律拒。
func (s *Scalar) UnmarshalJSON(raw []byte) error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return fmt.Errorf("%w: 标量为空", ErrInvalidSpec)
	}
	switch trimmed[0] {
	case '"':
		var v string
		if err := json.Unmarshal(trimmed, &v); err != nil {
			return fmt.Errorf("%w: 字符串标量无法解码：%v", ErrInvalidSpec, err)
		}
		scalar, err := NewStringScalar(v)
		if err != nil {
			return err
		}
		*s = scalar
		return nil
	case 't', 'f':
		var v bool
		if err := json.Unmarshal(trimmed, &v); err != nil {
			return fmt.Errorf("%w: 布尔标量无法解码：%v", ErrInvalidSpec, err)
		}
		*s = NewBoolScalar(v)
		return nil
	case 'n':
		return fmt.Errorf("%w: 标量不允许 null（未提供请省略该键）", ErrInvalidSpec)
	default:
		// 数字：用 UseNumber 保住原始文本，再套用十进制纪律。
		dec := json.NewDecoder(bytes.NewReader(trimmed))
		dec.UseNumber()
		var v any
		if err := dec.Decode(&v); err != nil {
			return fmt.Errorf("%w: 标量无法解码：%v", ErrInvalidSpec, err)
		}
		num, ok := v.(json.Number)
		if !ok {
			return fmt.Errorf("%w: 标量只允许字符串 / 数字 / 布尔，得到 %T", ErrInvalidSpec, v)
		}
		text, err := normalizeDecimalText(num.String())
		if err != nil {
			return err
		}
		*s = Scalar{kind: scalarNumber, text: text}
		return nil
	}
}

// canonicalNumber 把 float64 编成满足 §3.2.4 的定点文本；越界即拒（不取整）。
func canonicalNumber(v float64) (string, error) {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "", fmt.Errorf("%w: 数字标量必须是有限数，得到 %v", ErrInvalidSpec, v)
	}
	if v == 0 {
		return "0", nil
	}
	text := strconv.FormatFloat(v, 'f', -1, 64)
	return normalizeDecimalText(text)
}

// normalizeDecimalText 校验并规范化十进制文本：
//   - 禁止 `+` 前缀与 `-0`；
//   - 禁止科学计数法；
//   - 最多 MaxDecimalPlaces 位小数（超出即拒，不四舍五入）；
//   - 去掉末尾 0 与前导 0（整数部分写作 0）。
func normalizeDecimalText(raw string) (string, error) {
	if raw == "" {
		return "", fmt.Errorf("%w: 数字标量为空", ErrInvalidSpec)
	}
	if strings.ContainsAny(raw, "eE") {
		return "", fmt.Errorf("%w: 数字标量禁止科学计数法，得到 %q", ErrInvalidSpec, raw)
	}
	if strings.HasPrefix(raw, "+") {
		return "", fmt.Errorf("%w: 数字标量禁止 + 前缀，得到 %q", ErrInvalidSpec, raw)
	}

	neg := strings.HasPrefix(raw, "-")
	body := strings.TrimPrefix(raw, "-")
	intPart := body
	fracPart := ""
	if idx := strings.IndexByte(body, '.'); idx >= 0 {
		intPart, fracPart = body[:idx], body[idx+1:]
	}
	if intPart == "" && fracPart == "" {
		return "", fmt.Errorf("%w: 数字标量 %q 缺少数字", ErrInvalidSpec, raw)
	}
	for _, part := range []string{intPart, fracPart} {
		for i := 0; i < len(part); i++ {
			if part[i] < '0' || part[i] > '9' {
				return "", fmt.Errorf("%w: 数字标量 %q 含非数字字符", ErrInvalidSpec, raw)
			}
		}
	}

	// 去掉末尾 0；全为 0 的小数部分折算为空。
	fracPart = strings.TrimRight(fracPart, "0")
	if len(fracPart) > MaxDecimalPlaces {
		return "", fmt.Errorf("%w: 数字标量 %q 超过 %d 位小数（不四舍五入）", ErrInvalidSpec, raw, MaxDecimalPlaces)
	}
	// 去掉前导 0。
	intPart = strings.TrimLeft(intPart, "0")
	if intPart == "" {
		intPart = "0"
	}

	if neg && intPart == "0" && fracPart == "" {
		return "", fmt.Errorf("%w: 数字标量禁止 -0，得到 %q", ErrInvalidSpec, raw)
	}
	out := intPart
	if fracPart != "" {
		out += "." + fracPart
	}
	if neg {
		out = "-" + out
	}
	return out, nil
}

// parseDecimalText 校验已是规范形式的数字文本。
func parseDecimalText(text string) (string, error) {
	normalized, err := normalizeDecimalText(text)
	if err != nil {
		return "", err
	}
	if normalized != text {
		return "", fmt.Errorf("%w: 数字标量 %q 不是规范形式（应为 %q）", ErrInvalidSpec, text, normalized)
	}
	return normalized, nil
}

// canonScalarMap 把 `map[string]Scalar` 编成键升序、值标量的 canonical 对象。
func canonScalarMap(m map[string]Scalar) (string, error) {
	if m == nil {
		return "null", nil
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	keys = sortStringsCopy(keys)
	var b strings.Builder
	b.WriteByte('{')
	for i, k := range keys {
		if i > 0 {
			b.WriteByte(',')
		}
		key, err := canonString(k)
		if err != nil {
			return "", err
		}
		val, err := m[k].canonical()
		if err != nil {
			return "", fmt.Errorf("scalar %q：%w", k, err)
		}
		b.WriteString(key)
		b.WriteByte(':')
		b.WriteString(val)
	}
	b.WriteByte('}')
	return b.String(), nil
}

// validateScalarMap 校验标量映射：必须提供（nil 拒）、键不能空白、值必须自洽。
func validateScalarMap(field string, m map[string]Scalar) error {
	if m == nil {
		return fmt.Errorf("%w: %s 必填（未提供与空对象不是一回事；空对象请写 {}）", ErrInvalidSpec, field)
	}
	for k, v := range m {
		if strings.TrimSpace(k) == "" {
			return fmt.Errorf("%w: %s 含空白键", ErrInvalidSpec, field)
		}
		if err := v.Valid(); err != nil {
			return fmt.Errorf("%s[%q]：%w", field, k, err)
		}
	}
	return nil
}
