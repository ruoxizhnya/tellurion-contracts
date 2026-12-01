package risk

import (
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func legacyRules() []SnapshotRule {
	return []SnapshotRule{
		{RuleID: "aa_position", Revision: 1, Scope: ScopeGlobal, Type: RuleTypePositionSizing, Params: json.RawMessage(`{"max_position":0.1}`), VersionHash: "1111111111111111111111111111111111111111111111111111111111111111"},
		{RuleID: "bb_stop", Revision: 1, Scope: ScopeGlobal, Type: RuleTypeStopLoss, Params: json.RawMessage(`{"stop_loss":0.08}`), VersionHash: "2222222222222222222222222222222222222222222222222222222222222222"},
		{RuleID: "cc_regime", Revision: 1, Scope: ScopeGlobal, Type: RuleTypeRegime, Params: json.RawMessage(`{"ma_window":20}`), VersionHash: "3333333333333333333333333333333333333333333333333333333333333333"},
		{RuleID: "dd_tp", Revision: 1, Scope: ScopeGlobal, Type: RuleTypeTakeProfit, Params: json.RawMessage(`{"take_profit":0.2}`), VersionHash: "4444444444444444444444444444444444444444444444444444444444444444"},
	}
}

func boundsRule() SnapshotRule {
	return SnapshotRule{
		RuleID:   "ee_bounds",
		Revision: 3,
		Scope:    ScopeGlobal,
		Type:     RuleTypeParameterBounds,
		Params: json.RawMessage(`{
			"max_position_weight": 0.15,
			"max_leverage": 1,
			"stop_loss_min": 0.02,
			"stop_loss_max": 0.15,
			"industry_exposure_cap": 0.3,
			"style_exposure_cap": 0.35,
			"daily_turnover_cap": 0.5,
			"bounds_version": "pb-v1"
		}`),
		VersionHash: "5555555555555555555555555555555555555555555555555555555555555555",
	}
}

// TestParameterBounds 是 E-V33-4 的契约兼容 golden：
// 旧四类快照的 hash 不变；新增 parameter_bounds 可解析、可哈希、不破坏 ValidateScope。
func TestParameterBounds(t *testing.T) {
	legacy := Snapshot{Rules: legacyRules()}
	legacyHash, err := legacy.Hash()
	if err != nil {
		t.Fatalf("旧四类快照 hash 报错: %v", err)
	}
	const wantLegacy = "873523e76726e40d6b6b3bb7dc01fd5f43753c4ac21796ff3e829220cbbde2e5"
	if legacyHash != wantLegacy {
		t.Fatalf("旧四类快照 hash = %s，期望 %s（读者升级不得改变历史编码）", legacyHash, wantLegacy)
	}

	extended := Snapshot{Rules: append(legacyRules(), boundsRule())}
	hash, err := extended.Hash()
	if err != nil {
		t.Fatalf("含 parameter_bounds 的快照必须可哈希，得到 %v", err)
	}
	if hash == legacyHash {
		t.Fatal("新增规则未进入 hash（同快照不同内容却同 hash）")
	}
	extended.RiskRulesHash = hash
	if err := extended.Verify(); err != nil {
		t.Fatalf("Verify 报错: %v", err)
	}
	if err := extended.ValidateScope(ScopeGlobal); err != nil {
		t.Fatalf("ValidateScope 仍只校验旧四类，应通过，得到 %v", err)
	}

	missingLegacy := Snapshot{Rules: append(legacyRules()[:3], boundsRule())}
	if err := missingLegacy.ValidateScope(ScopeGlobal); err == nil {
		t.Fatal("旧四类缺一条必须拒绝（新族不得顶替旧四类）")
	}

	if _, err := (Snapshot{Rules: []SnapshotRule{{
		RuleID: "x", Revision: 1, Scope: ScopeGlobal, Type: RuleType("vol_target"),
		Params: json.RawMessage(`{}`), VersionHash: "6666666666666666666666666666666666666666666666666666666666666666",
	}}}).Hash(); !errors.Is(err, ErrInvalidRuleType) {
		t.Fatalf("未知规则类型必须 fail-closed，得到 %v", err)
	}
}

// TestParameterBoundsParse 钉住严格解码：未知键 / 缺版本 / 区间颠倒一律拒绝。
func TestParameterBoundsParse(t *testing.T) {
	good := json.RawMessage(`{
		"max_position_weight": 0.15, "max_leverage": 1,
		"stop_loss_min": 0.02, "stop_loss_max": 0.15,
		"industry_exposure_cap": 0.3, "style_exposure_cap": 0.35,
		"daily_turnover_cap": 0.5, "bounds_version": "pb-v1"
	}`)
	bounds, err := ParseParameterBounds(good)
	if err != nil {
		t.Fatalf("合法边界被拒: %v", err)
	}
	if bounds.BoundsVersion != "pb-v1" || bounds.MaxPositionWeight != 0.15 {
		t.Fatalf("解码值不符: %+v", bounds)
	}

	cases := []struct {
		name string
		raw  string
		want string
	}{
		{"未知键", `{"max_position_weight":0.1,"max_leverage":1,"stop_loss_min":0,"stop_loss_max":0.1,"industry_exposure_cap":0.3,"style_exposure_cap":0.3,"daily_turnover_cap":0.5,"bounds_version":"v1","max_short":0.2}`, "解码失败"},
		{"缺版本", `{"max_position_weight":0.1,"max_leverage":1,"stop_loss_min":0,"stop_loss_max":0.1,"industry_exposure_cap":0.3,"style_exposure_cap":0.3,"daily_turnover_cap":0.5}`, "bounds_version"},
		{"仓位权重越界", `{"max_position_weight":1.5,"max_leverage":1,"stop_loss_min":0,"stop_loss_max":0.1,"industry_exposure_cap":0.3,"style_exposure_cap":0.3,"daily_turnover_cap":0.5,"bounds_version":"v1"}`, "max_position_weight"},
		{"杠杆小于 1", `{"max_position_weight":0.1,"max_leverage":0.5,"stop_loss_min":0,"stop_loss_max":0.1,"industry_exposure_cap":0.3,"style_exposure_cap":0.3,"daily_turnover_cap":0.5,"bounds_version":"v1"}`, "max_leverage"},
		{"止损区间颠倒", `{"max_position_weight":0.1,"max_leverage":1,"stop_loss_min":0.2,"stop_loss_max":0.1,"industry_exposure_cap":0.3,"style_exposure_cap":0.3,"daily_turnover_cap":0.5,"bounds_version":"v1"}`, "stop_loss_min"},
		{"换手为 0", `{"max_position_weight":0.1,"max_leverage":1,"stop_loss_min":0,"stop_loss_max":0.1,"industry_exposure_cap":0.3,"style_exposure_cap":0.3,"daily_turnover_cap":0,"bounds_version":"v1"}`, "daily_turnover_cap"},
		{"非对象", `[1,2,3]`, "解码失败"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseParameterBounds(json.RawMessage(tc.raw))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("期望错误含 %q，得到 %v", tc.want, err)
			}
			if err != nil && !errors.Is(err, ErrInvalidParams) {
				t.Fatalf("错误必须可 errors.Is(ErrInvalidParams)，得到 %v", err)
			}
		})
	}
}

