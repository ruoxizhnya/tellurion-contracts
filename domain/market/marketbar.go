package market

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"time"
)

// MarketBar 是事件内核**唯一**消费的静态核心 bar（V-28.P1，ADR-044 D2）。
//
// 为什么不是复用可变 OHLCV：`OHLCV` 是历史存量的 DTO，字段全部可写，
// 任何一段代码都能在取数之后改掉 close 再交给引擎 —— 事后没人能证明
// 「引擎看到的就是库里的那条」。事件内核的输入必须是**构造即冻结**的：
// 字段全未导出，只能经 NewMarketBar 构造，构造时把所有不变量当场校验掉。
//
// 字段集与高层 V-28.P1 逐项对应：`timestamp_utc_ms` / `symbol` / OHLC /
// `volume` / `is_tradable` / `adjust_factor` / `trading_status`。另加三项
// 显式声明（V-28.P5 与 V-23.P1 的要求，不是新增字段集的自由发挥）：
// 价格单位、成交量单位、可见时间点。前两项缺失就无法判「元 vs 点」「股 vs 手」；
// 后一项缺失就无法判 PIT，而 PIT 缺失等于把未来数据放进决策。
type MarketBar struct {
	tsUTCms      int64
	symbol       string
	open         float64
	high         float64
	low          float64
	close        float64
	volume       float64
	isTradable   bool
	adjustFactor float64
	tradingState TradingStatus
	frequency    Frequency
	visibleAt    time.Time
	priceUnit    PriceUnit
	volumeUnit   VolumeUnit
}

// TradingStatus 是 bar 自带的交易状态。零值 "" 是**未声明**，不算合法状态。
type TradingStatus string

const (
	// TradingStatusTrading 正常交易。
	TradingStatusTrading TradingStatus = "trading"
	// TradingStatusSuspended 停牌。
	TradingStatusSuspended TradingStatus = "suspended"
	// TradingStatusLimitUp 涨停。
	TradingStatusLimitUp TradingStatus = "limit_up"
	// TradingStatusLimitDown 跌停。
	TradingStatusLimitDown TradingStatus = "limit_down"
	// TradingStatusDelisted 已摘牌。
	TradingStatusDelisted TradingStatus = "delisted"
)

var knownTradingStatuses = []TradingStatus{
	TradingStatusTrading,
	TradingStatusSuspended,
	TradingStatusLimitUp,
	TradingStatusLimitDown,
	TradingStatusDelisted,
}

// Valid 报告交易状态是否在词表内。
func (s TradingStatus) Valid() bool {
	for _, k := range knownTradingStatuses {
		if s == k {
			return true
		}
	}
	return false
}

// Tradable 报告该状态是否允许成交。只有 trading / limit_up / limit_down 可交易
// （涨跌停可成交但受价格约束，由执行面规则裁决，不在静态核心判定）。
func (s TradingStatus) Tradable() bool {
	switch s {
	case TradingStatusTrading, TradingStatusLimitUp, TradingStatusLimitDown:
		return true
	default:
		return false
	}
}

// String 让 TradingStatus 可直接进日志/错误信息。
func (s TradingStatus) String() string { return string(s) }

// MarketBarFields 是构造 MarketBar 的输入形状（构造后即冻结）。
//
// 单独建一个形状而不是把 13 个参数铺开：参数超过 5 个时位置容易错位，
// 而错位的 OHLC 不会报错，只会让回测悄悄按错的价格成交。
type MarketBarFields struct {
	TimestampUTCms int64
	Symbol         string
	Open           float64
	High           float64
	Low            float64
	Close          float64
	Volume         float64
	IsTradable     bool
	AdjustFactor   float64
	TradingStatus  TradingStatus
	Frequency      Frequency
	// VisibleAt 是这条 bar 的**知识时间**（V-23.P1 的 knowledge_time）：
	// 从这一刻起决策才允许看到它。零值 = 未声明 ⇒ 拒绝构造。
	VisibleAt  time.Time
	PriceUnit  PriceUnit
	VolumeUnit VolumeUnit
}

