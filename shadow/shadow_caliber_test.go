package shadow

// V-25.P2 · 同口径锁的执法测试（E-V25-1 的契约腿，v0.23.0 从 core 下沉）。
//
// 钉住五件事：
//  1. **逐字节对齐**：同一口径在旧实现（core `walkforward.LockShadowCaliber`）与
//     本包算出的 hex 必须相同 —— 黄金值 `2779306d…` 取自旧实现实跑（不是本包自证）；
//  2. 五项口径任一被改 ⇒ 任务失败并**点名**；
//  3. 同口径但表达顺序不同（票池顺序、费率 map 迭代顺序）⇒ 放行，不产生假红；
//  4. 口径未定义（无时间窗/无票池/换手未表态）⇒ 拒绝锁定；
//  5. 换手四态：已接入（> 0 有限值）/ 未接入（显式）/ 非法（0、负数、NaN、Inf）/
//     未表态（零值）。**0 不是「不限」，未接入也不折成 0**。

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"

	engine "github.com/ruoxizhnya/tellurion-contracts/engine"
)

// goldenHash 是旧实现（core `pkg/backtest/walkforward/shadow_spec.go` 的
// `computeHash`）在同一口径下的实跑输出。改这个常量 = 改已冻结的 v1 编码。
const goldenHash = "2779306ded2a0b463f86267d8400e306f53008b6b1846d4c0dc90ba6a3f78d99"

func testCaliber() Caliber {
	return Caliber{
		RunSpec: engine.RunSpecInput{
			Start:     time.Date(2021, 1, 4, 0, 0, 0, 0, time.UTC),
			End:       time.Date(2023, 12, 29, 0, 0, 0, 0, time.UTC),
			StockPool: []string{"600000.SH", "000001.SZ"},
			IndexCode: "000300.SH",
			Fees: map[string]float64{
				"commission":   0.00025,
				"stamp_tax":    0.001,
				"transfer_fee": 0.00001,
			},
			Slippage:       0.0005,
			CostModel:      "linear",
			FillTiming:     engine.FillTiming("next_open"),
			PriceLimitRule: "ashare_10pct",
			TPlus:          "t+1",
			LotSize:        100,
			Kernel:         "legacy_daily_bar",
			EngineVersion:  "test-1",
			Seed:           7,
		},
		Turnover: AttachedTurnover(0.30),
	}
}

// TestLockGoldenBytes 钉住 v1 编码：与旧实现逐字节一致。
func TestLockGoldenBytes(t *testing.T) {
	lock, err := Lock(testCaliber())
	if err != nil {
		t.Fatalf("Lock: %v", err)
	}
	if lock.Hash != goldenHash {
		t.Fatalf("Hash = %q，黄金值 %q —— v1 编码被改动（既存锁档全部作废）", lock.Hash, goldenHash)
	}
	// 五项渲染串也逐字对齐：只对 hash 不足以证明「漂的是哪一项」。
	for _, want := range []struct{ name, got, want string }{
		{"时间窗", lock.TimeWindow, "2021-01-04~2023-12-29"},
		{"标的池", lock.Universe, "index=000300.SH;pool=000001.SZ,600000.SH"},
		{"成本", lock.Cost, "model=linear;slippage=0.0005;fees={commission=0.00025,stamp_tax=0.001,transfer_fee=1e-05}"},
		{"撮合", lock.Matching, "fill_timing=next_open;price_limit=ashare_10pct;t_plus=t+1;lot=100"},
		{"换手", lock.Turnover.describe(), "0.3"},
	} {
		if want.got != want.want {
			t.Fatalf("%s = %q，want %q", want.name, want.got, want.want)
		}
	}
}

