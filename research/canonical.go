package research

// canonical.go 只保留本包**自己的**东西：五个研究域标签，以及通往共享字节
// 原语包 `canonical/` 的薄封装。
//
// 字节规则（字段序以外的一切）**只有一份实现**，住在 `canonical/`：
//
//	content_hash = lower_hex(sha256(domain_tag + "\n" + canonical_bytes))
//
// 这里没有任何编码算法：canonObject / canonString / canonFloat / canonInt /
// canonStrings / canonInts / canonObjectArray / hashCanonical / sortStringsCopy /
// sortInt64Copy 一律委托 `canonical`，语义与报错文本保持不变（错误一律包进
// ErrInvalidSpec，调用方仍可用 `errors.Is(err, research.ErrInvalidSpec)` 判定）。
//
// 域标签逐字节冻结。换标签 = 换 hash 语义 = 新版本；同一字节在不同对象下因
// 域标签不同而必得不同 hash，禁止跨对象复用。

import (
	"fmt"

	"github.com/ruoxizhnya/tellurion-contracts/canonical"
)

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

// canonObject 按声明顺序拼出无空白 JSON 对象（编码本身委托 canonical.Object）。
func canonObject(fields []canonField) string {
	shared := make([]canonical.Field, len(fields))
	for i, f := range fields {
		shared[i] = canonical.Field{Key: f.key, Value: f.value}
	}
	return canonical.Object(shared)
}

// canonString 是 JSON 字符串编码：标准转义、不做 HTML 转义。
func canonString(s string) (string, error) {
	out, err := canonical.String(s)
	if err != nil {
		return "", fmt.Errorf("%w: 字符串无法编码：%v", ErrInvalidSpec, err)
	}
	return out, nil
}

// canonStrings 编码字符串数组；调用方负责先排序/去重（本函数不排序）。
func canonStrings(values []string) (string, error) {
	out, err := canonical.StringArray(values)
	if err != nil {
		return "", fmt.Errorf("%w: 字符串数组无法编码：%v", ErrInvalidSpec, err)
	}
	return out, nil
}

// canonInts 编码整数数组；调用方负责先排序。
func canonInts(values []int64) string { return canonical.IntArray(values) }

// canonFloat 编码有限浮点：定点、最多 6 位小数、`-0` 归一为 `0`，超出即拒。
func canonFloat(v float64) (string, error) {
	out, err := canonical.Float(v)
	if err != nil {
		return "", fmt.Errorf("%w: 数字 %v 不满足 canonical 口径（最多 6 位小数、超出即拒、不四舍五入）：%v",
			ErrInvalidSpec, v, err)
	}
	return out, nil
}

// canonInt 编码单个整数：委托 canonical.IntArray 的唯一编码实现（去掉数组括号）。
func canonInt(v int) string {
	encoded := canonical.IntArray([]int64{int64(v)})
	return encoded[1 : len(encoded)-1]
}

// canonObjectArray 把已经编码好的对象串拼成数组。
func canonObjectArray(objects []string) string { return canonical.ObjectArray(objects) }

// hashCanonical 按域标签派生 content_hash。
func hashCanonical(domainTag string, canonicalBytes []byte) string {
	return canonical.Hash(domainTag, canonicalBytes)
}

// sortStringsCopy 返回升序副本，不修改调用方切片。
func sortStringsCopy(values []string) []string { return canonical.SortStrings(values) }

// sortInt64Copy 返回升序副本，不修改调用方切片。
func sortInt64Copy(values []int64) []int64 { return canonical.SortInt64(values) }
