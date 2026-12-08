package lifecycle

// wire.go 是生命周期形状的严格解码入口。
//
// 设计 §5 的「解码一律 DisallowUnknownFields；未知字段拒；尾部多余内容同样拒」在这里落成
// 唯一实现。调用方不要各自写一份 json.Unmarshal：标准库默认忽略未知键，而「多带一个字段
// 但 hash 照旧」正是最容易被静默吞掉的漂移。
//
// 对 `Trigger` 这条纪律还多一层意义：设计 §4.3 规则 6 要求触发**不得**携带 `to`
// （从形状上排除「触发即迁移」）。本包不在 `Trigger` 上声明该字段，所以带 `to` 的报文
// 会被这里的未知字段门直接拒掉 —— 那是形状判据，不是「忘了读写」。
//
// 本文件只做解码 + `Validate`；不做存储、不做引用解析、不读时钟。

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

var (
	// ErrUnknownField 是「报文带了未登记字段」的哨兵（严格解码的第一道门）。
	ErrUnknownField = errors.New("lifecycle: 未知字段")
	// ErrInvalidPayload 是「报文形状不合法」的哨兵（类型错误 / 尾部多余内容 / 空报文）。
	ErrInvalidPayload = errors.New("lifecycle: 报文不合形状")
)

// decodeStrict 严格解码：未知键、尾部内容、类型错误全部拒。
func decodeStrict(raw []byte, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		if strings.Contains(err.Error(), "unknown field") {
			return fmt.Errorf("%w：%v", ErrUnknownField, err)
		}
		return fmt.Errorf("%w：%v", ErrInvalidPayload, err)
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return fmt.Errorf("%w：报文尾部有多余内容（解码必须恰好消费一份 JSON 对象）", ErrInvalidPayload)
	}
	return nil
}

// ParseTransition 严格解码并校验一条迁移记录（含 `transition_hash` 复算比对）。
func ParseTransition(raw []byte) (Transition, error) {
	var out Transition
	if err := decodeStrict(raw, &out); err != nil {
		return Transition{}, err
	}
	if err := out.Validate(); err != nil {
		return Transition{}, err
	}
	return out, nil
}

// ParseTrigger 严格解码并校验一次触发事件（含 `trigger_hash` 复算比对）。
//
// 报文带 `to` 会在这里被 `ErrUnknownField` 拒掉（设计 §4.3 规则 6）。
func ParseTrigger(raw []byte) (Trigger, error) {
	var out Trigger
	if err := decodeStrict(raw, &out); err != nil {
		return Trigger{}, err
	}
	if err := out.Validate(); err != nil {
		return Trigger{}, err
	}
	return out, nil
}