// boundsBaseJSON 是不含熔断阈值的合法边界（v0.11.0 已发出的形状）。
// 它同时是「加可选字段不得破坏既有快照」这条不变量的事实来源。
const boundsBaseJSON = `{
	"max_position_weight": 0.15, "max_leverage": 1,
	"stop_loss_min": 0.02, "stop_loss_max": 0.15,
	"industry_exposure_cap": 0.3, "style_exposure_cap": 0.35,
	"daily_turnover_cap": 0.5, "bounds_version": "pb-v1"
}`

// TestCircuitParams 是 E-V36-1 的 contracts 腿（I-V36.P2 / ADR-046 D5）：
// 熔断阈值必须能作为 `parameter_bounds` 的**可选**字段承载，且「未登记」与
// 「登记为 0」必须可区分（缺省退化成 0 = 熔断静默失效，这正是本单要挡的）。
func TestCircuitParams(t *testing.T) {
	t.Run("旧快照缺省：三阈值均未登记且不是 0", func(t *testing.T) {
		bounds, err := ParseParameterBounds(json.RawMessage(boundsBaseJSON))
		if err != nil {
			t.Fatalf("v0.11.0 形状的边界必须仍可解析（纯加法），得到 %v", err)
		}
		if bounds.MaxDrawdownLimit != nil || bounds.DailyLossLimit != nil || bounds.ConsecutiveLossLimit != nil {
			t.Fatalf("缺键必须是 nil（未登记），得到 %+v", bounds)
		}
		// nil 与「指向 0」必须区分：后者是非法输入，前者是「按保守默认并告警」。
		zero := 0.0
		if bounds.MaxDrawdownLimit != nil && *bounds.MaxDrawdownLimit == zero {
			t.Fatal("未登记不得退化成 0 —— 那等于把熔断关掉")
		}
		want := []string{"max_drawdown_limit", "daily_loss_limit", "consecutive_loss_limit"}
		if got := bounds.MissingCircuitThresholds(); !reflect.DeepEqual(got, want) {
			t.Fatalf("MissingCircuitThresholds() = %v，期望 %v（按冻结顺序）", got, want)
		}
	})

	t.Run("三阈值齐备", func(t *testing.T) {
		raw := strings.Replace(boundsBaseJSON, "{",
			`{"max_drawdown_limit": 0.12, "daily_loss_limit": 0.04, "consecutive_loss_limit": 3,`, 1)
		bounds, err := ParseParameterBounds(json.RawMessage(raw))
		if err != nil {
			t.Fatalf("合法熔断阈值被拒: %v", err)
		}
		if bounds.MaxDrawdownLimit == nil || *bounds.MaxDrawdownLimit != 0.12 {
			t.Fatalf("max_drawdown_limit 解码不符: %+v", bounds.MaxDrawdownLimit)
		}
		if bounds.DailyLossLimit == nil || *bounds.DailyLossLimit != 0.04 {
			t.Fatalf("daily_loss_limit 解码不符: %+v", bounds.DailyLossLimit)
		}
		if bounds.ConsecutiveLossLimit == nil || *bounds.ConsecutiveLossLimit != 3 {
			t.Fatalf("consecutive_loss_limit 解码不符: %+v", bounds.ConsecutiveLossLimit)
		}
		if missing := bounds.MissingCircuitThresholds(); missing != nil {
			t.Fatalf("三阈值齐备时不该报缺失，得到 %v", missing)
		}
	})

	t.Run("部分登记只报缺的那几个", func(t *testing.T) {
		raw := strings.Replace(boundsBaseJSON, "{", `{"daily_loss_limit": 0.03,`, 1)
		bounds, err := ParseParameterBounds(json.RawMessage(raw))
		if err != nil {
			t.Fatalf("部分登记必须可解析: %v", err)
		}
		want := []string{"max_drawdown_limit", "consecutive_loss_limit"}
		if got := bounds.MissingCircuitThresholds(); !reflect.DeepEqual(got, want) {
			t.Fatalf("MissingCircuitThresholds() = %v，期望 %v", got, want)
		}
	})

	t.Run("null 等同未登记", func(t *testing.T) {
		raw := strings.Replace(boundsBaseJSON, "{", `{"max_drawdown_limit": null,`, 1)
		bounds, err := ParseParameterBounds(json.RawMessage(raw))
		if err != nil {
			t.Fatalf("null 应被当作未登记: %v", err)
		}
		if bounds.MaxDrawdownLimit != nil {
			t.Fatalf("null 必须解成 nil（未登记），得到 %v", *bounds.MaxDrawdownLimit)
		}
	})

	t.Run("非法取值一律拒", func(t *testing.T) {
		cases := []struct {
			name string
			kv   string
			want string
		}{
			{"回撤阈值写 0（不是「关闭」）", `"max_drawdown_limit":0,`, "max_drawdown_limit"},
			{"回撤阈值超上界", `"max_drawdown_limit":1.2,`, "max_drawdown_limit"},
			{"日亏阈值为负", `"daily_loss_limit":-0.05,`, "daily_loss_limit"},
			{"日亏阈值超上界", `"daily_loss_limit":1.0001,`, "daily_loss_limit"},
			{"连续亏损写 0", `"consecutive_loss_limit":0,`, "consecutive_loss_limit"},
			{"连续亏损写小数", `"consecutive_loss_limit":2.5,`, "解码失败"},
			{"近似拼写（少 limit）", `"max_drawdown":0.1,`, "解码失败"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				raw := strings.Replace(boundsBaseJSON, "{", "{"+tc.kv, 1)
				_, err := ParseParameterBounds(json.RawMessage(raw))
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("期望错误含 %q，得到 %v", tc.want, err)
				}
				if err != nil && !errors.Is(err, ErrInvalidParams) {
					t.Fatalf("错误必须可 errors.Is(ErrInvalidParams)，得到 %v", err)
				}
			})
		}
	})

	t.Run("阈值进入快照 hash", func(t *testing.T) {
		// 两条向量都是**回归向量**（本仓实现产出后钉死）：它们防的是「编码/字典悄悄变化」，
		// 不是跨仓对拍的唯一真相——跨仓编码那条真相仍由 `TestGoldenVector_SnapshotHash`
		// 的 `14ecab86…` 与 `TestParameterBounds` 的 `873523e7…` 守着（两者本次零改动）。
		legacy := boundsRule()
		withCircuit := boundsRule()
		withCircuit.Params = json.RawMessage(strings.Replace(string(legacy.Params), "{",
			`{"max_drawdown_limit": 0.12, "daily_loss_limit": 0.04, "consecutive_loss_limit": 3,`, 1))

		baseHash, err := Snapshot{Rules: append(legacyRules(), legacy)}.Hash()
		if err != nil {
			t.Fatalf("不含阈值的快照报错: %v", err)
		}
		const wantBase = "63d60b0fa6c8c25ea69711c9a2473a2574bb2301e4e7042cbe8f5d1d9e637d8b"
		if baseHash != wantBase {
			t.Fatalf("不含熔断阈值的快照 hash = %s，期望 %s（旧边界编码不得改变）", baseHash, wantBase)
		}
		hash, err := Snapshot{Rules: append(legacyRules(), withCircuit)}.Hash()
		if err != nil {
			t.Fatalf("含熔断阈值的快照必须可哈希: %v", err)
		}
		const wantWithCircuit = "fe19d15df419bc2593b1c087b9dcb4ab27c54c04774803e0612ca9fa3a05d35f"
		if hash != wantWithCircuit {
			t.Fatalf("含熔断阈值的快照 hash = %s，期望 %s", hash, wantWithCircuit)
		}
		if hash == baseHash {
			t.Fatal("熔断阈值没有进入 hash（同 hash 不同内容）")
		}
	})
}

