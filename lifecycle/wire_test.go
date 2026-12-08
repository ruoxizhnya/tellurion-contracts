package lifecycle

// 严格解码的判据（V3 M3 T11，设计 §5）。
//
// 这些用例都从**合法 wire 报文**出发，只改一处：证明拒绝来自我们想要的判据，
// 而不是夹具本身不合法。
//
//   - 未知键 ⇒ `ErrUnknownField`（并点名键名）；
//   - 尾部多余内容 / 非对象 / 空报文 / 类型错 ⇒ `ErrInvalidPayload`；
//   - `Trigger` 带 `to` ⇒ `ErrUnknownField`（设计 §4.3 规则 6：触发不得携带目标态）；
//   - 空白与键序不同 ⇒ 解码后 fingerprint 不变；
//   - 未知枚举 / hash 不复算 ⇒ 解码后的 `Validate` 点名。

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func mustMarshal(t *testing.T, v any) []byte {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal %T：%v", v, err)
	}
	return raw
}

func TestParseTransitionAcceptsGolden(t *testing.T) {
	raw := mustMarshal(t, sealedTransition(t, nil))
	parsed, err := ParseTransition(raw)
	if err != nil {
		t.Fatalf("合法迁移记录不应被拒：%v", err)
	}
	if parsed.TransitionHash != sealedTransition(t, nil).TransitionHash {
		t.Fatalf("解码后指纹漂移：%s", parsed.TransitionHash)
	}
}

func TestParseTransitionRejectsUnknownField(t *testing.T) {
	const unknownKey = "unexpected_wire_field"
	raw := mustMarshal(t, sealedTransition(t, nil))
	patched := []byte(strings.Replace(string(raw), "{", `{"`+unknownKey+`":1,`, 1))

	_, err := ParseTransition(patched)
	if !errors.Is(err, ErrUnknownField) {
		t.Fatalf("未知键必须 ErrUnknownField，got %v", err)
	}
	if !strings.Contains(err.Error(), unknownKey) {
		t.Errorf("错误里必须点名未知键 %q：%v", unknownKey, err)
	}
}

func TestParseTransitionRejectsTrailingContent(t *testing.T) {
	raw := mustMarshal(t, sealedTransition(t, nil))
	if _, err := ParseTransition(append(raw, []byte(`{}`)...)); !errors.Is(err, ErrInvalidPayload) {
		t.Fatalf("尾部多余内容必须 ErrInvalidPayload，got %v", err)
	}
}

func TestParseRejectsNonObjectAndEmpty(t *testing.T) {
	parsers := map[string]func([]byte) error{
		"ParseTransition": func(raw []byte) error { _, err := ParseTransition(raw); return err },
		"ParseTrigger":    func(raw []byte) error { _, err := ParseTrigger(raw); return err },
	}
	for name, parse := range parsers {
		for payloadName, payload := range map[string][]byte{
			"数组报文": []byte(`[]`),
			"空报文":  {},
		} {
			t.Run(name+"/"+payloadName, func(t *testing.T) {
				if err := parse(payload); !errors.Is(err, ErrInvalidPayload) {
					t.Fatalf("%s 必须 ErrInvalidPayload，got %v", payloadName, err)
				}
			})
		}
	}
}

func TestParseTransitionRejectsTypeError(t *testing.T) {
	raw := strings.Replace(string(mustMarshal(t, sealedTransition(t, nil))),
		`"transition_id":"0123456789abcdef0123456789abcdef"`, `"transition_id":123`, 1)
	if _, err := ParseTransition([]byte(raw)); !errors.Is(err, ErrInvalidPayload) {
		t.Fatalf("类型错误必须 ErrInvalidPayload，got %v", err)
	}
}

func TestParseTransitionRejectsUnknownState(t *testing.T) {
	raw := strings.Replace(string(mustMarshal(t, sealedTransition(t, nil))), `"from":"active"`, `"from":"running"`, 1)
	if _, err := ParseTransition([]byte(raw)); err == nil || !strings.Contains(err.Error(), "八态") {
		t.Fatalf("未知状态必须被拒并点名八态，got %v", err)
	}
}

func TestParseTriggerAcceptsGolden(t *testing.T) {
	if _, err := ParseTrigger(mustMarshal(t, sealedTrigger(t, nil))); err != nil {
		t.Fatalf("合法触发事件不应被拒：%v", err)
	}
}

