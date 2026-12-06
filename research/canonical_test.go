package research

import (
	"errors"
	"strings"
	"testing"
)

// 数组排序规则逐字段验收（设计 §3.2.5）：
//   - 升序字段：counter_hypotheses / forbidden_scope / symbols / primary_metrics /
//     secondary_metrics / random_seeds / parameter_space 键；
//   - 保持声明顺序：asset_scope / stopping_rules / members 以外的对象数组。
func TestCanonicalArrayOrdering(t *testing.T) {
	t.Run("ResearchSpec 可排序数组顺序无关", func(t *testing.T) {
		base := validResearchSpec(t)
		reversed := base
		reversed.CounterHypotheses = []string{"mean_reversion_works", "regime_shift_explains_returns"}
		reversed.ForbiddenScope = []string{"live_trading", "xtp"}
		hashOf := func(s ResearchSpec) string {
			h, err := s.Hash()
			if err != nil {
				t.Fatalf("Hash: %v", err)
			}
			return h
		}
		if got, want := hashOf(reversed), hashOf(base); got != want {
			t.Errorf("升序字段换序后 hash 变了：got %s，want %s", got, want)
		}
	})

	t.Run("ResearchSpec asset_scope 保持声明顺序", func(t *testing.T) {
		a := validResearchSpec(t)
		b := validResearchSpec(t)
		a.AssetScope = []string{"a_share", "hk"}
		b.AssetScope = []string{"hk", "a_share"}
		ha, _ := a.Hash()
		hb, _ := b.Hash()
		if ha == hb {
			t.Errorf("asset_scope 不在升序清单里，换序不应同 hash；got 同一个 %s", ha)
		}
	})

	t.Run("UniverseSpec symbols 与 members 顺序无关", func(t *testing.T) {
		base := validUniverseSpec(t)
		reversed := base
		reversed.Symbols = []string{"600000.SH", "000002.SZ", "000001.SZ"}
		reversed.Members = []UniverseMember{
			base.Members[2],
			base.Members[0],
			base.Members[1],
		}
		hashOf := func(u UniverseSpec) string {
			h, err := u.Hash()
			if err != nil {
				t.Fatalf("Hash: %v", err)
			}
			return h
		}
		if got, want := hashOf(reversed), hashOf(base); got != want {
			t.Errorf("symbols/members 换序后 hash 变了：got %s，want %s", got, want)
		}
	})

	t.Run("LabelSpec primary_metrics 顺序无关", func(t *testing.T) {
		base := validLabelSpec(t)
		reversed := base
		reversed.PrimaryMetrics = []string{"avg_test_return", "avg_test_sharpe", "overall_pass"}
		hashOf := func(l LabelSpec) string {
			h, err := l.Hash()
			if err != nil {
				t.Fatalf("Hash: %v", err)
			}
			return h
		}
		if got, want := hashOf(reversed), hashOf(base); got != want {
			t.Errorf("primary_metrics 换序后 hash 变了：got %s，want %s", got, want)
		}
	})

	t.Run("ResearchProtocol 升序字段顺序无关", func(t *testing.T) {
		base := validProtocol(t)
		reversed := base
		reversed.SecondaryMetrics = []string{"avg_test_sharpe", "avg_test_return", "avg_degradation"}
		reversed.RandomSeeds = []int64{11, 7}
		hashOf := func(p ResearchProtocol) string {
			h, err := p.Hash()
			if err != nil {
				t.Fatalf("Hash: %v", err)
			}
			return h
		}
		if got, want := hashOf(reversed), hashOf(base); got != want {
			t.Errorf("secondary_metrics/random_seeds 换序后 hash 变了：got %s，want %s", got, want)
		}

		// parameter_space 是 map：canonical 必须自己按 key 排序，不能依赖 map 遍历序。
		first, err := base.Hash()
		if err != nil {
			t.Fatalf("Hash: %v", err)
		}
		for i := 0; i < 50; i++ {
			h, err := base.Hash()
			if err != nil {
				t.Fatalf("第 %d 次 Hash: %v", i, err)
			}
			if h != first {
				t.Fatalf("parameter_space map 遍历序导致 hash 漂移：第 %d 次 %s != %s", i, h, first)
			}
		}
	})

	t.Run("ResearchProtocol stopping_rules 保持声明顺序", func(t *testing.T) {
		a := validProtocol(t)
		b := validProtocol(t)
		b.StoppingRules = []string{"daily_loss_limit_hit", "trial_budget_exhausted"}
		ha, _ := a.Hash()
		hb, _ := b.Hash()
		if ha == hb {
			t.Errorf("stopping_rules 不在升序清单里，换序不应同 hash；got 同一个 %s", ha)
		}
	})
}

