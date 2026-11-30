package market

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func validFields() MarketBarFields {
	return MarketBarFields{
		TimestampUTCms: time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC).UnixMilli(),
		Symbol:         "600000.SH",
		Open:           10,
		High:           10.5,
		Low:            9.8,
		Close:          10.2,
		Volume:         1_000_000,
		IsTradable:     true,
		AdjustFactor:   1.02,
		TradingStatus:  TradingStatusTrading,
		Frequency:      Freq1d,
		VisibleAt:      time.Date(2026, 11, 30, 15, 0, 0, 0, AsiaShanghai),
		PriceUnit:      PriceUnitCNYPerShare,
		VolumeUnit:     VolumeUnitShare,
	}
}

// TestMarketBar 钉住静态核心的两件事：字段集可读且只读；线格式往返不改值。
func TestMarketBar(t *testing.T) {
	bar, err := NewMarketBar(validFields())
	if err != nil {
		t.Fatalf("NewMarketBar 意外报错: %v", err)
	}
	if bar.Symbol() != "600000.SH" || bar.Close() != 10.2 || bar.Volume() != 1_000_000 {
		t.Fatalf("访问器返回值不符: %+v", bar)
	}
	if !bar.VisibleBy(time.Date(2026, 11, 30, 15, 0, 0, 0, AsiaShanghai)) {
		t.Fatal("收盘时刻应可见")
	}
	if bar.VisibleBy(time.Date(2026, 11, 30, 14, 59, 0, 0, AsiaShanghai)) {
		t.Fatal("收盘前不可见（知识时间未到）")
	}

	raw, err := json.Marshal(bar)
	if err != nil {
		t.Fatalf("Marshal 报错: %v", err)
	}
	for _, key := range []string{
		"timestamp_utc_ms", "symbol", "open", "high", "low", "close", "volume",
		"is_tradable", "adjust_factor", "trading_status", "frequency", "visible_at",
		"price_unit", "volume_unit",
	} {
		if !strings.Contains(string(raw), `"`+key+`"`) {
			t.Errorf("线格式缺少字段 %q：%s", key, raw)
		}
	}
	var back MarketBar
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatalf("Unmarshal 报错: %v", err)
	}
	if back.Symbol() != bar.Symbol() || back.Close() != bar.Close() ||
		!back.VisibleAt().Equal(bar.VisibleAt()) || back.VolumeUnit() != bar.VolumeUnit() {
		t.Fatalf("往返后值改变：%+v vs %+v", back, bar)
	}
	if bar.Open() != 10 || bar.High() != 10.5 || bar.Low() != 9.8 || !bar.IsTradable() ||
		bar.AdjustFactor() != 1.02 || bar.TradingStatus() != TradingStatusTrading ||
		bar.Frequency() != Freq1d || bar.PriceUnit() != PriceUnitCNYPerShare ||
		bar.TimestampUTCms() != validFields().TimestampUTCms {
		t.Fatalf("OHLC/状态访问器不符: %+v", bar)
	}
	if err := json.Unmarshal([]byte(`{"symbol":"x"}`), &back); err == nil {
		t.Fatal("缺字段的 JSON 必须拒绝反序列化（不得补零通过）")
	}
	if err := json.Unmarshal([]byte(`{"timestamp_utc_ms":1,"symbol":"600000.SH","open":10,"high":10,"low":10,"close":10,"volume":0,"is_tradable":true,"adjust_factor":1,"trading_status":"trading","frequency":"1d","visible_at":"2026-11-30T15:00:00+08:00","price_unit":"CNY/share","volume_unit":"share","extra":1}`), &back); err == nil {
		t.Fatal("未知字段必须拒绝（反序列化不是绕过不变量的后门）")
	}
}

// TestMarketBarRejectsInvalid 逐条钉住构造校验：不完整/不自洽的 bar 一律拒绝。
func TestMarketBarRejectsInvalid(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*MarketBarFields)
		want   string
	}{
		{"缺 symbol", func(f *MarketBarFields) { f.Symbol = "" }, "缺少 symbol"},
		{"缺时间", func(f *MarketBarFields) { f.TimestampUTCms = 0 }, "timestamp_utc_ms"},
		{"缺频率", func(f *MarketBarFields) { f.Frequency = "" }, "频率"},
		{"缺交易状态", func(f *MarketBarFields) { f.TradingStatus = "" }, "交易状态"},
		{"缺价格单位", func(f *MarketBarFields) { f.PriceUnit = "" }, "价格单位"},
		{"缺成交量单位", func(f *MarketBarFields) { f.VolumeUnit = "" }, "成交量单位"},
		{"缺 visible_at", func(f *MarketBarFields) { f.VisibleAt = time.Time{} }, "visible_at"},
		{"知识早于事实", func(f *MarketBarFields) {
			f.VisibleAt = time.UnixMilli(f.TimestampUTCms).Add(-time.Second)
		}, "知识不能先于事实"},
		{"价格为 0", func(f *MarketBarFields) { f.Open = 0 }, "open"},
		{"high 低于 close", func(f *MarketBarFields) { f.High = 9 }, "high"},
		{"low 高于 open", func(f *MarketBarFields) { f.Low = 11 }, "low"},
		{"负成交量", func(f *MarketBarFields) { f.Volume = -1 }, "volume"},
		{"复权因子为 0", func(f *MarketBarFields) { f.AdjustFactor = 0 }, "adjust_factor"},
		{"停牌却说可交易", func(f *MarketBarFields) { f.TradingStatus = TradingStatusSuspended }, "声明可交易"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := validFields()
			tc.mutate(&f)
			if _, err := NewMarketBar(f); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("期望错误含 %q，得到 %v", tc.want, err)
			}
		})
	}
}

// TestNullSemantics 钉住「缺失 ≠ 0」：0 是存在值，null 才是缺失。
func TestNullSemantics(t *testing.T) {
	zero := Some(0.0)
	if !zero.Present() {
		t.Fatal("Some(0) 必须是存在值")
	}
	raw, err := json.Marshal(zero)
	if err != nil || string(raw) != "0" {
		t.Fatalf("Some(0) 应编码为 0，得到 %s（err=%v）", raw, err)
	}
	missing := Missing[float64]()
	if missing.Present() {
		t.Fatal("Missing 不得报告存在")
	}
	raw, err = json.Marshal(missing)
	if err != nil || string(raw) != "null" {
		t.Fatalf("Missing 应编码为 null，得到 %s（err=%v）", raw, err)
	}
	if v, ok := missing.Get(); ok || v != 0 {
		t.Fatalf("Missing.Get 应返回 (0,false)，得到 (%v,%v)", v, ok)
	}

	var decoded Optional[float64]
	if err := json.Unmarshal([]byte("0"), &decoded); err != nil {
		t.Fatalf("解码 0 报错: %v", err)
	}
	if !decoded.Present() {
		t.Fatal("JSON 0 必须解成存在值（0 不是空）")
	}
	if err := json.Unmarshal([]byte("null"), &decoded); err != nil {
		t.Fatalf("解码 null 报错: %v", err)
	}
	if decoded.Present() {
		t.Fatal("JSON null 必须解成缺失")
	}
	if Some(1.5).String() != "1.5" || missing.String() != "<missing>" {
		t.Fatalf("Optional.String 不符: %q / %q", Some(1.5).String(), missing.String())
	}
}