// TestParameterBoundsFrozenParamKeys 是 params 词典的**冻结守卫**。
//
// 两件事一起钉：
//   - 每个字段都必须有 json tag。没有 tag 的字段在 `encoding/json` 里按 Go 字段名匹配，
//     snake_case 的线上键会被**静默丢弃**（`domain.WalkForwardParams` 正是这么坏的）——
//     `DisallowUnknownFields` 也挡不住，因为它只拒「结构体里没有的键」。
//   - 键集合的任何增删改都必须同时改这份清单：加可选字段是本仓的 MINOR 决策，
//     不能因为「顺手补个字段」就悄悄改变跨仓解码面。
func TestParameterBoundsFrozenParamKeys(t *testing.T) {
	want := []string{
		"bounds_version",
		"consecutive_loss_limit",
		"daily_loss_limit",
		"daily_turnover_cap",
		"industry_exposure_cap",
		"max_drawdown_limit",
		"max_leverage",
		"max_position_weight",
		"participation_cap",
		"stop_loss_max",
		"stop_loss_min",
		"style_exposure_cap",
	}
	typ := reflect.TypeOf(ParameterBounds{})
	got := make([]string, 0, typ.NumField())
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		tag := field.Tag.Get("json")
		if tag == "" {
			t.Fatalf("字段 %s 没有 json tag —— snake_case 键会被静默丢弃（切窗参数踩过的同一个坑）", field.Name)
		}
		got = append(got, strings.Split(tag, ",")[0])
	}
	sort.Strings(got)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("冻结词典变了：\n得到 %v\n期望 %v\n加字段是 MINOR 决策，请同时更新本清单、docs/API.md 与 CHANGELOG", got, want)
	}
}