// 域标签必须参与 hash：同一 canonical 字节在不同对象下不能同 hash。
func TestDomainSeparation(t *testing.T) {
	canonical := []byte(`{"same":"bytes"}`)
	tags := []string{
		DomainResearchSpecHash,
		DomainUniverseSpecHash,
		DomainLabelSpecHash,
		DomainResearchProtocolHash,
		DomainProtocolRefHash,
	}
	seen := map[string]string{}
	for _, tag := range tags {
		h := hashCanonical(tag, canonical)
		if prev, ok := seen[h]; ok {
			t.Fatalf("域标签 %s 与 %s 产出同一 hash %s", tag, prev, h)
		}
		seen[h] = tag
	}
}

// 可选字段统一写 null：nil 指针不得省略键，也不得写成空串。
func TestOptionalFieldsEncodeNull(t *testing.T) {
	label := validLabelSpec(t)
	label.BenchmarkRef = nil
	canonical, err := label.CanonicalBytes()
	if err != nil {
		t.Fatalf("CanonicalBytes: %v", err)
	}
	if !containsSubstring(canonical, `"benchmark_ref":null`) {
		t.Fatalf("nil benchmark_ref 必须编码为 null：%s", canonical)
	}

	protocol := validProtocol(t)
	protocol.BaselineRef = nil
	canonical, err = protocol.CanonicalBytes()
	if err != nil {
		t.Fatalf("CanonicalBytes: %v", err)
	}
	if !containsSubstring(canonical, `"baseline_ref":null`) {
		t.Fatalf("nil baseline_ref 必须编码为 null：%s", canonical)
	}
}

// frozen_at 不参与 hash（设计 §3.1）：同一内容登记两次拿到不同时刻必须同 hash；
// 但 frozen_at 本身必须是 RFC3339 UTC 秒级 `Z`，非零偏移 / 小数秒一律拒。
func TestFrozenAtExcludedFromHash(t *testing.T) {
	base := validProtocol(t)
	other := base
	other.FrozenAt = "2026-12-06T16:45:00Z"
	hb, err := base.Hash()
	if err != nil {
		t.Fatalf("base.Hash: %v", err)
	}
	ho, err := other.Hash()
	if err != nil {
		t.Fatalf("other.Hash: %v", err)
	}
	if hb != ho {
		t.Errorf("frozen_at 不应参与 hash：%s != %s", hb, ho)
	}
	for _, bad := range []string{
		"2026-12-06T15:30:00+00:00",
		"2026-12-06T16:30:00+01:00",
		"2026-12-06T15:30:00.500Z",
	} {
		p := base
		p.FrozenAt = bad
		if _, err := p.Hash(); !errors.Is(err, ErrInvalidSpec) {
			t.Errorf("frozen_at=%q 必须 ErrInvalidSpec，got %v", bad, err)
		}
	}
}

// ProtocolRef 的自身身份随三元组内容变化；它不读目标协议的内容。
func TestProtocolRefHashDrift(t *testing.T) {
	base := validProtocolRef(t)
	h1, err := base.Hash()
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	changed := base
	changed.ContentHash = "ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff"
	h2, err := changed.Hash()
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	if h1 == h2 {
		t.Errorf("content_hash 变了，引用身份 hash 不应相同：%s", h1)
	}
}

func containsSubstring(raw []byte, sub string) bool {
	return strings.Contains(string(raw), sub)
}
