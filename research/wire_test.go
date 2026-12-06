package research

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// 未知键 / 未知枚举 / 非法版本 / hash 缺失与漂移的破坏验证。
//
// 这些用例都从**合法 wire 报文**出发，只改一处：证明拒绝来自我们想要的判据，
// 而不是夹具本身不合法。
func TestStrictDecodeRejectsUnknownKeys(t *testing.T) {
	objects := []struct {
		name  string
		valid func(t *testing.T) any
		parse func([]byte) error
	}{
		{"ResearchSpec", func(t *testing.T) any { return validResearchSpec(t) }, func(raw []byte) error { _, err := ParseResearchSpec(raw); return err }},
		{"UniverseSpec", func(t *testing.T) any { return validUniverseSpec(t) }, func(raw []byte) error { _, err := ParseUniverseSpec(raw); return err }},
		{"LabelSpec", func(t *testing.T) any { return validLabelSpec(t) }, func(raw []byte) error { _, err := ParseLabelSpec(raw); return err }},
		{"ResearchProtocol", func(t *testing.T) any { return validProtocol(t) }, func(raw []byte) error { _, err := ParseResearchProtocol(raw); return err }},
		{"ProtocolRef", func(t *testing.T) any { return validProtocolRef(t) }, func(raw []byte) error { _, err := ParseProtocolRef(raw); return err }},
		{"ResearchContext", func(t *testing.T) any { return validResearchContext(t) }, func(raw []byte) error { _, err := ParseResearchContext(raw); return err }},
	}
	const unknownKey = "unexpected_wire_field"
	for _, obj := range objects {
		t.Run(obj.name, func(t *testing.T) {
			raw, err := json.Marshal(obj.valid(t))
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			raw = []byte(strings.Replace(string(raw), "{", `{"`+unknownKey+`":1,`, 1))
			err = obj.parse(raw)
			if !errors.Is(err, ErrUnknownField) {
				t.Fatalf("未知键必须 ErrUnknownField，got %v", err)
			}
			if !strings.Contains(err.Error(), unknownKey) {
				t.Errorf("错误里必须点名未知键 %q：%v", unknownKey, err)
			}
		})
	}
}

func TestStrictDecodeRejectsUnknownEnumAndVersion(t *testing.T) {
	s := validResearchSpec(t)
	raw, err := json.Marshal(s)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	// 未知枚举：registration_mode 改成冻结点之外的词。
	badEnum := strings.Replace(string(raw), `"registration_mode":"retrospective_replay"`, `"registration_mode":"frozen"`, 1)
	if _, err := ParseResearchSpec([]byte(badEnum)); !errors.Is(err, ErrInvalidEnum) {
		t.Fatalf("未知 registration_mode 必须 ErrInvalidEnum，got %v", err)
	}

	// 非法版本：v1 → v2。
	badVersion := strings.Replace(string(raw), `"version":"v1"`, `"version":"v2"`, 1)
	if _, err := ParseResearchSpec([]byte(badVersion)); !errors.Is(err, ErrInvalidVersion) {
		t.Fatalf("v2 必须 ErrInvalidVersion，got %v", err)
	}
}

func TestStrictDecodeRejectsHashMissing(t *testing.T) {
	s := validResearchSpec(t)
	raw, err := json.Marshal(s)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	without := strings.Replace(string(raw), `,"content_hash":"`+s.ContentHash+`"`, ``, 1)
	if _, err := ParseResearchSpec([]byte(without)); !errors.Is(err, ErrHashMissing) {
		t.Fatalf("删掉 content_hash 必须 ErrHashMissing，got %v", err)
	}
}

// 破坏验证 #1：协议字节改动但不换 hash ⇒ 解码后 Validate 必须报 hash_mismatch。
func TestStrictDecodeRejectsHashDrift(t *testing.T) {
	t.Run("ResearchSpec", func(t *testing.T) {
		s := validResearchSpec(t)
		changed := s
		changed.Owner = "drifted-owner"
		changed.ContentHash = s.ContentHash // 故意保留旧 hash
		raw, err := json.Marshal(changed)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		if _, err := ParseResearchSpec(raw); !errors.Is(err, ErrHashMismatch) {
			t.Fatalf("内容改动但 hash 未换必须 ErrHashMismatch，got %v", err)
		}
	})

	t.Run("UniverseSpec", func(t *testing.T) {
		u := validUniverseSpec(t)
		changed := u
		changed.EffectiveEnd = "2026-11-14"
		changed.ContentHash = u.ContentHash
		raw, err := json.Marshal(changed)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		if _, err := ParseUniverseSpec(raw); !errors.Is(err, ErrHashMismatch) {
			t.Fatalf("内容改动但 hash 未换必须 ErrHashMismatch，got %v", err)
		}
	})

	t.Run("LabelSpec", func(t *testing.T) {
		l := validLabelSpec(t)
		changed := l
		changed.PrimaryMetrics = []string{"avg_test_sharpe"}
		changed.ContentHash = l.ContentHash
		raw, err := json.Marshal(changed)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		if _, err := ParseLabelSpec(raw); !errors.Is(err, ErrHashMismatch) {
			t.Fatalf("内容改动但 hash 未换必须 ErrHashMismatch，got %v", err)
		}
	})

	t.Run("ResearchProtocol", func(t *testing.T) {
		p := validProtocol(t)
		changed := p
		changed.TrialBudget.MaxTrials = 13
		changed.ContentHash = p.ContentHash
		raw, err := json.Marshal(changed)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		if _, err := ParseResearchProtocol(raw); !errors.Is(err, ErrHashMismatch) {
			t.Fatalf("内容改动但 hash 未换必须 ErrHashMismatch，got %v", err)
		}
	})
}

func TestStrictDecodeRejectsTrailingContent(t *testing.T) {
	s := validResearchSpec(t)
	raw, err := json.Marshal(s)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if _, err := ParseResearchSpec(append(raw, []byte(`{}`)...)); !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("尾部多余内容必须 ErrInvalidSpec，got %v", err)
	}
}

func TestStrictDecodeRejectsNullRequiredArray(t *testing.T) {
	u := validUniverseSpec(t)
	u.Symbols = nil
	u.ContentHash = "" // 先让 marshal 成功；解码后缺 symbols 会先被拒
	raw, err := json.Marshal(u)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if _, err := ParseUniverseSpec(raw); !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("symbols=null 必须 ErrInvalidSpec，got %v", err)
	}
}

func TestStrictDecodeRejectsNonObject(t *testing.T) {
	if _, err := ParseResearchSpec([]byte(`[]`)); err == nil {
		t.Fatal("数组报文必须被拒")
	}
}
