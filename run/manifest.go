package run

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/ruoxizhnya/tellurion-contracts/domain"
	"github.com/ruoxizhnya/tellurion-contracts/domain/market"
)

// 策略声明（V-29.P1）。
//
// 目的只有一个：把「缺特征 / 错参数 / 数据依赖不存在」的成本从「跑数小时后」
// 提前到「启动瞬间」。因此声明的每一项都必须**可机械核对**，而不是叙述性
// 说明文字：
//
//   - `required_features` 声明策略要读哪些特征键（名称 + 类型 + 单位）；
//   - `params` 声明参数 schema（类型、取值范围、是否必填、默认值）；
//   - `data_dependencies` 声明数据依赖（数据集、频率、最大陈旧度）；
//   - `frequency` / `universe` 声明运行口径。
//
// 本文件只做**形状与自洽**校验（纯函数，零 I/O，ADR-0004）。「特征在不在目录里」
// 「参数有没有越界」这些需要外部真相的判定属于执行侧启动校验（core `pkg/strategy`），
// 契约层不建第二份目录。

// ParamType 是参数值类型词表。
type ParamType string

const (
	// ParamTypeString 字符串参数。
	ParamTypeString ParamType = "string"
	// ParamTypeNumber 数值参数（整数与浮点共用；范围由 Min/Max 约束）。
	ParamTypeNumber ParamType = "number"
	// ParamTypeBool 布尔参数。
	ParamTypeBool ParamType = "bool"
)

var knownParamTypes = []ParamType{ParamTypeString, ParamTypeNumber, ParamTypeBool}

// Valid 报告参数类型是否在词表内。
func (p ParamType) Valid() bool {
	for _, k := range knownParamTypes {
		if p == k {
			return true
		}
	}
	return false
}

// String 让 ParamType 可直接进日志/错误信息。
func (p ParamType) String() string { return string(p) }

// FeatureRequirement 是策略声明读取的一条特征。
type FeatureRequirement struct {
	// Name 是特征名（与特征目录一致）。
	Name string `json:"name"`
	// DType 是期望的值类型；与目录登记不一致即启动失败。
	DType domain.DType `json:"dtype"`
	// Unit 是期望的单位；与目录登记不一致即启动失败（单位错是最难发现的错）。
	Unit string `json:"unit"`
	// Required 为 false 时允许缺失（策略必须自己处理缺失分支）。
	Required bool `json:"required"`
}

// ParamSchema 是一个策略参数的声明。
type ParamSchema struct {
	Name string    `json:"name"`
	Type ParamType `json:"type"`
	// Min / Max 只对 number 有意义；nil = 该侧无界。
	Min *float64 `json:"min,omitempty"`
	Max *float64 `json:"max,omitempty"`
	// Required 为 true 时请求必须显式给出该参数（不得只靠默认值）。
	Required bool `json:"required"`
	// Default 是默认值；类型必须与 Type 一致（nil 表示无默认值）。
	Default any `json:"default,omitempty"`
}

// DataDependency 是策略声明的一条数据依赖。
type DataDependency struct {
	// Dataset 是数据集名（与数据目录登记一致）。
	Dataset string `json:"dataset"`
	// Frequency 是需要的频率口径。
	Frequency market.Frequency `json:"frequency"`
	// MaxStalenessSeconds 是允许的最大陈旧度（秒）；0 = 不限制。
	MaxStalenessSeconds int64 `json:"max_staleness_seconds"`
}

// StrategyManifest 是策略的完整声明。
type StrategyManifest struct {
	StrategyID       string               `json:"strategy_id"`
	Version          string               `json:"version"`
	Frequency        market.Frequency     `json:"frequency"`
	Universe         []string             `json:"universe"`
	RequiredFeatures []FeatureRequirement `json:"required_features"`
	Params           []ParamSchema        `json:"params"`
	DataDependencies []DataDependency     `json:"data_dependencies"`
}

