package risk

import (
	"encoding/json"
	"errors"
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
