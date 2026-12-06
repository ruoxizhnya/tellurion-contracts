package research

import "errors"

// M0 研究协议的跨仓哨兵错误族。
//
// HTTP 层要把它们映射到设计 §7.1 的错误码（unknown_field / unknown_enum /
// hash_mismatch / …）。哨兵只回答「是哪一类失败」，具体字段名与期望值仍在
// 错误文本里；调用方不应靠字符串匹配错误类型。
var (
	// ErrInvalidSpec：形状不自洽（缺字段、日期倒序、重复 symbol、refs 不完整等）。
	ErrInvalidSpec = errors.New("research spec is invalid")
	// ErrInvalidVersion：版本缺失或不在 M0 冻结版本（仅 v1）。
	ErrInvalidVersion = errors.New("research version is not supported")
	// ErrInvalidEnum：枚举值不在冻结词表。
	ErrInvalidEnum = errors.New("research enum is not in the frozen vocabulary")
	// ErrHashMissing：content_hash 缺失或不是 64 位小写 hex。
	ErrHashMissing = errors.New("research content_hash is missing")
	// ErrHashMismatch：声称的 content_hash 与重算值不一致。
	ErrHashMismatch = errors.New("research content_hash does not match canonical content")
	// ErrUnknownField：严格解码遇到未登记字段 / 尾部多余内容。
	ErrUnknownField = errors.New("research payload is not strictly decodable")
)
