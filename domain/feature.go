package domain

import (
	"fmt"
	"sort"
	"time"
)

// 动态层：强类型特征键与目录（V-28.P2 / V-19.P1）。
//
// 一个特征的身份由六项构成（高层 V-19.P1）：name / dtype / unit / owner /
// visible_at_rule / version。缺任何一项都无法回答「这个数从哪来、什么时候可见、
// 谁负责、换了算法没有」——而这四个问题正是回测结论能否复现的全部前提。
//
// 类型安全在这里是**双向**的：
//   - 写：FeatureKey[T] 的 dtype 由 T 推导，不能手写成别的类型；
//   - 读：Resolve[T] 校验目录登记的 dtype 与 T 一致，不一致当场报错，
//     而不是把 float64 断言成 int64 得到一个静默截断的数字。

// DType 是特征值的数据类型词表。零值 "" 不是合法类型。
type DType string

const (
	// DTypeFloat64 连续值（收益率、因子值、比率）。
	DTypeFloat64 DType = "float64"
	// DTypeInt64 整数计数（成交笔数、持仓天数）。
	DTypeInt64 DType = "int64"
	// DTypeBool 布尔标记（停牌、可交易）。
	DTypeBool DType = "bool"
	// DTypeString 分类值（行业、板块、状态名）。
	DTypeString DType = "string"
	// DTypeTime 时间点（事件时间、披露时间）。
	DTypeTime DType = "time"
)

var knownDTypes = []DType{DTypeFloat64, DTypeInt64, DTypeBool, DTypeString, DTypeTime}

// Valid 报告类型是否在词表内。
func (d DType) Valid() bool {
	for _, k := range knownDTypes {
		if d == k {
			return true
		}
	}
	return false
}

// String 让 DType 可直接进日志/错误信息。
func (d DType) String() string { return string(d) }

// DTypeOf 返回 Go 类型 T 对应的特征值类型。
//
// 只接受词表内的五种；其它类型（含指针、结构体）返回错误 —— 让它们进来
// 等于允许「随便什么都能当特征」，类型安全就退化成注释。
func DTypeOf[T any]() (DType, error) {
	var zero T
	switch any(zero).(type) {
	case float64:
		return DTypeFloat64, nil
	case int64:
		return DTypeInt64, nil
	case bool:
		return DTypeBool, nil
	case string:
		return DTypeString, nil
	case time.Time:
		return DTypeTime, nil
	default:
		return "", fmt.Errorf("domain: 不支持的特征值类型 %T（词表：float64/int64/bool/string/time）", zero)
	}
}

// FeatureKeySpec 是特征键的声明输入（六项身份的原始值）。
type FeatureKeySpec struct {
	// Name 是特征名（全目录唯一）。
	Name string
	// Unit 是值单位（如 "CNY" / "ratio" / "share"）。必填：无量纲也写 "dimensionless"。
	Unit string
	// Owner 是负责该特征计算与口径的模块/人。必填：出了问题必须能找到人。
	Owner string
	// VisibleAtRule 是该特征的可见性规则（可见性口径名，如 "after_close" / "announcement_day"）。
	// 必填：缺可见性规则的特征在事件内核里无法判定 PIT。
	VisibleAtRule string
	// Version 是该特征口径的版本（从 1 起）。改算法 = 新版本。
	Version int
}

func (s FeatureKeySpec) validate() error {
	if s.Name == "" {
		return fmt.Errorf("domain: 特征键缺少 name")
	}
	if s.Unit == "" {
		return fmt.Errorf("domain: 特征 %q 缺少 unit（无量纲请写 dimensionless）", s.Name)
	}
	if s.Owner == "" {
		return fmt.Errorf("domain: 特征 %q 缺少 owner", s.Name)
	}
	if s.VisibleAtRule == "" {
		return fmt.Errorf("domain: 特征 %q 缺少 visible_at_rule", s.Name)
	}
	if s.Version <= 0 {
		return fmt.Errorf("domain: 特征 %q 的 version 必须为正，得到 %d", s.Name, s.Version)
	}
	return nil
}

// FeatureKey 是强类型特征键：同一个 name 只能以唯一的 dtype 被引用。
//
// 字段全未导出、只能经 NewFeatureKey（或目录 Resolve）构造 —— 「手写一个
// 名字字符串当键」在类型上不成立，这正是「魔术字符串禁止」的落地方式。
type FeatureKey[T any] struct {
	name          string
	dtype         DType
	unit          string
	owner         string
	visibleAtRule string
	version       int
}

