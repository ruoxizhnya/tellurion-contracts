package contracts

// QT-03 · 可复现留痕体系：三份 hash 的**唯一定义**。
//
// 立单理由（p0-round2-review N6/N7）：
//   - `run_spec_hash` 全设计集只被引用、从未定义 —— 参数只是 run 输入的一小部分，
//     只哈希参数等于没哈希。
//   - `dataset_snapshot_hash` 有两处不一致的定义（数据服务文档 4 项 vs adr-029
//     要求含 Axis），实现者会随机挑一个。
//   - `version_hash` 不含 toolchain，而 `strategy_ref@hash` 的 `@` 却指向它 ——
//     「锁定版本」锁不住字节码。
//
// 本文件把三者一次定死，并**成为唯一正文**：其余文档改为引用这里。
// 落库位置见文件末的说明（前提被证伪，另立单）。

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

// sha256Hex 是留痕 hash 的统一摘要函数（域标签与帧结构在 Canonical 里，摘要在这里）。
func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// ─── artifact_hash：执行真相 ────────────────────────────────────

// ArtifactHash 返回 wasm / 插件字节码的 sha256（hex）。
//
// 刻意**不加域标签**：这一份要能被编译服务、缓存层、外部工具各自独立算出来并
// 逐字节相同（内容寻址）。域标签是给「我们自己的语义 hash」用的，字节码不是。
//
// N7 裁决：**执行与结果一律以 artifact_hash 为真相**；version_hash 降级为
// 「源码版本的人读标签」，两者是 1:N（同一份源码、两套工具链 → 两个 artifact_hash）。
func ArtifactHash(bytes []byte) string {
	return sha256Hex(bytes)
}

// ─── version_hash：源码版本的人读标签 ──────────────────────────

// StrategyVersionInput 是 version_hash 的**全部**决定性输入（QT-22 冻结的六项）。
//
// 集合已裁死，不许就地加项：
//   - `strategy_id`：内容寻址的第一维，改 id = 新资产。
//   - `carrier`：wasm / so / builtin 决定装载路径，换载体语义必变。
//   - `abi_version`：host ABI 是执行语义的一部分（on_bar/1 vs /2）。
//   - `scope`：同源码 market / symbol 行为不同。
//   - `entry`：入口函数名换 = 不同字节语义。
//   - `source`：源码本体；ArtifactHash 只覆盖编译产物，源码版本身份靠它。
//
// 刻意**不含** `capability`：它只参与市场路由，不改变源码语义；给同一份源码补一个
// 能力声明不该变成新版本（否则产物字节没变却要重新 promote —— 错误方向）。
// 也**不含** `params_defaults`：资产服务今天没有这个字段（零生产者），把空对象
// 塞进 v1 只会让所有调用方传同一个空值；要加必须升 `v2` 域标签并走双标签过渡。
//
// ⚠️ 本类型与 `tellurion-strategy:internal/asset/hash.go` 的 `VersionInput`
// **逐字段、逐顺序一致**（`Carrier` 在那边是命名类型，这里用其底层 string 承载；
// 值域由资产服务校验），两个仓必须算出同一个 hex（对拍腿在
// provenance_vector_test.go 的 TestStrategyVersionInput_MatchesStrategyRepoEncoding
// 与固定向量）。
type StrategyVersionInput struct {
	StrategyID string
	Carrier    string // "wasm" / "so" / "builtin" / "dsl" / "external"
	ABIVersion string // "on_bar/1" / "on_bar/2"
	Scope      StrategyScope
	Entry      string
	Source     string
}

// Hash 产出 version_hash。
//
// 全字段是字符串，编码不可能失败；仍返回 error 是为了与 RunSpecInput.Hash 同一
// 调用形状，避免调用点各自写两套判错逻辑。
func (in StrategyVersionInput) Hash() (string, error) {
	c := NewCanonical(DomainStrategyVersionHash)
	c.Str("strategy_id", in.StrategyID)
	c.Str("carrier", in.Carrier)
	c.Str("abi_version", in.ABIVersion)
	c.Str("scope", string(in.Scope))
	c.Str("entry", in.Entry)
	c.Str("source", in.Source)
	return c.Hex()
}