// TestDailyTurnoverCap_FailClosed_AD10 钉住 AD-10：daily_turnover_cap 未配置（nil）
// 必须 fail-closed（拒跑），**严禁**读成「不限」；显式 0 也是非法值。
func TestDailyTurnoverCap_FailClosed_AD10(t *testing.T) {
	const withoutCap = `{
		"max_position_weight": 0.15, "max_leverage": 1,
		"stop_loss_min": 0.02, "stop_loss_max": 0.15,
		"industry_exposure_cap": 0.3, "style_exposure_cap": 0.35,
		"bounds_version": "pb-v1"
	}`
	if _, err := ParseParameterBounds(json.RawMessage(withoutCap)); !errors.Is(err, ErrInvalidParams) {
		t.Fatalf("未配置 daily_turnover_cap 必须 fail-closed（拒跑，不是「不限」），得到 %v", err)
	}

	const zeroCap = `{
		"max_position_weight": 0.15, "max_leverage": 1,
		"stop_loss_min": 0.02, "stop_loss_max": 0.15,
		"industry_exposure_cap": 0.3, "style_exposure_cap": 0.35,
		"daily_turnover_cap": 0, "bounds_version": "pb-v1"
	}`
	if _, err := ParseParameterBounds(json.RawMessage(zeroCap)); !errors.Is(err, ErrInvalidParams) {
		t.Fatalf("显式 0 的 daily_turnover_cap 必须非法（0 不是「不限」），得到 %v", err)
	}

	const goodCap = `{
		"max_position_weight": 0.15, "max_leverage": 1,
		"stop_loss_min": 0.02, "stop_loss_max": 0.15,
		"industry_exposure_cap": 0.3, "style_exposure_cap": 0.35,
		"daily_turnover_cap": 0.5, "bounds_version": "pb-v1"
	}`
	if _, err := ParseParameterBounds(json.RawMessage(goodCap)); err != nil {
		t.Fatalf("显式正上限应合法，得到 %v", err)
	}
}

