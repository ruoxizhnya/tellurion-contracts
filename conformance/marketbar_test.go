package conformance

// V-28.P6：核心（MarketBar）与动态层（FeatureKey）的契约用例。
//
// 与 conformance_test.go 分工：那里是已有的费率/可见性/run_spec 语料，
// 这里只跑 marketbar_shape / feature_key_shape 两类。语料仍在同一份
// cases.json 里（唯一真相），断言住在契约侧本文件。
//
// 判据只有一条：**同一个 input，三仓实现必须得到同一个结论**。所以用例
// 的 expect 只写「能否通过 + 失败原因片段」，不写实现细节。

import (
	"strings"
	"testing"

	"github.com/ruoxizhnya/tellurion-contracts/domain"
	"github.com/ruoxizhnya/tellurion-contracts/domain/market"
)

// TestMarketBarContract 是 V-28.P6 的入口（§3 E-V28-1 的契约侧证据）。
func TestMarketBarContract(t *testing.T) {
	cases, err := loadCases(".")
	if err != nil {
		t.Fatalf("加载契约语料失败: %v", err)
	}

	handlers := map[string]func(*testing.T, caseSpec){
		"marketbar_shape":   checkMarketBarShape,
		"feature_key_shape": checkFeatureKeyShape,
	}

	ran := 0
	for _, c := range cases {
		c := c
		handler, ok := handlers[c.Kind]
		if !ok {
			continue
		}
		if !declaresSide(c.Sides, "contracts") {
			t.Fatalf("用例 %q 的 kind %q 声明在契约侧却未声明 contracts 侧", c.ID, c.Kind)
		}
		ran++
		t.Run(c.ID, func(t *testing.T) { handler(t, c) })
	}
	if ran == 0 {
		t.Fatalf("契约侧一条 marketbar/feature 用例都没执行 —— 语料与断言脱节")
	}
}

func checkMarketBarShape(t *testing.T, c caseSpec) {
	t.Helper()
	var in struct {
		TimestampUTCms int64   `json:"timestamp_utc_ms"`
		Symbol         string  `json:"symbol"`
		Open           float64 `json:"open"`
		High           float64 `json:"high"`
		Low            float64 `json:"low"`
		Close          float64 `json:"close"`
		Volume         float64 `json:"volume"`
		IsTradable     bool    `json:"is_tradable"`
		AdjustFactor   float64 `json:"adjust_factor"`
		TradingStatus  string  `json:"trading_status"`
		Frequency      string  `json:"frequency"`
		VisibleAt      string  `json:"visible_at"`
		PriceUnit      string  `json:"price_unit"`
		VolumeUnit     string  `json:"volume_unit"`
	}
	var want struct {
		OK            bool   `json:"ok"`
		ErrorContains string `json:"error_contains"`
	}
	decodePair(t, c, &in, &want)

	_, err := market.NewMarketBar(market.MarketBarFields{
		TimestampUTCms: in.TimestampUTCms,
		Symbol:         in.Symbol,
		Open:           in.Open,
		High:           in.High,
		Low:            in.Low,
		Close:          in.Close,
		Volume:         in.Volume,
		IsTradable:     in.IsTradable,
		AdjustFactor:   in.AdjustFactor,
		TradingStatus:  market.TradingStatus(in.TradingStatus),
		Frequency:      market.Frequency(in.Frequency),
		VisibleAt:      parseTimeArg(t, c, "visible_at", in.VisibleAt),
		PriceUnit:      market.PriceUnit(in.PriceUnit),
		VolumeUnit:     market.VolumeUnit(in.VolumeUnit),
	})
	requireOutcome(t, c, err, want.OK, want.ErrorContains)
}

func checkFeatureKeyShape(t *testing.T, c caseSpec) {
	t.Helper()
	var in struct {
		Name          string `json:"name"`
		DType         string `json:"dtype"`
		Unit          string `json:"unit"`
		Owner         string `json:"owner"`
		VisibleAtRule string `json:"visible_at_rule"`
		Version       int    `json:"version"`
	}
	var want struct {
		OK            bool   `json:"ok"`
		DType         string `json:"dtype"`
		ErrorContains string `json:"error_contains"`
	}
	decodePair(t, c, &in, &want)

	// dtype 由调用方的 Go 类型决定（这正是强类型键的意义）：语料里的 dtype
	// 用于选一个**具体类型**来构造键，然后比对推导结果。
	var err error
	switch in.DType {
	case string(domain.DTypeFloat64):
		var key domain.FeatureKey[float64]
		key, err = domain.NewFeatureKey[float64](domain.FeatureKeySpec{
			Name: in.Name, Unit: in.Unit, Owner: in.Owner,
			VisibleAtRule: in.VisibleAtRule, Version: in.Version,
		})
		if err == nil && string(key.DType()) != want.DType {
			t.Fatalf("用例 %q: 推导 dtype = %s，期望 %s", c.ID, key.DType(), want.DType)
		}
	default:
		// 未知 dtype 在契约侧必须拒绝：这里用不支持的值类型（[]float64）构造，
		// 与 core 侧「类型不在词表即拒绝」同一结论。
		_, err = domain.NewFeatureKey[[]float64](domain.FeatureKeySpec{
			Name: in.Name, Unit: in.Unit, Owner: in.Owner,
			VisibleAtRule: in.VisibleAtRule, Version: in.Version,
		})
	}
	requireOutcome(t, c, err, want.OK, want.ErrorContains)
}

// requireOutcome 把「错误与否」与「错误原因片段」一起核对。
func requireOutcome(t *testing.T, c caseSpec, err error, wantOK bool, wantContains string) {
	t.Helper()
	if wantOK {
		if err != nil {
			t.Fatalf("用例 %q: 期望通过，实际报错: %v", c.ID, err)
		}
		return
	}
	if err == nil {
		t.Fatalf("用例 %q: 期望拒绝，实际通过", c.ID)
	}
	if wantContains != "" && !strings.Contains(err.Error(), wantContains) {
		t.Fatalf("用例 %q: 错误信息缺少 %q，得到 %v", c.ID, wantContains, err)
	}
}