// TestLockDeterministic 钉住「换顺序不换口径」：不能因 map/切片顺序造成假红。
func TestLockDeterministic(t *testing.T) {
	base, err := Lock(testCaliber())
	if err != nil {
		t.Fatalf("Lock base: %v", err)
	}

	permuted := testCaliber()
	permuted.RunSpec.StockPool = []string{"000001.SZ", "600000.SH", "600000.SH"} // 换序 + 重复
	// 重新插入费率，改变 map 的内部迭代顺序（值不变）。
	permuted.RunSpec.Fees = map[string]float64{}
	for _, kv := range [][2]any{
		{"stamp_tax", 0.001}, {"transfer_fee", 0.00001}, {"commission", 0.00025},
	} {
		permuted.RunSpec.Fees[kv[0].(string)] = kv[1].(float64)
	}
	got, err := Lock(permuted)
	if err != nil {
		t.Fatalf("Lock permuted: %v", err)
	}
	if got.Hash != base.Hash {
		t.Fatalf("同口径换序后 Hash 变了：%q vs %q", got.Hash, base.Hash)
	}
	if err := base.Verify(permuted); err != nil {
		t.Fatalf("同口径换序应放行，得到 %v", err)
	}
}

// TestLockRejectsUndefinedCaliber 钉住「未定义 ≠ 相同」。
func TestLockRejectsUndefinedCaliber(t *testing.T) {
	cases := map[string]func(*Caliber){
		"无时间窗": func(c *Caliber) { c.RunSpec.Start = time.Time{}; c.RunSpec.End = time.Time{} },
		"无票池":  func(c *Caliber) { c.RunSpec.StockPool = nil; c.RunSpec.Universe = nil; c.RunSpec.IndexCode = "" },
	}
	for name, mutate := range cases {
		c := testCaliber()
		mutate(&c)
		if _, err := Lock(c); err == nil {
			t.Fatalf("%s：应当拒绝锁定", name)
		}
	}
}

// TestTurnoverStates 钉住换手四态（0 不是「不限」，未接入不折成 0）。
func TestTurnoverStates(t *testing.T) {
	t.Run("未表态拒绝", func(t *testing.T) {
		c := testCaliber()
		c.Turnover = Turnover{}
		_, err := Lock(c)
		if err == nil || !contains(err.Error(), "未表态") {
			t.Fatalf("零值换手项应报「未表态」，得到 %v", err)
		}
	})

	t.Run("已接入但缺上限拒绝", func(t *testing.T) {
		c := testCaliber()
		c.Turnover = Turnover{State: TurnoverAttached}
		_, err := Lock(c)
		if err == nil || !contains(err.Error(), "没有上限值") {
			t.Fatalf("attached 无上限应拒绝，得到 %v", err)
		}
	})

	for name, v := range map[string]float64{
		"显式 0": 0,
		"负数":   -0.3,
		"NaN":  math.NaN(),
		"正无穷":  math.Inf(1),
		"负无穷":  math.Inf(-1),
	} {
		t.Run("非法上限 "+name, func(t *testing.T) {
			c := testCaliber()
			c.Turnover = AttachedTurnover(v)
			if _, err := Lock(c); err == nil || !contains(err.Error(), "正有限值") {
				t.Fatalf("%s 应判非法，得到 %v", name, err)
			}
		})
	}

	t.Run("未接入是显式状态且指纹不同于已接入", func(t *testing.T) {
		attached, err := Lock(testCaliber())
		if err != nil {
			t.Fatalf("Lock attached: %v", err)
		}
		c := testCaliber()
		c.Turnover = NotAttachedTurnover()
		notAttached, err := Lock(c)
		if err != nil {
			t.Fatalf("未接入应可锁定（它是显式事实，不是缺失值）：%v", err)
		}
		if notAttached.Turnover.describe() != "未接入" {
			t.Fatalf("未接接入的渲染 = %q，want 未接入", notAttached.Turnover.describe())
		}
		if notAttached.Hash == attached.Hash {
			t.Fatal("「未接入」与「已接入 0.3」不得同指纹 —— 那会把没有这道门与门开到某档混为一谈")
		}
		// 未接入也不能与 0 上限同指纹（0 本身非法，这里用渲染串兜底钉住）。
		if notAttached.Turnover.describe() == "0" {
			t.Fatal("未接入被折成了 0")
		}
	})

	t.Run("未接入却带上限 = 自相矛盾", func(t *testing.T) {
		c := testCaliber()
		cap := 0.3
		c.Turnover = Turnover{State: TurnoverNotAttached, Cap: &cap}
		if _, err := Lock(c); err == nil || !contains(err.Error(), "自相矛盾") {
			t.Fatalf("矛盾表态应拒绝，得到 %v", err)
		}
	})

	t.Run("未知状态拒绝", func(t *testing.T) {
		c := testCaliber()
		c.Turnover = Turnover{State: TurnoverState("attached_v2")}
		if _, err := Lock(c); err == nil || !contains(err.Error(), "未表态") {
			t.Fatalf("未知状态应拒绝，得到 %v", err)
		}
	})
}

