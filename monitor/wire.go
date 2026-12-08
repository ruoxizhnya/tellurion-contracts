package monitor

// wire.go 是五维快照的严格解码入口。
//
// 设计 §5 的「解码一律 DisallowUnknownFields；未知字段拒；尾部多余内容同样拒」在这里落成
// 唯一实现。调用方不要各自写一份 json.Unmarshal：标准库默认忽略未知键，而「多带一个字段
// 但 hash 照旧」正是最容易被静默吞掉的漂移。
//
// 本文件只做解码 + `Validate`；不做存储、不做引用解析、不读时钟。未知枚举 / 缺维 /
// 缺输入折 0 / hash 不复算都在 `Validate` 里被点名。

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
	ErrUnknownField = errors.New("monitor: 未知字段")
	// ErrInvalidPayload 是「报文形状不合法」的哨兵（类型错误 / 尾部多余内容 / 空报文）。
	ErrInvalidPayload = errors.New("monitor: 报文不合形状")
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

// ParseActualVsExpected 严格解码并校验快照（含 `snapshot_id` / `content_hash` 复算比对）。
func ParseActualVsExpected(raw []byte) (ActualVsExpected, error) {
	var out ActualVsExpected
	if err := decodeStrict(raw, &out); err != nil {
		return ActualVsExpected{}, err
	}
	if err := out.Validate(); err != nil {
		return ActualVsExpected{}, err
	}
	return out, nil
}
