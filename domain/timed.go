package domain

import (
	"fmt"
	"time"
)

// TimedValue 是「带双时点的值」（V-23.P1 / V-23.P2）。
//
// 两个时间是两个不同的问题，混成一个就必然出前视偏差：
//
//   - EventTime（事实发生）：财报说的是哪一期、bar 覆盖哪一段行情；
//   - KnowledgeTime（可知时间，`visible_at`）：从这一刻起决策才允许看到它。
//
// 决策只允许消费 **KnowledgeTime <= as_of** 的值。EventTime 早期的数据
// （例如上一季度的财报）常常在之后的某一天才披露，用 EventTime 判可见性
// 就是把未来的信息提前泄露。
//
// 零值语义：KnowledgeTime 为零 = **未声明**，一律视为不可用（拒绝构造）。
// 用「零值即可见」处理会让所有漏填时点的数据静默通过闸门。
type TimedValue[T any] struct {
	eventTime     time.Time
	knowledgeTime time.Time
	value         T
}

// NewTimedValue 构造双时点值：两个时间都必须非零，且知识时间不早于事件时间。
func NewTimedValue[T any](eventTime, knowledgeTime time.Time, value T) (TimedValue[T], error) {
	if eventTime.IsZero() {
		return TimedValue[T]{}, fmt.Errorf("domain: TimedValue 缺少 event_time")
	}
	if knowledgeTime.IsZero() {
		return TimedValue[T]{}, fmt.Errorf("domain: TimedValue 缺少 knowledge_time（visible_at 缺失即不可用）")
	}
	if knowledgeTime.Before(eventTime) {
		return TimedValue[T]{}, fmt.Errorf("domain: TimedValue 的 knowledge_time(%s) 早于 event_time(%s)",
			knowledgeTime.UTC().Format(time.RFC3339Nano), eventTime.UTC().Format(time.RFC3339Nano))
	}
	return TimedValue[T]{eventTime: eventTime, knowledgeTime: knowledgeTime, value: value}, nil
}

// EventTime 是事实发生时间。
func (v TimedValue[T]) EventTime() time.Time { return v.eventTime }

// KnowledgeTime 是可知时间（visible_at）。
func (v TimedValue[T]) KnowledgeTime() time.Time { return v.knowledgeTime }

// Value 是值本身。调用方必须先用 VisibleBy(asOf) 判定可用性再消费。
func (v TimedValue[T]) Value() T { return v.value }

// VisibleBy 是 PIT 判据：knowledge_time <= asOf 且两个时点均已声明。
func (v TimedValue[T]) VisibleBy(asOf time.Time) bool {
	return !v.eventTime.IsZero() && !v.knowledgeTime.IsZero() && !v.knowledgeTime.After(asOf)
}

// IsZero 报告这是否是零值（未构造）。
func (v TimedValue[T]) IsZero() bool {
	return v.eventTime.IsZero() && v.knowledgeTime.IsZero()
}
