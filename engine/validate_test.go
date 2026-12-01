package contracts

// AD-3 / AD-4 的判据（CONTRACTS-REQ-02，v0.17.0）。

import "testing"

func TestBacktestRequestValidate_AD3_AD4(t *testing.T) {
	base := func() BacktestRequest {
		return BacktestRequest{Strategy: "momentum", InitialCapital: 1_000_000}
	}

	if err := base().Validate(); err != nil {
		t.Fatalf("合法请求应通过（未提供 risk_free_rate = 按默认），得到 %v", err)
	}

	noCapital := base()
	noCapital.InitialCapital = 0
	if err := noCapital.Validate(); err == nil {
		t.Fatal("initial_capital = 0 必须拒（AD-3：不再默认 1e6）")
	}

	negCapital := base()
	negCapital.InitialCapital = -1
	if err := negCapital.Validate(); err == nil {
		t.Fatal("initial_capital < 0 必须拒")
	}

	zeroRate := base()
	zeroRate.RiskFreeRate = fptr(0)
	if err := zeroRate.Validate(); err != nil {
		t.Fatalf("显式 0%% 风险利率必须合法（AD-4），得到 %v", err)
	}

	badRate := base()
	badRate.RiskFreeRate = fptr(1)
	if err := badRate.Validate(); err == nil {
		t.Fatal("risk_free_rate >= 1 必须拒")
	}

	negRate := base()
	negRate.RiskFreeRate = fptr(-0.01)
	if err := negRate.Validate(); err == nil {
		t.Fatal("risk_free_rate < 0 必须拒")
	}
}

func fptr(v float64) *float64 { return &v }
