package research

// wire.go 是研究协议的严格解码入口。
//
// 设计 §3.3 的「解码一律 DisallowUnknownFields；未知字段 → 400 unknown_field；
// 尾部多余内容同样拒」在这里落成唯一实现。调用方不要各自写一份 json.Unmarshal：
// 标准库默认忽略未知键，而「多带一个字段但 hash 照旧」正是最容易被静默吞掉的漂移。
//
// 注意：本文件只做解码 + Validate；不做存储、不做 refs 解析、不读时钟。

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// decodeStrict 严格解码：未知键、尾部内容、类型错误全部拒。
func decodeStrict(raw []byte, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		if strings.Contains(err.Error(), "unknown field") {
			return fmt.Errorf("%w: %v", ErrUnknownField, err)
		}
		return fmt.Errorf("%w: %v", ErrInvalidSpec, err)
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return fmt.Errorf("%w: 报文尾部有多余内容（解码必须恰好消费一份 JSON 对象）", ErrInvalidSpec)
	}
	return nil
}

// ParseResearchSpec 严格解码并校验 ResearchSpec（含 content_hash 比对）。
func ParseResearchSpec(raw []byte) (ResearchSpec, error) {
	var out ResearchSpec
	if err := decodeStrict(raw, &out); err != nil {
		return ResearchSpec{}, err
	}
	if err := out.Validate(); err != nil {
		return ResearchSpec{}, err
	}
	return out, nil
}

// ParseUniverseSpec 严格解码并校验 UniverseSpec（含 content_hash 比对）。
func ParseUniverseSpec(raw []byte) (UniverseSpec, error) {
	var out UniverseSpec
	if err := decodeStrict(raw, &out); err != nil {
		return UniverseSpec{}, err
	}
	if err := out.Validate(); err != nil {
		return UniverseSpec{}, err
	}
	return out, nil
}

// ParseLabelSpec 严格解码并校验 LabelSpec（含 content_hash 比对）。
func ParseLabelSpec(raw []byte) (LabelSpec, error) {
	var out LabelSpec
	if err := decodeStrict(raw, &out); err != nil {
		return LabelSpec{}, err
	}
	if err := out.Validate(); err != nil {
		return LabelSpec{}, err
	}
	return out, nil
}

// ParseResearchProtocol 严格解码并校验 ResearchProtocol（含 content_hash 比对）。
func ParseResearchProtocol(raw []byte) (ResearchProtocol, error) {
	var out ResearchProtocol
	if err := decodeStrict(raw, &out); err != nil {
		return ResearchProtocol{}, err
	}
	if err := out.Validate(); err != nil {
		return ResearchProtocol{}, err
	}
	return out, nil
}

// ParseProtocolRef 严格解码并校验 ProtocolRef（只校验三元组形状）。
func ParseProtocolRef(raw []byte) (ProtocolRef, error) {
	var out ProtocolRef
	if err := decodeStrict(raw, &out); err != nil {
		return ProtocolRef{}, err
	}
	if err := out.Validate(); err != nil {
		return ProtocolRef{}, err
	}
	return out, nil
}

// ParseResearchContext 严格解码并校验 ResearchContext（只校验坐标形状）。
func ParseResearchContext(raw []byte) (ResearchContext, error) {
	var out ResearchContext
	if err := decodeStrict(raw, &out); err != nil {
		return ResearchContext{}, err
	}
	if err := out.Validate(); err != nil {
		return ResearchContext{}, err
	}
	return out, nil
}
