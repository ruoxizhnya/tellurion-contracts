package research

// canonical.go 是研究协议的 canonical bytes 与版本化域标签 hash 的唯一实现。
//
// 口径（设计 §3）：
//
//	content_hash = lower_hex(sha256(domain_tag + "\n" + canonical_bytes))
//
// canonical_bytes 是**固定字段序、无空白**的 JSON 对象：
//
//   - UTF-8、无 BOM、只允许 `\n`（本文件不写换行，字符串内的换行按 JSON 转义）；
//   - 对象字段按结构体声明顺序写出，不依赖 map 遍历序；
//   - 字符串按 JSON 标准转义，不做 HTML 转义（`<`/`>`/`&` 原样）；
//   - 数字只允许整数 / 十进制定点：浮点用 `strconv.FormatFloat(…, 'f', -1, 64)`，
//     禁止科学计数法；NaN/Inf 在 Validate 阶段已拒；
//   - 数组排序逐字段定义：Symbols / CounterHypotheses / ForbiddenScope /
//     PrimaryMetrics / SecondaryMetrics / RandomSeeds / ParameterSpace 键升序，
//     其余数组保持声明顺序；
//   - 日期固定 `YYYY-MM-DD`，时间戳固定 RFC3339 UTC（`Z` 结尾）；
//   - 可空字段统一写 `null`（指针 nil），不省略键。
//
// 编码只在这里做一次；任何消费仓若自己手写 canonical，就会在第一次排序差异时
// 产出两个都「看着合理」的 hash。

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// 域标签，逐字节冻结。换标签 = 换 hash 语义 = 新版本。
//
// 同一字节在不同对象下因域标签不同而必得不同 hash；禁止跨对象复用。
const (
	// DomainResearchSpecHash 是 ResearchSpec.content_hash 的域标签。
	DomainResearchSpecHash = "tellurion.research.research_spec/v1"
	// DomainUniverseSpecHash 是 UniverseSpec.content_hash 的域标签。
	DomainUniverseSpecHash = "tellurion.research.universe_spec/v1"
	// DomainLabelSpecHash 是 LabelSpec.content_hash 的域标签。
	DomainLabelSpecHash = "tellurion.research.label_spec/v1"
	// DomainResearchProtocolHash 是 ResearchProtocol.content_hash 的域标签。
	DomainResearchProtocolHash = "tellurion.research.research_protocol/v1"
	// DomainProtocolRefHash 是 ProtocolRef 自身的引用身份 hash 的域标签。
	//
	// 注意：ProtocolRef.content_hash 指向**被引用协议**的 hash；本标签派生的
	// 是「这个引用三元组本身」的身份，供幂等键/审计使用，不写回 content_hash。
	DomainProtocolRefHash = "tellurion.research.protocol_ref/v1"
)

// canonField 是一个已编码的 canonical 对象字段。
//
// key 只来自本包的编译期常量（[a-z0-9_]），因此不做转义；value 必须已由
// canonString / canonInt / canonFloat / canonObject 等函数编码。
type canonField struct {
	key   string
	value string
}

// canonObject 按声明顺序拼出无空白 JSON 对象。
func canonObject(fields []canonField) string {
	var b strings.Builder
	b.WriteByte('{')
	for i, f := range fields {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteByte('"')
		b.WriteString(f.key)
		b.WriteString(`":`)
		b.WriteString(f.value)
	}
	b.WriteByte('}')
	return b.String()
}

// canonString 是 JSON 字符串编码：标准转义、不做 HTML 转义。
func canonString(s string) (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(s); err != nil {
		return "", fmt.Errorf("%w: 字符串无法编码：%v", ErrInvalidSpec, err)
	}
	out := buf.String()
	// Encoder.Encode 在末尾写一个换行；canonical 不允许任何多余空白。
	return strings.TrimSuffix(out, "\n"), nil
}

// canonStrings 编码字符串数组；调用方负责先排序/去重（本函数不排序）。
func canonStrings(values []string) (string, error) {
	var b strings.Builder
	b.WriteByte('[')
	for i, v := range values {
		if i > 0 {
			b.WriteByte(',')
		}
		enc, err := canonString(v)
		if err != nil {
			return "", err
		}
		b.WriteString(enc)
	}
	b.WriteByte(']')
	return b.String(), nil
}

// canonInts 编码整数数组；调用方负责先排序。
func canonInts(values []int64) string {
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

// canonFloat 编码有限浮点：只允许十进制定点，最多 6 位小数；-0 归一为 0。
//
// 越界（NaN/Inf、超过 6 位小数）返回错误而不是取整：静默四舍五入会让
// 两个不同的冻结值落成同一个 hash。
func canonFloat(v float64) (string, error) {
	return canonicalNumber(v)
}

// canonInt 编码整数。
func canonInt(v int) string { return strconv.Itoa(v) }

// canonObjectArray 把已经编码好的对象串拼成数组。
func canonObjectArray(objects []string) string {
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

// hashCanonical 按域标签派生 content_hash。
func hashCanonical(domainTag string, canonical []byte) string {
	sum := sha256.Sum256([]byte(domainTag + "\n" + string(canonical)))
	return hex.EncodeToString(sum[:])
}

// sortStringsCopy 返回升序副本，不修改调用方切片。
func sortStringsCopy(values []string) []string {
	out := append([]string(nil), values...)
	sort.Strings(out)
	return out
}

// sortInt64Copy 返回升序副本，不修改调用方切片。
func sortInt64Copy(values []int64) []int64 {
	out := append([]int64(nil), values...)
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}