// TestTriggerHasNoToField 从**类型**上钉住「触发不得携带目标态」（设计 §4.3 规则 6）。
func TestTriggerHasNoToField(t *testing.T) {
	typ := reflect.TypeOf(Trigger{})
	if field, ok := typ.FieldByName("To"); ok {
		t.Fatalf("Trigger 不得有 To 字段（得到 %s）：触发即迁移必须从形状上排除", field.Name)
	}
	raw := mustMarshal(t, sealedTrigger(t, nil))
	if strings.Contains(string(raw), `"to"`) {
		t.Fatalf("Trigger 的 wire 形状里不得出现 to：%s", raw)
	}
}

// TestParseTriggerRejectsToField 显式断言「带 `to` 的触发报文被拒」。
func TestParseTriggerRejectsToField(t *testing.T) {
	raw := mustMarshal(t, sealedTrigger(t, nil))
	patched := []byte(strings.Replace(string(raw), "{", `{"to":"suspended",`, 1))

	_, err := ParseTrigger(patched)
	if !errors.Is(err, ErrUnknownField) {
		t.Fatalf("带 to 的触发报文必须 ErrUnknownField，got %v", err)
	}
	if !strings.Contains(err.Error(), `"to"`) {
		t.Errorf("错误里必须点名 to：%v", err)
	}
}

func TestParseTriggerRejectsUnknownKind(t *testing.T) {
	raw := strings.Replace(string(mustMarshal(t, sealedTrigger(t, nil))), `"kind":"snapshot_changed"`, `"kind":"model_swapped"`, 1)
	if _, err := ParseTrigger([]byte(raw)); err == nil || !strings.Contains(err.Error(), "八类触发") {
		t.Fatalf("未知 kind 必须被拒并点名八类，got %v", err)
	}
}

func TestParseTriggerRejectsUnavailableWithoutReason(t *testing.T) {
	trigger := sealedTrigger(t, func(tr *Trigger) {
		tr.State = TriggerUnavailable
		tr.Reason = ""
	})
	if _, err := ParseTrigger(mustMarshal(t, trigger)); err == nil || !strings.Contains(err.Error(), "reason") {
		t.Fatalf("unavailable 缺 reason 必须被拒，got %v", err)
	}
}

// TestParseIgnoresWhitespaceAndKeyOrder 证明指纹只看内容：缩进 / 键序不同，hash 不变。
func TestParseIgnoresWhitespaceAndKeyOrder(t *testing.T) {
	sealed := sealedTransition(t, nil)
	wantHash := sealed.TransitionHash

	compact := mustMarshal(t, sealed)
	indented, err := json.MarshalIndent(sealed, "", "    ")
	if err != nil {
		t.Fatalf("MarshalIndent：%v", err)
	}
	if string(indented) == string(compact) {
		t.Fatal("夹具必须真的产生不同空白")
	}

	var asMap map[string]any
	if err := json.Unmarshal(compact, &asMap); err != nil {
		t.Fatalf("unmarshal 到 map：%v", err)
	}
	reordered, err := json.Marshal(asMap)
	if err != nil {
		t.Fatalf("map marshal：%v", err)
	}
	if string(reordered) == string(compact) {
		t.Fatal("map 编码必须真的改变键序（否则本用例证明不了键序无关）")
	}

	for name, payload := range map[string][]byte{"缩进": indented, "键序重排": reordered} {
		t.Run(name, func(t *testing.T) {
			parsed, err := ParseTransition(payload)
			if err != nil {
				t.Fatalf("%s 报文不应被拒：%v", name, err)
			}
			got, err := parsed.ComputeHash()
			if err != nil {
				t.Fatalf("ComputeHash 失败：%v", err)
			}
			if got != wantHash {
				t.Fatalf("%s 不应改变指纹：got %s want %s", name, got, wantHash)
			}
		})
	}
}

// TestParseRejectsHashDrift 走完整解析路径证明「自报指纹」不能通过。
func TestParseRejectsHashDrift(t *testing.T) {
	drifted := sealedTrigger(t, nil)
	drifted.SourceRef = "report://analytics/m3/monitor/snapshot#4"
	if _, err := ParseTrigger(mustMarshal(t, drifted)); err == nil || !strings.Contains(err.Error(), "不一致") {
		t.Fatalf("内容改动但指纹未换必须被拒，got %v", err)
	}
}
