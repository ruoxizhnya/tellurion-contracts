package contracts

import (
	"testing"
	"time"
)

// TestRunSpecHashManifest 钉住 V-29.P4 的两面：
// 声明指纹参与身份（不同声明 → 不同 hash），空声明不参与编码（历史口径不变）。
func TestRunSpecHashManifest(t *testing.T) {
	base := RunSpecInput{
		Start:                   time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
		End:                     time.Date(2026, 6, 30, 0, 0, 0, 0, time.UTC),
		InitialCapital:          1_000_000,
		RiskFreeRate:            0.02,
		StrategyArtifactHash:    "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		StrategyVersionHash:     "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
		StrategyParamsEffective: map[string]any{"max_position": 0.1},
		StockPool:               []string{"600000.SH", "000001.SZ"},
		Frequency:               "1d",
		FillTiming:              FillTimingNextOpen,
		Kernel:                  "go",
		EngineVersion:           "v2.0.0",
		Fees:                    map[string]float64{"commission": 0.00025, "stamp_tax": 0.0005},
		LotSize:                 100,
		TPlus:                   "t+1",
		PriceLimitRule:          "ashare_v1",
		Seed:                    7,
	}

	legacy, err := base.Hash()
	if err != nil {
		t.Fatalf("Hash 报错: %v", err)
	}
	// 空声明必须逐字节复现 V-29 之前的编码：这个 hex 是口径不变的钉子。
	const wantLegacy = "2b66cc28cc3459a46d46797d681b39c6f45818ae05a1ccfc7f1422c880f774cc"
	if legacy != wantLegacy {
		t.Fatalf("空声明 hash = %s，期望 %s（历史 run_spec_hash 口径被破坏）", legacy, wantLegacy)
	}

	withManifest := base
	withManifest.StrategyManifestHash = "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"
	got, err := withManifest.Hash()
	if err != nil {
		t.Fatalf("带声明 Hash 报错: %v", err)
	}
	if got == legacy {
		t.Fatal("声明指纹未参与编码：同参不同声明得到同一 hash")
	}
	again, err := withManifest.Hash()
	if err != nil || again != got {
		t.Fatalf("同一输入两次 hash 不一致: %s vs %s (err=%v)", got, again, err)
	}
}