// NewFeatureKey 由声明构造强类型键；dtype 从 T 推导，不接受调用方指定。
func NewFeatureKey[T any](spec FeatureKeySpec) (FeatureKey[T], error) {
	if err := spec.validate(); err != nil {
		return FeatureKey[T]{}, err
	}
	dtype, err := DTypeOf[T]()
	if err != nil {
		return FeatureKey[T]{}, err
	}
	return FeatureKey[T]{
		name:          spec.Name,
		dtype:         dtype,
		unit:          spec.Unit,
		owner:         spec.Owner,
		visibleAtRule: spec.VisibleAtRule,
		version:       spec.Version,
	}, nil
}

// Name 是特征名。
func (k FeatureKey[T]) Name() string { return k.name }

// DType 是值类型。
func (k FeatureKey[T]) DType() DType { return k.dtype }

// Unit 是值单位。
func (k FeatureKey[T]) Unit() string { return k.unit }

// Owner 是口径负责人。
func (k FeatureKey[T]) Owner() string { return k.owner }

// VisibleAtRule 是可见性规则名。
func (k FeatureKey[T]) VisibleAtRule() string { return k.visibleAtRule }

// Version 是口径版本。
func (k FeatureKey[T]) Version() int { return k.version }

// IsZero 报告这是否是零值键（未构造的键）。零值键不得参与读写。
func (k FeatureKey[T]) IsZero() bool { return k.name == "" }

// FeatureLifecycle 是特征的登记生命周期（V-19.P3 的形状部分）。
//
// 生命周期状态**住在账本**（core `pkg/mining` 的因子登记簿，ADR-045 D2）；
// 本枚举只是跨仓共享的取值词表，目录不自行维护第二份真相。
type FeatureLifecycle string

const (
	// FeatureLifecycleRegistered 已登记、尚未批准参与计算。
	FeatureLifecycleRegistered FeatureLifecycle = "registered"
	// FeatureLifecycleActive 可用：可被策略声明与读取。
	FeatureLifecycleActive FeatureLifecycle = "active"
	// FeatureLifecycleDeprecated 已弃用：保留读取兼容期，读取必须告警。
	FeatureLifecycleDeprecated FeatureLifecycle = "deprecated"
	// FeatureLifecycleRetired 已退役：不可再被引用。
	FeatureLifecycleRetired FeatureLifecycle = "retired"
)

var knownLifecycles = []FeatureLifecycle{
	FeatureLifecycleRegistered,
	FeatureLifecycleActive,
	FeatureLifecycleDeprecated,
	FeatureLifecycleRetired,
}

// Valid 报告生命周期取值是否在词表内。
func (l FeatureLifecycle) Valid() bool {
	for _, k := range knownLifecycles {
		if l == k {
			return true
		}
	}
	return false
}

// String 让 FeatureLifecycle 可直接进日志/错误信息。
func (l FeatureLifecycle) String() string { return string(l) }

// FeatureCatalogEntry 是目录里的一条登记（形状层；真相在因子登记簿）。
type FeatureCatalogEntry struct {
	Name          string           `json:"name"`
	DType         DType            `json:"dtype"`
	Unit          string           `json:"unit"`
	Owner         string           `json:"owner"`
	VisibleAtRule string           `json:"visible_at_rule"`
	Version       int              `json:"version"`
	Lifecycle     FeatureLifecycle `json:"lifecycle"`
}

// FeatureCatalog 是进程内的特征目录：只做「名字 → 身份」的唯一登记与查表。
//
// 它不是真相源，是真相源（因子登记簿）在本进程的只读投影：登记写入由
// 账本驱动（ADR-045 D1/D8），目录只拒绝自相矛盾的投影（同名不同类型）。
type FeatureCatalog struct {
	entries map[string]FeatureCatalogEntry
}

// NewFeatureCatalog 返回空目录。
func NewFeatureCatalog() *FeatureCatalog {
	return &FeatureCatalog{entries: make(map[string]FeatureCatalogEntry)}
}

