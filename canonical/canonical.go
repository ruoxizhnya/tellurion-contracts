package canonical

// Package canonical 是跨仓共享的 canonical 字节原语（**唯一一份**）。
//
// 口径（V3 M1 设计 §3.1 / §3.2）：
//
//	content_hash = lower_hex(sha256(domain_tag + "\n" + canonical_bytes))
//
// canonical_bytes 是**固定字段序、无空白**的 JSON 对象：
//
//   - 字段按调用方给的顺序写出（= 结构体声明序），不依赖 map 遍历序，不排序键名；
//   - 字符串按 JSON 标准转义，**不做 HTML 转义**（`<`/`>`/`&` 原样）；
//   - 数字只允许十进制定点：最多 6 位小数，**超出即报错、不四舍五入**；
//     `-0` 归一为 `0`；禁止科学计数法、NaN、Inf、`+` 前缀与前导 0；
//   - 键名由调用方保证是 `[a-z0-9_]`（本包不转义 Key），键名只能来自编译期常量。
//
// **本包只出字节原语，不出业务算法**（ADR-053 D4 裁定）：域标签、字段集合、
// 派生时机归各 owner 仓（`definition_hash` → strategy；`policy_hash` /
// `rebalance_hash` / `portfolio_snapshot_hash` → core）。消费仓不得重写这里的
// 字节规则；手写一份即第二权威。

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// ErrInvalidNumber 是「数字不符合 canonical 口径」的哨兵：
// NaN / Inf / 科学计数法 / 超过 6 位小数一律归到这里，调用方用
// `errors.Is(err, canonical.ErrInvalidNumber)` 判定。
var ErrInvalidNumber = errors.New("canonical: 数字不符合 canonical 口径")

// maxDecimalPlaces 是 canonical 允许的最大小数位数（设计 §3.2 规则 2）。
const maxDecimalPlaces = 6

// Field 是一个已编码的 canonical 对象字段。
//
// Key 由调用方保证是编译期常量 `[a-z0-9_]`，因此本包**不转义 Key**；
// Value 必须已经由 String / Number / IntArray / ObjectArray 等函数编码好。
type Field struct {
	Key   string
	Value string
}

// Object 按传入顺序拼出无空白 JSON 对象（`{}` / `{"k":v,...}`）。
func Object(fields []Field) string {
	var b strings.Builder
	b.WriteByte('{')
	for i, f := range fields {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteByte('"')
		b.WriteString(f.Key)
		b.WriteString(`":`)
		b.WriteString(f.Value)
	}
	b.WriteByte('}')
	return b.String()
}

// String 是 JSON 字符串编码：标准转义、不做 HTML 转义、去掉 Encode 的尾换行。
func String(s string) (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(s); err != nil {
		return "", fmt.Errorf("canonical: 字符串无法编码：%v", err)
	}
	// Encoder.Encode 在末尾写一个换行；canonical 不允许任何多余空白。
	return strings.TrimSuffix(buf.String(), "\n"), nil
}

// Number 编码有限浮点：十进制定点、最多 6 位小数、无科学计数法、`-0` → `"0"`。
//
// 越界（NaN / Inf / 超过 6 位小数）返回错误而不是取整：静默四舍五入会让
// 两个不同的冻结值落成同一个 hash。
func Number(v float64) (string, error) {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "", fmt.Errorf("%w: 必须是有限数，得到 %v", ErrInvalidNumber, v)
	}
	if v == 0 {
		// 同时吃掉 +0 与 -0：两者是同一个冻结值，必须同字节。
		return "0", nil
	}
	// FormatFloat 的 'f' 形态永不写科学计数法；剩下的位数与形态纪律交给下面统一判定。
	return normalizeDecimalText(strconv.FormatFloat(v, 'f', -1, 64))
}

// Float 是 Number 的别名（语义完全相同：`research` 里 canonFloat 的口径）。
func Float(v float64) (string, error) { return Number(v) }

