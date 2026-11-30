package domain

import (
	"testing"
	"time"
)

// TestTimedValue 钉住双时点语义：知识时间缺失即拒绝；可见性只看 knowledge_time。
func TestTimedValue(t *testing.T) {
	eventTime := time.Date(2026, 9, 30, 0, 0, 0, 0, time.UTC)
	knowledgeTime := time.Date(2026, 10, 25, 0, 0, 0, 0, time.UTC)

	v, err := NewTimedValue(eventTime, knowledgeTime, 3.14)
	if err != nil {
		t.Fatalf("NewTimedValue 报错: %v", err)
	}
	if !v.VisibleBy(knowledgeTime) {
		t.Fatal("知识时间当刻应可见")
	}
	if v.VisibleBy(eventTime.Add(24 * time.Hour)) {
		t.Fatal("报告期结束但未披露时不可见（用 event_time 判可见即前视）")
	}
	if v.Value() != 3.14 || v.EventTime() != eventTime || v.KnowledgeTime() != knowledgeTime {
		t.Fatalf("字段不符: %+v", v)
	}
	if _, err := NewTimedValue(eventTime, time.Time{}, 1.0); err == nil {
		t.Fatal("缺 knowledge_time 必须拒绝")
	}
	if _, err := NewTimedValue(time.Time{}, knowledgeTime, 1.0); err == nil {
		t.Fatal("缺 event_time 必须拒绝")
	}
	if _, err := NewTimedValue(knowledgeTime, eventTime, 1.0); err == nil {
		t.Fatal("知识时间早于事件时间必须拒绝")
	}
	var zero TimedValue[float64]
	if !zero.IsZero() || zero.VisibleBy(time.Now().Add(24*time.Hour)) {
		t.Fatal("零值 TimedValue 不得可见")
	}
}