// NewMarketBar 校验并构造 MarketBar。任何不变量不成立都返回错误，绝不夹紧、
// 不补默认值 —— 静默修正会让「为什么这条 bar 的价格是 0」变成无法追溯的问题。
//
// 校验项：
//   - symbol 非空白；timestamp 为正；
//   - 频率 / 交易状态 / 价格单位 / 成交量单位均已声明且在词表内；
//   - visible_at 非零且不早于 event time（知识不能先于事实）；
//   - OHLC 均为有限正数；high 不低于 open/close/low，low 不高于 open/close/high；
//   - volume 有限非负（0 = 当日无成交，是**存在**的值，不是缺失）；
//   - adjust_factor 为有限正数；
//   - is_tradable 与 trading_status 不矛盾（停牌/摘牌时不得声明可交易）。
func NewMarketBar(f MarketBarFields) (MarketBar, error) {
	if f.Symbol == "" {
		return MarketBar{}, fmt.Errorf("market: MarketBar 缺少 symbol")
	}
	if f.TimestampUTCms <= 0 {
		return MarketBar{}, fmt.Errorf("market: MarketBar(%s) 的 timestamp_utc_ms 必须为正，得到 %d", f.Symbol, f.TimestampUTCms)
	}
	if !f.Frequency.Valid() {
		return MarketBar{}, fmt.Errorf("market: MarketBar(%s) 频率未声明或非法：%q", f.Symbol, f.Frequency)
	}
	if !f.TradingStatus.Valid() {
		return MarketBar{}, fmt.Errorf("market: MarketBar(%s) 交易状态未声明或非法：%q", f.Symbol, f.TradingStatus)
	}
	if !f.PriceUnit.Valid() {
		return MarketBar{}, fmt.Errorf("market: MarketBar(%s) 价格单位未声明或非法：%q", f.Symbol, f.PriceUnit)
	}
	if !f.VolumeUnit.Valid() {
		return MarketBar{}, fmt.Errorf("market: MarketBar(%s) 成交量单位未声明或非法：%q", f.Symbol, f.VolumeUnit)
	}
	if f.VisibleAt.IsZero() {
		return MarketBar{}, fmt.Errorf("market: MarketBar(%s) 缺少 visible_at（缺时点的数据一律不可用）", f.Symbol)
	}
	eventTime := time.UnixMilli(f.TimestampUTCms)
	if f.VisibleAt.Before(eventTime) {
		return MarketBar{}, fmt.Errorf("market: MarketBar(%s) 的 visible_at(%s) 早于事件时间(%s)：知识不能先于事实",
			f.Symbol, f.VisibleAt.UTC().Format(time.RFC3339Nano), eventTime.UTC().Format(time.RFC3339Nano))
	}
	for name, v := range map[string]float64{"open": f.Open, "high": f.High, "low": f.Low, "close": f.Close} {
		if math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
			return MarketBar{}, fmt.Errorf("market: MarketBar(%s) 的 %s 必须是有限正数，得到 %v", f.Symbol, name, v)
		}
	}
	if f.High < f.Open || f.High < f.Close || f.High < f.Low {
		return MarketBar{}, fmt.Errorf("market: MarketBar(%s) 的 high(%v) 低于 open/close/low", f.Symbol, f.High)
	}
	if f.Low > f.Open || f.Low > f.Close || f.Low > f.High {
		return MarketBar{}, fmt.Errorf("market: MarketBar(%s) 的 low(%v) 高于 open/close/high", f.Symbol, f.Low)
	}
	if math.IsNaN(f.Volume) || math.IsInf(f.Volume, 0) || f.Volume < 0 {
		return MarketBar{}, fmt.Errorf("market: MarketBar(%s) 的 volume 必须是有限非负数，得到 %v", f.Symbol, f.Volume)
	}
	if math.IsNaN(f.AdjustFactor) || math.IsInf(f.AdjustFactor, 0) || f.AdjustFactor <= 0 {
		return MarketBar{}, fmt.Errorf("market: MarketBar(%s) 的 adjust_factor 必须是有限正数，得到 %v", f.Symbol, f.AdjustFactor)
	}
	if f.IsTradable && !f.TradingStatus.Tradable() {
		return MarketBar{}, fmt.Errorf("market: MarketBar(%s) 声明可交易但交易状态是 %q", f.Symbol, f.TradingStatus)
	}
	return MarketBar{
		tsUTCms:      f.TimestampUTCms,
		symbol:       f.Symbol,
		open:         f.Open,
		high:         f.High,
		low:          f.Low,
		close:        f.Close,
		volume:       f.Volume,
		isTradable:   f.IsTradable,
		adjustFactor: f.AdjustFactor,
		tradingState: f.TradingStatus,
		frequency:    f.Frequency,
		visibleAt:    f.VisibleAt,
		priceUnit:    f.PriceUnit,
		volumeUnit:   f.VolumeUnit,
	}, nil
}

// TimestampUTCms 是事件时间（bar 周期起点，UTC 毫秒）。
func (b MarketBar) TimestampUTCms() int64 { return b.tsUTCms }

// Symbol 是标的代码。
func (b MarketBar) Symbol() string { return b.symbol }

// Open 是周期开盘价（单位见 PriceUnit）。
func (b MarketBar) Open() float64 { return b.open }

