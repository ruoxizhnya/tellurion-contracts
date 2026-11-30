package market

import (
	"encoding/json"
	"fmt"
)

// 单位与空值语义（V-28.P5）。
//
// 两条红线：
//
//   - **单位显式**：价格是「每股多少元」还是「指数点」，与成交量是「股」还是「手」
//     是两件独立的事。历史事故（DATA-04）就是成交量按「手」入库、下游按「股」
//     消费，差额 100 倍却没有任何类型能拦住。单位必须随记录声明，不得靠表名隐式区分。
//   - **缺失 ≠ 0**：PE=0 会被读成「白送的股票」。缺失必须用 Optional 表达，
//     禁止用零值冒充「已发布且等于 0」。

// PriceUnit 是价格字段的单位。零值 "" 是**未声明**，不算合法单位。
type PriceUnit string

const (
	// PriceUnitCNYPerShare 每股人民币（股票 OHLC）。
	PriceUnitCNYPerShare PriceUnit = "CNY/share"
	// PriceUnitIndexPoint 指数点（指数日线）。
	PriceUnitIndexPoint PriceUnit = "index_point"
)

var knownPriceUnits = []PriceUnit{PriceUnitCNYPerShare, PriceUnitIndexPoint}

// Valid 报告单位是否在词表内。零值不是合法单位。
func (u PriceUnit) Valid() bool {
	for _, k := range knownPriceUnits {
		if u == k {
			return true
		}
	}
	return false
}

// String 让 PriceUnit 可直接进日志/错误信息。
func (u PriceUnit) String() string { return string(u) }

// VolumeUnit 是成交量字段的单位。零值 "" 是**未声明**。
type VolumeUnit string

const (
	// VolumeUnitShare 股（规范层唯一入库口径）。
	VolumeUnitShare VolumeUnit = "share"
	// VolumeUnitLot 手（100 股，源侧口径；同步边界必须换算成股再入库）。
	VolumeUnitLot VolumeUnit = "lot"
)

var knownVolumeUnits = []VolumeUnit{VolumeUnitShare, VolumeUnitLot}

// Valid 报告单位是否在词表内。零值不是合法单位。
func (u VolumeUnit) Valid() bool {
	for _, k := range knownVolumeUnits {
		if u == k {
			return true
		}
	}
	return false
}

// String 让 VolumeUnit 可直接进日志/错误信息。
func (u VolumeUnit) String() string { return string(u) }

// Optional 是显式空值语义的承载：Present=false 表示**缺失**，与「已发布的 0」不同。
//
// 为什么不是 *T：指针能表达缺失，但也能被随手解引用成零值（`*p` 在 p==nil 时 panic，
// 在 p!=nil 且 Value==0 时与缺失同形）。Optional 把「在不在」「是多少」拆成两个
// 显式问题，读方必须先判 Present 才能取值，漏判拿不到值。
//
// JSON 语义：缺失编码为 `null`，存在时按值编码（与 `*float64` 的线格式一致，
// 换类型不改变既有报文字节）。
type Optional[T any] struct {
	value   T
	present bool
}

// Some 构造一个「存在」的 Optional（值为零也算存在）。
func Some[T any](v T) Optional[T] { return Optional[T]{value: v, present: true} }

// Missing 构造一个「缺失」的 Optional。
func Missing[T any]() Optional[T] { return Optional[T]{} }

// Present 报告值是否存在。
func (o Optional[T]) Present() bool { return o.present }

// Get 返回值与存在标志；不存在时返回 T 的零值，调用方必须先看 ok。
func (o Optional[T]) Get() (T, bool) { return o.value, o.present }

// MarshalJSON 把缺失编码为 null、存在编码为值本身。
func (o Optional[T]) MarshalJSON() ([]byte, error) {
	if !o.present {
		return []byte("null"), nil
	}
	return json.Marshal(o.value)
}

// UnmarshalJSON 把 null 解成缺失、其它解成值。
//
// 注意 `0` 与 `false` 都是**存在**的值：JSON 里它们不是空。
func (o *Optional[T]) UnmarshalJSON(raw []byte) error {
	if o == nil {
		return fmt.Errorf("market: Optional.UnmarshalJSON on nil receiver")
	}
	if string(raw) == "null" {
		*o = Optional[T]{}
		return nil
	}
	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		return fmt.Errorf("market: Optional 解码: %w", err)
	}
	*o = Optional[T]{value: v, present: true}
	return nil
}

// String 便于日志：缺失打印 `<missing>`，存在打印值。
func (o Optional[T]) String() string {
	if !o.present {
		return "<missing>"
	}
	return fmt.Sprintf("%v", o.value)
}
