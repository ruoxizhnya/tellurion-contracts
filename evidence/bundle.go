package evidence

// bundle.go 是策略级证据聚合读模型的形状（`EvidenceBundle`，V3 M2 T1a，`v0.27.0`）。
//
// 与 `pack.go` 的分工（设计 `v3-0-m2-implementation-design.md` §3.1）：
//
//   - `Pack` 是 **run 级**证据包：一次读取的逐类结论，类目是原四类；
//   - `Bundle` 是 **策略级**聚合：按 `definition_hash` + `protocol_ref` 把 7 类
//     结论聚成一份可被迁移账本引用的读模型（**不物化、不重算**）。
//
// 三条提取出来的机械判据（本包只判形状，判定结果归 owner 仓）：
//
//  1. **7 类必须齐全**：`items` 恰好覆盖 `BundleClasses()` 全集且不重复。
//     缺证据不是「少一行」，而是一条 `absent` 条目 —— 省略会让「没查」与
//     「查了没有」再次混成一个形状。
//  2. **identity 由内容派生**：`evidence_id` 稳定（迁移账本用它引用策略→协议），
//     `content_hash` 覆盖内容（不含两个身份字段自身，避免自引用）。
//  3. **coverage 不得状态互借**：三值是 items 的函数，不是调用方的自由裁量。
//     有 `unavailable` 却写 `complete`、有 `absent` 却写 `complete` 一律拒。
//
// canonical 字节规则**只有一份**，住在 `canonical/`（`Object` 固定字段序 +
// `Hash(domainTag, bytes)`）。本文件不写任何编码算法，只决定字段序与域标签：
//
//	evidence_id  = lower_hex(sha256("tellurion.evidence.bundle_id/v1" + "\n" + {"definition_hash","protocol_ref"}))[0:32]
//	content_hash = lower_hex(sha256("tellurion.evidence.bundle_content/v1" + "\n" + {"definition_hash","protocol_ref","counts","items"}))
//
// 两条纪律：`items` 在 canonical 里按**类名升序**排列（与结构体里的书写顺序无关），
// 每条只写 `class,status,ref,hash,reason` 五个键（结论本体 `shadow`/`oos` 不进
// bundle hash —— 它属于 run 级结论，bundle 只引用坐标与指纹）。
//
// 本包零 I/O、零时钟、零存储（ADR-0004）。

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/ruoxizhnya/tellurion-contracts/canonical"
)

// 域标签逐字节冻结：换标签 = 换 hash 语义 = 必须升版本，不得就地改。
const (
	// bundleIDDomain 是 `evidence_id` 的域标签（设计 §4）。
	bundleIDDomain = "tellurion.evidence.bundle_id/v1"
	// bundleContentDomain 是 bundle `content_hash` 的域标签（设计 §4）。
	bundleContentDomain = "tellurion.evidence.bundle_content/v1"
)

// bundleClassOrder 是 bundle 类目的**固定顺序**（7 类，与 `Class` 的 8 值闭集不同：
// `v1_elements` 是 run 级文件报告，不参与策略级聚合）。
var bundleClassOrder = []Class{
	ClassStrategyIdentity,
	ClassShadowComparison,
	ClassOOSConclusion,
	ClassBatchEventDiff,
	ClassInvestmentValidation,
	ClassTechnicalValidation,
	ClassTrialCounts,
}

// BundleClasses 返回 bundle 类目的固定顺序**拷贝**（7 类）。
//
// 调用方拿到的是副本：改它不会污染本包的冻结顺序。顺序本身是契约的一部分
// （读面按它排表格），因此不排序、不按字母序重排。
func BundleClasses() []Class {
	out := make([]Class, len(bundleClassOrder))
	copy(out, bundleClassOrder)
	return out
}

// isBundleClass 报告 class 是否属于 bundle 的 7 类（`v1_elements` 不在其内）。
func isBundleClass(c Class) bool {
	for _, known := range bundleClassOrder {
		if c == known {
			return true
		}
	}
	return false
}

