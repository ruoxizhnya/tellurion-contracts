# tasks-archive-2026-12 — 已完成任务（2026-12）

> 归档规则见 [`README.md`](README.md)：完成即归档，活跃层（[`../TASKS.md`](../TASKS.md)）只留未完成项。
> 本文件按月份合并（2026-11 起的约定），**不参与**任何 CI 校验。

## 检索索引

| ID | 标题 | 收口日期 | commit | 证据 |
|---|---|---|---|---|
| `CONTRACTS-V2-V43-EVIDENCE-PACK` | V2 晋级证据的两类载荷 + 证据包三态（新增 `evidence/` 包，随 MINOR `v0.18.0`） | 2026-12-01 | 本条施工 commit + 台账 commit | 本文件同节「判据」「下游」 |
| `CONTRACTS-REQ-02 / AD-1…AD-11 裁决` | 「没填 ≠ 填了零」逐条落地（17 字段改三态 + AD-10 fail-closed，随 MINOR `v0.17.0`） | 2026-12-01 | 本条施工 commit + 台账 commit | 本文件同节「判据」「破坏验证」「下游」 |
| `CONTRACTS-REQ-02` | 「可缺失」数值/时间字段不得用值类型 + 登记式守卫（随 MINOR `v0.16.0`） | 2026-12-01 | `637e86b` + 台账 commit | 本文件同节「判据」「破坏验证」 |
| `CONTRACTS-REQ-01` | wire 结构体显式 json tag + 守卫（随 MINOR `v0.15.0`） | 2026-12-01 | `b69a08d` + 台账 commit | 本文件同节「判据」「破坏验证」 |
| `CONTRACTS-V2-V40-SLIPPAGE-DEFAULT-SINGLE-TRUTH` | 滑点默认单一化（paper 与引擎同取 0.001，随 MINOR `v0.14.0`） | 2026-12-01 | `eea84ad` + 台账 commit | 本文件同节「施工记录」 |
| `VR-29` | v0.13.0 契约缺口补丁（熔断阈值 / 名单 hash 下沉 / 切窗参数 tag） | 2026-12-01 | `9b9f687` / `ea01b65` / `ec5b37d` + 发版账 commit | 本文件同节「施工记录」 |

---

## ✅ CONTRACTS-V2-V43-EVIDENCE-PACK ｜ V2 晋级证据的两类载荷 + 证据包三态（随 MINOR `v0.18.0`）

- **背景与依据**：`tellurion-orchestration:docs/adr/0007-evidence-assembly-ownership.md`
  （用户裁决 B：证据组装归 orchestration，core 只消费）。该 ADR 把「analytics 与 orch 各定义
  一份载荷」列为 B2 的**前置检查** —— 不收口就等于把两套口径搬进一个端点。
- **落点**：`evidence/payload.go`（`ShadowComparisonPayload` / `OOSPayload` + `Validate(runID)`）、
  `evidence/pack.go`（`Status` / `Class` / `PackItem` / `Pack` + `Validate`）、
  `conformance/wire_tags_test.go`（4 个 wire 根 + 包审计）、
  `conformance/wire_presence_test.go`（7 个必填数值字段）、`docs/API.md` §4、`docs/api-surface.txt`。
- **判据**：`go test ./evidence`（逐字段拒绝 + 三态互斥 + 空包/重复类/词表外）与
  `go test ./conformance -run TestWire` 绿；四道护栏绿；导出面 588 → 609、
  `api-surface.txt` +21 行、canonical hash 与既有向量零改动。
- **下游**：`tellurion-orchestration`（入账校验 + 证据包读面）与 `tellurion-analytics`
  （`BuildComparisonEvidence` 返回本包类型）同批切 `v0.18.0`；core 归 B3。
- **代价（如实登记）**：`OOSPayload` today 只有 orchestration 一个使用方，按本仓「≥2 仓」
  门槛属提前入册 —— 理由是三态读面把它的坐标经 `PackItem` 交给 core（B3），且它与
  `shadow_comparison` 同属一份「结论证据」口径，拆开会让两份校验再次分家。

## ✅ VR-29 ｜ v0.13.0 契约缺口补丁（三笔，随 MINOR `v0.13.0` 发出）

