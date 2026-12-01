package domain

import (
	"fmt"
	"strconv"
	"strings"
)

// 契约版本策略（V-28.P3）。
//
// 核心层（MarketBar 的字段集）与动态层（FeatureKey / FeatureCatalog）**各自独立
// 版本化**：给核心加一个字段不该逼所有特征重新登记，加一个特征也不该让核心
// 消费方升级。两类版本用同一套「主/次」语义，但兼容规则不同：
//
//   - 核心（core）：次版本只允许**加**字段，读者必须能忽略未知字段；主版本变更
//     表示删字段 / 改语义，旧读者必须拒绝（fail-closed），不得猜测。
//   - 动态（dynamic）：每个键自带 version，目录升级不改变既有键的语义；主版本
//     变更只要求「键的解析走新目录」，不构成读取方破坏。
//
// 判定是纯函数（ADR-0004：无 I/O、无时钟、无环境依赖）。

// ContractKind 是契约的层名。零值 "" 不是合法层。
type ContractKind string

const (
	// ContractKindCore 静态核心（MarketBar）。
	ContractKindCore ContractKind = "core"
	// ContractKindDynamic 动态层（特征键与目录）。
	ContractKindDynamic ContractKind = "dynamic"
)

var knownContractKinds = []ContractKind{ContractKindCore, ContractKindDynamic}

// Valid 报告层名是否在词表内。
func (k ContractKind) Valid() bool {
	for _, known := range knownContractKinds {
		if k == known {
			return true
		}
	}
	return false
}

// String 让 ContractKind 可直接进日志/错误信息。
func (k ContractKind) String() string { return string(k) }

// ContractVersion 是「主.次」版本号。零值 = 未声明。
//
// json tag 是 wire 承诺（CONTRACTS-REQ-01）：本类型嵌在 ContractDescriptor 里，
// 序列化成 {"major":1,"minor":2}。此前无 tag，JSON 键是 Go 名 `Major`/`Minor`，
// snake_case（或小写）对端会静默丢弃 —— 与 WalkForwardParams 同一个失效方式。
type ContractVersion struct {
	Major int `json:"major"`
	Minor int `json:"minor"`
}

// ParseContractVersion 解析 "1" / "1.2" 形态；缺失、负数、多余段一律报错。
func ParseContractVersion(raw string) (ContractVersion, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ContractVersion{}, fmt.Errorf("domain: 契约版本为空")
	}
	parts := strings.Split(trimmed, ".")
	if len(parts) > 2 {
		return ContractVersion{}, fmt.Errorf("domain: 契约版本 %q 段数过多（期望 \"major\" 或 \"major.minor\"）", raw)
	}
	major, err := strconv.Atoi(parts[0])
	if err != nil || major < 0 {
		return ContractVersion{}, fmt.Errorf("domain: 契约版本 %q 的主版本不是非负整数", raw)
	}
	minor := 0
	if len(parts) == 2 {
		minor, err = strconv.Atoi(parts[1])
		if err != nil || minor < 0 {
			return ContractVersion{}, fmt.Errorf("domain: 契约版本 %q 的次版本不是非负整数", raw)
		}
	}
	return ContractVersion{Major: major, Minor: minor}, nil
}

// String 还原成 "major.minor"。
func (v ContractVersion) String() string {
	return strconv.Itoa(v.Major) + "." + strconv.Itoa(v.Minor)
}

// Compare 返回 -1 / 0 / 1（按主版本、再按次版本比较）。
func (v ContractVersion) Compare(other ContractVersion) int {
	switch {
	case v.Major != other.Major:
		if v.Major < other.Major {
			return -1
		}
		return 1
	case v.Minor != other.Minor:
		if v.Minor < other.Minor {
			return -1
		}
		return 1
	default:
		return 0
	}
}

// Compatibility 是一次「读者要求的版本 → 提供方给出的版本」判定结果。
type Compatibility struct {
	// Compatible 报告读者能否直接消费提供方的形状。
	Compatible bool
	// Breaking 报告这次升级是否破坏了读取方（主版本变更）。
	Breaking bool
	// Reason 是给实现者看的说明（不写「版本不兼容」四个字就完事）。
	Reason string
}