// StringArray 编码字符串数组；调用方负责先排序/去重（本函数不排序）。
func StringArray(values []string) (string, error) {
	var b strings.Builder
	b.WriteByte('[')
	for i, v := range values {
		if i > 0 {
			b.WriteByte(',')
		}
		enc, err := String(v)
		if err != nil {
			return "", err
		}
		b.WriteString(enc)
	}
	b.WriteByte(']')
	return b.String(), nil
}

// ObjectArray 把已经编码好的对象串拼成数组（调用方负责排序）。
func ObjectArray(objects []string) string {
	var b strings.Builder
	b.WriteByte('[')
	for i, obj := range objects {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(obj)
	}
	b.WriteByte(']')
	return b.String()
}

// IntArray 编码整数数组；调用方负责先排序。
func IntArray(values []int64) string {
	var b strings.Builder
	b.WriteByte('[')
	for i, v := range values {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.FormatInt(v, 10))
	}
	b.WriteByte(']')
	return b.String()
}

// Hash 按域标签派生内容身份：sha256(tag + "\n" + canonicalBytes) → 小写 hex。
//
// 域标签归调用方（owner 仓）决定，本包不定义任何域标签。
func Hash(domainTag string, canonicalBytes []byte) string {
	sum := sha256.Sum256([]byte(domainTag + "\n" + string(canonicalBytes)))
	return hex.EncodeToString(sum[:])
}

// SortStrings 返回升序副本，不修改入参。
func SortStrings(values []string) []string {
	out := append([]string(nil), values...)
	sort.Strings(out)
	return out
}

// SortInt64 返回升序副本，不修改入参。
func SortInt64(values []int64) []int64 {
	out := append([]int64(nil), values...)
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// normalizeDecimalText 校验并规范化**已经过 FormatFloat**的十进制文本：
//   - 禁止 `+` 前缀、`-0` 与科学计数法；
//   - 最多 maxDecimalPlaces 位小数（超出即拒，不四舍五入）；
//   - 去掉末尾 0 与前导 0（整数部分写作 0）。
func normalizeDecimalText(raw string) (string, error) {
	if raw == "" {
		return "", fmt.Errorf("%w: 数字为空", ErrInvalidNumber)
	}
	if strings.ContainsAny(raw, "eE") {
		return "", fmt.Errorf("%w: 禁止科学计数法，得到 %q", ErrInvalidNumber, raw)
	}
	if strings.HasPrefix(raw, "+") {
		return "", fmt.Errorf("%w: 禁止 + 前缀，得到 %q", ErrInvalidNumber, raw)
	}

	neg := strings.HasPrefix(raw, "-")
	body := strings.TrimPrefix(raw, "-")
	intPart := body
	fracPart := ""
	if idx := strings.IndexByte(body, '.'); idx >= 0 {
		intPart, fracPart = body[:idx], body[idx+1:]
	}
	if intPart == "" && fracPart == "" {
		return "", fmt.Errorf("%w: %q 缺少数字", ErrInvalidNumber, raw)
	}
	for _, part := range []string{intPart, fracPart} {
		for i := 0; i < len(part); i++ {
			if part[i] < '0' || part[i] > '9' {
				return "", fmt.Errorf("%w: %q 含非数字字符", ErrInvalidNumber, raw)
			}
		}
	}

	// 去掉末尾 0；全为 0 的小数部分折算为空。
	fracPart = strings.TrimRight(fracPart, "0")
	if len(fracPart) > maxDecimalPlaces {
		return "", fmt.Errorf("%w: %q 超过 %d 位小数（不四舍五入）", ErrInvalidNumber, raw, maxDecimalPlaces)
	}
	// 去掉前导 0。
	intPart = strings.TrimLeft(intPart, "0")
	if intPart == "" {
		intPart = "0"
	}

	if neg && intPart == "0" && fracPart == "" {
		return "", fmt.Errorf("%w: 禁止 -0，得到 %q", ErrInvalidNumber, raw)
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