- **背景与依据**：
  1. `E-V36-1` 的 contracts 腿要求 `go test ./risk -run TestCircuitParams`，但该用例不存在
     —— 熔断阈值无契约形状（I-V36.P2 要求承载在 `parameter_bounds` 内，**不新增第四族**；
     ADR-046 D5）。core 的 `pkg/risk/breaker.go` 与裁剪器版本审计（I-V33.P3/P4）都在等它。
  2. 名单内容 `list_version_hash` 的规范化只有 core 一侧实现
     （`tellurion:pkg/risk/blacklist.go` 的 `DomainBlacklistListHash` + `BlacklistList.Hash()`），
     risk 侧只校验 64 位小写 hex 格式 ⇒ 两支产出/校验方只要时区表示、条目顺序或字段序差一点，
     哈希就静默对不上，而两边各自的用例都会绿（V-31.P2 / ADR-046 D4）。
  3. `domain.WalkForwardParams` 四个字段没有 json tag ⇒ 线上 snake_case 的
     `walk_forward_params` 被 `encoding/json` **整段静默丢弃**并按 250/60/60 跑
     （`DisallowUnknownFields` 也挡不住：它只拒结构体里完全没有的键）。core 侧曾用显式
     DTO（`cmd/analysis/handlers_walkforward.go`）绕开，契约本身该修。
- **落点**：`risk/parameter_bounds.go`（+`_test.go`）、`risk/snapshot.go`（注释）、
  新建 `risk/blacklist.go`（+`_test.go`）、`domain/backtest.go`、`domain/walkforward_json_test.go`；
  登记面 `docs/API.md` §4/§5.6、`docs/api-schema.md` §3.3、`docs/api-surface.txt`。
- **判据**（2026-12-01 本机实测）：
  - `go test ./risk -run TestCircuitParams -v` → PASS（旧快照缺省 / 齐备 / 部分 / `null` /
    非法值 / 进 hash 六个子用例）；
  - `go test ./risk -run TestBlacklist -v` → PASS（黄金向量 `c25143ab…`、
    换序 / 换时区 / 换源 JSON 键序同 hash、改一位必变、畸形九例拒收）；
  - `go test ./domain -run TestWalkForwardParams -v` → PASS；
  - 四条守卫：`check_api_surface` 583/583、`check_surface_freeze` 572 = 572、
    `check_contract_shape` 0、`check_release_matrix` 0；
  - **旧向量零改动**：`TestGoldenVector_SnapshotHash` 的 `14ecab86…`、
    `TestParameterBounds` 的 `873523e7…`、`broker/wire_test.go` 13 条。
- **破坏验证**（临时 worktree，逐字节还原）：
  1. `parameter_bounds.go` 的 `*c.v <= 0` → `*c.v < 0`（允许熔断阈值写 0）⇒ `TestCircuitParams` 红；
  2. `blacklist.go` 去掉三处 `.UTC()` ⇒ 黄金向量 + 时区腿 + 源键序腿三条红；
  3. `domain/backtest.go` 删掉 `json:"test_days"` ⇒ `TestWalkForwardParams_*` 两条红。
  三处均以 `git checkout --` 逐字节还原（SHA256 与改前一致），`go test ./risk ./domain` 复绿。
- **依赖与顺序**：纯加法 + 一处 tag 修正，无编译破坏。**先升读侧再产报文**：core（`pkg/risk`
  解析 + `cmd/analysis` 读切窗参数）与 risk（`internal/rule` 解析 / 名单写入自校验）先升
  `v0.13.0`，之后才产出含熔断阈值的 `parameter_bounds` 规则与 snake_case 的 WFA 报文；
  仓序 data → agent → core，其余仓各自独立提交。
- **裁决与风险（如实留痕）**：
  - 契约**不**落熔断阈值的默认常数值：契约只保证「未登记」可判定
    （`MissingCircuitThresholds`），默认松紧属消费侧策略，写进来就是替消费方拍业务常数。
  - `ListID` 不进名单内容 hash（内容寻址对象是条目；`list_id` 由快照 params 单独钉住并比对），
    已在代码注释与 `TestBlacklistListHash_ListIDNotCovered` 里写明。
  - `WalkForwardParams` 的 marshal 键名由 `TrainDays` 形态改为 `train_days`：旧格式的
    `test_window_lock` 报文在新版本下解成 0 ⇒ `OOSLock.Verify` 的 digest 比对**报错拒跑**
    （不会静默按默认值跑）。需要保留旧锁档的部署应在升级前重签。
  - 本次不加 `conformance/cases.json` 语料：两个编码的消费方都不是「契约 / core / agent」
    三侧同测面，塞进 `cases.json` 只会给 core/agent 的加载腿加一条它们不消费的用例；
    真正的对拍腿是名单 hash 的 core 实测黄金向量与 `parameter_bounds` 旧编码向量。