// isBundleOnlyClass 报告 class 是否只属于 bundle（run 级 `Pack` 不得出现）。
//
// `valid` 类目有 8 个值，其中 4 个是 bundle 专有：run 包收到它们必须点名拒绝，
// 否则「run 级证据包」会被悄悄放宽成「策略级聚合」。
func isBundleOnlyClass(c Class) bool {
	switch c {
	case ClassBatchEventDiff, ClassInvestmentValidation, ClassTechnicalValidation, ClassTrialCounts:
		return true
	default:
		return false
	}
}

// Coverage 是 bundle 的覆盖结论（三值闭集，优先级 unavailable > incomplete > complete）。
type Coverage string

const (
	// CoverageComplete：7 类全是 present（唯一允许谈「齐全」的取值）。
	CoverageComplete Coverage = "complete"
	// CoverageIncomplete：没有 unavailable，但至少一类 absent。
	CoverageIncomplete Coverage = "incomplete"
	// CoverageUnavailable：至少一类读不到（优先级最高，不得降级为 absent/incomplete）。
	CoverageUnavailable Coverage = "unavailable"
)

// Valid 报告是否三值之一（零值 `""` → false）。
func (c Coverage) Valid() bool {
	return c == CoverageComplete || c == CoverageIncomplete || c == CoverageUnavailable
}

// TrialCounts 是试验/修订计数快照（生产者 orchestration，落 bundle 的 `counts`）。
//
// 计数的语义是「各状态各几次」，不是「成功率」：本包不派生比率、不四舍五入。
// `attempts` 是分母，其余各项是落在该状态上的次数；**各项之和不得超过 attempts**，
// 否则同一次试验被记进两个状态。
type TrialCounts struct {
	// SourceRef 是计数快照的来源坐标（哪个账本/哪次聚合，必填）。
	SourceRef string `json:"source_ref"`
	// Attempts 是试验总次数（分母，>= 其余各项之和）。
	Attempts int `json:"attempts"`
	// Failed 是失败次数。
	Failed int `json:"failed"`
	// Inconclusive 是结论不确定的次数。
	Inconclusive int `json:"inconclusive"`
	// EnvironmentFailed 是环境失败（数据/机器/依赖）的次数。
	EnvironmentFailed int `json:"environment_failed"`
	// Uncovered 是未覆盖（做了但没有可用结论）的次数。
	Uncovered int `json:"uncovered"`
	// Amendments 是协议修订次数（修订不是试验，但占用同一次试验的注意力预算）。
	Amendments int `json:"amendments"`
}

// Validate 校验计数快照：来源必填、各项非负、`attempts` 不小于其余各项之和。
func (t TrialCounts) Validate() error {
	if strings.TrimSpace(t.SourceRef) == "" {
		return fmt.Errorf("counts.source_ref 必填（计数必须说明是哪份快照）")
	}
	for _, field := range []struct {
		name  string
		value int
	}{
		{"counts.attempts", t.Attempts},
		{"counts.failed", t.Failed},
		{"counts.inconclusive", t.Inconclusive},
		{"counts.environment_failed", t.EnvironmentFailed},
		{"counts.uncovered", t.Uncovered},
		{"counts.amendments", t.Amendments},
	} {
		if field.value < 0 {
			return fmt.Errorf("%s 不能为负，得到 %d", field.name, field.value)
		}
	}
	sum := t.Failed + t.Inconclusive + t.EnvironmentFailed + t.Uncovered + t.Amendments
	if sum > t.Attempts {
		return fmt.Errorf("counts 各项之和 %d 超过 attempts=%d（同一次试验不得记进两个状态）", sum, t.Attempts)
	}
	return nil
}