// MustHash 是给「输入已由上层校验过」的调用点用的便捷出口。
func (in StrategyVersionInput) MustHash() string {
	hex, err := in.Hash()
	if err != nil {
		panic(fmt.Sprintf("contracts: strategy_version_hash: %v", err))
	}
	return hex
}

// ─── 分量 hash：universe / calendar / 复权锚点 ──────────────────

// UniverseHash 是票池**集合**的指纹（排序 + 去重后编码）。
//
// 集合语义：`["A","B"]` 与 `["B","A"]` 同一个 hash。反过来 calendar 是序列语义，
// 见 CalendarHash —— 这两个函数一个是 set 一个是 list，区别是刻意的，别互换。
func UniverseHash(symbols []string) string {
	c := NewCanonical(DomainUniverseHash)
	c.SymbolSet("symbols", symbols)
	return c.MustHex()
}

// CalendarHash 是交易日轴（Axis）的指纹，**保序**。
//
// 为什么 Axis 必须进 dataset_snapshot_hash（§7.1 / B1）：日历变了（供应商换了、
// 补了节假日）而 OHLCV 一个都没变时，T 的推进序列会变、结果会变。不把它纳入
// hash，就永远解释不了「同 hash 不同结果」。
//
// 保序不排序：`[d1,d2]` 与 `[d2,d1]` 是两条不同的轴。
func CalendarHash(days []time.Time) string {
	c := NewCanonical(DomainCalendarHash)
	encoded := make([]string, len(days))
	for i, d := range days {
		if d.IsZero() {
			encoded[i] = ""
			continue
		}
		encoded[i] = d.UTC().Format("2006-01-02")
	}
	c.Sequence("days", encoded)
	return c.MustHex()
}

// AdjustmentAnchorDigestsHash 是复权锚点 digest 集合的指纹（A11：按
// (symbol, start_date) 排序后的集合）。
//
// 为什么它是 run_spec_hash 的分量而不是 dataset 的分量：锚点快照是**这个 run
// 区间**冻结出来的（首写者胜、PK (symbol,start_date)），换一个区间就换一组锚点。
// A11 已经证明它能让 run 失败 —— 能让结果不同的东西必须能进 hash。
func AdjustmentAnchorDigestsHash(digests []string) string {
	c := NewCanonical(DomainAnchorDigestsHash)
	c.SymbolSet("digests", digests)
	return c.MustHex()
}

// ─── dataset_snapshot_hash：唯一正文 ───────────────────────────

// DatasetSnapshotInput 是一次数据快照的身份分量（N6-2 冻结的六项）。
//
// ⚠️ 本类型是 `dataset_snapshot_hash` 的**唯一定义处**。
// `data-service-contract-and-ownership.md` §2.1 那份四项定义（票池+窗口+频率+
// 数据版本）缺 `calendar_hash` 与 `adjustment_basis`，已在文档侧改为引用这里。
// 缺 calendar 的那一份会导致「日历补一个节假日 → 同 hash 不同结果」，正是
// A4/B1 反复要防的事。
type DatasetSnapshotInput struct {
	Universe        []string    // 票池集合（内部折成 universe_hash）
	Window          DateRange   // 请求区间
	Frequency       string      // "1d" / "1m" / …
	DataVersion     string      // 数据版本（供应商批次 / 表水位）
	Calendar        []time.Time // Axis：交易日轴（保序）
	AdjustmentBasis string      // 复权口径 + 基准锚点摘要（qfq/hfq/none + 锚点）
}

// DateRange 是一个闭区间日期对（UTC 日历日参与编码）。
type DateRange struct {
	Start time.Time
	End   time.Time
}