// CheckCompatibility 判定某层从 required 升到 provided 是否兼容。
//
// 核心层：主版本相同才兼容；提供方次版本更低说明读者要求的新字段不存在 ⇒ 不兼容。
// 动态层：主版本变更仍可兼容（键自带版本，解析走新目录），但会标记 Breaking
// 以便调用方刷新目录缓存。
func CheckCompatibility(kind ContractKind, required, provided ContractVersion) Compatibility {
	if !kind.Valid() {
		return Compatibility{Reason: fmt.Sprintf("未知契约层 %q（已知：core/dynamic）", kind)}
	}
	if required.Major == 0 && required.Minor == 0 {
		return Compatibility{Reason: "读者未声明要求的契约版本"}
	}
	if provided.Compare(required) < 0 {
		if provided.Major < required.Major {
			return Compatibility{
				Breaking: true,
				Reason: fmt.Sprintf("%s 契约主版本不足：需要 %s，提供 %s（主版本变更不得静默兼容）",
					kind, required, provided),
			}
		}
		return Compatibility{
			Reason: fmt.Sprintf("%s 契约次版本不足：需要 %s，提供 %s（读者要求的字段在该版本不存在）",
				kind, required, provided),
		}
	}
	if kind == ContractKindDynamic {
		return Compatibility{
			Compatible: true,
			Breaking:   provided.Major != required.Major,
			Reason: fmt.Sprintf("%s 契约版本 %s → %s：动态键各自带版本，读取兼容",
				kind, required, provided),
		}
	}
	if provided.Major != required.Major {
		return Compatibility{
			Breaking: true,
			Reason: fmt.Sprintf("%s 契约主版本变更：需要 %s，提供 %s（删字段/改语义，旧读者必须拒绝）",
				kind, required, provided),
		}
	}
	return Compatibility{
		Compatible: true,
		Reason:     fmt.Sprintf("%s 契约 %s → %s：次版本只增字段，读取兼容", kind, required, provided),
	}
}

// ContractDescriptor 是一条契约的名字、层与当前版本。
type ContractDescriptor struct {
	Name    string          `json:"name"`
	Kind    ContractKind    `json:"kind"`
	Version ContractVersion `json:"version"`
}

// ContractRegistry 是进程内的契约版本登记表：声明 + 升级判定。
//
// 它不是真相源（版本随契约仓发版走），而是让「不兼容升级」在**启动时**暴露：
// 装配方声明自己要求哪个版本，登记表回答能不能继续。
type ContractRegistry struct {
	declared map[string]ContractDescriptor
}

// NewContractRegistry 返回空登记表。
func NewContractRegistry() *ContractRegistry {
	return &ContractRegistry{declared: make(map[string]ContractDescriptor)}
}

// Declare 登记一条契约；同名重复登记（哪怕版本相同）返回错误，
// 因为重复声明意味着两处配置在争同一份真相。
func (r *ContractRegistry) Declare(d ContractDescriptor) error {
	if d.Name == "" {
		return fmt.Errorf("domain: 契约声明缺少 name")
	}
	if !d.Kind.Valid() {
		return fmt.Errorf("domain: 契约 %q 的 kind 未声明或非法：%q", d.Name, d.Kind)
	}
	if d.Version.Major == 0 && d.Version.Minor == 0 {
		return fmt.Errorf("domain: 契约 %q 的 version 未声明", d.Name)
	}
	if existing, ok := r.declared[d.Name]; ok {
		return fmt.Errorf("domain: 契约 %q 已声明为 %s v%s，拒绝重复声明为 %s v%s",
			d.Name, existing.Kind, existing.Version, d.Kind, d.Version)
	}
	r.declared[d.Name] = d
	return nil
}

// CheckUpgrade 判定登记表里 name 的已声明版本能否被 provided 满足。
// 未声明的契约返回不兼容（未声明 = 不承诺，不得按默认放行）。
func (r *ContractRegistry) CheckUpgrade(name string, provided ContractVersion) Compatibility {
	d, ok := r.declared[name]
	if !ok {
		return Compatibility{Reason: fmt.Sprintf("契约 %q 未登记，无法判定版本兼容性", name)}
	}
	return CheckCompatibility(d.Kind, d.Version, provided)
}