// High 是周期最高价（单位见 PriceUnit）。
func (b MarketBar) High() float64 { return b.high }

// Low 是周期最低价（单位见 PriceUnit）。
func (b MarketBar) Low() float64 { return b.low }

// Close 是周期收盘价（单位见 PriceUnit）。
func (b MarketBar) Close() float64 { return b.close }

// Volume 是周期成交量（单位见 VolumeUnit）。
func (b MarketBar) Volume() float64 { return b.volume }

// IsTradable 报告该 bar 是否允许成交。
func (b MarketBar) IsTradable() bool { return b.isTradable }

// AdjustFactor 是复权因子（前复权口径下当日因子，> 0）。
func (b MarketBar) AdjustFactor() float64 { return b.adjustFactor }

// TradingStatus 是 bar 自带的交易状态。
func (b MarketBar) TradingStatus() TradingStatus { return b.tradingState }

// Frequency 是 bar 自带的频率。
func (b MarketBar) Frequency() Frequency { return b.frequency }

// VisibleAt 是知识时间（该 bar 从这一刻起才可见）。
func (b MarketBar) VisibleAt() time.Time { return b.visibleAt }

// PriceUnit 是价格字段单位。
func (b MarketBar) PriceUnit() PriceUnit { return b.priceUnit }

// VolumeUnit 是成交量字段单位。
func (b MarketBar) VolumeUnit() VolumeUnit { return b.volumeUnit }

// VisibleBy 是 PIT 判据：该 bar 在 asOf 时刻是否已可见。
//
// 与 OHLCV.VisibleBy 同口径（`visible_at <= as_of`）。MarketBar 构造时已拒绝
// 零值 visible_at，所以这里不需要再处理「未声明」分支。
func (b MarketBar) VisibleBy(asOf time.Time) bool {
	return !b.visibleAt.IsZero() && !b.visibleAt.After(asOf)
}

// marketBarWire 是 MarketBar 的线格式（与字段集一一对应，语义同结构体注释）。
type marketBarWire struct {
	TimestampUTCms int64         `json:"timestamp_utc_ms"`
	Symbol         string        `json:"symbol"`
	Open           float64       `json:"open"`
	High           float64       `json:"high"`
	Low            float64       `json:"low"`
	Close          float64       `json:"close"`
	Volume         float64       `json:"volume"`
	IsTradable     bool          `json:"is_tradable"`
	AdjustFactor   float64       `json:"adjust_factor"`
	TradingStatus  TradingStatus `json:"trading_status"`
	Frequency      Frequency     `json:"frequency"`
	VisibleAt      time.Time     `json:"visible_at"`
	PriceUnit      PriceUnit     `json:"price_unit"`
	VolumeUnit     VolumeUnit    `json:"volume_unit"`
}

// MarshalJSON 按线格式编码；零值 MarketBar 编码出的字段集同样完整（不省略零值），
// 让「缺字段」与「字段为 0」在报文上可区分。
func (b MarketBar) MarshalJSON() ([]byte, error) {
	return json.Marshal(marketBarWire{
		TimestampUTCms: b.tsUTCms,
		Symbol:         b.symbol,
		Open:           b.open,
		High:           b.high,
		Low:            b.low,
		Close:          b.close,
		Volume:         b.volume,
		IsTradable:     b.isTradable,
		AdjustFactor:   b.adjustFactor,
		TradingStatus:  b.tradingState,
		Frequency:      b.frequency,
		VisibleAt:      b.visibleAt,
		PriceUnit:      b.priceUnit,
		VolumeUnit:     b.volumeUnit,
	})
}

// UnmarshalJSON 解码后**重新走构造校验**：反序列化不是绕过不变量的后门。
func (b *MarketBar) UnmarshalJSON(raw []byte) error {
	if b == nil {
		return fmt.Errorf("market: MarketBar.UnmarshalJSON on nil receiver")
	}
	var w marketBarWire
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&w); err != nil {
		return fmt.Errorf("market: MarketBar 解码: %w", err)
	}
	bar, err := NewMarketBar(MarketBarFields{
		TimestampUTCms: w.TimestampUTCms,
		Symbol:         w.Symbol,
		Open:           w.Open,
		High:           w.High,
		Low:            w.Low,
		Close:          w.Close,
		Volume:         w.Volume,
		IsTradable:     w.IsTradable,
		AdjustFactor:   w.AdjustFactor,
		TradingStatus:  w.TradingStatus,
		Frequency:      w.Frequency,
		VisibleAt:      w.VisibleAt,
		PriceUnit:      w.PriceUnit,
		VolumeUnit:     w.VolumeUnit,
	})
	if err != nil {
		return err
	}
	*b = bar
	return nil
}