// TestVerifyNamesDrift 钉住「口径变更任务失败」并逐项点名。
func TestVerifyNamesDrift(t *testing.T) {
	base := testCaliber()
	lock, err := Lock(base)
	if err != nil {
		t.Fatalf("Lock: %v", err)
	}
	if err := lock.Verify(base); err != nil {
		t.Fatalf("同口径应放行：%v", err)
	}

	cases := []struct {
		name   string
		mutate func(*Caliber)
		want   []string
	}{
		{"改时间窗", func(c *Caliber) { c.RunSpec.End = c.RunSpec.End.AddDate(0, 0, 20) }, []string{"时间窗", "2023-12-29"}},
		{"改标的池", func(c *Caliber) {
			c.RunSpec.StockPool = append(append([]string{}, c.RunSpec.StockPool...), "600519.SH")
		}, []string{"标的池", "600519.SH"}},
		{"改指数口径", func(c *Caliber) { c.RunSpec.IndexCode = "000905.SH" }, []string{"标的池"}},
		{"改费率", func(c *Caliber) {
			c.RunSpec.Fees = map[string]float64{"commission": 0.0005, "stamp_tax": 0.001, "transfer_fee": 0.00001}
		}, []string{"成本", "commission"}},
		{"改滑点", func(c *Caliber) { c.RunSpec.Slippage = 0.002 }, []string{"成本"}},
		{"改撮合时点", func(c *Caliber) { c.RunSpec.FillTiming = engine.FillTiming("next_close") }, []string{"撮合"}},
		{"改交收", func(c *Caliber) { c.RunSpec.TPlus = "t+0" }, []string{"撮合"}},
		{"改最小单位", func(c *Caliber) { c.RunSpec.LotSize = 200 }, []string{"撮合"}},
		{"换手从已接入变未接入", func(c *Caliber) { c.Turnover = NotAttachedTurnover() }, []string{"换手上限", "未接入"}},
		{"改换手上限", func(c *Caliber) { c.Turnover = AttachedTurnover(0.5) }, []string{"换手上限", "0.3", "0.5"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := base
			tc.mutate(&c)
			err := lock.Verify(c)
			if err == nil {
				t.Fatal("应当报口径漂移")
			}
			for _, w := range tc.want {
				if !contains(err.Error(), w) {
					t.Fatalf("错误未点名 %q：%v", w, err)
				}
			}
		})
	}
}

// TestVerifyRejectsTamperedLock 钉住「锁档被改写」必须先于逐项比对被发现。
func TestVerifyRejectsTamperedLock(t *testing.T) {
	lock, err := Lock(testCaliber())
	if err != nil {
		t.Fatalf("Lock: %v", err)
	}
	tampered := lock
	tampered.Turnover = NotAttachedTurnover() // 只改内容，不改 Hash
	err = tampered.Verify(testCaliber())
	if err == nil || !contains(err.Error(), "锁档后被改写") {
		t.Fatalf("改内容的锁档应报「锁档后被改写」，得到 %v", err)
	}

	empty := Spec{}
	if err := empty.Verify(testCaliber()); err == nil || !contains(err.Error(), "为空") {
		t.Fatalf("空锁档应拒绝，得到 %v", err)
	}
}

