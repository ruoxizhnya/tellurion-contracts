package dualrun

// wire.go 是双跑形状的严格解码入口。
//
// 设计 §5 的「解码一律 DisallowUnknownFields；未知字段拒；尾部多余内容同样拒」在这里落成
// 唯一实现。调用方不要各自写一份 json.Unmarshal：标准库默认忽略未知键，而「多带一个字段
// 但 hash 照旧」正是最容易被静默吞掉的漂移。
//
// 注意：本文件只做解码 + `Validate`；不做存储、不做引用解析、不读时钟。未知枚举 / 非 v1 /
// 缺必填 / hash 不复算都在 `Validate` 里被点名。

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
	ErrUnknownField = errors.New("dualrun: 未知字段")
	// ErrInvalidPayload 是「报文形状不合法」的哨兵（类型错误 / 尾部多余内容 / 空报文）。
	ErrInvalidPayload = errors.New("dualrun: 报文不合形状")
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

// ParseSpec 严格解码并校验 Spec（含 `spec_hash` 复算比对）。
func ParseSpec(raw []byte) (Spec, error) {
	var out Spec
	if err := decodeStrict(raw, &out); err != nil {
		return Spec{}, err
	}
	if err := out.Validate(); err != nil {
		return Spec{}, err
	}
	return out, nil
}

// ParseTolerance 严格解码并校验 Tolerance（含 `content_hash` 复算比对）。
func ParseTolerance(raw []byte) (Tolerance, error) {
	var out Tolerance
	if err := decodeStrict(raw, &out); err != nil {
		return Tolerance{}, err
	}
	if err := out.Validate(); err != nil {
		return Tolerance{}, err
	}
	return out, nil
}

// ParseDailyRecord 严格解码并校验 DailyRecord（日账行不自带 hash，故只校验形状与链状态耦合）。
func ParseDailyRecord(raw []byte) (DailyRecord, error) {
	var out DailyRecord
	if err := decodeStrict(raw, &out); err != nil {
		return DailyRecord{}, err
	}
	if err := out.Validate(); err != nil {
		return DailyRecord{}, err
	}
	return out, nil
}

// ParseAuthoritySwitch 严格解码并校验 AuthoritySwitch（含 `switch_hash` 复算比对）。
func ParseAuthoritySwitch(raw []byte) (AuthoritySwitch, error) {
	var out AuthoritySwitch
	if err := decodeStrict(raw, &out); err != nil {
		return AuthoritySwitch{}, err
	}
	if err := out.Validate(); err != nil {
		return AuthoritySwitch{}, err
	}
	return out, nil
}