// Hash 产出 dataset_snapshot_hash。
func (in DatasetSnapshotInput) Hash() string {
	c := NewCanonical(DomainDatasetSnapshotHash)
	c.Str("universe_hash", UniverseHash(in.Universe))
	c.Time("window_start", in.Window.Start)
	c.Time("window_end", in.Window.End)
	c.Str("frequency", in.Frequency)
	c.Str("data_version", in.DataVersion)
	c.Str("calendar_hash", CalendarHash(in.Calendar))
	c.Str("adjustment_basis", in.AdjustmentBasis)
	return c.MustHex()
}

// ─── run_spec_hash：结果的一等身份 ────────────────────────────

// RunSpecInput 是一次回测的**全部决定性输入**（N6-1 冻结的 canonical 集合）。
//
// 写这个结构体的规矩：
//   - 影响结果的输入**必须**是这里的字段。加一个不影响 hash 的输入字段 = 造出
//     「同 hash 不同结果」，那是本体系唯一要防的失败模式。
//   - 字段的**编码顺序**在 Hash() 里逐行写死，与本结构的字段声明顺序无关；
//     想调整顺序等于让所有历史 hash 失效，必须升域标签（v1 → v2）。
//   - 空串/零值是**合法输入**（例如 builtin 载体没有 artifact_hash、批式策略没有
//     seed），Hash() 不判必填 —— 必填性由各契约自己管（如 QT-02 的
//     ErrFillTimingMissing）。哈希函数保持全函数，才能被任何调用点安全使用。
type RunSpecInput struct {
	// 区间与资金
	Start          time.Time
	End            time.Time
	InitialCapital float64
	RiskFreeRate   float64

	// 策略身份（N7：artifact_hash 是执行真相，version_hash 是人读标签）
	StrategyArtifactHash    string
	StrategyVersionHash     string
	StrategyParamsEffective map[string]any // 定义默认 ⊕ run 覆写后的**生效值**（A3）

	// StrategyManifestHash 是策略声明（required_features / 参数 schema / 数据依赖）
	// 的指纹（V-29.P4）。
	//
	// **空值不参与编码**：不带声明的是 V-29 之前的历史请求，它们的 run_spec_hash
	// 必须逐字节不变（ADR-047 D2「不改 run_spec_hash 口径」）。带了声明的新请求
	// 才会多出一帧，因此「同参不同声明」不会被误判为同一次运行。
	StrategyManifestHash string

	// 票池（B4：RunUniverse 是 run 级稳定超集，当日可交易性不进 hash）
	StockPool []string
	IndexCode string
	Universe  []string

	// 频率与成交口径
	Frequency string
	// FillTiming 是 QT-02 冻结的成交时点口径。底型 string ⇒ canonical 字节编码
	// 与它还是裸 string 时逐字节相同（黄金向量在 provenance_vector_test.go 钉住
	// 这一条：换成命名类型不该让任何历史 hash 变化）。
	FillTiming FillTiming

	// 内核与引擎版本（N6-5：结果必须记**实际执行核**，路由改写也要记）
	Kernel        string
	EngineVersion string

	// 成本与交易规则（今天完全不在任何 hash 里，却直接决定净值）
	Fees           map[string]float64 // 费率项名 → 费率（stamp_tax / commission / transfer_fee …）
	Slippage       float64
	CostModel      string
	LotSize        int64
	TPlus          string // "t+1" / "t+0"
	PriceLimitRule string // 涨跌停口径名（档位数值本身在 Fees/规则里，不重复登记）

	// 其它 hash 分量（各自有唯一正文）
	RiskRulesHash       string
	DatasetSnapshotHash string

	// 复权锚点集合（A11）
	AdjustmentAnchorDigests []string

	// 随机源（N6-4：默认 0 且必须显式）
	Seed int64

	// RiskCooldownIdentity 是**本次 run 实际生效的**冷静期触发判据身份
	// （V-35.P6）：判据版本、冷却窗口、亏损统计窗口、阈值 bps、权益口径折成
	// 一条规范串，由 core 的 `risk.CooldownTriggerPolicy.Identity()` 产出。
	//
	// 为什么它必须在这里而不是在结果面：判据决定「止损后该不该冷却」，而冷却
	// 发生在**日循环之内**。只把它记进结果表，就是「跑完才知道按什么跑」——
	// 同一个 run_spec_hash 下可以有两种判据，正是本体系唯一要防的失败模式。
	// 进 run_spec_hash ⇒ 参数不同的两次运行从**提交那一刻**就是两次运行。
	//
	// **空值不参与编码**：没接判据的 run（V-35.P1 之前的路径 / 单测夹具）历史
	// hash 必须逐字节不变；只有真的接了判据的 run 才多一帧。
	RiskCooldownIdentity string
}