// Validate 校验声明自身是否自洽。
//
// 拒绝项（E-V29-1「缺特征启动失败」的契约侧入口）：
//   - 缺 strategy_id / version / frequency 或频率不在词表内；
//   - required_features 为空、含空名、类型/单位未声明、或同名重复；
//   - params 含空名、类型未声明、同名重复、Min>Max、Default 类型不符或越界；
//   - data_dependencies 含空数据集名、非法频率、负陈旧度；
//   - universe 含空项或重复项。
func (m StrategyManifest) Validate() error {
	if strings.TrimSpace(m.StrategyID) == "" {
		return fmt.Errorf("run: StrategyManifest 缺少 strategy_id")
	}
	if strings.TrimSpace(m.Version) == "" {
		return fmt.Errorf("run: StrategyManifest(%s) 缺少 version", m.StrategyID)
	}
	if !m.Frequency.Valid() {
		return fmt.Errorf("run: StrategyManifest(%s) 的 frequency 未声明或非法：%q", m.StrategyID, m.Frequency)
	}
	if len(m.RequiredFeatures) == 0 {
		return fmt.Errorf("run: StrategyManifest(%s) 未声明任何 required_features（无声明 = 运行期隐式读取，禁止启动）", m.StrategyID)
	}
	featureNames := make(map[string]bool, len(m.RequiredFeatures))
	for i, f := range m.RequiredFeatures {
		if strings.TrimSpace(f.Name) == "" {
			return fmt.Errorf("run: StrategyManifest(%s) 的 required_features[%d] 缺少 name", m.StrategyID, i)
		}
		if !f.DType.Valid() {
			return fmt.Errorf("run: StrategyManifest(%s) 的 required_features[%d](%s) dtype 未声明或非法：%q",
				m.StrategyID, i, f.Name, f.DType)
		}
		if strings.TrimSpace(f.Unit) == "" {
			return fmt.Errorf("run: StrategyManifest(%s) 的 required_features[%d](%s) 缺少 unit",
				m.StrategyID, i, f.Name)
		}
		if featureNames[f.Name] {
			return fmt.Errorf("run: StrategyManifest(%s) 的 required_features 重复声明 %q", m.StrategyID, f.Name)
		}
		featureNames[f.Name] = true
	}
	paramNames := make(map[string]bool, len(m.Params))
	for i, p := range m.Params {
		if strings.TrimSpace(p.Name) == "" {
			return fmt.Errorf("run: StrategyManifest(%s) 的 params[%d] 缺少 name", m.StrategyID, i)
		}
		if !p.Type.Valid() {
			return fmt.Errorf("run: StrategyManifest(%s) 的 params[%d](%s) type 未声明或非法：%q",
				m.StrategyID, i, p.Name, p.Type)
		}
		if paramNames[p.Name] {
			return fmt.Errorf("run: StrategyManifest(%s) 的 params 重复声明 %q", m.StrategyID, p.Name)
		}
		paramNames[p.Name] = true
		if p.Min != nil && p.Max != nil && *p.Min > *p.Max {
			return fmt.Errorf("run: StrategyManifest(%s) 的 params[%d](%s) min(%v) 大于 max(%v)",
				m.StrategyID, i, p.Name, *p.Min, *p.Max)
		}
		if p.Type != ParamTypeNumber && (p.Min != nil || p.Max != nil) {
			return fmt.Errorf("run: StrategyManifest(%s) 的 params[%d](%s) 类型为 %s，不能声明数值范围",
				m.StrategyID, i, p.Name, p.Type)
		}
		if err := validateDefault(m.StrategyID, p); err != nil {
			return err
		}
	}
	for i, d := range m.DataDependencies {
		if strings.TrimSpace(d.Dataset) == "" {
			return fmt.Errorf("run: StrategyManifest(%s) 的 data_dependencies[%d] 缺少 dataset", m.StrategyID, i)
		}
		if !d.Frequency.Valid() {
			return fmt.Errorf("run: StrategyManifest(%s) 的 data_dependencies[%d](%s) frequency 未声明或非法：%q",
				m.StrategyID, i, d.Dataset, d.Frequency)
		}
		if d.MaxStalenessSeconds < 0 {
			return fmt.Errorf("run: StrategyManifest(%s) 的 data_dependencies[%d](%s) max_staleness_seconds 为负",
				m.StrategyID, i, d.Dataset)
		}
	}
	seenUniverse := make(map[string]bool, len(m.Universe))
	for i, sym := range m.Universe {
		if strings.TrimSpace(sym) == "" {
			return fmt.Errorf("run: StrategyManifest(%s) 的 universe[%d] 为空", m.StrategyID, i)
		}
		if seenUniverse[sym] {
			return fmt.Errorf("run: StrategyManifest(%s) 的 universe 重复出现 %q", m.StrategyID, sym)
		}
		seenUniverse[sym] = true
	}
	return nil
}

// validateDefault 校验默认值与声明类型一致且落在范围内。
func validateDefault(strategyID string, p ParamSchema) error {
	if p.Default == nil {
		return nil
	}
	switch p.Type {
	case ParamTypeNumber:
		v, ok := toFloat(p.Default)
		if !ok {
			return fmt.Errorf("run: StrategyManifest(%s) 的 params[%q] 默认值 %T 不是数值", strategyID, p.Name, p.Default)
		}
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return fmt.Errorf("run: StrategyManifest(%s) 的 params[%q] 默认值非有限数", strategyID, p.Name)
		}
		if p.Min != nil && v < *p.Min {
			return fmt.Errorf("run: StrategyManifest(%s) 的 params[%q] 默认值 %v 小于 min %v", strategyID, p.Name, v, *p.Min)
		}
		if p.Max != nil && v > *p.Max {
			return fmt.Errorf("run: StrategyManifest(%s) 的 params[%q] 默认值 %v 大于 max %v", strategyID, p.Name, v, *p.Max)
		}
	case ParamTypeString:
		if _, ok := p.Default.(string); !ok {
			return fmt.Errorf("run: StrategyManifest(%s) 的 params[%q] 默认值 %T 不是 string", strategyID, p.Name, p.Default)
		}
	case ParamTypeBool:
		if _, ok := p.Default.(bool); !ok {
			return fmt.Errorf("run: StrategyManifest(%s) 的 params[%q] 默认值 %T 不是 bool", strategyID, p.Name, p.Default)
		}
	}
	return nil
}

// toFloat 把常见数值宽度折成 float64；非数值返回 ok=false。
func toFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int32:
		return float64(n), true
	case int64:
		return float64(n), true
	default:
		return 0, false
	}
}

// FeatureNames 返回 required_features 的名称（升序），便于启动校验比对目录。
func (m StrategyManifest) FeatureNames() []string {
	out := make([]string, 0, len(m.RequiredFeatures))
	for _, f := range m.RequiredFeatures {
		out = append(out, f.Name)
	}
	sort.Strings(out)
	return out
}

// FeatureRequirement 按名字查询（不存在返回 ok=false）。
func (m StrategyManifest) FeatureRequirement(name string) (FeatureRequirement, bool) {
	for _, f := range m.RequiredFeatures {
		if f.Name == name {
			return f, true
		}
	}
	return FeatureRequirement{}, false
}
