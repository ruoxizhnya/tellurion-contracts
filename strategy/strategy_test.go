package strategy

import (
	"strings"
	"testing"

	"github.com/ruoxizhnya/tellurion-contracts/research"
)

// hexOf 造一个 n 位小写 hex 夹具（只用于形状测试）。
func hexOf(c byte, n int) string { return strings.Repeat(string(c), n) }

// validDefinition 是全字段合法的基线；下面每条用例只改一处。
func validDefinition() StrategyDefinition {
	risk := "risk.policy/m1/v1"
	return StrategyDefinition{
		StrategyID: "momentum-m1",
		Version:    "v1",
		ProtocolRef: research.ProtocolRef{
			ProtocolID:  "replay-e-v44-2",
			Version:     "v1",
			ContentHash: hexOf('a', 64),
		},
		UniverseRef:   research.SpecRef{ID: "e-v44-2-universe", Version: "v1", ContentHash: hexOf('b', 64)},
		LabelRef:      research.SpecRef{ID: "wfa-eval-v1", Version: "v1", ContentHash: hexOf('c', 64)},
		SignalRefs:    []SignalRef{{FactorID: "mom_10", Version: "v1"}, {FactorID: "mom_20", Version: "v1"}},
		PortfolioRef:  PolicyRef{PolicyID: "equal-weight-m1", Version: "v1", ContentHash: hexOf('d', 64)},
		RiskPolicyRef: &risk,
		ExecutionRef:  "next_open",
		CostModelRef:  "core.fees.ashare/v1",
		VersionHash:   hexOf('e', 64),
		ConfigHash:    hexOf('f', 64),
	}
}

func TestPolicyRefTripleRequired(t *testing.T) {
	t.Run("完整三元组合法", func(t *testing.T) {
		ref := PolicyRef{PolicyID: "equal-weight-m1", Version: "v1", ContentHash: hexOf('d', 64)}
		if err := ref.Validate(); err != nil {
			t.Fatalf("完整三元组必须合法：%v", err)
		}
	})

	cases := []struct {
		name    string
		mutate  func(*PolicyRef)
		wantSub string
	}{
		{"缺 policy_id", func(r *PolicyRef) { r.PolicyID = "" }, "policy_id"},
		{"缺 version", func(r *PolicyRef) { r.Version = " " }, "version"},
		{"缺 content_hash", func(r *PolicyRef) { r.ContentHash = "" }, "content_hash"},
		{"content_hash 非 64 hex", func(r *PolicyRef) { r.ContentHash = hexOf('d', 63) }, "content_hash"},
		{"content_hash 大写", func(r *PolicyRef) { r.ContentHash = strings.ToUpper(hexOf('d', 64)) }, "content_hash"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ref := PolicyRef{PolicyID: "equal-weight-m1", Version: "v1", ContentHash: hexOf('d', 64)}
			tc.mutate(&ref)
			err := ref.Validate()
			if err == nil {
				t.Fatalf("缺字段必须拒（%s）", tc.name)
			}
			if !strings.Contains(err.Error(), tc.wantSub) {
				t.Errorf("错误信息必须能定位字段 %q：%v", tc.wantSub, err)
			}
			// 同一处缺失也必须让整个 StrategyDefinition 拒。
			def := validDefinition()
			def.PortfolioRef = ref
			if err := def.Validate(); err == nil {
				t.Errorf("StrategyDefinition 必须继承 portfolio_ref 的三元组校验（%s）", tc.name)
			}
		})
	}
}