// Hash 产出 run_spec_hash。
//
// 不可编码的参数值（如 map 里塞了 struct）会返回错误而不是「跳过那个字段」：
// 跳过的字段改了也不变 hash，那就是一份会撒谎的留痕。
func (in RunSpecInput) Hash() (string, error) {
	c := NewCanonical(DomainRunSpecHash)
	c.Time("start", in.Start)
	c.Time("end", in.End)
	c.Float("initial_capital", in.InitialCapital)
	c.Float("risk_free_rate", in.RiskFreeRate)

	c.Str("strategy_artifact_hash", in.StrategyArtifactHash)
	c.Str("strategy_version_hash", in.StrategyVersionHash)
	c.Value("strategy_params_effective", in.StrategyParamsEffective)
	// V-29.P4：声明指纹只在**声明存在**时入编码。空值不写帧 —— 否则每一个
	// 历史 run_spec_hash 都会变，ADR-047 D2 的「不改口径」被破坏。
	if in.StrategyManifestHash != "" {
		c.Str("strategy_manifest_hash", in.StrategyManifestHash)
	}

	c.SymbolSet("stock_pool", in.StockPool)
	c.Str("index_code", in.IndexCode)
	c.Str("universe_hash", UniverseHash(in.Universe))

	c.Str("frequency", in.Frequency)
	c.Str("fill_timing", string(in.FillTiming))

	c.Str("kernel", in.Kernel)
	c.Str("engine_version", in.EngineVersion)

	c.Value("fees", in.Fees)
	c.Float("slippage", in.Slippage)
	c.Str("cost_model", in.CostModel)
	c.Int("lot_size", in.LotSize)
	c.Str("t_plus", in.TPlus)
	c.Str("price_limit_rule", in.PriceLimitRule)

	c.Str("risk_rules_hash", in.RiskRulesHash)
	c.Str("dataset_snapshot_hash", in.DatasetSnapshotHash)

	c.SymbolSet("adjustment_anchor_digests", in.AdjustmentAnchorDigests)
	c.Int("seed", in.Seed)
	// V-35.P6：冷静期判据身份只在**接了判据**时写帧。空值不写 —— 否则每一个
	// 历史 run_spec_hash 都会变，黄金向量（provenance_vector_test.go）立刻红。
	if in.RiskCooldownIdentity != "" {
		c.Str("risk_cooldown_identity", in.RiskCooldownIdentity)
	}

	return c.Hex()
}

// MustHash 是给「输入已被上层校验过」的调用点用的便捷出口。
func (in RunSpecInput) MustHash() string {
	hex, err := in.Hash()
	if err != nil {
		panic(fmt.Sprintf("contracts: run_spec_hash: %v", err))
	}
	return hex
}

// ParamsHash 是「生效参数」的独立指纹（QT-63 的 params_hash 列）。
//
// 与 RunSpecInput.Hash 里那一项是**同一个编码、不同域标签**：域分开是为了让
// 「同一组参数跑过哪些区间/票池」这类查询可以只按参数比对，而不会被整份
// run_spec_hash 的其它分量带偏。nil map 与空 map 是同一个身份（「没有声明
// 任何参数」），因为它们在本函数的类型下指同一件事 —— 不会因为调用方写
// `var m map[string]any` 还是 `map[string]any{}` 就得到两个 hash。
func ParamsHash(effective map[string]any) (string, error) {
	c := NewCanonical(DomainParamsHash)
	c.Value("strategy_params_effective", effective)
	return c.Hex()
}