- **施工记录**：`9b9f687`（domain tag）→ `ea01b65`（熔断阈值）→ `ec5b37d`（名单 hash）→
  发版账 commit（登记面 + CHANGELOG + 兼容矩阵）→ annotated tag `v0.13.0`。

---

## ✅ CONTRACTS-V2-V40-SLIPPAGE-DEFAULT-SINGLE-TRUTH ｜ 滑点默认单一化（随 MINOR `v0.14.0` 发出）

- **背景与依据**：core 的 `CORE-V2-V40-SLIPPAGE-DEFAULT-SPLIT`（P2）实测 —— contracts 的
  `fees.DefaultSlippageRate` = `0.0001`（0.01%）且是 `DefaultAShareFees` 的默认（paper / 模拟盘），
  而引擎默认（`tellurion:pkg/backtest.DefaultSlippageRate = fees.FixedSlippageRate`）= `0.001`（0.1%）：
  **同名两义**，回测与 paper 的成本假设天然差 10 倍，报告里看不出差在哪。主任选定**方案 A：单一默认**
  （方案 B 分域改名被否，理由见下）。
- **落点**：`fees/ashare.go`（常量改为派生 + 注释订正）、`fees/ashare_test.go`（新判据 + 既有值钉子同步）、
  `conformance/cases.json`（5 条期望值）、`docs/API.md`（§4 `fees/` 两行改写 + 新增 §5.9 口径表）、
  `docs/api-surface.txt`（`check_surface_freeze -update` 重生成）、`CHANGELOG.md` v0.14.0、`README.md` 兼容矩阵。
- **判据（2026-12-01 本机实测）**：
  - `TestSlippageDefault_SingleTruth`（`go test ./fees -run TestSlippageDefault_SingleTruth` → PASS）：
    一条用例同时断言 `DefaultSlippageRate == 0.001`（引擎默认**数值**；本仓不 import core，故写字面量）、
    `== FixedSlippageRate`、`DefaultAShareFees().SlippageRate` 与 `ApplyDefaults` 同值；
  - `go build ./... && go vet ./... && go test ./... -count=1` 全 0；全仓语句覆盖 **81.5%**（门 74%）、
    `fees` 包 **100.0%**；
  - 四条守卫：`check_api_surface` 583/583、`check_surface_freeze` 572 = 572、`check_contract_shape` 0、
    `check_release_matrix` 0；
  - **旧向量零改动**：`risk` 的 `14ecab86…` / `873523e7…`、`broker` 13 条 wire、`run` 的 run_spec、
    `engine` 的 provenance / version_hash 向量断言一字未改（滑点默认不进任何 hash 口径）；
  - `docs/api-surface.txt` diff = `1 / 1`：仅 `fees/DefaultSlippageRate` 一行（`0.0001` → `FixedSlippageRate`）。
- **破坏验证**（临时 worktree `%TEMP%\tw-v40-slippage` @ `eea84ad`，用完即删，共享树只留终态）：
  把 `DefaultSlippageRate` 改回字面量 `0.0001` ⇒ `TestSlippageDefault_SingleTruth` 两条断言复红
  （`= 0.000100, want 0.001000` 与 `!= FixedSlippageRate`），`conformance` 的
  `fee-defaults/defaults` / `apply-zero` / `apply-partial` 三例同红；
  `git checkout -- fees/ashare.go` 还原后 blob hash `fe4c0b3f…` 与 `HEAD:fees/ashare.go` **逐字节一致**，两条复绿。
- **裁决与风险（如实留痕）**：
  - **方案 B（`PaperSlippageRate` / `BacktestSlippageRate`）被否**：它把「两边不一样」变成合法常态；
    要不同值的调用方**显式配置**，本仓不提供第二个默认，也不加第三个。
  - **`DefaultSlippageRate` 写成派生而非字面量**（`= FixedSlippageRate`）：两者无法各自漂移；代价是
    `api-surface.txt` 那一行记表达式而非数值 —— 与既有 `engine/DefaultMinCommission = fees.DefaultMinCommission`
    同形，数值由 `FixedSlippageRate` 那行与 `TestSlippageDefault_SingleTruth` 共同钉住。
  - **行为变更（可见）**：paper / 模拟盘的成本估算滑点 0.01% → 0.1%（10 倍，成本更保守）；
    回测引擎默认不变（本来就是 0.1%）。显式配过 `SlippageRate` 的调用方不受影响。
  - **语料改动 ≠ 动黄金向量**：`fee-defaults/*`（contracts 侧三例）与 `fee-defaults-yaml/*`
    （agent 侧两例）是**默认值探针**，常量改了什么就记什么；hash 黄金向量另账、零改动。
