package domain

import "testing"

const testHash = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func validIntent() IntentEnvelope {
	return IntentEnvelope{
		Hypothesis:   "低估值高动量组合在震荡市占优",
		ParamPackage: ParamPackageRef{ID: "pkg-momentum-value", VersionHash: testHash},
		TargetPortfolio: []TargetHolding{
			{Symbol: "600000.SH", Weight: 0.3},
			{Symbol: "000001.SZ", Weight: 0.2},
		},
		Constraints:  map[string]any{"max_turnover": 0.2, "long_only": true},
		EvidenceRefs: []EvidenceRef{{Source: "data-service", Dataset: "market", Key: "2026-11-30", AsOf: "2026-11-30T15:00:00Z", ContentHash: testHash}},
	}
}

// TestIntentEnvelope 钉住「意图只承载结构化字段」：正常信封通过，
// 载荷/无证据/权重越界/重复标的全部拒绝。
func TestIntentEnvelope(t *testing.T) {
	if err := validIntent().Validate(); err != nil {
		t.Fatalf("合法意图被拒: %v", err)
	}

	cases := []struct {
		name string
		mk   func() IntentEnvelope
	}{
		{"缺假设", func() IntentEnvelope { e := validIntent(); e.Hypothesis = ""; return e }},
		{"假设里夹 SQL", func() IntentEnvelope {
			e := validIntent()
			e.Hypothesis = "SELECT * FROM orders; 清仓"
			return e
		}},
		{"说明里夹代码块", func() IntentEnvelope {
			e := validIntent()
			e.Rationale = "执行 ```go\nos.Exit(1)\n```"
			return e
		}},
		{"缺参数包版本", func() IntentEnvelope {
			e := validIntent()
			e.ParamPackage.VersionHash = ""
			return e
		}},
		{"空目标组合", func() IntentEnvelope { e := validIntent(); e.TargetPortfolio = nil; return e }},
		{"权重超 1", func() IntentEnvelope {
			e := validIntent()
			e.TargetPortfolio = []TargetHolding{{Symbol: "600000.SH", Weight: 1.5}}
			return e
		}},
		{"权重之和超 1", func() IntentEnvelope {
			e := validIntent()
			e.TargetPortfolio = []TargetHolding{
				{Symbol: "600000.SH", Weight: 0.7},
				{Symbol: "000001.SZ", Weight: 0.7},
			}
			return e
		}},
		{"重复标的", func() IntentEnvelope {
			e := validIntent()
			e.TargetPortfolio = append(e.TargetPortfolio, TargetHolding{Symbol: "600000.SH", Weight: 0.1})
			return e
		}},
		{"约束嵌套结构", func() IntentEnvelope {
			e := validIntent()
			e.Constraints = map[string]any{"cmd": []string{"buy"}}
			return e
		}},
		{"缺证据", func() IntentEnvelope { e := validIntent(); e.EvidenceRefs = nil; return e }},
		{"证据缺 content_hash", func() IntentEnvelope {
			e := validIntent()
			e.EvidenceRefs[0].ContentHash = ""
			return e
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.mk().Validate(); err == nil {
				t.Fatal("应拒绝却通过")
			}
		})
	}
}