// ─── strategy_ref 三形态（N7-3）──────────────────────────────

// StrategyRef 是一次运行引用的解析结果。
//
// 三种形态（asset-api §1.1/§3.3 + D25 + N7-3 写死的语义）：
//
//	形式                 语义                                   可复现性
//	id@artifact_hash    直接锁定字节码（CI / K15 / 台账推荐）      强
//	id@version_hash     解析到该源码版本当前 promote 的 artifact，  中（依赖 promote 不变）
//	                     并把实际 artifact_hash 回写进结果
//	id                  latest：提交边界解析 → 固化为 artifact_hash  强（提交后）
type StrategyRef struct {
	ID   string
	Hash string // 64 位 hex；空 = latest 语法糖
}

// IsLatest 报告这是不是不带 hash 的 latest 引用。
func (r StrategyRef) IsLatest() bool { return r.Hash == "" }

// String 还原成线上形态（与 ParseStrategyRef 互为逆运算）。
func (r StrategyRef) String() string {
	if r.IsLatest() {
		return r.ID
	}
	return r.ID + StrategyRefSeparator + r.Hash
}

// StrategyRefSeparator 是 id 与 hash 之间的分隔符。
const StrategyRefSeparator = "@"

// ErrStrategyRefMalformed 是引用串形状不对（空 id、多 @、hash 非 64 hex）。
var ErrStrategyRefMalformed = fmt.Errorf("provenance: malformed strategy_ref")

// ParseStrategyRef 解析 `id` / `id@hash`。
//
// ⚠️ **形态不可自证**：artifact_hash 与 version_hash 都是 sha256 的 64 位 hex，
// 光看字符串无法区分。谁是谁由 resolve 侧的查表决定（先查 artifact 行，查不到再
// 当 version_hash 解析到当前 promote 的 artifact）。⇒ 结果必须**同时记两个 hash**
// （`{strategy_ref_input, version_hash, artifact_hash}`，N7-5），否则「当初用的
// 是哪个引用」这个问题无法回答。这条限制在代码里留了测试钉住（TestStrategyRef_HashKindIsUndecidable）。
func ParseStrategyRef(raw string) (StrategyRef, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return StrategyRef{}, fmt.Errorf("%w: empty", ErrStrategyRefMalformed)
	}
	id, hash, hasSep := strings.Cut(trimmed, StrategyRefSeparator)
	if id == "" {
		return StrategyRef{}, fmt.Errorf("%w: %q has an empty strategy id", ErrStrategyRefMalformed, raw)
	}
	if !hasSep {
		return StrategyRef{ID: id}, nil
	}
	if strings.Contains(hash, StrategyRefSeparator) {
		return StrategyRef{}, fmt.Errorf("%w: %q has more than one %q", ErrStrategyRefMalformed, raw, StrategyRefSeparator)
	}
	if len(hash) != artifactHexLen {
		return StrategyRef{}, fmt.Errorf("%w: %q hash is %d chars, want %d hex",
			ErrStrategyRefMalformed, raw, len(hash), artifactHexLen)
	}
	if _, err := hex.DecodeString(hash); err != nil || strings.ContainsAny(hash, "ABCDEF") {
		// 严格小写：hash 的**字节**才是身份，容许大写就会有两个字符串指向同一个
		// hash、又各自被当成不同引用存进台账（N7-5 要回答的正是「当初用的哪个引用」）。
		return StrategyRef{}, fmt.Errorf("%w: %q hash is not lowercase hex", ErrStrategyRefMalformed, raw)
	}
	return StrategyRef{ID: id, Hash: hash}, nil
}

// artifactHexLen 是 sha256 的 hex 长度。
const artifactHexLen = 64