// TestSpecJSONRoundTrip 钉住落盘往返：状态与上限都要能原样读回。
func TestSpecJSONRoundTrip(t *testing.T) {
	c := testCaliber()
	c.Turnover = NotAttachedTurnover()
	lock, err := Lock(c)
	if err != nil {
		t.Fatalf("Lock: %v", err)
	}
	raw, err := json.Marshal(lock)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var back Spec
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if back.Hash != lock.Hash || back.Turnover.State != TurnoverNotAttached || back.Turnover.Cap != nil {
		t.Fatalf("往返后变了：%+v", back)
	}
	if err := back.Verify(c); err != nil {
		t.Fatalf("往返后应仍可校验：%v", err)
	}

	attached, err := Lock(testCaliber())
	if err != nil {
		t.Fatalf("Lock attached: %v", err)
	}
	raw, err = json.Marshal(attached)
	if err != nil {
		t.Fatalf("marshal attached: %v", err)
	}
	var backAttached Spec
	if err := json.Unmarshal(raw, &backAttached); err != nil {
		t.Fatalf("unmarshal attached: %v", err)
	}
	if backAttached.Turnover.Cap == nil || *backAttached.Turnover.Cap != 0.30 {
		t.Fatalf("已接入的上限往返后丢了：%+v", backAttached.Turnover)
	}
}

// TestHashFrameText 把编码文本本身逐字钉住。
//
// 只断言「两个口径的 hash 不同」抓不住「未接入被折成 0」——两者仍然不同。
// 所以这里独立写出期望帧（不经被测算的实现），再比 sha256：任何渲染改动都会红。
func TestHashFrameText(t *testing.T) {
	attached, err := Lock(testCaliber())
	if err != nil {
		t.Fatalf("Lock attached: %v", err)
	}
	wantAttached := "window:2021-01-04~2023-12-29;" +
		"universe:index=000300.SH;pool=000001.SZ,600000.SH;" +
		"cost:model=linear;slippage=0.0005;fees={commission=0.00025,stamp_tax=0.001,transfer_fee=1e-05};" +
		"matching:fill_timing=next_open;price_limit=ashare_10pct;t_plus=t+1;lot=100;" +
		"turnover:0.3;"
	if got := sha256Hex(wantAttached); got != attached.Hash {
		t.Fatalf("已接入帧文本不一致：期望帧 sha256 = %s，实际 Hash = %s", got, attached.Hash)
	}

	c := testCaliber()
	c.Turnover = NotAttachedTurnover()
	notAttached, err := Lock(c)
	if err != nil {
		t.Fatalf("Lock not_attached: %v", err)
	}
	wantNotAttached := "window:2021-01-04~2023-12-29;" +
		"universe:index=000300.SH;pool=000001.SZ,600000.SH;" +
		"cost:model=linear;slippage=0.0005;fees={commission=0.00025,stamp_tax=0.001,transfer_fee=1e-05};" +
		"matching:fill_timing=next_open;price_limit=ashare_10pct;t_plus=t+1;lot=100;" +
		"turnover:未接入;"
	if got := sha256Hex(wantNotAttached); got != notAttached.Hash {
		t.Fatalf("未接入帧文本不一致：期望帧 sha256 = %s，实际 Hash = %s —— 未接入被折成了别的值？", got, notAttached.Hash)
	}
	// 钉住「未接入」不是 0 帧：0 会被判非法、根本锁不出来，但渲染层仍不得等价。
	if sha256Hex(wantNotAttached) == sha256Hex(strings.Replace(wantNotAttached, "turnover:未接入;", "turnover:0;", 1)) {
		t.Fatal("未接入帧与 0 帧撞了")
	}
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func contains(haystack, needle string) bool { return strings.Contains(haystack, needle) }