- **下游（发版后必须做）**：
  - `tellurion`（core）：升 pin `v0.14.0`。`pkg/backtest/constants.go` 的
    `DefaultSlippageRate = fees.FixedSlippageRate` **不用改**；要改的是
    `pkg/backtest/constants_drift_test.go:41` 的 `assert.NotEqual(fees.DefaultSlippageRate, DefaultSlippageRate)`
    —— 升 pin 后它会红，语义反转成「单一口径」断言；`docs/SPEC.md`「滑点口径」表补「全系统单一默认」。
  - `tellurion-agent`：升 pin；`pkg/ai/yaml/generator.go:194` 的注释
    （「must use DefaultSlippageRate (0.0001)」）与 `pkg/ai/yaml/generator_test.go:76` 的
    `slippage_rate: 0.00010` 断言改 `0.001`；`internal/conformance` 读同一份语料自动跟随。
- **施工记录**：`eea84ad`（代码 + 语料 + 登记面 + 发版账）→ 本条台账 commit → annotated tag `v0.14.0`。

---

## ✅ CONTRACTS-REQ-01 ｜ wire 结构体必须有显式 json tag + 守卫（随 MINOR `v0.15.0` 发出）

- **来源**：`tellurion-agent:docs/requests/CONTRACTS-REQ-01-wire-json-tags.md`（对应缺陷
  `AGENT-DEFECT-WIRE-JSON-TAG`）。事故面：`domain.WalkForwardParams` 在 v0.12.0 及以前没有 json tag，
  wire 键是 `TrainDays`；core 的 snake_case DTO 把未知键静默忽略 ⇒ 四个窗口参数落零、回落 250/60/60，
  「自定义 walk-forward 窗口」从来没生效过，且无报错、无日志。
- **分级（先扫后改）**：全仓 **20** 个结构体有导出字段缺 tag。
  - 真进 wire **2**：`dataprotocol.UnifiedDataPoint`（七字段补 snake_case）、
    `domain.ContractVersion`（`major`/`minor`；经 `ContractDescriptor.Version` 闭包命中）。
  - 内部 **18** 进 `nonWireStructs` 白名单并逐条理由：canonical hash 输入 5（`RunSpecInput` /
    `DatasetSnapshotInput` / `DateRange` / `StrategyVersionInput` / `StrategyRef`）、mapstructure 配置 2
    （`TradingConfig` / `PriceLimitConfig`）、wasm abi 进程内形状 5（`HostFnContract` /
    `HostRegionDeclaration` / `StaticDataImage` / `StaticDataSegment` / `BarEmission`）、
    进程内判定/比对 3（`InvalidReason` / `KernelCaliber` / `Compatibility`）、构造输入 2
    （`FeatureKeySpec` / `MarketBarFields`）、费率计算值对象 1（`AShareFees`）。
- **落点**：`conformance/wire_tags_test.go`（新守卫，零导出符号）、`dataprotocol/dataprotocol.go`、
  `domain/version.go`、`docs/API.md`（§4 两行 + 新增 §5.10）、`docs/api-schema.md`（新增 §3.4）、
  `AGENTS.md`（CI 步骤）、`CHANGELOG.md` v0.15.0、`README.md` 兼容矩阵。
- **判据（2026-12-01 实测）**：`go test ./conformance -run TestWireStructsHaveJSONTags -v` → PASS
  （命中真实用例，非零匹配）；`go build ./... && go vet ./... && go test ./... -count=1` 全 0；
  四条守卫 583/583、572 = 572、0、0；`api-surface.txt` **零改动**（tag 不进形状指纹）；
  hash 向量（`14ecab86…` / `873523e7…` / broker 13 条 wire / run_spec / provenance）零改动、断言未动。
- **破坏验证（四条，目录副本 `%TEMP%\tw-req01`，用完即删；共享树只留终态）**：
  1. `run.ParentWindows` 加无 tag 的 `Foo int` ⇒ 红，路径
     `run.ParentSubmitRequest.WalkForward[].Windows.Foo`（证明闭包穿指针 + 切片 + 嵌套）；
  2. 在 `ParentWindows` 嵌入字段全无 tag 的 `legacyWindows` ⇒ 红（`…Windows.legacyWindows.Bar`）；
  3. `WalkForwardParams.TrainDays` 的 tag 改 `json:"TrainDays"` ⇒ 红（键名等于 Go 字段名）；
  4. 新增无人引用、字段全无 tag 的 `run.brandNewShape` ⇒ 红（既不在闭包、也不在白名单，
     钉死「新增结构体默认不受检」）。
  四处还原后复绿。