// canonicalBytes 编码计数对象（字段序 = 结构体声明序，整数不带小数位）。
func (t TrialCounts) canonicalBytes() (string, error) {
	sourceRef, err := canonical.String(t.SourceRef)
	if err != nil {
		return "", fmt.Errorf("counts.source_ref 无法编码：%v", err)
	}
	intField := func(v int) string { return strconv.FormatInt(int64(v), 10) }
	return canonical.Object([]canonical.Field{
		{Key: "source_ref", Value: sourceRef},
		{Key: "attempts", Value: intField(t.Attempts)},
		{Key: "failed", Value: intField(t.Failed)},
		{Key: "inconclusive", Value: intField(t.Inconclusive)},
		{Key: "environment_failed", Value: intField(t.EnvironmentFailed)},
		{Key: "uncovered", Value: intField(t.Uncovered)},
		{Key: "amendments", Value: intField(t.Amendments)},
	}), nil
}

// Bundle 是策略级证据聚合读模型（`GET /api/evidence-bundles/{definition_hash}` 的响应体）。
//
// `items` 恰好 7 条、覆盖 `BundleClasses()` 全集且不重复；`coverage` 必须是 items 的
// 函数（见 `Validate`）。bundle **不落表**：实时聚合，本结构体只是它的 wire 形状。
type Bundle struct {
	// EvidenceID 是稳定身份（32 位小写 hex），必须等于 `ComputeEvidenceID(DefinitionHash, ProtocolRef)`。
	//
	// 迁移账本按它引用「这条策略在这份协议下的证据」；内容变了它不变，所以它不能当内容指纹。
	EvidenceID string `json:"evidence_id"`
	// ContentHash 是内容指纹（64 位小写 hex），必须等于 `ComputeContentHash()` 的返回值。
	ContentHash string `json:"content_hash"`
	// StrategyRef 是被聚合的策略引用（必填）。
	StrategyRef string `json:"strategy_ref"`
	// DefinitionHash 是策略定义身份（64 位小写 hex，strategy 仓派生）。
	DefinitionHash string `json:"definition_hash"`
	// ProtocolRef 是研究协议引用（必填；bundle 只覆盖「经协议提交的 run」）。
	ProtocolRef string `json:"protocol_ref"`
	// Items 是逐类证据结论（恰好 7 条，覆盖 `BundleClasses()` 全集）。
	Items []PackItem `json:"items"`
	// Counts 是试验/修订计数快照。
	Counts TrialCounts `json:"counts"`
	// Coverage 是覆盖结论，必须与 Items 的实际状态一致。
	Coverage Coverage `json:"coverage"`
	// Unresolved 是阻断项名字（与迁移门禁的 `Missing` 同名）；空数组合法，但必须去重且升序。
	Unresolved []string `json:"unresolved"`
}