// TestParticipationCap_ThreeState_AD10 钉住 v0.22.0 的三态（AD-10 同一纪律）：
//   - 缺键 / `null` = **未登记**（流动性门不在适用集；**不是**「参与率无限」，也**不是**配置缺失）；
//   - `(0,1]` = 生效上限；
//   - 显式 `0` / 负数 / NaN / Inf / `> 1` = **非法**。
//
// 与 `daily_turnover_cap` 的差异是刻意的：换手门对任何策略都适用，所以那边 nil 拒跑；
// 流动性门只在 preset 声明适用时才入集，所以这边 nil 必须能登记为「不声明」。
func TestParticipationCap_ThreeState_AD10(t *testing.T) {
	t.Run("缺键 = 未登记", func(t *testing.T) {
		bounds, err := ParseParameterBounds(json.RawMessage(boundsBaseJSON))
		if err != nil {
			t.Fatalf("v0.11.0 形状的边界必须仍可解析（纯加法），得到 %v", err)
		}
		if bounds.ParticipationCap != nil {
			t.Fatalf("缺键必须是 nil（未登记），得到 %v", *bounds.ParticipationCap)
		}
	})

	t.Run("null 等同未登记", func(t *testing.T) {
		raw := strings.Replace(boundsBaseJSON, "{", `{"participation_cap": null,`, 1)
		bounds, err := ParseParameterBounds(json.RawMessage(raw))
		if err != nil {
			t.Fatalf("null 应被当作未登记: %v", err)
		}
		if bounds.ParticipationCap != nil {
			t.Fatalf("null 必须解成 nil（未登记），得到 %v", *bounds.ParticipationCap)
		}
	})

	t.Run("合法上限 (0,1]", func(t *testing.T) {
		for _, v := range []string{"0.1", "1"} {
			raw := strings.Replace(boundsBaseJSON, "{", `{"participation_cap": `+v+`,`, 1)
			bounds, err := ParseParameterBounds(json.RawMessage(raw))
			if err != nil {
				t.Fatalf("participation_cap=%s 应合法，得到 %v", v, err)
			}
			if bounds.ParticipationCap == nil {
				t.Fatalf("participation_cap=%s 解成 nil", v)
			}
		}
	})

	t.Run("非法取值一律拒", func(t *testing.T) {
		for _, v := range []string{"0", "-0.1", "1.0001"} {
			raw := strings.Replace(boundsBaseJSON, "{", `{"participation_cap": `+v+`,`, 1)
			_, err := ParseParameterBounds(json.RawMessage(raw))
			if err == nil || !strings.Contains(err.Error(), "participation_cap") {
				t.Fatalf("participation_cap=%s 必须被拒且点名该键，得到 %v", v, err)
			}
			if !errors.Is(err, ErrInvalidParams) {
				t.Fatalf("错误必须可 errors.Is(ErrInvalidParams)，得到 %v", err)
			}
		}
	})

	t.Run("NaN / Inf 经 Validate 拒（JSON 表达不了）", func(t *testing.T) {
		for _, v := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
			bounds, err := ParseParameterBounds(json.RawMessage(boundsBaseJSON))
			if err != nil {
				t.Fatalf("基线必须可解析: %v", err)
			}
			bounds.ParticipationCap = &v
			if err := bounds.Validate(); !errors.Is(err, ErrInvalidParams) || !strings.Contains(err.Error(), "participation_cap") {
				t.Fatalf("participation_cap=%v 必须被 Validate 拒，得到 %v", v, err)
			}
		}
	})

	t.Run("显式登记进入快照 hash，缺省不进", func(t *testing.T) {
		base := boundsRule()
		withCap := boundsRule()
		withCap.Params = json.RawMessage(strings.Replace(string(base.Params), "{", `{"participation_cap": 0.1,`, 1))
		baseHash, err := Snapshot{Rules: append(legacyRules(), base)}.Hash()
		if err != nil {
			t.Fatalf("基线快照报错: %v", err)
		}
		const wantBase = "63d60b0fa6c8c25ea69711c9a2473a2574bb2301e4e7042cbe8f5d1d9e637d8b"
		if baseHash != wantBase {
			t.Fatalf("不含 participation_cap 的快照 hash = %s，期望 %s（旧边界编码不得改变）", baseHash, wantBase)
		}
		capHash, err := Snapshot{Rules: append(legacyRules(), withCap)}.Hash()
		if err != nil {
			t.Fatalf("含参与率上限的快照必须可哈希: %v", err)
		}
		if capHash == baseHash {
			t.Fatal("participation_cap 没有进入 hash（同 hash 不同内容）")
		}
	})
}
