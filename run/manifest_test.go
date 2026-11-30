package run

import (
	"strings"
	"testing"

	"github.com/ruoxizhnya/tellurion-contracts/domain"
	"github.com/ruoxizhnya/tellurion-contracts/domain/market"
)

func validManifest() StrategyManifest {
	min := 0.0
	max := 1.0
	return StrategyManifest{
		StrategyID: "momentum_value",
		Version:    "1.0.0",
		Frequency:  market.Freq1d,
		Universe:   []string{"600000.SH", "000001.SZ"},
		RequiredFeatures: []FeatureRequirement{
			{Name: "pe_ttm", DType: domain.DTypeFloat64, Unit: "ratio", Required: true},
			{Name: "mom_20d", DType: domain.DTypeFloat64, Unit: "ratio", Required: true},
		},
		Params: []ParamSchema{
			{Name: "max_position", Type: ParamTypeNumber, Min: &min, Max: &max, Required: true, Default: 0.1},
			{Name: "rebalance", Type: ParamTypeString, Required: true, Default: "weekly"},
			{Name: "long_only", Type: ParamTypeBool, Default: true},
		},
		DataDependencies: []DataDependency{
			{Dataset: "ohlcv_daily_qfq", Frequency: market.Freq1d, MaxStalenessSeconds: 86400},
		},
	}
}

// TestManifest 钉住「声明缺失即拒绝启动」：合法声明通过，缺项/自相矛盾逐条拒绝。
func TestManifest(t *testing.T) {
	m := validManifest()
	if err := m.Validate(); err != nil {
		t.Fatalf("合法声明被拒: %v", err)
	}
	if got := m.FeatureNames(); len(got) != 2 || got[0] != "mom_20d" || got[1] != "pe_ttm" {
		t.Fatalf("FeatureNames 未按名字升序: %v", got)
	}
	if _, ok := m.FeatureRequirement("pe_ttm"); !ok {
		t.Fatal("FeatureRequirement 查不到已声明的特征")
	}
	if _, ok := m.FeatureRequirement("nope"); ok {
		t.Fatal("未声明的特征不得被查到")
	}

	badMin, badMax := 2.0, 1.0
	cases := []struct {
		name string
		mut  func(*StrategyManifest)
		want string
	}{
		{"缺 strategy_id", func(m *StrategyManifest) { m.StrategyID = "" }, "strategy_id"},
		{"缺 version", func(m *StrategyManifest) { m.Version = "" }, "version"},
		{"非法频率", func(m *StrategyManifest) { m.Frequency = "5m" }, "frequency"},
		{"无特征声明", func(m *StrategyManifest) { m.RequiredFeatures = nil }, "required_features"},
		{"特征缺单位", func(m *StrategyManifest) { m.RequiredFeatures[0].Unit = "" }, "unit"},
		{"特征类型非法", func(m *StrategyManifest) { m.RequiredFeatures[0].DType = "" }, "dtype"},
		{"特征重复", func(m *StrategyManifest) {
			m.RequiredFeatures = append(m.RequiredFeatures, m.RequiredFeatures[0])
		}, "重复声明"},
		{"参数缺类型", func(m *StrategyManifest) { m.Params[0].Type = "" }, "type"},
		{"参数 min>max", func(m *StrategyManifest) { m.Params[0].Min = &badMin; m.Params[0].Max = &badMax }, "大于 max"},
		{"默认值越界", func(m *StrategyManifest) { big := 5.0; m.Params[0].Default = big }, "大于 max"},
		{"默认值类型不符", func(m *StrategyManifest) { m.Params[1].Default = 1 }, "不是 string"},
		{"非数值声明范围", func(m *StrategyManifest) { m.Params[2].Min = &badMax }, "不能声明数值范围"},
		{"数据依赖非法频率", func(m *StrategyManifest) { m.DataDependencies[0].Frequency = "" }, "frequency"},
		{"负陈旧度", func(m *StrategyManifest) { m.DataDependencies[0].MaxStalenessSeconds = -1 }, "max_staleness_seconds"},
		{"universe 重复", func(m *StrategyManifest) { m.Universe = []string{"600000.SH", "600000.SH"} }, "重复出现"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mut := validManifest()
			tc.mut(&mut)
			err := mut.Validate()
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("期望错误含 %q，得到 %v", tc.want, err)
			}
		})
	}
}