- **风险与留痕**：两处补 tag 此前无 JSON 消费方（2026-12-01 全仓 grep 无直接 `json.Marshal` 调用点），
  故无已发报文变化；若外部私仓直接 Marshal 这两类型，键名会由 Go 名变 snake_case —— CHANGELOG 记为
  「潜在破坏（非实际破坏）」。白名单不允许「历史遗留」整块豁免，过期条目被反向核对挡红。
- **下游**：无编译/行为变化，core / agent 升 pin 即可；agent 的 `AGENT-DEFECT-WIRE-JSON-TAG` 可关闭。
- **施工记录**：`b69a08d`（守卫 + 补 tag + 登记面 + 发版账）→ 本条台账 commit → annotated tag `v0.15.0`。

---

## ✅ CONTRACTS-REQ-02 ｜「可缺失」的数值/时间字段不得用值类型（随 MINOR `v0.16.0` 发出）

- **来源**：主任派单（同族缺陷 `ArrivalPrice`：未捕获写 0 → 下游拿 0 算成本）。要求先扫全仓分级，
  明确可缺失的改三态、拿不准的挂起待裁决，守卫走**登记式**而不是自动推断。
- **扫描口径**：复用 CONTRACTS-REQ-01 的 wire 根清单 + 传递闭包，枚举 `int*` / `uint*` / `float*` /
  `time.Time` 字段（指针与 `market.Optional[T]` 记为已可缺失）。路径级 250 条（含嵌套展开重复），
  去重后按「结构体.字段」裁决。
- **分级**：
  - **明确必填 123 个字段 / 37 组** → `requiredScalarFields`，每组写明「0/零值为什么合法」；
  - **明确可缺失 1 个** → `dataprotocol.UnifiedDataPoint.VisibleAt` 改 `*time.Time`
    （文档早已写「零值 = 尚未填写」，值类型让这句话在结构上不成立；未填写从此是 `null`）；
  - **拿不准 18 个字段（AD-1…AD-11）** → `pendingScalarFields`，**本单不替业务决定语义**：
    `OrderRequest.LimitPrice`、`OrderState.AvgFillPrice`、`BacktestRequest.InitialCapital`、
    `BacktestRequest.RiskFreeRate`、`WalkForwardParams.*`（4）、`ParentWindows.*`（4）、
    `Dividend.PayDate`、`Stock.MarketCap`、`BacktestResult.MaxDrawdownDate`、
    `MarketRegime.Sentiment`、`ParameterBounds.DailyTurnoverCap`、`IndexConstituent.OutDate`。
- **落点**：`conformance/wire_presence_test.go`（新守卫，零导出符号）、`dataprotocol/dataprotocol.go` +
  单测（`TestVisibleAt_MissingIsNotZeroTime`）、`docs/API.md`（§4 一行 + 新增 §5.11 含 AD 表）、
  `docs/api-schema.md`（§3.5）、`AGENTS.md`（CI 步骤）、`CHANGELOG.md` v0.16.0、`README.md` 兼容矩阵、
  `docs/api-surface.txt`（1 行形状变更，`-update` 重生成）。
- **判据（2026-12-01 实测）**：`go test ./conformance -run TestWireScalarFieldsDeclared -v` PASS；
  `go test ./dataprotocol -run TestVisibleAt -v` PASS；`go build ./... && go vet ./... && go test ./... -count=1`
  全 0；四条守卫 583/583、572 = 572、0、0；`api-surface.txt` diff = `1 / 1`（仅 `UnifiedDataPoint` 的
  `VisibleAt time.Time` → `*time.Time`）。
- **破坏验证（四条，目录副本 `%TEMP%\tw-req02`，用完即删）**：
  1. `broker.Cash` 加未登记 `Extra int` ⇒ 红（「所在结构体已登记必填清单，但本字段不在清单里」）；
  2. 登记表写一个不存在的字段 ⇒ 红（「不是 wire 闭包里的数值/时间字段，条目过期」）；
  3. 删掉 `pendingScalarFields` 的 `market.Stock.MarketCap` ⇒ 红（待裁决字段不能悄悄消失）；
  4. 加 `TempOpt *float64` 并同时登记为必填 ⇒ 红（「已改成可选表达：条目过期，必须删除」）。
  四处还原后复绿。