// Validate 校验 bundle 的形状与自洽（逐条点名缺什么，不留给消费方补默认值）。
//
// 顺序是刻意的：先身份（谁、哪份协议、哪版策略），再计数，再 items（7 类），
// 然后 coverage（items 的函数），最后两个派生身份与 unresolved。
func (b Bundle) Validate() error {
	if strings.TrimSpace(b.StrategyRef) == "" {
		return fmt.Errorf("strategy_ref 必填（bundle 必须说明聚合的是哪条策略）")
	}
	if err := validateLowerHex("definition_hash", b.DefinitionHash, 64); err != nil {
		return err
	}
	if strings.TrimSpace(b.ProtocolRef) == "" {
		return fmt.Errorf("protocol_ref 必填（bundle 只覆盖经研究协议提交的 run）")
	}
	if err := b.Counts.Validate(); err != nil {
		return err
	}
	if !b.Coverage.Valid() {
		return fmt.Errorf("coverage %q 不在三值内（complete / incomplete / unavailable）", b.Coverage)
	}

	if len(b.Items) == 0 {
		return fmt.Errorf("items 不得为空：缺类也必须写一条 absent，省略会让「没查」与「查了没有」混成一个形状")
	}
	seen := make(map[Class]bool, len(b.Items))
	for _, item := range b.Items {
		if err := item.Validate(); err != nil {
			return err
		}
		if !isBundleClass(item.Class) {
			return fmt.Errorf("class %s 不是 bundle 类目（bundle 只收 %s 这 7 类，v1_elements 属于 run 级证据包）", item.Class, joinClasses(BundleClasses()))
		}
		if seen[item.Class] {
			return fmt.Errorf("class %s 在 bundle.items 里重复出现（缺类写 absent，不得并列两条让人挑着信）", item.Class)
		}
		seen[item.Class] = true
	}
	var missing []string
	for _, class := range bundleClassOrder {
		if !seen[class] {
			missing = append(missing, string(class))
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("bundle.items 缺少类目 %s（7 类必须齐全，缺的写成 absent）", strings.Join(missing, "、"))
	}

	if want := coverageOf(b.Items); b.Coverage != want {
		return fmt.Errorf("coverage=%s 与 items 的实际状态 %s 不一致（任一 unavailable ⇒ unavailable；否则任一 absent ⇒ incomplete；否则 complete）：状态不得互借", b.Coverage, want)
	}

	if err := validateLowerHex("evidence_id", b.EvidenceID, 32); err != nil {
		return err
	}
	wantID, err := ComputeEvidenceID(b.DefinitionHash, b.ProtocolRef)
	if err != nil {
		return fmt.Errorf("evidence_id 无法复算：%v", err)
	}
	if b.EvidenceID != wantID {
		return fmt.Errorf("evidence_id=%q 与 ComputeEvidenceID(definition_hash, protocol_ref)=%q 不一致（身份必须内容派生）", b.EvidenceID, wantID)
	}

	if err := validateLowerHex("content_hash", b.ContentHash, 64); err != nil {
		return err
	}
	wantHash, err := b.ComputeContentHash()
	if err != nil {
		return fmt.Errorf("content_hash 无法复算：%v", err)
	}
	if b.ContentHash != wantHash {
		return fmt.Errorf("content_hash=%q 与复算值 %q 不一致（内容指纹必须由内容派生，不得自报）", b.ContentHash, wantHash)
	}

	for i, name := range b.Unresolved {
		if strings.TrimSpace(name) == "" {
			return fmt.Errorf("unresolved[%d] 是空白（阻断项必须点名）", i)
		}
		if i > 0 && name <= b.Unresolved[i-1] {
			return fmt.Errorf("unresolved 必须去重且升序，unresolved[%d]=%q 不大于前一项 %q", i, name, b.Unresolved[i-1])
		}
	}
	return nil
}

// ComputeContentHash 用内容派生 bundle 指纹（64 位小写 hex）。
//
// canonical 字段序固定 `definition_hash, protocol_ref, counts, items`；
// `items` 按**类名升序**（`sort.Slice` 按 string）排列，每条字段序固定
// `class, status, ref, hash, reason`（空值写 `""`，不省略键）。
// **排除** `evidence_id` 与 `content_hash` 自身，避免自引用。
func (b Bundle) ComputeContentHash() (string, error) {
	definitionHash, err := canonical.String(b.DefinitionHash)
	if err != nil {
		return "", fmt.Errorf("definition_hash 无法编码：%v", err)
	}
	protocolRef, err := canonical.String(b.ProtocolRef)
	if err != nil {
		return "", fmt.Errorf("protocol_ref 无法编码：%v", err)
	}
	counts, err := b.Counts.canonicalBytes()
	if err != nil {
		return "", err
	}
	items, err := canonicalItems(b.Items)
	if err != nil {
		return "", err
	}
	body := canonical.Object([]canonical.Field{
		{Key: "definition_hash", Value: definitionHash},
		{Key: "protocol_ref", Value: protocolRef},
		{Key: "counts", Value: counts},
		{Key: "items", Value: items},
	})
	return canonical.Hash(bundleContentDomain, []byte(body)), nil
}

// ComputeEvidenceID 派生 bundle 的稳定身份（32 位小写 hex = 域标签 hash 的前 32 字符）。
//
// 域标签 `tellurion.evidence.bundle_id/v1`，canonical 对象
// `{"definition_hash":…,"protocol_ref":…}`。入参为空即拒：空 `definition_hash`
// 派生出的身份会与「缺失」这个事实绑定，无法与任何真实策略对上。
func ComputeEvidenceID(definitionHash, protocolRef string) (string, error) {
	if strings.TrimSpace(definitionHash) == "" {
		return "", fmt.Errorf("definition_hash 必填（身份不能由空串派生）")
	}
	if strings.TrimSpace(protocolRef) == "" {
		return "", fmt.Errorf("protocol_ref 必填（身份不能由空串派生）")
	}
	def, err := canonical.String(definitionHash)
	if err != nil {
		return "", fmt.Errorf("definition_hash 无法编码：%v", err)
	}
	ref, err := canonical.String(protocolRef)
	if err != nil {
		return "", fmt.Errorf("protocol_ref 无法编码：%v", err)
	}
	body := canonical.Object([]canonical.Field{
		{Key: "definition_hash", Value: def},
		{Key: "protocol_ref", Value: ref},
	})
	full := canonical.Hash(bundleIDDomain, []byte(body))
	return full[:32], nil
}

// canonicalItems 编码 items 数组：按类名升序，每条只写五个字段。
func canonicalItems(items []PackItem) (string, error) {
	sorted := make([]PackItem, len(items))
	copy(sorted, items)
	sort.Slice(sorted, func(i, j int) bool { return string(sorted[i].Class) < string(sorted[j].Class) })
	objects := make([]string, len(sorted))
	for i, item := range sorted {
		class, err := canonical.String(string(item.Class))
		if err != nil {
			return "", fmt.Errorf("items[%d].class 无法编码：%v", i, err)
		}
		status, err := canonical.String(string(item.Status))
		if err != nil {
			return "", fmt.Errorf("items[%d].status 无法编码：%v", i, err)
		}
		ref, err := canonical.String(item.Ref)
		if err != nil {
			return "", fmt.Errorf("items[%d].ref 无法编码：%v", i, err)
		}
		hash, err := canonical.String(item.Hash)
		if err != nil {
			return "", fmt.Errorf("items[%d].hash 无法编码：%v", i, err)
		}
		reason, err := canonical.String(item.Reason)
		if err != nil {
			return "", fmt.Errorf("items[%d].reason 无法编码：%v", i, err)
		}
		objects[i] = canonical.Object([]canonical.Field{
			{Key: "class", Value: class},
			{Key: "status", Value: status},
			{Key: "ref", Value: ref},
			{Key: "hash", Value: hash},
			{Key: "reason", Value: reason},
		})
	}
	return canonical.ObjectArray(objects), nil
}

// coverageOf 由 items 派生覆盖结论（三值优先级：unavailable > incomplete > complete）。
func coverageOf(items []PackItem) Coverage {
	anyAbsent := false
	for _, item := range items {
		switch item.Status {
		case StatusUnavailable:
			return CoverageUnavailable
		case StatusAbsent:
			anyAbsent = true
		}
	}
	if anyAbsent {
		return CoverageIncomplete
	}
	return CoverageComplete
}

// validateLowerHex 校验「小写 hex + 定长」的身份字段（32 / 64）。
func validateLowerHex(field, value string, length int) error {
	if value == "" {
		return fmt.Errorf("%s 必填（身份缺失即拒，不得用空串补）", field)
	}
	if len(value) != length {
		return fmt.Errorf("%s 必须是 %d 位小写 hex，得到 %d 位 %q", field, length, len(value), value)
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return fmt.Errorf("%s 必须是 %d 位小写 hex，第 %d 位 %q 不合法", field, length, i, string(c))
		}
	}
	return nil
}

// joinClasses 把类目列表渲染成 `a / b / c` 的点名串。
func joinClasses(classes []Class) string {
	parts := make([]string, len(classes))
	for i, class := range classes {
		parts[i] = string(class)
	}
	return strings.Join(parts, " / ")
}
