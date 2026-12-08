package model

// wire.go 是模型形状的严格解码入口（设计 §6 统一口径）。
//
// `DisallowUnknownFields` + 尾部检查 + `Validate` 在这里落成唯一实现：调用方不要各自写
// json.Unmarshal —— 标准库默认忽略未知键，而「多带一个字段但 hash 照旧」正是最容易被
// 静默吞掉的漂移。五个 `Parse*` 都做解码 + `Validate`（含派生身份复算比对）。
//
// 本文件只做解码 + 校验；不做存储、不做引用解析、不读时钟。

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
	ErrUnknownField = errors.New("model: 未知字段")
	// ErrInvalidPayload 是「报文形状不合法」的哨兵（类型错误 / 尾部多余内容 / 空报文）。
	ErrInvalidPayload = errors.New("model: 报文不合形状")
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

// ParseModelArtifactRef 严格解码并校验一份制品引用。
func ParseModelArtifactRef(raw []byte) (ModelArtifactRef, error) {
	var out ModelArtifactRef
	if err := decodeStrict(raw, &out); err != nil {
		return ModelArtifactRef{}, err
	}
	if err := out.Validate(); err != nil {
		return ModelArtifactRef{}, err
	}
	return out, nil
}

// ParseCalibrationRecord 严格解码并校验一份校准记录。
func ParseCalibrationRecord(raw []byte) (CalibrationRecord, error) {
	var out CalibrationRecord
	if err := decodeStrict(raw, &out); err != nil {
		return CalibrationRecord{}, err
	}
	if err := out.Validate(); err != nil {
		return CalibrationRecord{}, err
	}
	return out, nil
}

// ParseServingConfig 严格解码并校验一份服务配置。
func ParseServingConfig(raw []byte) (ServingConfig, error) {
	var out ServingConfig
	if err := decodeStrict(raw, &out); err != nil {
		return ServingConfig{}, err
	}
	if err := out.Validate(); err != nil {
		return ServingConfig{}, err
	}
	return out, nil
}

// ParseModelEvaluation 严格解码并校验一条评估结论。
func ParseModelEvaluation(raw []byte) (ModelEvaluation, error) {
	var out ModelEvaluation
	if err := decodeStrict(raw, &out); err != nil {
		return ModelEvaluation{}, err
	}
	if err := out.Validate(); err != nil {
		return ModelEvaluation{}, err
	}
	return out, nil
}

// ParseFallbackPolicy 严格解码并校验一份回退策略。
func ParseFallbackPolicy(raw []byte) (FallbackPolicy, error) {
	var out FallbackPolicy
	if err := decodeStrict(raw, &out); err != nil {
		return FallbackPolicy{}, err
	}
	if err := out.Validate(); err != nil {
		return FallbackPolicy{}, err
	}
	return out, nil
}