- **风险与留痕**：`visible_at` 的「未填写」编码由 `0001-01-01T00:00:00Z` 变 `null`；全仓无非测试调用点
  直接 Marshal 该结构体（data 仓只用 `DataType*` 常量 + 本地镜像），记为**潜在破坏**。
  `ToJSON` / `DeduplicateKey` / connector 语料 / 全部 hash 向量零改动。
  **AD-1…AD-11 挂起**：裁决后二选一（改三态 或 迁入必填登记）；AD-5（walk-forward 窗口）与
  AD-4（风险利率）会同时牵动 core 的「0 = 取默认」分支与 agent 的请求构造，必须三仓同批。
- **施工记录**：`637e86b`（守卫 + VisibleAt 改指针 + 登记面 + 发版账）→ 本条台账 commit →
  annotated tag `v0.16.0`。

---

## ✅ CONTRACTS-REQ-02 / AD-1…AD-11 裁决 ｜「没填 ≠ 填了零」（随 MINOR `v0.17.0` 发出）

- **来源**：主任对 REQ-02 挂起的 18 个待裁决字段逐条裁定。原则一句话：**「没填」与「填了零」是两件事**，
  只要两者在业务上可能不同就必须能区分；**「0 = 取默认」这种便利一律不准留**（= walk-forward 窗口失效同族）。
- **裁决与落点**：
  - 改三态 **17 个字段**：`OrderRequest.LimitPrice`（AD-1，含限价/市价交叉校验）、`OrderState.AvgFillPrice`
    （AD-2，含状态交叉校验）、`BacktestRequest.RiskFreeRate`（AD-4）、`WalkForwardParams.*` 4 个与
    `ParentWindows.*` 4 个（AD-5，nil = 默认，显式 0 ⇒ 400）、`Dividend.PayDate`（AD-6）、
    `Stock.MarketCap`（AD-7）、`BacktestResult.MaxDrawdownDate`（AD-8）、`MarketRegime.Sentiment`（AD-9）、
    `ParameterBounds.DailyTurnoverCap`（AD-10）、`IndexConstituent.OutDate`（AD-11）。
  - 保持必填 1 个字段：`BacktestRequest.InitialCapital`（AD-3）——值类型 + `Validate` 拒 `<= 0`，
    「不填就 1e6」的默认删除。
  - 新增 5 个 `Validate`：`OrderRequest` / `OrderState` / `BacktestRequest` / `WalkForwardParams` / `ParentWindows`。
- **AD-10 是 fail-closed**：`daily_turnover_cap` 缺键 / `null` = **未配置 ⇒ 拒跑**（`ErrInvalidParams`），
  不是「不限」；`0` 也不是「不限」而是非法。该口径同时写死在字段注释、`docs/API.md` §5.11、
  `docs/api-schema.md` §3.5，并有 `TestDailyTurnoverCap_FailClosed_AD10` 挡着。
- **守卫变化**：删除 `pendingScalarFields` 第三档 —— 「待裁决」不是终态。改为二选一，
  登记表 38 组 / 124 字段。
- **判据（2026-12-01 实测）**：`go build ./... && go vet ./... && go test ./... -count=1` 全 0；四条守卫
  588/588、577 = 577、0、0；`api-surface.txt` diff = `16 / 11`（5 个方法行 + 11 处字段类型）。
- **破坏验证（五条，目录副本 `%TEMP%\tw-ad17` 用完即删；副本内 `TestReleaseTagShipsCorpus` 因缺 `.git` 红，属伪影）**：
  1. AD-10 去掉 nil 分支（实现成「不限」）⇒ `TestDailyTurnoverCap_FailClosed_AD10` 红；
  2. `InitialCapital` 改 `*float64` ⇒ `TestWireScalarFieldsDeclared` 红（「已改成可选表达：条目过期」）；
  3. `broker.Cash` 加未登记 `ExtraZero int` ⇒ 红（「本字段不在清单里」）；
  4. 登记表 `Available` 写成 `Availble` ⇒ 红（「不是 wire 闭包里的数值/时间字段」）；
  5. 把已可选的 `LimitPrice` 登记进必填 ⇒ 红（「已改成可选表达」）。五处还原后复绿。
- **下游**：`AD-4` / `AD-5` 必须 **core + agent 同批**（报文同一份）。逐仓文件清单见 `CHANGELOG.md` v0.17.0「下游」段。