// Register 登记一条特征身份。
//
// 拒绝项（E-V19-2「类型错误拒绝」的入口）：
//   - 缺 name / unit / owner / visible_at_rule 或 version<=0；
//   - dtype / lifecycle 不在词表内；
//   - 同名但 dtype 不同（同一个名字指向两种类型，读侧必然错一半）；
//   - 同名同类型但版本或口径不同（那是**新版本**，不是重复登记）；
//   - 已退役的特征不重新登记（要复活必须走新版本）。
//
// 幂等：完全相同的条目重复登记返回 nil。
func (c *FeatureCatalog) Register(entry FeatureCatalogEntry) error {
	if err := (FeatureKeySpec{
		Name:          entry.Name,
		Unit:          entry.Unit,
		Owner:         entry.Owner,
		VisibleAtRule: entry.VisibleAtRule,
		Version:       entry.Version,
	}).validate(); err != nil {
		return err
	}
	if !entry.DType.Valid() {
		return fmt.Errorf("domain: 特征 %q 的 dtype 未声明或非法：%q", entry.Name, entry.DType)
	}
	if !entry.Lifecycle.Valid() {
		return fmt.Errorf("domain: 特征 %q 的 lifecycle 未声明或非法：%q", entry.Name, entry.Lifecycle)
	}
	if existing, ok := c.entries[entry.Name]; ok {
		if existing == entry {
			return nil
		}
		if existing.DType != entry.DType {
			return fmt.Errorf("domain: 特征 %q 已登记为 %s，拒绝再以 %s 登记（同名不同类型会让读侧错一半）",
				entry.Name, existing.DType, entry.DType)
		}
		if existing.Lifecycle == FeatureLifecycleRetired {
			return fmt.Errorf("domain: 特征 %q 已退役，不得原地复活（复活必须走新版本）", entry.Name)
		}
		return fmt.Errorf("domain: 特征 %q 已登记为 v%d（unit=%q owner=%q rule=%q），拒绝以 v%d（unit=%q owner=%q rule=%q）覆盖",
			entry.Name, existing.Version, existing.Unit, existing.Owner, existing.VisibleAtRule,
			entry.Version, entry.Unit, entry.Owner, entry.VisibleAtRule)
	}
	c.entries[entry.Name] = entry
	return nil
}

// RegisterKey 用强类型键登记（dtype 由键的 T 决定，不接受调用方另行声明）。
func RegisterKey[T any](c *FeatureCatalog, key FeatureKey[T], lifecycle FeatureLifecycle) error {
	if key.IsZero() {
		return fmt.Errorf("domain: 不能登记零值特征键")
	}
	return c.Register(FeatureCatalogEntry{
		Name:          key.Name(),
		DType:         key.DType(),
		Unit:          key.Unit(),
		Owner:         key.Owner(),
		VisibleAtRule: key.VisibleAtRule(),
		Version:       key.Version(),
		Lifecycle:     lifecycle,
	})
}

// Lookup 返回登记项；不存在返回 ok=false（不构造假的零值条目）。
func (c *FeatureCatalog) Lookup(name string) (FeatureCatalogEntry, bool) {
	entry, ok := c.entries[name]
	return entry, ok
}

// Entries 返回按 name 升序的登记项副本（目录对外只读）。
func (c *FeatureCatalog) Entries() []FeatureCatalogEntry {
	out := make([]FeatureCatalogEntry, 0, len(c.entries))
	for _, e := range c.entries {
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Resolve 按名字解析出强类型键，并校验目录登记的 dtype 与 T 一致。
//
// 这一条是「类型不匹配在边界拒绝」的读侧实现：`Resolve[int64]("pe")` 在 pe
// 登记为 float64 时当场报错，而不是返回一个值被截断的键。
func Resolve[T any](c *FeatureCatalog, name string) (FeatureKey[T], error) {
	entry, ok := c.Lookup(name)
	if !ok {
		return FeatureKey[T]{}, fmt.Errorf("domain: 特征 %q 未登记（未登记特征不可发现、不可读取）", name)
	}
	want, err := DTypeOf[T]()
	if err != nil {
		return FeatureKey[T]{}, err
	}
	if entry.DType != want {
		return FeatureKey[T]{}, fmt.Errorf("domain: 特征 %q 登记为 %s，不能按 %s 解析", name, entry.DType, want)
	}
	if entry.Lifecycle == FeatureLifecycleRetired {
		return FeatureKey[T]{}, fmt.Errorf("domain: 特征 %q 已退役，不可读取", name)
	}
	return FeatureKey[T]{
		name:          entry.Name,
		dtype:         entry.DType,
		unit:          entry.Unit,
		owner:         entry.Owner,
		visibleAtRule: entry.VisibleAtRule,
		version:       entry.Version,
	}, nil
}