// 形状本身不排序（排序责任在 owner 的 canonical 装配）；本包只断言：
// 重复 factor_id 被拒，换序不拒。
func TestSignalRefsShapeSorted(t *testing.T) {
	base := validDefinition()
	if err := base.Validate(); err != nil {
		t.Fatalf("基线必须合法：%v", err)
	}

	duplicated := validDefinition()
	duplicated.SignalRefs = []SignalRef{
		{FactorID: "mom_10", Version: "v1"},
		{FactorID: "mom_10", Version: "v2"},
	}
	if err := duplicated.Validate(); err == nil {
		t.Fatal("重复 factor_id（哪怕 version 不同）必须拒，避免权重合并歧义")
	} else if !strings.Contains(err.Error(), "factor_id") {
		t.Errorf("重复 factor_id 的错误必须点名 factor_id：%v", err)
	}

	reversed := validDefinition()
	reversed.SignalRefs = []SignalRef{
		{FactorID: "mom_20", Version: "v1"},
		{FactorID: "mom_10", Version: "v1"},
	}
	if err := reversed.Validate(); err != nil {
		t.Fatalf("本包不排序：换序必须仍合法（排序由 owner 做），得到 %v", err)
	}
}

func TestStrategyDefinitionValidate(t *testing.T) {
	if err := validDefinition().Validate(); err != nil {
		t.Fatalf("基线必须合法：%v", err)
	}
	sealed := validDefinition()
	sealed.DefinitionHash = hexOf('9', 64)
	if err := sealed.ValidateSealed(); err != nil {
		t.Fatalf("已密封定义必须合法：%v", err)
	}
	if err := validDefinition().ValidateSealed(); err == nil {
		t.Fatal("definition_hash 为空必须被 ValidateSealed 拒")
	}

	cases := []struct {
		name    string
		mutate  func(*StrategyDefinition)
		wantSub string
	}{
		{"空 strategy_id", func(d *StrategyDefinition) { d.StrategyID = "  " }, "strategy_id"},
		{"version 非 v1", func(d *StrategyDefinition) { d.Version = "v2" }, "version"},
		{"protocol_ref 缺 hash", func(d *StrategyDefinition) { d.ProtocolRef.ContentHash = "" }, "protocol_ref"},
		{"universe_ref 缺 id", func(d *StrategyDefinition) { d.UniverseRef.ID = "" }, "universe_ref"},
		{"label_ref 缺 version", func(d *StrategyDefinition) { d.LabelRef.Version = "" }, "label_ref"},
		{"signal_refs 为空", func(d *StrategyDefinition) { d.SignalRefs = nil }, "signal_refs"},
		{"signal_ref 缺 version", func(d *StrategyDefinition) { d.SignalRefs = []SignalRef{{FactorID: "mom_10"}} }, "version"},
		{"risk_policy_ref 空串", func(d *StrategyDefinition) { empty := ""; d.RiskPolicyRef = &empty }, "risk_policy_ref"},
		{"execution_ref 空", func(d *StrategyDefinition) { d.ExecutionRef = "" }, "execution_ref"},
		{"cost_model_ref 空", func(d *StrategyDefinition) { d.CostModelRef = "" }, "cost_model_ref"},
		{"code_artifact_hash 非 hex", func(d *StrategyDefinition) { d.CodeArtifactHash = "not-a-hash" }, "code_artifact_hash"},
		{"version_hash 空", func(d *StrategyDefinition) { d.VersionHash = "" }, "version_hash"},
		{"config_hash 非 64 hex", func(d *StrategyDefinition) { d.ConfigHash = hexOf('f', 65) }, "config_hash"},
		{"definition_hash 非 hex", func(d *StrategyDefinition) { d.DefinitionHash = "deadbeef" }, "definition_hash"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			def := validDefinition()
			tc.mutate(&def)
			err := def.Validate()
			if err == nil {
				t.Fatalf("%s 必须拒", tc.name)
			}
			if !strings.Contains(err.Error(), tc.wantSub) {
				t.Errorf("错误信息必须能定位字段 %q：%v", tc.wantSub, err)
			}
			if err := def.ValidateSealed(); err == nil {
				t.Errorf("%s 必须同时被 ValidateSealed 拒", tc.name)
			}
		})
	}

	// nil = 未绑定风控（合法）；builtin 无字节码（空串合法）。
	unbound := validDefinition()
	unbound.RiskPolicyRef = nil
	unbound.CodeArtifactHash = ""
	if err := unbound.Validate(); err != nil {
		t.Errorf("risk_policy_ref=nil 与 code_artifact_hash=\"\" 必须合法：%v", err)
	}
}
