---
status: active
last-verified: 2026-12-08
verified-by: CONTRACTS-V3-M4-MODEL-SHAPES（2026-12-08：**V3 M4 T1 —— 新增 `model/` 可选模型与 challenger 纯形状包**（纯加法，导出面 963 → 1008（+45））：`ModelArtifactRef` / `CalibrationRecord` / `ServingConfig` / `ModelEvaluation` / `FallbackPolicy` + `Validate` 与各自的 `Compute*` 派生身份、`OOSMetric` / `Extension`、四个词表（`Family` 5 值 / `CalibrationMethod` 3 值 / `Verdict` 4 值 / 回退动作三选一）、五个严格 `Parse*` + 两个哨兵；五条域标签（artifact / calibration / serving / evaluation / fallback）；`extension` / `params` / `oos_metrics` 排副本升序；`format` 拒 `plugin`、`unavailable` 不带数值、`passed` 必带扣费后增量、`inconclusive` 必带 reason；**不做训练 / 推理 / 评估 / 回退执行**——存储归 strategy、预注册归 orchestration、报告归 analytics、基线与推理宿主归 core）；此前：CONTRACTS-V3-M3-LIFECYCLE-SHAPES（2026-12-08：**V3 M3 T11 —— 新增 `lifecycle/` 退役生命周期纯形状包**（纯加法，导出面 925 → 963（+38））：`State` 八值 + `IsValid` / `IsTerminal`、`AllowedTransitions` / `IsAllowedTransition`（§8.3 的 18 条边冻结）、`Transition` + `Validate` / `ComputeHash`、`Trigger` + `Validate` / `ComputeHash`、`TriggerKind` 八类 + `TriggerStatus` 三值（各带 `IsValid`）、严格 `ParseTransition` / `ParseTrigger` + 两个哨兵；两条域标签（`transition` / `trigger`）；`evidence_refs` 排副本升序；`Trigger` 形状上无 `to`（带 `to` ⇒ `ErrUnknownField`）；**不做状态机执行 / 不持状态 / 不读时钟**——当前态与历史归 strategy T12、八类可观测源归 orchestration T13）；此前：CONTRACTS-V3-M3-MONITOR-SHAPES（2026-12-08：**V3 M3 T7 —— 新增 `monitor/` 五维实际 vs 预期纯形状包**（纯加法，导出面 899 → 925（+26））：`ActualVsExpected` / `Dimension` / `MetricPair` + `Validate` / `ComputeSnapshotID` / `ComputeContentHash`、三个词表（`Coverage` 3 值 / `DimensionStatus` 3 值 / `ToleranceStatus` 3 值）、严格 `ParseActualVsExpected` + 两个哨兵；两条域标签（`actual_expected_id` 32 hex / `actual_expected` 64 hex，同源 body）；`conformance` 登记三个 wire 根 + 审计包；**不算指标 / 不读库 / 不读时钟**——归 core T8 与 analytics T9）；此前：CONTRACTS-V3-M3-DUALRUN-SHAPES（2026-12-08，`v0.29.0`：**V3 M3 T1a —— 新增 `dualrun/` 双跑纯形状包**（纯加法，导出面 **848 → 899（+51）**）：`Spec` + `Validate` / `ComputeSpecHash`、`Tolerance` + `ToleranceItem` + `Validate` / `ComputeContentHash`、`DailyRecord` + `ChainDay` + `DiffConclusion` + `Validate` / `ComputeHash`、`AuthoritySwitch` + `Validate` / `ComputeSwitchHash`、四个词表（`Dimension` 5 值 / `ChainStatus` 3 值 / `Conclusion` 4 值 / `Attribution` 4 值）、四个严格 `Parse*` + 两个哨兵；四条域标签（spec / tolerance / daily / authority_switch）；`conformance` 登记四 wire 根 + 三处必填数值登记；**不做状态机 / 调度 / I/O**——归 orchestration T2 / core T3）；此前：CONTRACTS-V3-M2-T1b（2026-12-07，`v0.28.0`：**V3 M2 T1b —— 复核声明 / 前瞻 Paper / 冠军冻结节三个纯形状包**（纯加法，导出面 **804 → 848（+44）**）：新包 `review/`（`Chain` 2 值 + `Role` 2 值 + `Decision` 4 值 + `Attestation` + `Validate` / `ComputeReviewID` + 包级 `ComputeReviewID`；`review_id` 32 hex，字母序字段序，**不做角色分离判定**——那是 T3/T4 职责）；新包 `forwardpaper/`（`State` 5 值 + `StopKind` 6 值 + `StopCondition` + `Validate`、`Spec` + `Validate` / `ComputeSpecHash`、`RunRecord` + `Validate`；`spec_hash` 64 hex，声明序 + 停止条件按 kind 升序排副本）；新包 `frozen/`（`Champion` + `Validate` / `ComputeSetHash`、`ComputeFreezeID`；`set_hash` 64 hex 字母序、`freeze_id` 32 hex，`review_refs` ≥ 2）；`api-surface.txt` +44 行、既有行零改动；`conformance` 把三个包的结构体登记为 wire 根并补两处必填数值登记）；此前：CONTRACTS-V3-M2-T1a（2026-12-07，`v0.27.0`：**V3 M2 T1a —— bundle 类目/聚合形状 + 8 级晋级阶梯**（纯加法，导出面 **770 → 804（+34）**）：`evidence/` 扩 `Class` 闭集为 **8 值**（新增 `ClassBatchEventDiff` / `ClassInvestmentValidation` / `ClassTechnicalValidation` / `ClassTrialCounts`）、新增 `BundleClasses()`（7 类固定序拷贝）、`Coverage` 三值 + `Valid`、`TrialCounts` + `Validate`、`Bundle`（7 类必齐 / coverage 与 items 机械一致 / `evidence_id` 与 `content_hash` 内容派生）+ `Validate` / `ComputeContentHash`、`ComputeEvidenceID`；`Pack.Validate` 守住 **run 级只收原四类**（bundle 专有类进来即点名拒绝）；新包 `promotion/`（`Stage` 8 级 + `LadderVersion` + `Stages` / `Valid` / `Rank` / `Next` / `Prev`、`Transition` + `Validate` / `ContentHash`），**只判形状、不判准入**（门禁归 orchestration T3）；`api-surface.txt` +34 行、既有行零改动；`conformance` 把 `evidence.Bundle` / `promotion.Transition` 登记为 wire 根，`evidence.TrialCounts` 登记为必填计数）；此前：CONTRACTS-V3-M1-T1-P1（2026-12-07，`v0.26.1`：**`portfolio.RebalanceDecision` 补两列输入身份** —— `dataset_snapshot_hash` / `info_set_hash` **插入**在 `policy_hash` 与 `as_of` 之间（纯加法，其余字段名/类型/相对顺序不变），`Validate` 加**条件耦合**（`missing_definition` / `missing_policy` 只放行对应那一项为空，其余任何原因六项身份仍须 64 位小写 hex；缺失定义/缺失策略的失败决策由此可被表示）；导出面符号数不变 **770**、`api-surface.txt` 仅 `RebalanceDecision` 1 行结构体指纹变更、其余行零改动；`decision_id` 注释改为**内容派生**口径（随机 ID 破坏可重放）；三形状仍零 hash 派生方法）；此前：CONTRACTS-V3-M1-T1（2026-12-07，`v0.26.0`：**canonical 字节规则原语化 + strategy/portfolio 纯形状**（V3 M1 T1，ADR-053 D4 按字面执行）——新增导出包 `canonical/`（`Object` / `String` / `Number` / `Float` / `StringArray` / `ObjectArray` / `IntArray` / `Hash` / `SortStrings` / `SortInt64` / `Field` / `ErrInvalidNumber`，**不定义任何域标签**）、`strategy/`（`StrategyDefinition` + `Validate` / `ValidateSealed`、`SignalRef`、`PolicyRef` + `Validate`）与 `portfolio/`（`PortfolioPolicy` + `Validate`、`RebalanceDecision` + `Validate`、三族枚举 + `Valid`，共 46 符号），**导出面 706 → 770（+64）**；`research` 的 12 个编码函数改为委托 `canonical`（薄封装、语义与报错文本不变），5 条研究 golden 逐字节不变；三形状**零 hash 派生方法**（`definition_hash` / `policy_hash` / `rebalance_hash` / `portfolio_snapshot_hash` 归 strategy / core，反射钉子 `TestShapeHasNoHashMethod`）；§4 新增三节、`api-surface.txt` +64 行、既有行零改动）；此前：CONTRACTS-V2-V44-WINDOWLOCK（2026-12-01，`v0.24.0`：**测试窗锁的签发 / 复判载荷下沉** —— 新增 `run.PurgeEmbargoSpec`（+`Gap` / `Validate`）、`run.LockedFold`、`run.WindowParams`、`run.OOSLock`、`run.WindowLockRequest`（+`Validate`）、`run.WindowLockResponse`、`run.ParentWalkForwardRequest.PurgeEmbargo`（必填，`omitempty` ⇒ 旧报文零改动）与 `ParentWalkForwardRequest.Validate`，共 **10 个新符号（导出面 620 → 630）**；**算法仍只在 core 一份**，契约层不收切窗、不收 digest 复算；§4 `run/` 小节由「三份形状」改为「四份」；`api-surface.txt` 11 增 1 改、其余行零改动）；此前：CONTRACTS-V2-V43-EVIDENCE-PACK（2026-12-01，`v0.18.0`：新增 `evidence/` 包 21 个符号 —— `ShadowComparisonPayload` / `OOSPayload` + `Validate(runID)`，证据包三态 `Status` / `Class` / `PackItem` / `Pack`（`Pack.Validate` 拒空 items、拒同类重复、状态与字段互斥）；导出面 588 → 609、`api-surface.txt` +21 行、既有行与 hash 向量零改动；§4 新增 `evidence/` 小节）；此前：CONTRACTS-REQ-02 / AD-1…AD-11 裁决（2026-12-01，`v0.17.0`：主任逐条裁定「没填 ≠ 填了零，禁止 0=取默认」——11 条中 10 条改三态（`LimitPrice`/`AvgFillPrice`/`RiskFreeRate`/`WalkForwardParams.*`/`ParentWindows.*`/`PayDate`/`MarketCap`/`MaxDrawdownDate`/`Sentiment`/`DailyTurnoverCap`/`OutDate` 共 17 个字段），`InitialCapital` 保持必填并由 `Validate` 拒零；新增 5 个 `Validate` 方法（`OrderRequest`/`OrderState`/`BacktestRequest`/`WalkForwardParams`/`ParentWindows`）；AD-10 `daily_turnover_cap` 是 **fail-closed**（nil = 未配置 ⇒ 拒跑，禁止读成「不限」）；删除 `pendingScalarFields` 第三档，登记表变为「可选 / 必填」二选一；§5.11 重写为裁决落地表 + 逐字段 wire 影响；`api-surface.txt` 有形状变更（见 CHANGELOG v0.17.0 逐条解释），canonical hash 向量零改动）；此前：CONTRACTS-REQ-02（2026-12-01：可缺失数值/时间字段守卫 `TestWireScalarFieldsDeclared`——登记式三选一，清单外默认红；`dataprotocol.UnifiedDataPoint.VisibleAt` 改 `*time.Time`（未填写 = null，不再用 0001-01-01 冒充）；§4 一行改写 + 新增 §5.11（含 AD-1…AD-11 待裁决清单）；`api-surface.txt` 1 行形状变更，hash 向量零改动）；此前：CONTRACTS-REQ-01（2026-12-01：wire json tag 纪律 + 守卫 `TestWireStructsHaveJSONTags`——根清单 + 传递闭包 + 全仓 AST 审计 + 白名单反向核对；20 个缺 tag 结构体分级落地：`domain.ContractVersion` / `dataprotocol.UnifiedDataPoint` 补 tag，18 个内部类型进白名单；§4 两行改写 + 新增 §5.10；导出面 583 不变、`api-surface.txt` 零改动；三条反判据改坏即红）；此前：CONTRACTS-V2-V40-SLIPPAGE-DEFAULT-SINGLE-TRUTH（2026-12-01：`fees.DefaultSlippageRate` 0.0001 → 0.001 并改为派生自 `FixedSlippageRate`（全系统单一滑点默认）；§4 `fees/` 两行改写 + 新增 §5.9 口径表；导出面 583 不变，`api-surface.txt` 仅该行值变更；`go build/vet/test ./... -count=1` 与四道护栏全绿）；CT-06-ALIAS-EXIT（2026-11-11：删除 `domain/` 根包 6 个 market 类型别名 —— `OHLCV` / `Stock` / `IndexDaily` / `Split` / `Dividend` / `Fundamental`，改用 `domain/market.*`；§4 登记区相应删 6 行、`api-surface.txt` 重生成；本仓 `go build/vet/test ./...` 与四道护栏全绿）；代码-文档对齐审计（2026-11-11：补 CT-06-B 执行结论；§6 因子族「待回收」改为已裁决；导出面 387 / 冻结基线 380 经 `check_api_surface` + `check_surface_freeze` 复核）；CT-06-A（2026-11-09：`domain.BuiltinHypothesisFor` 迁回唯一使用方 `tellurion-agent` 并删本仓导出；`domain/` 根包 107 → 106 符号 / 97 → 96 根名，迁回待办剩 60 个 core 根名；`api-surface.txt` 重生成）；CT-06 契约腿（2026-11-07：`domain/` 根名重跑取证 —— 119 根名逐一在 11 个同级仓 grep；删除 22 个 0 使用方根名 / 69 个符号（公司行为族 68 + `MarketDataProvider` 别名 1），61 个单使用方根名登记「迁回（待跨仓单）」，`CaliberRank`/`CaliberRaw` 作为封闭词表成员保留；导出面 487 → 418，冻结基线同步；§6.1 为逐名 grep 出处）；CT-03 契约腿（2026-11-07：新建 `risk/` 包 —— `Snapshot`/`SnapshotRule`/`Scope`/`RuleType` + 冻结词表 + `Snapshot.Hash()`/`Verify()`/`Clone()` + 4 个跨仓哨兵 + `DomainSnapshotHash`/`MaxParamsBytes`；编码逐字节搬运 risk 的 `SnapshotHash`，禁止换 `NewCanonical`；`Bundle`/`ParseBundle`/`ForScope` 与服务私有 7 哨兵不迁；导出面 465 → 487，冻结基线同步；固定向量与跨仓对拍腿在 `risk/snapshot_test.go`）；QT-40 X1a 契约腿（2026-10-24：新增 `dataprotocol/` 包 —— `UnifiedDataPoint` 七字段（含 `VisibleAt`）+ `ToJSON`/`DeduplicateKey` + 15 个 `DataType*` 常量；无构造器、不读时钟、不含 `Aggregator`；导出面 447 → 465，冻结基线 +18 行；§8 #4 按 (a) 先迁落定）；QT-22 契约腿（2026-10-24：`engine/provenance.go` 增 `StrategyVersionInput` 六字段 + `Hash()`/`MustHash()`，`engine/canonical.go` 增 `DomainStrategyVersionHash` = `tellurion.strategy_version_hash.v1`；集合 = `strategy_id + carrier + abi_version + scope + entry + source`，**不含** `capability`、**不含** `params_defaults`（后者若进必须升 v2）；导出面 443 → 447，冻结基线同步 +4 行）；QT-20 契约腿（2026-10-24：`BacktestRequest` 增可选 `StrategyRef`（wire 形态 = `ParseStrategyRef`/`String()` 的 `id`/`id@hash`）与 `StrategyParams`（浅层对象，嵌套键在 `ValidateRunSpec` 拒绝）；`domain.BacktestParams` 增生效参数 `Params`（对齐 core `RunMeta.Params`）；未知键清单不复制进本仓，归 core manifest（J2）；导出符号数不变 439，冻结基线 +2 行字段形状）；QT-41b ④ 错误族契约腿（2026-10-24：`ErrCompileFailed`/`ErrCompileUnavailable`/`ErrSourceTooLarge`/`ErrArtifactTooLarge` 四哨兵迁入 `engine/execution_errors.go`，名字语义不改，资产服务私有哨兵不迁；导出面 439 → 443）；QT-10 ③-① 契约腿（2026-10-23：三类执行错误哨兵 `ErrDataGap`/`ErrStrategyFault`/`ErrContractBreach` 落 `engine/execution_errors.go` + `CodeDataGapSkipped` 落 `engine/validity.go`）；QT-05 ③-① 本仓侧落码完成（`fees` 13 + `domain/market` 46 + `domain` 176 + `engine` 194 = 429 个符号当时已登记）；§8 待裁 #1（errors//abi/，ADR-0003）、#2（`*Config` 族，ADR-0002）、#3（fees 整包）均已裁决；#4（dataprotocol 时机）已登记为 X1a 待办（2026-10-22 推送回写：6 个 commit 已进 `origin/main`，该批 HEAD = `fbe9a2d`）
---

# API — 导出面规格（本仓有哪些符号、各自稳不稳定、错了怎么判）

> **与 [`api-schema.md`](api-schema.md) 的分工**：那份定**规则**（错误分类、幂等、版本兼容、不提供什么）；
> 本文件定**清单**（导出符号逐个回答「它在不在、稳不稳定、失败时是什么」）。
> 符号级冲突以本文件为准（它由 CI 核对，`api-schema.md` 不核对符号名）；规则级冲突以 `api-schema.md` 为准。
>
> **现状口径（开工前必读）**：本仓的**库代码已全部落地**（QT-05 ③-①，2026-10-22）：`fees/`、`domain/market/`、`domain/`、`engine/` 四个包，
> 加 QT-40 X1a 的 `dataprotocol/`（2026-10-24）共五个包，465 个导出符号全部登记在 §4（QT-40 后，2026-10-24）。`tools/` 下的命令是 `package main`，不计入导出面。
> **§5~§7 已从「目标面快照」变成「现行规格」**——它们的符号今天都在 §4 的登记表里，本节只是把冻结面 / 语义讲透。
> ✅ **下游今天已可 `import` 本仓**：6 个 commit 已于 2026-10-22 推到 `origin/main`（该批 HEAD `fbe9a2d`；仓外空模块里 `go get github.com/ruoxizhnya/tellurion-contracts@fbe9a2d` 实测解析为 `v0.0.0-20261022191510-fbe9a2d0df17`）。
> ⚠️ core / agent 切依赖那条腿（③-③④⑤⑦⑨）由下游仓执行；在它落地前，core 仍用自己那份 `pkg/domain` / `pkg/backtest/contracts`（双份真相窗口，见 `docs/ARCHITECTURE.md` §8）。

---

## 1. 本文件怎么被核对（CI 护栏）

```bash
go run ./tools/check_api_surface            # CI 同款；不一致即退出码 1
go run ./tools/check_api_surface -list      # 只打印实际导出面，用来生成登记行
go run ./tools/check_surface_freeze         # 形状指纹 ↔ docs/api-surface.txt；任何一行增删改即退出码 1
go run ./tools/check_surface_freeze -update # 重生成冻结基线（改签名/字段后必须与登记表同一 PR）
```

| 项 | 口径 |
|---|---|
| 核对粒度 | **包级导出符号名**：`func` / `type` / `const` / `var` 的名字，加上**导出类型的导出方法**（写作 `Type.Method`；接口的内联方法同样计入——端口的形状就是方法集） |
| 不参与核对 | `package main`（所以 `tools/` 天然不参与）、`*_test.go`、未导出符号、结构体字段与 tag |
| 红向 ① | **未登记**：代码里有导出符号、§4 登记表没有 ⇒ 红（新增导出符号必须先登记，这就是工单要的「未登记即红」） |
| 红向 ② | **已失效**：§4 登记了、代码里没有 ⇒ 红（改名/搬走没同步登记表，比缺登记更危险，因为它让下游按不存在的符号编码） |
| 红向 ③ | **结构红**：`docs/API.md` 找不到 `<!-- surface:begin/end -->` 标记对 ⇒ 红。登记表整段删不掉，护栏不能靠「删掉检查对象」变绿 |
| 红向 ④ | 解析失败（语法错误）与一个目录里多个包 ⇒ 红。否则解析失败的包会「凭空消失」，护栏静默空过 |
| 登记表形状 | 包小节标题必须带反引号包目录（形状见下面的示例）；**根包写 `.`**——不认根包就会让「根包新增导出符号」无路可登记，那是不可满足的护栏。标题不带目录时，那一节的表行**不算登记**：写错标题的人被「未登记」正面挡住，而不是悄悄登记进一个不存在的包 |

> ⚠️ **覆盖面限制（如实登记，别把它当全知护栏）**：内嵌接口（`type P interface { Base; Extra() }`）的**继承来的**方法名不在扫描粒度内——
> 那些方法本来就属于已登记的 `Base`，不是新符号。真要新增方法，新增的那个会被扫到。
> 结构体字段同理：字段增删**不触发**本护栏，它们由 core 侧的 SPEC 合规测试与 `resultspec_test.go` 那类字段级钉子管（见 §5）。

> **第二道门（surface 冻结）**：`tools/check_surface_freeze` 比对 `docs/api-surface.txt` 的形状指纹
> （函数签名 / 结构体字段 / 接口方法 / 底层类型 / const·var）。任何一行增删改都红——**结构体字段的增删在这里也会咬人**，
> 正好补上上一段说的覆盖面空白。新增符号必须**先登记本表、再 `-update` 基线**，两道门都过才算一次契约变更。

**登记表的形状**（§4 区内，一个包一个小节，小节标题里的反引号目录名就是包路径）：

```markdown
### `.` — 根包（今天只有占位的 doc.go）

| 符号 | 类别 | 稳定性 | 错误语义 / 判据 |
|---|---|---|---|
| `SomeRootSymbol` | var | stable | — |

### `engine/` — 包 `contracts`

| 符号 | 类别 | 稳定性 | 错误语义 / 判据 |
|---|---|---|---|
| `EngineRunner` | interface | frozen | 见 §5.2 |
| `EngineRunner.RunBacktest` | method | frozen | `errors.Is(err, ErrStrategyFault)`；status 是唯一成功判据 |
```

只有**第一列**（单反引号包裹的符号名）参与核对，其余列给人读。列写错了不会红——所以 §5 的冻结面每次变更评审必须人工逐行读这张表。

---

## 2. 稳定性词表

| 标注 | 含义 | 变更代价 |
|---|---|---|
| **frozen** | 冻结面：字段集 / 取值集 / 语义本身就是契约。改前必须先**破坏 core 的护栏测试**（`resultspec_test.go`、`registry_test.go` 等），再走 `tellurion:docs/TASKS.md`「维护本文件」节的**冻结 schema 变更评审（硬规则）** | 最贵：契约变更 = 一次显式发布 + 下游同步 |
| **stable** | 已发布、承诺兼容。加字段/加方法可以，破坏性改名要按 CT-02 的版本规则（0.x：bump MINOR + CHANGELOG） | 中：走版本，不走「顺手改一下」 |
| **experimental** | 形状未定，允许随时破坏。下游用之前应在自己仓里包一层适配 | 低：但**不许**被当成已冻结面引用 |
| 未标注 | 不存在——§4 的表要求逐行填写；空标注在评审里按「未登记」处理 | — |

> **为什么要有这一列**：本仓最大的诱惑是「契约层放实现、字段随手加」。稳定性把「这条承诺多重」写进表里，
> 让下游能分辨哪些形状改了要发版、哪些还不能依赖。

---

## 3. 错误语义（全仓统一，§4/§5 的表里只指回来，不重复正文）

1. **判定只用 `errors.Is` / `errors.As` + 本仓哨兵**。禁止字符串匹配（`err.Error()` 的措辞不属于契约，随时可改；拿它判断等于把日志文案当 API）。
2. **包装必须保链**：跨层用 `%w`，禁止 `%v` 断链——断链后 `errors.Is` 失效，调用方只能退化成字符串匹配（就是在违反第 1 条）。
3. **分类即契约**：provider 侧必须把底层错误归入 §5.4 的三类之一，禁止裸 `fmt.Errorf` 透出（`api-schema.md` §2）。
4. **无法归类 = fail-closed**：按 `ErrContractBreach` 处理，宁可停，不要跑出漂亮但错的曲线。
5. **`status` 三值不是错误**：`completed` / `invalid` / `failed` 是**结果属性**，走响应字段不走 error。调用方唯一判据是 `status`——**禁止**用 `id` 是否存在、HTTP 200 之类间接信号推断成功（这条在 core 的 SPEC 冻结节里，本节只指路）。
6. **`invalid_reasons` 的取值是稳定 Code**（见 §5.3）：`Code` 给机器判读、`Detail` 给人读且可改。按 `Detail` 判断 = 违反第 1 条。

> 第 3、4 条说的三类（`ErrDataGap` / `ErrStrategyFault` / `ErrContractBreach`）**已于 2026-10-23 落在
> `engine/execution_errors.go`**（QT-10 ③-①，§5.4 已改标 ✅）。
> ⚠️ 但**分类包装（QT-10 ③-②）在 core**：provider 侧把底层错误归入哪一类，是本仓之外的改动。
> 在它落地前，跨边界透出的仍是未分类 error——第 3、4 条对**生产者**依然是验收标准，只有对**消费方**的判据（`errors.Is` + 兜底类）今天可用。

---

## 4. 机器核对的导出面登记表（CI 读这一区）

<!-- surface:begin -->

> **登记口径**：一个包一个小节，标题里的反引号目录名就是包路径（根包写 `.`）。只有第一列参与核对，
> 其余三列给人读——所以**稳定性与错误语义靠评审逐行读，护栏核不到**（§1 末的覆盖面限制）。
> 新增导出符号：先跑 `go run ./tools/check_api_surface -list` 拿到符号名，在本区补行，再落代码；
> 顺序反了 CI 就红（红向 ①）。

### `.` — 根包（只有 `doc.go`，零导出符号）

| 符号 | 类别 | 稳定性 | 错误语义 / 判据 |
|---|---|---|---|

> 本区没有行是事实：根包只放文档（`package contracts`），代码一律住子包。留这个小节是为了
> 「根包新增导出符号」有路可登记——没有它，那条路是不存在的（CT-01 自审修的正是这一处）。

### `dataprotocol/` — 包 `dataprotocol`（数据面共享协议形状；2026-10-24 QT-40 X1a 新建）

> **不是冻结面**：七字段是今天三份副本（data 镜像 / core source / core storage）的交集再加 `VisibleAt`，语义见 §5.5。
> 迁移期 core / data 仍各留副本，**删副本与改 import 归各自单**；契约侧的字段集从本表起是唯一共享定义。
> **零 I/O、零时钟**：包内无构造器，`IngestTime` 必须由调用方注入（ADR-0004）。
> `DataType*` 的**字面量就是表路由**：改一个值 = 数据静默落错表，不是改名问题。

| 符号 | 类别 | 稳定性 | 错误语义 / 判据 |
|---|---|---|---|
| `UnifiedDataPoint` | type | stable | 七字段：`Symbol` / `TradeTime` / `Source` / `DataType` / `Data` / `IngestTime` / `VisibleAt`。字段顺序与 data 镜像一致（位置化字面量按此书写）；`VisibleAt` **可缺失**：类型 `*time.Time`，`nil` = 闸门尚未填写（wire 上是 `null`，`v0.16.0` 前是零值 `0001-01-01`），**不得**当成 `TradeTime` 的替代。**七个字段均带显式 snake_case json tag**（`v0.15.0` 补，CONTRACTS-REQ-01）：此前直序列化的键是 Go 名，snake_case 对端会静默丢弃；写入路径仍走 `ToJSON`（只序列化 `Data`），tag 与该缺口都不改变该投影 |
| `UnifiedDataPoint.ToJSON` | method | stable | `json.Marshal(Data)`；`nil` Data → `null`；不可序列化的值原样返错（不吞、不替换成空对象） |
| `UnifiedDataPoint.DeduplicateKey` | method | stable | `Symbol\|DataType\|TradeTime`（UTC，RFC3339Nano）。**Source 刻意不在键里**（fallback 链可能多源同一数据，留哪条由调用方裁决）；时区先归 UTC，同一时刻不同时区同键 |
| `DataTypeOHLCDaily` | const | stable | `"ohlcv_daily"`：日线 OHLCV |
| `DataTypeOHLCMinute` | const | stable | `"ohlcv_minute"`：分钟线 |
| `DataTypeRealtime` | const | stable | `"realtime_quote"`：实时快照 |
| `DataTypeCapitalFlow` | const | stable | `"capital_flow"`：资金流（同表多源口径靠 `Source` 区分，DBT-09） |
| `DataTypeFundamental` | const | stable | `"fundamentals"`：基本面 |
| `DataTypeSectors` | const | stable | `"sectors"`：板块列表 |
| `DataTypeStockSector` | const | stable | `"stock_sector"`：个股 ↔ 板块归属 |
| `DataTypeTopList` | const | stable | `"top_list"`：榜单（龙虎榜） |
| `DataTypeLimitUpPool` | const | stable | `"limit_up_pool"`：涨停池 |
| `DataTypeAnnounce` | const | stable | `"announcements"`：公告 |
| `DataTypeNews` | const | stable | `"news"`：新闻 |
| `DataTypeHotSearch` | const | stable | `"hot_search"`：热榜 |
| `DataTypeGlobalOHLCV` | const | stable | `"global_ohlcv"`：海外行情 |
| `DataTypeMacro` | const | stable | `"macro_series"`：宏观序列（落 `quant.macro_series`） |
| `DataTypeDailyBasic` | const | stable | `"daily_basic"`：每日行情指标（落 `market_activity`；声明 `after_close`） |

### `fees/` — 包 `fees`（A 股费率模型的数据形状；2026-10-22 自 `tellurion:pkg/fees` 迁入，代码逐字、注释有订正）

| 符号 | 类别 | 稳定性 | 错误语义 / 判据 |
|---|---|---|---|
| `DefaultCommissionRate` | const | **frozen** | `0.0003`（双边佣金，监管上限/历史默认）。**取值即契约**：改一位数，core 每一笔回测成交的成本跟着变，且不会报错 |
| `DefaultStampTaxRate` | const | **frozen** | `0.0005`（仅卖出，2023-08-28 起减半后的档）。AUD-06 修过 2 倍错值——历史教训是「常量错了曲线照样漂亮」 |
| `DefaultStampTaxRateBefore` | const | **frozen** | `0.001`（2008-09-19~2023-08-27 的卖出档）。跨削减日的窗口必须按日取档，见 `StampTaxRateFor` |
| `DefaultTransferFeeRate` | const | **frozen** | `0.00001`（过户费，双边，2022 起） |
| `DefaultMinCommission` | const | **frozen** | `5.0`（**绝对元**，不是比率；只约束佣金那一条线） |
| `DefaultSlippageRate` | const | **frozen** | `0.001`。**全系统单一滑点默认**（= 引擎默认 = `FixedSlippageRate`；2026-12-01 由 `0.0001` 提到 `0.001`，口径见 §5.9）。**非监管值**，是成本真实性旋钮；置 0 = 确定性测试里关掉滑点。**它不再有第二个含义**：要不同值由调用方显式配置，本仓不提供 `PaperSlippageRate` / `BacktestSlippageRate` 之类第二套默认 |
| `FixedSlippageRate` | const | **frozen** | `0.001`（"fixed" 模型费率名，也是全系统默认的**派生源**：`DefaultSlippageRate = FixedSlippageRate`，两个名字不许各自漂移。刻意悲观：该模型没有逐单波动率反馈） |
| `StampTaxCutDate` | var | **frozen** | 印花税减半生效日 `2023-08-28`（UTC 零点，只比日期不比墙钟）。⚠️ **它是导出 `var` 不是 `const`**（`time.Time` 做不了 const），进程内可被任何导入方改写；本仓按 QT-05 ④ 没动它，下游**只读**。要 const 化就得换成函数入口 = 破坏性改名，另立单 |
| `StampTaxRateFor` | func | **frozen** | 「按成交日取档」的**唯一**比较点：`asOf < StampTaxCutDate → before`，否则 `current`；`asOf` 零值 → `current`（给不出日期的调用方拿今天的规则，不静默拿历史档）；`before`/`current` 非正 → 回落包常量。判据由 `TestStampTaxRateFor_DateSegmented` / `_ZeroAndNegativeFallBack` 钉住 |
| `AShareFees` | type | stable | 五个费率旋钮的聚合（四个比率 + `MinCommission` 绝对元）。⚠️ **加字段必须先定零值语义**：零值在费率路径上不是「未设置」而是「**免费**」——实测 `tellurion:pkg/portfolio/portfolio.go:45` 的 `ComputeFees` 对零值 `AShareFees` 返回全 0 三项，且**不调** `ApplyDefaults`；两个生产消费方（`tellurion:pkg/backtest/tracker/tracker.go:141` 的 `feeSchedule(asOf)`、`tellurion:pkg/live/mock_trader.go:180` 的 `feeSchedule()`）各自按自己的配置逐字段构造，也不调它。所以加一个默认为 0 的新字段 = 让成交静默变便宜，**没有任何一层会报错** |
| `DefaultAShareFees` | func | stable | 返回监管默认档；等价于五个 `Default*` 常量装进结构体（`TestConstantsAreWiredToAShareFees` 逐位对拍） |
| `AShareFees.ApplyDefaults` | method | stable | **逐字段**填零值，不是整体替换；**幂等**（三条测试钉住：填零 / 保留覆写 / 全填时是 no-op）。**负值不清零**：负费率是调用方 bug，要它显形为错 P&L，不要静默回落。<br>⚠️ **今天零生产调用方**（全仓 grep：只有它自己的 `_test.go`）——它是 `MockTrader` 旧内联默认值（`if cfg.CommissionRate <= 0 {…}`）的迁移 shim。别因此当它可删：删掉就把"给不出默认值的构造方"逼回各自内联。<br>同型教训的正确出处是 **AUD-37**，但那条修的是 `tellurion:pkg/backtest/contracts` 的 `TradingConfig.WithDefaults`（整体替换会犯「我只改了一行 yaml，其余全被重置」的错），**不是本函数**——两者形状相同、来历不同，引用时别混 |
| `AShareFees.Validate` | method | stable | 区间即判据：三个比率 ∈ **[0, 0.05)**、`MinCommission` ∈ [0, 1000)、`SlippageRate` ∈ [0, 0.1)；越界返回 error（**不是** `AppError`，本包不依赖 kit）。**0 是刻意合法值**（免佣 VIP / 确定性测试关滑点），由 `TestValidate_AcceptsBoundary` 钉住——⚠️ 源码原注释曾写 `(0, 0.05)` 且声称「被 `OrderManager` 在下单前调用」，**两句都与实现不符**（实测零生产调用方，只有本包测试）；本仓已订正注释为 `[0, 0.05)` + 「尚未接线」（2026-10-22，仅注释、代码行零差异；core 旧包随 sed 删除）。另：**零值 `AShareFees{}` 也能通过 `Validate`**（全 0 在区间内），所以"先 Validate 再 ApplyDefaults"拦不住"整组费率忘配"——那是 `ApplyDefaults` 的活，不是它的。**放宽区间属语义变更**（原本被拒的配置会通过），按版本规则记账 |

### `domain/market/` — 包 `market`（行情值对象 + 频率/时间语义词表；2026-10-22 自 `tellurion:pkg/domain/market` 逐字迁入）

> **两条纪律决定这里的稳定性标注**：
> ① **字面量契约（跨语言）**：`Frequency` / `FrequencySpec` / `TimeSemantics` 的取值与 nt-sidecar `sidecar/mapping.py` 的常量逐字相同。**改一个已有字面量 = 同时改 Python 侧 = breaking**；**加一个词 = MINOR**（旧值照常解析）。
> ② **SPEC 互锁**：`OHLCV` / `Fundamental` 的字段集与 `Frequency` 词表由 core 的 `pkg/domain/spec_drift_test.go` 与 `tellurion:docs/SPEC.md` 双向比对（Go 有而 SPEC 没写 = 红；SPEC 写了而 Go 没有 = 红）。**那条测试刻意留 core**（它读 core 的 `docs/SPEC.md`），core 侧改依赖后它改为 import 本包 ⇒ **在本包给这两个类型加字段，core 侧会红**，这是设计意图，不是漏配。
> **单位口径（B 类规范化数据）**：`Volume` = **股**、`Turnover` = **CNY**；「缺失 ≠ 0」用指针表达（nil = 上游未发布）。`OHLCV` 的 `Turnover` / `TradeDays` 自 `v0.20.0` 起同此口径：**nil = 源端未披露/未计算，0 = 确为 0**，消费侧不得把 nil 当 0 用（`DATA-OHLCV-NULLABLE-FIELDS`）。
> **零值口径**：`Frequency` / `VisibleAt` 的零值都表示「**未声明**」，不是「默认」——未声明的 PIT 数据按**不可见**处理（fail-closed）。

| 符号 | 类别 | 稳定性 | 错误语义 / 判据 |
|---|---|---|---|
| `Frequency` | type | **frozen** | 记录自带频率字段（ADR-031 §4.1）。字面量 `"1m"` / `"15m"` / `"1d"`；零值 `""` = **未声明**，不是合法频率。扩展 = 常量 + 路由分支 + 聚合口径 + SPEC 词表**四件套**同步（见 `tellurion:docs/SPEC.md` 规范层 Schema 节） |
| `Freq1m` | const | **frozen** | `"1m"`（ohlcv_minute，mootdx）。与 nt-sidecar 的 `FREQ_1D` 等同族常量逐字对齐 |
| `Freq15m` | const | **frozen** | `"15m"`（由 1m 聚合产出，**不物化**） |
| `Freq1d` | const | **frozen** | `"1d"`（ohlcv_daily_qfq，Tushare 前复权——唯一进回测的口径） |
| `Frequency.Valid` | method | stable | 是否在词表内；零值 → false |
| `Frequency.String` | method | stable | 原样返回字面量，供日志/错误信息 |
| `Frequency.IsIntraday` | method | stable | `1m` / `15m` → true，`1d` 与零值 → false |
| `Frequency.IntradayMinutes` | method | stable | `(1,true)` / `(15,true)`；日频或未声明 → `(0,false)`（**不猜默认周期**） |
| `ParseFrequency` | func | stable | 接受集 = `Frequency` 词表；未知 ⇒ `fmt.Errorf("market: unknown frequency …")`。**不静默回退到"默认"频率**（回测里的"默认"就是泄漏） |
| `KnownFrequencies` | func | stable | 返回词表**拷贝**（防调用方改内部状态）。消费方（频率枚举 / 校验 / 防漂移测试）只读它，不各自维护清单 |
| `FrequencySpec` | type | **frozen** | connector 注册契约（D2）的「源口径」枚举，与记录自带的 `Frequency` **正交**：前者说"这个源怎么产出"，后者说"这条记录是什么频率"。零值 = 未声明 |
| `FreqSpecDaily` | const | **frozen** | `"daily"`（日线 / 资金流 / 龙虎榜等每日一条） |
| `FreqSpecIntraday` | const | **frozen** | `"intraday"`（1m bar / 实时快照） |
| `FreqSpecEvent` | const | **frozen** | `"event"`（披露 / 发布驱动的非等间隔记录；可见时间由记录自带的锚点承载） |
| `FrequencySpec.Valid` | method | stable | 是否在词表内；零值 → false |
| `FrequencySpec.String` | method | stable | 原样返回字面量 |
| `ParseFrequencySpec` | func | stable | 接受集 = 词表；未知 ⇒ error，**不回退默认口径** |
| `KnownFrequencySpecs` | func | stable | 词表**拷贝** |
| `TimeSemantics` | type | **frozen** | 「该数据源的数据什么时候才可见」的注册契约字段（ADR-031 §4.2 红线：每条数据必须自带可见时间，否则即泄漏）。字面量与 nt-sidecar 对齐 |
| `VisibleOnAnnouncementDay` | const | **frozen** | `"announcement_day"`（披露日 ≤ 回测日才可用：财报 / 公告 / 宏观发布） |
| `VisibleAfterClose` | const | **frozen** | `"after_close"`（交易日 15:00 后：日线 / 资金流 / 龙虎榜）。**保守**口径，不早于真实可见时刻 |
| `VisibleNextOpen` | const | **frozen** | `"next_open"`（次日开盘；用于收盘后仍拿不到的数据） |
| `VisibleCustom` | const | **frozen** | `"custom"`（必须随声明给出 `VisibleExpr`；实时快照 = 观察时刻，分钟 bar = 周期结束） |
| `TimeSemantics.Valid` | method | stable | 是否在词表内；零值 → false |
| `TimeSemantics.RequiresExpression` | method | stable | 仅 `VisibleCustom` → true；别的语义给了表达式也不报错（**由注册侧判**，本方法只回答"必需吗"） |
| `TimeSemantics.String` | method | stable | 原样返回字面量 |
| `ParseTimeSemantics` | func | stable | 接受集 = 词表；未知 ⇒ error（时间语义的"默认"就是数据泄漏，**不回退**） |
| `KnownTimeSemantics` | func | stable | 词表**拷贝**（扩展 = 常量 + 校验 + SPEC 三件套同步） |
| `AsiaShanghai` | **var** | **frozen** | A 股交易时区 = `time.FixedZone("Asia/Shanghai", +8h)`。**故意不用 `LoadLocation`**：1991 年后无夏令时，固定偏移语义等价，且 Windows 开发机 / 精简 CI 容器默认没有 tzdata（`LoadLocation` 会直接失败）。⚠️ 它是**导出 `var`**（`*time.Location` 做不了 const），进程内可被重新赋值 ⇒ 下游只读；要改成不可变入口 = 破坏性改名 |
| `DailyVisibleAt` | func | **frozen** | 日线 bar 可见点 = 交易日 **15:00 Asia/Shanghai**。入参按 UTC 零点解释（PG `DATE` 经 pgx 扫出的形态），**只取日历日期分量**，时段与位置另建——不要把入参的钟点带进来 |
| `IntradayVisibleAt` | func | **frozen** | 日内 bar 可见点 = **bar 周期结束**（1m stamped 10:00 → 10:01；15m bucket 09:30 → 09:45）。可见 ≠ 周期起点，提前一分钟就是前视 |
| `OHLCV` | type | **frozen**（字段集 SPEC 互锁） | 任意频率的 bar。`Frequency` / `VisibleAt` 零值 = **未声明**（遗留取数路径不填）。单位见本节抬头。`LimitUp` / `LimitDown` 是当日涨跌停标记。**`Turnover *float64` / `TradeDays *int`（v0.20.0，`DATA-OHLCV-NULLABLE-FIELDS`）**：nil = 源端未披露（缺成交额是合法源端行为，不是链路故障）；读面不得用 `COALESCE(…,0)` 兜底，消费侧不得把 nil 当 0（要么判不可判、要么显式拒） |
| `OHLCV.VisibleBy` | method | **frozen** | PIT 闸门判定原语（D6）：`VisibleAt` 非零且 ≤ asOf 才算可见；**零值 VisibleAt 恒不可见**（未声明 = 泄漏，不是"永远可见"）。闸门判据与 `VisibleAt` 的填充口径必须同文件同语义——拆开就会漂移 |
| `Stock` | type | stable | 证券主数据。⚠️ `DelistDate` 用指针：**nil = 仍在市**（零值 `time.Time` 是 0001-01-01，会让"今天还在市"被算成"一万年前就退市"）。没有它修不了幸存者偏差（P2-4）。⚠️ `MarketCap` 自 `v0.17.0` 起是 **`*float64`**：nil = 拿不到（次新股 / 停牌 / 缺源），0 不是兜底值（AD-7）——指标类字段的 0 会污染加权计算 |
| `Split` | type | stable | 拆股 / 送股 / 转增事件，供前复权校验。字段名与 JSON tag 是形状契约；**落库列名由 storage 侧映射，本包不持有** |
| `Dividend` | type | stable | 分红事件（公告日 / 登记日 / 派息日 / 现金与股票股利）。`PayDate` 自 `v0.17.0` 起是 **`*time.Time`**：nil = 方案未实施（还没定派息日），不再用 0001-01-01（AD-6） |
| `Fundamental` | type | **frozen**（字段集 SPEC 互锁） | 基本面快照。**数值字段一律 `*float64`**：缺失 ≠ 0（PE=0 会被读成"白送的股票"）。`Date` = **可用日**（读侧 `COALESCE(ann_date, trade_date)`），`AnnDate` = 真实披露日（nil = 不知道）——三季报 9/30 截止、10/25 披露，不可在 9/30 就可见（P0-1 / P1-4） |
| `FundamentalData` | type | stable | **持久化视图**（ODR-043 D3 soft layering 的 "view" 半边）：在 `Fundamental` 之上带 `ID` / `CreatedAt` / `TsCode` / `EndDate`。指针语义同上 |
| `IndexDaily` | type | stable | **指数**日线，与 `OHLCV` **刻意分开**（DATA-12）：身份列是 `Code`（→ `market.index_daily`），混用会让指数被当股票进票池。除 `Close`/`Volume` 外的数值列是指针（nil = 上游未发布） |
| `IndexConstituent` | type | stable | 指数成分（入 / 出日与权重）。`OutDate` 自 `v0.17.0` 起是 **`*time.Time`**：nil = 仍在成分内（AD-11），零时刻不再冒充「未调出」 |
| `Provider` | interface | experimental | 行情数据访问接口（原 `domain.MarketDataProvider`，S7-P3-4 改名；旧别名已按 CT-06 删除）。⚠️ **实测今天 0 实现 / 0 消费**：core 全仓除定义外无引用（`pkg/marketdata` 用的是它**自己的** `Provider`，与这个不是同一个类型），agent 侧 0 命中。所以它标 experimental 而不是 stable——一个没人实现的 port，稳定性无从谈起。X1a（data 服务拆分 / `DataPort`）会重新裁这个形状，届时走 ADR，不许两边各留一份 |
| `Provider.GetOHLCV` | method | experimental | 按 symbol + 区间取 bar，返回 `[]OHLCV`；**今天返回未分类 error**，QT-10 ③-② 落地后缺数据须包成 `ErrDataGap`（§5.4） |
| `Provider.GetFundamental` | method | experimental | 按 symbol + 日期取基本面（PIT：用可用日，不是报告期）；错误分类同上 |
| `Provider.GetStocks` | method | experimental | 按交易所取证券列表（含退市，见 `Stock.DelistDate`）；错误分类同上 |
| `Provider.GetLatestPrice` | method | experimental | 最新价（只给价格，不给时间戳——需要 PIT 判定的场景不要用它）；错误分类同上 |
| `Provider.GetIndexConstituents` | method | experimental | 取指数成分代码；错误分类同上 |
| `Event` | interface | stable | V2.0 W0 (see file comments and section 5) |
| `Event.EventTimestampUTCms` | type | stable | V2.0 W0 (see file comments and section 5) |
| `Event.EventType` | type | stable | V2.0 W0 (see file comments and section 5) |
| `Event.Sequence` | type | stable | V2.0 W0 (see file comments and section 5) |
| `Event.Validate` | type | stable | V2.0 W0 (see file comments and section 5) |
| `EventType` | type | stable | V2.0 W0 (see file comments and section 5) |
| `EventType.String` | method | stable | — |
| `EventType.Valid` | method | stable | — |
| `EventTypeFill` | const | stable | — |
| `EventTypeMarket` | const | stable | — |
| `EventTypeOrder` | const | stable | — |
| `EventTypeSignal` | const | stable | — |
| `FillEvent` | struct | stable | V2.0 W0 (see file comments and section 5) |
| `FillEvent.DecisionID` | method | stable | — |
| `FillEvent.EventTimestampUTCms` | method | stable | — |
| `FillEvent.EventType` | method | stable | — |
| `FillEvent.Fee` | method | stable | — |
| `FillEvent.OrderID` | method | stable | — |
| `FillEvent.Price` | method | stable | — |
| `FillEvent.Quantity` | method | stable | — |
| `FillEvent.Sequence` | method | stable | — |
| `FillEvent.Side` | method | stable | — |
| `FillEvent.Symbol` | method | stable | — |
| `FillEvent.Validate` | method | stable | — |
| `FillEvent.VisibleAt` | method | stable | — |
| `MarketBar` | struct | stable | V2.0 W0 (see file comments and section 5) |
| `MarketBar.AdjustFactor` | method | stable | — |
| `MarketBar.Close` | method | stable | — |
| `MarketBar.Frequency` | method | stable | — |
| `MarketBar.High` | method | stable | — |
| `MarketBar.IsTradable` | method | stable | — |
| `MarketBar.Low` | method | stable | — |
| `MarketBar.MarshalJSON` | method | stable | — |
| `MarketBar.Open` | method | stable | — |
| `MarketBar.PriceUnit` | method | stable | — |
| `MarketBar.Symbol` | method | stable | — |
| `MarketBar.TimestampUTCms` | method | stable | — |
| `MarketBar.TradingStatus` | method | stable | — |
| `MarketBar.UnmarshalJSON` | method | stable | — |
| `MarketBar.VisibleAt` | method | stable | — |
| `MarketBar.VisibleBy` | method | stable | — |
| `MarketBar.Volume` | method | stable | — |
| `MarketBar.VolumeUnit` | method | stable | — |
| `MarketBarFields` | struct | stable | V2.0 W0 (see file comments and section 5) |
| `MarketEvent` | struct | stable | V2.0 W0 (see file comments and section 5) |
| `MarketEvent.Bar` | method | stable | — |
| `MarketEvent.EventTimestampUTCms` | method | stable | — |
| `MarketEvent.EventType` | method | stable | — |
| `MarketEvent.Sequence` | method | stable | — |
| `MarketEvent.Validate` | method | stable | — |
| `Missing` | func | stable | V2.0 W0 (see file comments and section 5) |
| `NewFillEvent` | func | stable | V2.0 W0 (see file comments and section 5) |
| `NewMarketBar` | func | stable | V2.0 W0 (see file comments and section 5) |
| `NewMarketEvent` | func | stable | V2.0 W0 (see file comments and section 5) |
| `NewOrderEvent` | func | stable | V2.0 W0 (see file comments and section 5) |
| `NewSignalEvent` | func | stable | V2.0 W0 (see file comments and section 5) |
| `Optional` | struct（泛型） | stable | V2.0 W0 (see file comments and section 5) |
| `Optional.Get` | method | stable | — |
| `Optional.MarshalJSON` | method | stable | — |
| `Optional.Present` | method | stable | — |
| `Optional.String` | method | stable | — |
| `Optional.UnmarshalJSON` | type | stable | V2.0 W0 (see file comments and section 5) |
| `OrderEvent` | struct | stable | V2.0 W0 (see file comments and section 5) |
| `OrderEvent.DecisionID` | method | stable | — |
| `OrderEvent.EventTimestampUTCms` | method | stable | — |
| `OrderEvent.EventType` | method | stable | — |
| `OrderEvent.LimitPrice` | method | stable | — |
| `OrderEvent.OrderID` | method | stable | — |
| `OrderEvent.Quantity` | method | stable | — |
| `OrderEvent.Sequence` | method | stable | — |
| `OrderEvent.Side` | method | stable | — |
| `OrderEvent.Symbol` | method | stable | — |
| `OrderEvent.Validate` | method | stable | — |
| `OrderEvent.VisibleAt` | method | stable | — |
| `PriceUnit` | type | stable | V2.0 W0 (see file comments and section 5) |
| `PriceUnit.String` | method | stable | — |
| `PriceUnit.Valid` | method | stable | — |
| `PriceUnitCNYPerShare` | const | stable | — |
| `PriceUnitIndexPoint` | const | stable | — |
| `SignalEvent` | struct | stable | V2.0 W0 (see file comments and section 5) |
| `SignalEvent.EventTimestampUTCms` | method | stable | — |
| `SignalEvent.EventType` | method | stable | — |
| `SignalEvent.Reason` | method | stable | — |
| `SignalEvent.Sequence` | method | stable | — |
| `SignalEvent.Symbol` | method | stable | — |
| `SignalEvent.TargetWeight` | method | stable | — |
| `SignalEvent.Validate` | method | stable | — |
| `SignalEvent.VisibleAt` | method | stable | — |
| `Some` | func | stable | V2.0 W0 (see file comments and section 5) |
| `TradingStatus` | type | stable | V2.0 W0 (see file comments and section 5) |
| `TradingStatus.String` | method | stable | — |
| `TradingStatus.Tradable` | method | stable | — |
| `TradingStatus.Valid` | method | stable | — |
| `TradingStatusDelisted` | const | stable | — |
| `TradingStatusLimitDown` | const | stable | — |
| `TradingStatusLimitUp` | const | stable | — |
| `TradingStatusSuspended` | const | stable | — |
| `TradingStatusTrading` | const | stable | — |
| `VolumeUnit` | type | stable | V2.0 W0 (see file comments and section 5) |
| `VolumeUnit.String` | method | stable | — |
| `VolumeUnit.Valid` | method | stable | — |
| `VolumeUnitLot` | const | stable | — |
| `VolumeUnitShare` | const | stable | — |

### `domain/` — 包 `domain`（信号 / 订单 / 组合 / 公司行为 / 因子名册；2026-10-22 自 `tellurion:pkg/domain` 迁入）

> **迁入形状**：23 个文件（16 非测试 + 7 测试）自 core 拷入，刻意的改动只有三类：① import 换成本仓路径（`domain/market`、`fees`）；② **删掉 5 个零引用的部署配置类型**（`Config` / `DatabaseConfig` / `RedisConfig` / `ServiceConfig` / `TushareConfig`——core 与 agent 实测 0 引用；`Config` 还带 `Password` 字段，不该进公开库；裁决见 §8 #2 与 [`adr/0002`](adr/0002-config-族的边界处置.md)）；③ 随之删掉只为它们存在、且断言恒真的 `TestConfig_Types`。
> **等价性证据**：剥注释 + 归一化 import 后，20/23 文件与 core 完全相同；`execution_test.go` 只差 gofmt 的 import 顺序；`types.go` / `types_test.go` 只差被删的那两段（−31 / −24 行）。
> **稳定性口径（本节）**：`frozen` = SPEC 互锁（`market.OHLCV` / `market.Fundamental`）；`stable` = 引擎 / 策略 / 风控的领域词汇（改 = MINOR，破坏 = MAJOR）；`experimental` = §8 #2 的遗留形状与跨仓数据族（core + `tellurion-data`）。core-only 的族按 §6 的功能分组标 stable，并在备注里写明「core-only，③-⑨」——两处判断都留痕。
> **别名已删除（CT-06-ALIAS-EXIT，2026-11-11；随 MINOR `v0.10.0` 发布（2026-11-11，tag 已推 origin，7 仓已 pin））**：`OHLCV` / `Stock` / `IndexDaily` / `Split` / `Dividend` / `Fundamental` 六个根别名已从本包删除，实体仍在 `domain/market`——需要时直接 `import "github.com/ruoxizhnya/tellurion-contracts/domain/market"` 用同名类型。`FundamentalData` / `IndexConstituent` 两个根别名早前已按 CT-06-B 删除。删除前 11 仓重跑：六名经**根包别名**的真实残留为 0（core / agent 的命中经各仓自有 `pkg/domain`，data 已改 `market.Fundamental`）；证据见 §6.1 的「CT-06-ALIAS-EXIT 已执行」块。
> **方法体边界**：本包里的 `Validate` / `VersionHash` 是**纯函数行为**，随值对象迁入；判据（无 I/O、依赖受限、无跨调用持久状态、不替代服务）见 [`adr/0004`](adr/0004-值对象上的纯函数行为随类型走.md)。
>
> **CT-06-B（2026-11-10，补裁 #12）**：`domain/` 根包里**只有 core 一个编译使用方**的根名已物理迁回 `tellurion:pkg/domain`（core 新建该包承载，market 别名在 core 侧同形重建）。本仓本包因此只剩 ≥2 使用方的形状（当时留的 6 个 market 别名已于 2026-11-11 由 `CT-06-ALIAS-EXIT` 删除）。迁出清单：`Signal` / `Order` / `Position` / `Portfolio` / `RiskMetrics` / `TargetPosition` / `PositionSize` / `StopLossEvent` / `RiskManager` / `OrderType` 族；`BacktestParams`；因子族 `FactorKernel` / `FactorCaliber` / `FactorDefinition` / `FactorRegistration` / `FactorMiningRecord` / `FactorOutput` / `FactorCacheEntry` / `FactorReturn` / `ICEntry` / `BuiltinFactorDefinitions`；core-only 数据族 `Screen*` / `SWIndustryNode` / `RelationIndustryMember` / `SupplyChainEdge` / `IndustryVitality` / `ETFConstituent` / `FundamentalsDetailRow` / `ExecutionConfig`。**0 使用方直接删除、不在 core 重建**：`StrategyConfig`、`Sector` / `StockSector` / `StockIndustry`（11 仓重跑 0 命中）。逐名处置见 §6.1。

| 符号 | 类别 | 稳定性 | 错误语义 / 判据 |
|---|---|---|---|
| `Direction` | type | stable | 交易方向枚举；JSON 字面量是契约（`long` / `short` / `close` / `hold`） |
| `DirectionLong` | const | stable | `"long"`（开多 / 加多） |
| `DirectionShort` | const | stable | `"short"` |
| `DirectionClose` | const | stable | `"close"`（平仓；卖出方向判定印花税时按它） |
| `DirectionHold` | const | stable | `"hold"`（不动作） |
| `MarketRegime` | type | stable | 市场状态（趋势 / 波动 / 情绪分 / 时间戳）。`Trend` / `Volatility` 是裸字符串。`Sentiment` 自 `v0.17.0` 起是 **`*float64`**：nil = 未计算，显式 0 = 中性（AD-9）——0 是确切语义，不能被当成「没算」 |

> **CT-06 回收（2026-11-07）**：公司行为族（`CorporateAction` / `ActionType` / 5 个实现 / `ActionEngine` / `ApplyResult` / `ApplyOutcome` 共 68 个符号）经 11 仓重跑实测 **0 使用方**，已按 CT-06 ② 删除；旧名别名 `MarketDataProvider` 同批删除。完整清单与 grep 出处见 §6。

**因子名册与注册（§6「因子族」；core-only：agent 侧 0 命中。CT-06-B（2026-11-10）已裁决：本节符号留在本仓，见 §6 执行块）**

| 符号 | 类别 | 稳定性 | 错误语义 / 判据 |
|---|---|---|---|
| `FactorType` | type | stable | 因子名册名（**冻结词表**：`FactorDefinition.Validate` 用它判名，未登记的名字当场失败）。扩展 = 加常量 + 加定义 + 同步 SPEC |
| `FactorMomentum` | const | stable | `"momentum"`（价量类；有确定性默认表达式） |
| `FactorValue` | const | stable | `"value"`（价值类；**给不出**默认表达式——ADR-024 明确失败，不套无关价格表达式） |
| `FactorQuality` | const | stable | `"quality"` |
| `FactorSize` | const | stable | `"size"` |
| `FactorVolatility` | const | stable | `"volatility"` |
| `FactorGrowth` | const | stable | `"growth"` |
| `FactorGrossMarginTrend` | const | stable | `"gross_margin_trend"`（桥 B1 纵向基本面因子） |
| `FactorContractLiabilityRatio` | const | stable | `"contract_liability_ratio"`（桥 B1） |
| `FactorOCFToNetProfit` | const | stable | `"ocf_to_net_profit"`（桥 B1） |
| `FactorROEDuPontLeverage` | const | stable | `"roe_dupont_leverage"`（桥 B1） |
| `FactorInventoryTurnoverDelta` | const | stable | `"inventory_turnover_delta"`（桥 B1） |
| `FactorMarketActivity` | const | stable | `"market_activity"`（D5 新数据源样板：相对自身近 20 日均值的换手率异常度） |
| `ParseFactorType` | func | stable | 词表查找；未命中 → `("", false)`（**不回退默认因子**） |
| `FactorHypothesis` | type | stable | 因子假设（可证伪预测 / 依据 / 来源等），供 AI 挖掘链路记录 |
| `BuiltinFactorHypotheses` | var | stable | 内置因子假设种子（同上） |
| `FactorSourceLiterature` | const | stable | `"literature"`（有公开文献支撑） |
| `FactorSourceSupplyChain` | const | stable | `"supply_chain"`（产业链逻辑推导） |
| `FactorSourceAI` | const | stable | `"ai_hypothesis"`（AI 提出；**必须过可证伪检验**才可用） |
| `FactorSourceAdHoc` | const | stable | `"ad_hoc"`（临时 / 未记录来源；能用但别太当真） |

**回测输入输出（§6「回测输入输出」）**

| 符号 | 类别 | 稳定性 | 错误语义 / 判据 |
|---|---|---|---|
| `BacktestResult` | type | stable | 单次回测结果（指标 + 净值曲线 + 成交列表）。指标口径受 `tellurion:docs/SPEC.md` 冻结节约束。⚠️ **它没有也不该有 `Status`**（三值属响应层 `BacktestResponse`）。`UniverseMaxSize` 是**指针**：nil = 未评估/未知，0 = 明确为空票池（OBS-01：把未知编码成 0 会造出假红灯）；`MaxDrawdownDate` 自 `v0.17.0` 起是 **`*time.Time`**：nil = 无回撤（零时刻不是合法交易日，AD-8）；`InvalidReasons` 由引擎用 `CheckValidity` 算一次后挂上，消费方**只读不重算** |
| `PortfolioValue` | type | stable | 净值曲线的一个点（日期 / 总市值 / 现金 / 持仓市值） |
| `Trade` | type | stable | 成交记录（方向 / 数量 / 价格 / 三项费用 / 时间戳 / 未成交与已成交数量） |
| `WalkForwardParams` | type | stable | 滚动窗口参数（训练 / 测试 / 步长 / 最小训练窗）。**json tag 即 wire 契约**（`v0.13.0` 补）：`train_days` / `test_days` / `step_days` / `min_train_days`，**不带 `omitempty`**（键始终存在）。**AD-5 裁决（`v0.17.0`）**：四个字段是 **`*int`** —— `nil` = 未提供 ⇒ 引擎按默认窗口（250/60/60）；**显式 `0` / 负数 ⇒ 非法**（窗口 0 无意义），`Validate` 拒。旧说法「0 = 未提供、按默认」**已废止**（它会把用户显式 0 吞成默认）。判据：`domain/walkforward_json_test.go` 的 `TestWalkForwardParams_JSONTags` / `TestWalkForwardParams_EveryFieldTagged` |
| `WalkForwardParams.Validate` | method | stable | nil 放行（未提供 ⇒ 按默认）；非 nil 的窗口必须 `> 0`，显式 `0` / 负数拒（AD-5） |
| `WalkForwardResult` | type | stable | 单窗口结果（两段回测 + Sharpe + 收益 + 回撤）。⚠️ `OOSvsTrain` 名实不符（REV-20）：当前没有参数优化步骤，它只反映「B 段相对 A 段的衰减」，**不是**过拟合度量；json tag 是历史遗留，改名 = 破坏 API |
| `WalkForwardReport` | type | stable | 多窗口汇总（均值 / 标准差 / 通过率 / 总体是否通过）。⚠️ `OverfitScore` / `ProbNoOverfit` 同样是历史名（REV-20），当前语义是分段衰减的分档映射。**非有限指标（NaN/Inf）导出为 `null`、字段保留，并在对象上附 `undefined_metrics`**（2026-12-01 裁决，见 `CORE-WALKFORWARD-REPORT-NONFINITE`） |
| `WalkForwardResult.MarshalJSON` | method | stable | 单窗口结果的序列化：非有限浮点写 `null`、字段保留，并登记 `undefined_metrics`（`metric` + `reason`）。不允许因指标未定义就让整份报告失败 |
| `WalkForwardReport.MarshalJSON` | method | stable | 报告级同口径；`windows` 恒存在，嵌套窗口各带自己的 `undefined_metrics` |
| `UndefinedMetric` | type | stable | 「指标未定义」的显式说明（`metric` 字段路径 + `reason` 成因，如 `train_sharpe ≈ 0`） |
| `UndefinedMetricNames` | func | stable | 取 `[]UndefinedMetric` 的指标名列表，供消费端做显式未定义态判断 |

**跨仓数据族（core + `tellurion-data` 两个使用方 ⇒ 留本仓；标 experimental，下游不要依赖）**

| 符号 | 类别 | 稳定性 | 错误语义 / 判据 |
|---|---|---|---|
| `MacroSeries` | type | experimental | 宏观序列行（指标 / 频率 / 观测日 / 值 / 单位 / 来源 / as-of） |
| `MarketActivity` | type | experimental | 市场活跃度行（换手率 / 自由流通换手率 / 量比，全指针：nil = 上游未给） |
| `CheckCompatibility` | func | stable | V2.0 W0 (see file comments and section 5) |
| `Compatibility` | struct | stable | V2.0 W0 (see file comments and section 5) |
| `ContractDescriptor` | struct | stable | V2.0 W0 (see file comments and section 5) |
| `ContractKind` | type | stable | V2.0 W0 (see file comments and section 5) |
| `ContractKind.String` | method | stable | — |
| `ContractKind.Valid` | method | stable | — |
| `ContractKindCore` | const | stable | — |
| `ContractKindDynamic` | const | stable | — |
| `ContractRegistry` | struct | stable | V2.0 W0 (see file comments and section 5) |
| `ContractRegistry.CheckUpgrade` | method | stable | — |
| `ContractRegistry.Declare` | method | stable | — |
| `ContractVersion` | struct | stable | 主/次版本号；**两个字段带显式 json tag**（`major` / `minor`，`v0.15.0` 补，CONTRACTS-REQ-01）。它是 `ContractDescriptor.Version` 的嵌套类型，wire 形态是 `{"major":1,"minor":2}` —— 此前无 tag 时键是 Go 名，小写/ snake_case 对端会静默丢弃 |
| `ContractVersion.Compare` | method | stable | — |
| `ContractVersion.String` | method | stable | — |
| `DType` | type | stable | V2.0 W0 (see file comments and section 5) |
| `DType.String` | method | stable | — |
| `DType.Valid` | method | stable | — |
| `DTypeBool` | const | stable | — |
| `DTypeFloat64` | const | stable | — |
| `DTypeInt64` | const | stable | — |
| `DTypeOf` | func | stable | V2.0 W0 (see file comments and section 5) |
| `DTypeString` | const | stable | — |
| `DTypeTime` | const | stable | — |
| `EvidenceRef` | struct | stable | V2.0 W0 (see file comments and section 5) |
| `EvidenceRef.Validate` | method | stable | — |
| `FeatureCatalog` | struct | stable | V2.0 W0 (see file comments and section 5) |
| `FeatureCatalog.Entries` | method | stable | — |
| `FeatureCatalog.Lookup` | method | stable | — |
| `FeatureCatalog.Register` | method | stable | — |
| `FeatureCatalogEntry` | struct | stable | V2.0 W0 (see file comments and section 5) |
| `FeatureKey` | struct（泛型） | stable | V2.0 W0 (see file comments and section 5) |
| `FeatureKey.DType` | method | stable | — |
| `FeatureKey.IsZero` | method | stable | — |
| `FeatureKey.Name` | method | stable | — |
| `FeatureKey.Owner` | method | stable | — |
| `FeatureKey.Unit` | method | stable | — |
| `FeatureKey.Version` | method | stable | — |
| `FeatureKey.VisibleAtRule` | method | stable | — |
| `FeatureKeySpec` | struct | stable | V2.0 W0 (see file comments and section 5) |
| `FeatureLifecycle` | type | stable | V2.0 W0 (see file comments and section 5) |
| `FeatureLifecycle.String` | method | stable | — |
| `FeatureLifecycle.Valid` | method | stable | — |
| `FeatureLifecycleActive` | const | stable | — |
| `FeatureLifecycleDeprecated` | const | stable | — |
| `FeatureLifecycleRegistered` | const | stable | — |
| `FeatureLifecycleRetired` | const | stable | — |
| `IntentEnvelope` | struct | stable | V2.0 W0 (see file comments and section 5) |
| `IntentEnvelope.Validate` | method | stable | — |
| `NewContractRegistry` | func | stable | V2.0 W0 (see file comments and section 5) |
| `NewFeatureCatalog` | func | stable | V2.0 W0 (see file comments and section 5) |
| `NewFeatureKey` | func | stable | V2.0 W0 (see file comments and section 5) |
| `NewTimedValue` | func | stable | V2.0 W0 (see file comments and section 5) |
| `ParamPackageRef` | struct | stable | V2.0 W0 (see file comments and section 5) |
| `ParseContractVersion` | func | stable | V2.0 W0 (see file comments and section 5) |
| `RegisterKey` | func | stable | V2.0 W0 (see file comments and section 5) |
| `Resolve` | func | stable | V2.0 W0 (see file comments and section 5) |
| `TargetHolding` | struct | stable | V2.0 W0 (see file comments and section 5) |
| `TimedValue` | struct（泛型） | stable | V2.0 W0 (see file comments and section 5) |
| `TimedValue.EventTime` | method | stable | — |
| `TimedValue.IsZero` | method | stable | — |
| `TimedValue.KnowledgeTime` | method | stable | — |
| `TimedValue.Value` | method | stable | — |
| `TimedValue.VisibleBy` | method | stable | — |

### `engine/` — 包 `contracts`（四契约 / 内核路由 / 成交口径 / canonical 身份 / abi；2026-10-22 自 `tellurion:pkg/backtest/contracts` 逐字迁入）

> **目录叫 `engine/`、包名保持 `contracts`，是刻意的**（QT-05 ③-⑧）：调用点的 `contracts.X` 前缀一行不改，只有 import 路径变；改成 `package engine` 会波及 core 50 处 + agent 5 处。
> **迁入形状**：20 个文件（10 非测试 + 10 测试）逐字搬入，刻意的代码改动**只有 import 路径**（`domain` / `fees` / 测试包自引用）——剥注释 + 归一化 import 后，17/20 文件完全相同，3 个测试文件只差 gofmt 的 import 顺序，**0 处真实代码差异**。
> **留在 core**：`resultspec_test.go`（它读 core 的 `docs/SPEC.md` 做文档互锁；core 侧切换依赖后改为 import 本包）。
> **§8 #1 已裁决（[`adr/0003`](adr/0003-哨兵与-abi-不独立成包.md)）**：`errors/` 与 `abi/` **不独立成包**，随 `engine/` 走。理由不是「改动太大」——实测 `contracts.Err*` 只有 10 个消费文件、`contracts.Host*` 只有 4 个，**而且每个文件都在同时用同包的其它符号**（≥2 个），拆出去没有任何调用点能少 import 一个包，只会多 import 一个。
> **稳定性**：四契约 §5.1 frozen；status 与 invalid code §5.3 frozen；abi 常量族 §7 frozen；错误族 §5.4 stable；其余工具函数 stable。`TradingConfig` / `PriceLimitConfig` 按 [`adr/0002`](adr/0002-config-族的边界处置.md) ③「冻结面伴生名」保留原名。

| 符号 | 类别 | 稳定性 | 错误语义 / 判据 |
|---|---|---|---|
| `EngineRunner` | interface | **frozen** | 跑一次回测的接口（§5.1）：`RunBacktest(ctx, req) (*BacktestResponse, error)`。签名与 fail-closed 语义冻结 |
| `EngineRunner.RunBacktest` | method | **frozen** | status 是唯一成功判据；错误分类见 §5.4 |
| `BacktestRunner` | interface | stable | 另一条**跨仓**回测口（返回 `*domain.BacktestResult`，签名与 `EngineRunner` 不同）：被 agent 的 pipeline / copilot 与 core 的 strategy adapter 实现（agent 实测 5 个文件 import 本包）。加方法 = 破坏所有实现方 |
| `BacktestRunner.RunBacktest` | method | stable | `(ctx, strategyName, stockPool, startDate, endDate) → (*domain.BacktestResult, error)`；字符串日期是这条口的既有形状，别改成 time.Time 而不升版本 |
| `BacktestRequest` | type | **frozen** | `RunSpec` 的承载物（§5.1）：策略 / 票池 / 区间 / 资金 / 频率 / 内核 / 引擎参数 / 信号行 / 成交口径 / **策略引用与参数覆写（QT-20，可选）**。未知名拒绝（`ValidateRunSpec`）。**AD-3/AD-4（`v0.17.0`）**：`initial_capital` **必填**（未填与显式 0 都拒，不再默认 1e6）；`risk_free_rate` 是 **`*float64`**（nil = 未提供 ⇒ 引擎默认；显式 `0` = 0%，合法）。判据：`BacktestRequest.Validate` |
| `BacktestRequest.Validate` | method | stable | 校验 `initial_capital > 0`（AD-3）与 `risk_free_rate ∈ [0,1)`（nil 放行 = 未提供，AD-4）；错误由消费方映射成 400 |
| `BacktestResponse` | type | **frozen** | `ResultSpec` 的承载物（§5.1）：`status` 三值冻结 + `invalid_reasons` + 指标 + 净值 + 成交 |
| `SignalWeight` | type | stable | `SignalSpec` 的权重形状（§5.1；K15 目标权重流）：`Symbol` / `Weight` / `AsOf`（ISO 日期字符串） |
| `TradingConfig` | type | **frozen** | A 股交易规则集合（费率 / 涨跌停 / 新股天数 / 融券费率）。**名字按 [`adr/0002`](adr/0002-config-族的边界处置.md) ③ 保留**（SPEC 冻结文本的伴生符号） |
| `TradingConfig.WithDefaults` | method | **frozen** | **逐字段**填默认（不是整体替换；AUD-37 的教训：整体替换会犯「只改了一行 yaml，其余全被重置」） |
| `PriceLimitConfig` | type | **frozen** | 涨跌停档位（主板 / ST / 新股）——名字按 ADR-0002 ③ 保留 |
| `DefaultTradingConfig` | func | stable | 默认交易规则（五个费率项来自 `fees.Default*`，涨跌停 / 新股窗口 / 融券费率是本包字面量） |
| `StatusCompleted` | const | **frozen** | `"completed"`：`invalid_reasons` 空、`error` 空（§5.3） |
| `StatusInvalid` | const | **frozen** | `"invalid"`：`invalid_reasons` 必填、`error` 必空；指标照常给出但不得当成功观测（§5.3） |
| `StatusFailed` | const | **frozen** | `"failed"`：`error` 必填、`invalid_reasons` 空（§5.3）。**禁止第四值** |
| `DefaultStampTaxRate` | const | **frozen** | `= fees.DefaultStampTaxRate`（0.0005；2023-08-28 起）。别名而非新字面量——费率单一来源 |
| `DefaultStampTaxRateBefore` | const | **frozen** | `= fees.DefaultStampTaxRateBefore`（0.001；削减日前）。与上一个配对，跨削减日的窗口按日取档 |
| `DefaultMinCommission` | const | **frozen** | `= fees.DefaultMinCommission`（¥5 绝对额，不是比率） |
| `DefaultTransferFeeRate` | const | **frozen** | `= fees.DefaultTransferFeeRate`（0.00001，双边） |
| `DefaultPriceLimitNormal` | const | **frozen** | `0.10`（主板 ±10%）。创业板 / 科创板 ±20%、北交所 ±30% 由 symbol 在决策时派生，**不是**改这个常量 |
| `DefaultPriceLimitST` | const | **frozen** | `0.10`：主板 ST / *ST **2026-07-06 起**的涨跌停（AUD-07：原值 0.05 已过时；创业板/科创板风险警示股仍按板块 ±20%） |
| `DefaultPriceLimitSTBefore` | const | **frozen** | `0.05`：2026-07-06 **之前**的主板 ST 档位。跨规则变更的窗口按日取档 |
| `DefaultPriceLimitNew` | const | **frozen** | `0.20`：新股上市首日涨跌停（创业板 / 科创板口径） |
| `DefaultNewStockDays` | const | **frozen** | `60`：上市后多少天算「新股」 |
| `DefaultShortSellingRate` | const | **frozen** | `0.106`：融券年化费率，按持仓市值逐日计提 |
| `TradingDaysPerYear` | const | **frozen** | `252`：年化 → 日的除数（回测按交易日推进；实盘 margin 模块用 365，**别混**） |
| `FillTiming` | type | **frozen** | 成交时点口径（QT-02）：`next_open` / `same_close`。字面量进 `run_spec_hash`，改名 = 改所有历史 hash |
| `FillTimingNextOpen` | const | **frozen** | `"next_open"`：**默认口径**（信号日 D 的决策在 D+1 开盘成交） |
| `FillTimingSameClose` | const | **frozen** | `"same_close"`：D 日收盘成交（含 T 日信息参与成交的已知偏差，必须用 `KnownBiasSameCloseFill` 标注） |
| `DefaultFillTiming` | const | **frozen** | `= FillTimingNextOpen` |
| `FillTiming.Valid` | method | stable | 是否在两个合法字面量内；零值 → false（零值是**未声明**，不是默认口径） |
| `FillTiming.String` | method | stable | 原样返回字面量 |
| `FillTiming.KnownBiases` | method | stable | `same_close` → `["same_close_fill"]`；`next_open` → nil。**结果必须自带已知偏差**，别让读者自己猜 |
| `KnownBiasSameCloseFill` | const | stable | `"same_close_fill"`：同收盘成交的已知偏差标签 |
| `ResolveFillTiming` | func | stable | 严格解析：空 → `ErrFillTimingMissing`；不认识 → `ErrFillTimingUnknown`；**绝不回落默认值**（默认只在 `EffectiveFillTiming` 那一处决定） |
| `BacktestRequest.EffectiveFillTiming` | method | stable | 空值 → `DefaultFillTiming`；**不写回**请求（回填会改变存量 JSON 序列化） |
| `BacktestRequest.EffectiveKernel` | method | stable | 空值 → `DefaultKernel`；同样**不写回**（存量请求的 JSON 不多出 `"kernel":"go"`） |
| `BacktestRequest.ValidateRunSpec` | method | stable | 返回非 nil = 请求非法（API 层映射 400）：引擎参数未知名、signals 行非法值、**显式声明**但不认识的 fill_timing。空值**不拒**（走默认语义） |
| `DefaultKernel` | const | stable | `"go"` |
| `KnownEngineParams` | func | stable | 该内核已登记的引擎参数名（排序副本）；未登记的内核返回空切片 = 「不接受任何引擎特有参数」 |
| `KernelCaliber` | type | stable | 内核口径对（内核名 + **实际成交**口径），K15 双跑的前置断言输入 |
| `ErrFillTimingMissing` | var | stable | 见 §5.4：必填面缺失（声明为空）——与「不认识」「两侧不符」分开，调用方才知道该改哪边 |
| `ErrFillTimingUnknown` | var | stable | 见 §5.4：给了但不认识（拼错 / 上游新增口径而本内核没实现） |
| `ErrFillTimingMismatch` | var | stable | 见 §5.4：两内核各自声明的口径不一致（K15 对拍前置门；口径不符 ≠ 结果超差） |
| `CompareKernelCalibers` | func | stable | 两侧都取自「实际成交」一侧；任一侧为空 / 不认识 → 错误（`ErrFillTiming*` 包装内核名）。**口径不符 ≠ 结果超差**：前者根本没有可比性 |
| `EngineRegistry` | type | stable | 内核注册表（并发安全）。**零静默回退**：未注册内核必须点名报错 |
| `NewEngineRegistry` | func | stable | 构造空注册表 |
| `EngineRegistry.Register` | method | stable | 装配期登记（**无热插拔**）。Must 风格：**空名 / nil runner / 重名 → panic**（装配期编程错误，fail-fast；panic 前先解锁，残留状态仍可用）。注意 typed-nil 陷阱：`Register(name, (*Engine)(nil))` 过不了接口 nil 检查，会在首次 `RunBacktest` 才崩 |
| `EngineRegistry.Resolve` | method | stable | 取内核；未注册 → `ErrKernelNotRegistered`（不回落 `go`） |
| `EngineRegistry.Names` | method | stable | 已注册内核名（排序副本），供诊断 / 诊断端点 |
| `ErrKernelNotRegistered` | var | stable | 见 §5.4：请求期 400；零静默回退 |
| `MarketRouter` | type | stable | 市场 → 内核路由器（配置驱动）。**零值不可用**（nil 表一律拒绝，请用构造器）。市场名构造时归一（去空白 + 大写：`US` 与 `us` 是同一条路由） |
| `NewMarketRouter` | func | stable | 由映射构造；**空表合法**（存量部署没有 `kernel_routing` 配置时，不带市场的请求行为必须逐字节不变）。拒绝并报错：市场名为空、内核名为空、大小写归一并冲突（同一条路由两个答案——挑一个就是静默回退） |
| `NewMarketRouterFromConfig` | func | stable | 配置读取包装；nil / 缺配置节 = 空表（不报错） |
| `MarketRouter.ResolveKernel` | method | stable | 按市场（归一后）取内核；未命中 / 空名 / nil 表 → `ErrMarketNotRegistered`，错误里点名「被拒的市场 + 已登记集合 + 不回落默认内核」——**绝不猜默认内核** |
| `MarketRouter.Markets` | method | stable | 已路由的市场名（排序副本） |
| `ErrMarketNotRegistered` | var | stable | 见 §5.4 |
| `ResolveRunTarget` | func | stable | 市场 + 显式内核 → 生效内核名。四种组合：都不给 → `""`（走默认语义，**不回填**）；只给内核 → 原样；只给市场 → 查路由；两者都给 → **必须一致**，不一致 → 错误（拒绝替调用方挑一个）。**不校验内核是否已注册**（那是 `EngineRegistry.Resolve` 的单一职责） |
| `CheckValidity` | func | stable | 「无效运行」的**唯一**判定实现（OBS-01）：返回 `InvalidReason` 列表；消费方读结果里的 `InvalidReasons`，不各自重算 |
| `InvalidReason` | type | **frozen** | 无效原因（Code + Detail）；**Code 是稳定集，Detail 才可改** |
| `InvalidReasonCodes` | func | **frozen** | 全部合法 Code（排序副本），供文档 / 前端枚举 |
| `InvalidEmptyUniverse` | const | **frozen** | `empty_universe` |
| `InvalidZeroTrades` | const | **frozen** | `zero_trades` |
| `InvalidZeroStartDate` | const | **frozen** | `zero_start_date` |
| `InvalidGarbageMetric` | const | **frozen** | `garbage_metric`（NaN / Inf 等） |
| `InvalidExecAlgoUnknownStyle` | const | **frozen** | `exec_algo_unknown_style` |
| `InvalidExecAlgoAttachFailed` | const | **frozen** | `exec_algo_attach_failed` |
| `CodeDataGapSkipped` | const | **frozen** | QT-10 ③-④：`data_gap_skipped`——`ErrDataGap` 跳天的落账 Code，走**既有** `invalid_reasons` 通道。⚠️ 它是 Code 不是状态：`status` 三值仍是 frozen（§5.3） |
| `Canonical` | type | stable | 确定性编码器（链式 API，错误在内部累积，`Hex` 时一次性返回）。输出是 hash 的字节基础：**编码顺序写死，改顺序 = 所有历史 hash 失效** |
| `NewCanonical` | func | stable | 开启一段编码，先写域标签（`Domain*Hash`） |
| `Canonical.Str` | method | stable | 字符串字段 |
| `Canonical.Int` | method | stable | int64 字段 |
| `Canonical.Float` | method | stable | 浮点字段：**NaN / Inf 不可 canonical 编码** → `ErrCanonicalUnsupported` |
| `Canonical.Time` | method | stable | 时间字段（UTC 日历日编码） |
| `Canonical.Sequence` | method | stable | **保序**序列（如交易日轴） |
| `Canonical.SymbolSet` | method | stable | **集合**语义（排序 + 去重；票池用它）。与 `Sequence` 的区别是刻意的，别互换 |
| `Canonical.Value` | method | stable | 任意值（走 canonicalValue）；不支持的类型 → `ErrCanonicalUnsupported` |
| `Canonical.Hex` | method | stable | 返回 sha256 hex；内部有错误则返回该错误 |
| `Canonical.MustHex` | method | stable | 只用于**已证明可编码**的调用点；内部错误 → panic（不是丢字段） |
| `ErrCanonicalUnsupported` | var | stable | 见 §5.4：不可编码 → 当场失败，禁止退化成「猜一个 hash」 |
| `DomainRunSpecHash` | const | **frozen** | `"tellurion.run_spec_hash.v1"` 域标签（升版本 = 所有历史 hash 失效） |
| `DomainDatasetSnapshotHash` | const | **frozen** | `"tellurion.dataset_snapshot_hash.v1"` |
| `DomainUniverseHash` | const | **frozen** | `"tellurion.universe_hash.v1"` |
| `DomainCalendarHash` | const | **frozen** | `"tellurion.calendar_hash.v1"` |
| `DomainAnchorDigestsHash` | const | **frozen** | `"tellurion.adjustment_anchor_digests.v1"` |
| `DomainParamsHash` | const | **frozen** | `"tellurion.params_hash.v1"`：**生效参数**的独立指纹，与 `run_spec_hash` 里那份**不同域**（只比参数时别误命中换了区间/票池的 run） |
| `DomainStrategyVersionHash` | const | **frozen** | `"tellurion.strategy_version_hash.v1"`（QT-22）：`version_hash` 的域标签，覆盖**六项** `strategy_id` + `carrier` + `abi_version` + `scope` + `entry` + `source`。与 `DomainParamsHash` **不同域，禁止复用**。改标签 = 所有历史 version_hash 失效（它同时是策略资产四张表的键与 `run_spec_hash` 的分量）⇒ 加项必须升 `v2` 并走双标签过渡；`capability` / `params_defaults` **不在集合内** |
| `DomainRunIdentityHash` | const | **frozen** | `"tellurion.run_identity_hash.v1"`（QT-16）：检查点身份复合域，覆盖 `{run_universe_hash, scope, shard_key, param_effective_hash}` 四分量；计算函数在 core `pkg/strategy`（消费方只有 core，不进本仓） |
| `ArtifactHash` | func | stable | 字节码 sha256（hex），**刻意不加域标签**：要能被编译服务 / 缓存 / 外部工具独立算出且逐字节相同（内容寻址）。执行与结果以它为真相（N7） |
| `UniverseHash` | func | stable | 票池**集合**指纹（排序 + 去重）：`["A","B"]` 与 `["B","A"]` 同 hash |
| `CalendarHash` | func | stable | 交易日轴指纹，**保序**（`[d1,d2]` ≠ `[d2,d1]`）。Axis 必须进 dataset hash，否则解释不了「同 hash 不同结果」 |
| `AdjustmentAnchorDigestsHash` | func | stable | 复权锚点 digest 集合指纹（按 `(symbol,start_date)` 排序）：属 **run** 分量，不是 dataset 分量 |
| `DatasetSnapshotInput` | type | stable | dataset hash 的全部输入（票池 / 区间 / 频率 / 数据版本 / 交易日轴 / 复权口径） |
| `DatasetSnapshotInput.Hash` | method | stable | 产出 `dataset_snapshot_hash` |
| `DateRange` | type | stable | 闭区间日期对（UTC 日历日参与编码） |
| `RunSpecInput` | type | **frozen** | 一次回测的**全部决定性输入**（N6-1）：**影响结果的就必须是字段**（加一个不进 hash 的输入 = 造出「同 hash 不同结果」）。空串/零值是合法输入（哈希保持全函数），必填性由各契约自己管。`v0.21.0` 加法：**`RiskCooldownIdentity`**（V-35.P6，冷静期触发判据身份：判据版本 / 冷却窗口 / 亏损统计窗口 / 阈值 bps / 权益口径折成的规范串，由 core `risk.CooldownTriggerPolicy.Identity()` 产出）—— **空值不写帧**，未接判据的 run 历史 hash 逐字节不变；非空则多一帧（`risk_cooldown_identity`），参数不同的两次运行从提交那一刻就是两次运行 |
| `RunSpecInput.Hash` | method | **frozen** | 产出 `run_spec_hash`；不可编码的值返回错误而**不是跳过字段**（跳过的字段改了也不变 hash = 会撒谎的留痕） |
| `RunSpecInput.MustHash` | method | stable | 已证明可编码时用；错误 → panic |
| `ParamsHash` | func | stable | 生效参数指纹（QT-63 的 `params_hash` 列） |
| `StrategyVersionInput` | type | stable | QT-22：`version_hash` 的**全部决定性输入**，六字段 `StrategyID` / `Carrier` / `ABIVersion` / `Scope`（`StrategyScope`）/ `Entry` / `Source`。与 `tellurion-strategy:internal/asset/hash.go` 的 `VersionInput` **逐字段同序**（两仓同输入必须同 hex）。形状稳定；**加字段 = 换语义 = 升 `v2`**（0.x 阶段按破坏性留账） |
| `StrategyVersionInput.Hash` | method | stable | 产出 `version_hash`（`DomainStrategyVersionHash` 域）；全字段字符串，编码不会失败，但仍返回 error 以统一调用形状 |
| `StrategyVersionInput.MustHash` | method | stable | 已证明可编码时用；错误 → panic（与 `RunSpecInput.MustHash` 同型） |
| `StrategyRef` | type | stable | 策略引用（`name@hash` 形态；`Hash=""` = 最新） |
| `StrategyRef.IsLatest` | method | stable | `Hash == ""` → true |
| `StrategyRef.String` | method | stable | 还原 `name@hash` |
| `ParseStrategyRef` | func | stable | 解析 `name@hash`；格式不对 → `ErrStrategyRefMalformed`（artifact hex 段必须 64 位且**必须小写**——大写会被拒，避免同一 hash 出现两个引用） |
| `StrategyRefSeparator` | const | **frozen** | `"@"`：`strategy_ref` 的分隔符，改它 = 破坏所有已落库的 ref |
| `ErrStrategyRefMalformed` | var | stable | 见 §5.4 |

**abi 面（`engine/abi.go`；host 函数名 / 版本 / 内存区所有权按 §7 冻结）**

| 符号 | 类别 | 稳定性 | 错误语义 / 判据 |
|---|---|---|---|
| `HostFnGetBar` | const | **frozen** | v1：`(i32 bar_idx, i32 field_id) → f64`。见 §7 |
| `HostFnGetSeriesLen` | const | **frozen** | v1：`(i32) → i32` |
| `HostFnGetSymbolCount` | const | **frozen** | v1：`() → i32` |
| `HostFnGetCrossSection` | const | **frozen** | v1：`(i32,i32,i32) → f64` |
| `HostFnGetState` | const | **frozen** | v1：`(i32 key, i32 len) → i64`；traps 见 §7 |
| `HostFnSetState` | const | **frozen** | v1：`(i32,i32,i32,i32)`；traps 见 §7 |
| `HostFnEmitSignal` | const | **frozen** | v1：`(i32 symbol_idx, i32 action, f64 strength)`；traps 见 §7 |
| `HostFnLog` | const | **frozen** | v1：`(i32,i32,i32)` |
| `HostFnGetBar2` | const | **frozen** | v2 新增：`(i32,i32,i32) → f64`（带频率 / 口径参数） |
| `HostFnGetSeriesLen2` | const | **frozen** | v2 新增：`(i32) → i32` |
| `HostFnGetDate2` | const | **frozen** | v2 新增：`() → i32`（yyyymmdd） |
| `HostFnEmitTarget2` | const | **frozen** | v2 新增：目标权重流；与 `emit_signal` **同 bar 同 symbol 混用即错**（`ErrEmitSourcesMixed`） |
| `HostFnCount` | func | **frozen** | 返回 `len(hostFnContracts)`（枚举结果），**不是**文档字面数；今天是 **12** |
| `HostFnContract` | type | **frozen** | 单条 host 函数契约（名 / Since / Params / Results / Traps / Doc） |
| `HostFnContract.Signature` | method | **frozen** | 签名字符串（导入表比对用）；artifact 导入表不符 → `ErrImportSignatureMismatch` |
| `HostABIContracts` | func | **frozen** | 全部契约（深拷贝，防调用方改内部表） |
| `HostABIContract` | func | **frozen** | 按名字取一条；未知 → `(零值, false)` |
| `HostAbiVersion` | type | **frozen** | abi 版本（1 / 2） |
| `HostAbiV1` | const | **frozen** | `1` |
| `HostAbiV2` | const | **frozen** | `2` |
| `HostAbiVersion.Valid` | method | **frozen** | 只认 1 / 2 |
| `HostAbiVersion.String` | method | **frozen** | `"v1"` / `"v2"` / `"unknown"` |
| `HostAbiVersionFromName` | func | **frozen** | 解析 `on_bar/N` 的 N；失败 → `ErrAbiVersionUnknown` |
| `HostValueType` | type | **frozen** | host 值类型（i32 / i64 / f64） |
| `HostI32` | const | **frozen** | 枚举值 1 |
| `HostI64` | const | **frozen** | 枚举值 2 |
| `HostF64` | const | **frozen** | 枚举值 3 |
| `HostValueType.String` | method | **frozen** | `"i32"` / `"i64"` / `"f64"` |
| `FieldID` | type | **frozen** | bar 字段索引（abi 里的整数） |
| `FieldClose` | const | **frozen** | `0` ——**索引即契约**，换序 = 所有 artifact 静默读错列 |
| `FieldOpen` | const | **frozen** | `1` |
| `FieldHigh` | const | **frozen** | `2` |
| `FieldLow` | const | **frozen** | `3` |
| `FieldVolume` | const | **frozen** | `4` |
| `FieldID.Valid` | method | **frozen** | 是否在 0..4 |
| `FieldIDs` | func | **frozen** | 全部字段（按索引升序） |
| `Action` | type | **frozen** | 信号动作（abi 里的整数值） |
| `ActionHold` | const | **frozen** | `0` |
| `ActionLong` | const | **frozen** | `1` |
| `ActionClose` | const | **frozen** | `2` |
| `ActionShort` | const | **frozen** | `3` |
| `Action.Valid` | method | **frozen** | 是否在 0..3 |
| `Action.Direction` | method | **frozen** | 映射到 `domain.Direction`；非法值返回 **error**（调用方 trap，**不回落 hold**） |
| `Actions` | func | **frozen** | 全部动作（按值升序） |
| `StrategyScope` | type | **frozen** | 信号作用域（market / symbol） |
| `ScopeMarket` | const | **frozen** | `"market"`：1 实例/run，横截面，Axis 为日期轴 |
| `ScopeSymbol` | const | **frozen** | `"symbol"`：N 实例/run |
| `StrategyScope.Valid` | method | **frozen** | 是否在两个字面量内 |
| `ResolveScope` | func | **frozen** | 按 abi 版本裁定生效作用域：**v1 只能是 symbol**（v1 协议表达不了横截面）——`""` 按 symbol 补（兼容期唯一允许的「空值有意义」），声明 market ⇒ `ErrScopeMarketV1`；**v2 必须显式声明**且 ∈ {market, symbol}，否则 `ErrScopeUnknown`；版本不认识 ⇒ `ErrAbiVersionUnknown` |
| `EmitSource` | type | stable | 发射来源（signal / target）——用于同 bar 混用检测 |
| `EmitSourceSignal` | const | stable | `"signal"` |
| `EmitSourceTarget` | const | stable | `"target"` |
| `EmitSource.String` | method | stable | 原样返回字面量 |
| `BarEmission` | type | stable | 一根 bar 上的一次发射（来源 / symbol / 值）；预算与混用检查的输入 |
| `CheckEmitSources` | func | stable | 同 bar 同 symbol 混用两种来源 → `ErrEmitSourcesMixed`；未知来源 → `ErrEmitSourceUnknown` |
| `CheckSignalBudget` | func | stable | 每 bar 发射数超 `MaxSignalsPerBar(symbolCount)` → `ErrSignalBudgetExceeded` |
| `CheckStateBudget` | func | stable | 输入是「**本次写入之后**」的 key 数 / 总字节（调用方负责先算再写）：超 `MaxStateKeys` / `MaxInstanceStateBytes` → `ErrStateBudgetExceeded` |
| `ValidateStrength` | func | stable | 非 finite 或越界 → `ErrStrengthOutOfRange`（非法信号 = 策略故障） |
| `ValidateTargetWeight` | func | stable | 非 finite 或越界 → `ErrTargetWeightOutOfRange` |
| `MaxParamsBytes` | const | **frozen** | `4096`：params 区上限（截断**不允许** → `ErrParamsTooLarge`） |
| `MaxStateValueBytes` | const | **frozen** | `64 << 10`：单 state 值上限 |
| `MaxInstanceStateBytes` | const | **frozen** | `4 << 20`：单实例 state 总字节上限 |
| `MaxStateKeys` | const | **frozen** | `4096`：state key 数上限 |
| `MaxScratchPerBar` | const | **frozen** | `256 << 10`：单 bar scratch 上限 |
| `MaxSignalsPerBar` | func | **frozen** | 与 symbolCount 相关的每 bar 发射上限（函数而非常量） |
| `HostRegionAlignment` | const | **frozen** | `8`：内存区指针对齐 |
| `MinHostParamsPtr` | const | **frozen** | `= MaxParamsBytes`：params 区最小起始地址 |
| `MinHostScratchSize` | const | **frozen** | `= MaxStateValueBytes`：scratch 区最小尺寸 |
| `ExportHostParamsPtr` | const | **frozen** | `"__host_params_ptr"` 导出名（artifact 必须导出） |
| `ExportHostScratchPtr` | const | **frozen** | `"__host_scratch_ptr"` |
| `ExportHostScratchSize` | const | **frozen** | `"__host_scratch_size"` |
| `HostRegionExports` | func | **frozen** | 三个必须存在的导出名；缺失 → `ErrHostRegionMissing` |
| `HostRegionDeclaration` | type | **frozen** | 宿主内存区声明（params ptr / scratch ptr / scratch size） |
| `HostRegionDeclaration.Validate` | method | **frozen** | 对齐、最小地址、最小尺寸逐条校验；不合法 → `ErrHostRegionInvalid` |
| `HostRegionDeclaration.CheckAgainstStaticData` | method | stable | QT-62：宿主区 × 模块静态数据（Data section 活动段并集）重叠判定；重叠 → `ErrHostRegionOverlapsData`，图像不可证 → `ErrHostRegionDataUnprovable`。零长段不算重叠；区间算术 uint64 不绕回 |
| `StaticDataSegment` | type | stable | QT-62：模块 Data section 里一个活动段的常量区间（`Offset` / `Length`，uint32） |
| `StaticDataImage` | type | stable | QT-62：从 artifact 字节解出的静态数据布局；`Unprovable` 非空 = 存在无法证明不重叠的段，调用方必须 fail-closed，不许当空图放行 |
| `ValidateParamsWrite` | func | stable | 写 params 前的边界校验：`paramsLen < 0` 或 `paramsLen > min(MaxParamsBytes, scratch_ptr−params_ptr)` → `ErrParamsTooLarge`。**截断是明确禁止的**（截断等于让策略读到半个 JSON）；阈值本身是 frozen 常量 |
| `ErrAbiVersionUnknown` | var | stable | 见 §5.4（abi / artifact 校验族） |
| `ErrAbiVersionMismatch` | var | stable | 见 §5.4 |
| `ErrAbiFamilyMissing` | var | stable | 见 §5.4 |
| `ErrAbiFamilyMixed` | var | stable | 见 §5.4 |
| `ErrImportNotWhitelisted` | var | stable | 见 §5.4 |
| `ErrImportSignatureMismatch` | var | stable | 见 §5.4 |
| `ErrHostRegionMissing` | var | stable | 见 §5.4 |
| `ErrHostRegionInvalid` | var | stable | 见 §5.4 |
| `ErrHostRegionOverlapsData` | var | stable | QT-62：宿主区落在模块自己的静态数据上 |
| `ErrHostRegionDataUnprovable` | var | stable | QT-62：无法从 artifact 字节证明宿主区不踩模块数据（被动段 / 非常量 offset / 非零 memory index）——读不懂即拒绝 |
| `ErrParamsTooLarge` | var | stable | 见 §5.4 |
| `ErrScopeUnknown` | var | stable | 见 §5.4 |
| `ErrScopeMarketV1` | var | stable | 见 §5.4；解禁要立 ADR（D25） |
| `ErrActionIllegal` | var | stable | 见 §5.4（信号校验族，归策略故障） |
| `ErrStrengthOutOfRange` | var | stable | 见 §5.4 |
| `ErrTargetWeightOutOfRange` | var | stable | 见 §5.4 |
| `ErrEmitSourcesMixed` | var | stable | 见 §5.4 |
| `ErrEmitSourceUnknown` | var | stable | 见 §5.4 |
| `ErrSignalBudgetExceeded` | var | stable | 见 §5.4 |
| `ErrStateBudgetExceeded` | var | stable | 见 §5.4 |
| `ErrDataGap` | var | stable | QT-10 ③-① 三分法之首：数据缺口 → **跳过当天** + `invalid_reasons` 写 `CodeDataGapSkipped`，run 继续、终态 `invalid`。三类里唯一不终止 run 的（§5.4） |
| `ErrStrategyFault` | var | stable | QT-10：策略故障（wasm trap / 非法信号 / 预算超限 / artifact 校验失败）→ **终止 run** `status=failed` + `error`；禁止降级成「跳过这天继续」（§5.4） |
| `ErrContractBreach` | var | stable | QT-10：契约违规（前视 / 未知参数 / abi 不符）→ **终止 run** `status=failed`；同时是「无法归类」的兜底类（§3.4） |
| `ErrCompileFailed` | var | stable | QT-41b ④：源码编译失败（跨仓可识别；包装须带 toolchain + 日志）。与 `ErrCompileUnavailable` 分开：一个改源码，一个改配置（§5.4） |
| `ErrCompileUnavailable` | var | stable | QT-41b ④：资产服务未配置编译端口（可重试 / 需报警，不是源码问题） |
| `ErrSourceTooLarge` | var | stable | QT-41b ④：上传源码超过 1 MiB（不可重试，改输入） |
| `ErrArtifactTooLarge` | var | stable | QT-41b ④：artifact 超过 8 MiB blob 上限（fail-loud，不截断；上限本身属资产服务配置） |

### `risk/` — 包 `risk`（风控规则快照的形状 + 冻结词表 + hash 纯函数；2026-11-07 CT-03 新建，`v0.7.0`）

> **编码逐字节冻结**：`Snapshot.Hash()` 与 `tellurion-risk:internal/rule/snapshot.go` 的 `SnapshotHash`
> 必须同 hex；算法细节见 §5.6。**禁止**改用 `engine.NewCanonical`（帧结构、域标签、参数规范化三处都不同，
> 换编码 = 全历史 `risk_rules_hash` 作废）。
> **不迁**（按 CT-03 ④）：`Bundle` / `ParseBundle` / `ForScope` 带 decode、默认值填充与进程内索引，属服务策略；
> 服务私有哨兵（`ErrRuleNotFound` 等 7 个）只经 wire code 消费，也不进契约。
> **零 I/O、零时钟**：包内无构造器；`CreatedAt` 只是被承载的字段，不参与 hash（ADR-0004）。
> **scope 语义（2026-11-11 主任裁决，正式口径）**：进程级策略源的选择顺序是 `global` → `strategy`
> （global 提供组合级基线，strategy 提供单策略覆盖；回退是**正常优先级语义**，不是兜底）；
> `account` / `symbol` 不参与进程级选择。选中 scope 内**四类规则各恰好一条**，缺一类或同类多条 ⇒ 拒。
> 三族新规则（`parameter_bounds` / `governance_blacklist` / `overnight_budget`）是**可选**族
> （ADR-046 D1）：出现时至多一条/类/scope，缺它们不改变上面这条旧四类口径；
> 「至多一条 + params 词典 + 版本哈希」的扩展校验在消费方（ADR-046 D2）。
> `params` 的严格解码（未知键拒收）在消费方，冻结词典归 `tellurion-risk`；本包只做规范化与体积上限。
>
> **v0.13.0 是「有意扩张」，不是形状漂移**（MINOR）：`parameter_bounds` 族补三个**可选**熔断阈值
> （I-V36.P2 / ADR-046 D5，**不新增第四族**），新增 `BlacklistList.Hash` 这份名单内容的**唯一**
> 规范化编码（此前只有 core 一侧实现，risk 侧只校验格式）。判据 —— 旧四类与 `parameter_bounds`
> 必填 8 键的编码一个字没动：`TestGoldenVector_SnapshotHash` 的 `14ecab86…` 与
> `TestParameterBounds` 的 `873523e7…` 两份向量**零改动**；域标签仍是
> `tellurion.risk_snapshot_hash.v1`（不升 v2）。

| 符号 | 类别 | 稳定性 | 错误语义 / 判据 |
|---|---|---|---|
| `DomainSnapshotHash` | const | **frozen** | `"tellurion.risk_snapshot_hash.v1"`。改它 = 全历史 `risk_rules_hash` 作废（`tellurion-risk:docs/db-schema.md` §5）；要改必须 ADR 级裁决并升 v2 |
| `MaxParamsBytes` | const | **frozen** | `65536`（规则参数 JSON 上限，超限 fail-loud 不截断）。⚠️ **与 `engine/` 的 `MaxParamsBytes`（4096，wasm `initialize` 的 params 区）同名不同值不同义**，禁止为「统一」改成 4096——会拒掉今天所有合法快照 |
| `RuleType` | type | **frozen** | 冻结枚举（`string` 底层）。旧读者遇未知类型必须 fail-closed 拒收；新增取值 = MINOR，改既有语义 = breaking |
| `RuleTypePositionSizing` | const | **frozen** | `"position_sizing"`，与 risk 仓逐字一致 |
| `RuleTypeStopLoss` | const | **frozen** | `"stop_loss"` |
| `RuleTypeRegime` | const | **frozen** | `"regime"` |
| `RuleTypeTakeProfit` | const | **frozen** | `"take_profit"` |
| `RuleTypeParameterBounds` | const | stable | `"parameter_bounds"`（V-33.P2 / ADR-046 D1）。**可选族**：至多一条/scope，缺失不破坏 `ValidateScope` |
| `RuleTypeGovernanceBlacklist` | const | stable | `"governance_blacklist"`（V-31.P2 / ADR-046 D1）。**可选族**：至多一条/scope；params 关键字段 `list_id` / `list_version_hash` / `as_of` / `source_policy`，名单条目按 `list_version_hash` 内容寻址、不在快照内联 |
| `RuleTypeOvernightBudget` | const | stable | `"overnight_budget"`（V-32.P2 / ADR-046 D1）。**可选族**：至多一条/scope；params 关键字段 `threshold_set_version` / `exposure_cap_multiplier` / `leverage_cap` / `conservative_default`（缺数据默认降仓，不是放行） |
| `Scope` | type | **frozen** | 规则适用范围（`string` 底层）。⚠️ 与 `engine/` 的 `ScopeSymbol`（`StrategyScope` 的取值 `"symbol"`，指每实例绑定一个 symbol）**不是同一个概念**，禁止用类型别名互转 |
| `ScopeGlobal` | const | **frozen** | `"global"` |
| `ScopeAccount` | const | **frozen** | `"account"` |
| `ScopeStrategy` | const | **frozen** | `"strategy"` |
| `ScopeSymbol` | const | **frozen** | `"symbol"` |
| `Scope.Valid` | method | stable | 纯函数：是否在冻结四值内（ADR-0004）。零值 `""` → `false` |
| `Scope.ProcessLevel` | method | stable | 纯函数：该 scope 是否参与进程级策略源选择。`global` / `strategy` → `true`；`account` / `symbol` 及未知值 → `false`（2026-11-11 裁决） |
| `SnapshotRule` | type | stable | 六字段：`RuleID` / `Revision` / `Scope` / `Type` / `Params`（`json.RawMessage`，须为 JSON 对象）/ `VersionHash`。**字段顺序即位置化字面量的顺序** |
| `Snapshot` | type | stable | 三字段：`RiskRulesHash` / `Rules` / `CreatedAt`。内容寻址：同 hash 同字节，原地改内容禁止 |
| `Snapshot.Clone` | method | stable | 深拷贝 `Rules` 与每条 `Params`，避免与 Store / 来源共享可变内存 |
| `Snapshot.Hash` | method | **frozen** | 由 `Rules` 派生 `risk_rules_hash`：按 `rule_id` 升序、长度前缀帧、逐条六字段。**不含** `CreatedAt` 与 `RiskRulesHash`（后者只参与 `Verify`）。错误族：空快照 / 重复 `rule_id` / 缺 `rule_id` / `Revision <= 0` / 缺 `version_hash` / 非法 params → `ErrInvalidParams`；未知 `Type` → `ErrInvalidRuleType`；未知 `Scope` → `ErrInvalidScope` |
| `Snapshot.Verify` | method | stable | 重新 derive 并与 `RiskRulesHash` 比对；不符 → `ErrSnapshotMismatch`（fail-loud，不吞、不回退） |
| `Snapshot.ValidateScope` | method | stable | 纯结构校验：指定 scope 下**四类规则各恰好一条**；缺一类或同类多条 → `ErrInvalidParams`，未知 scope → `ErrInvalidScope`，未知 type → `ErrInvalidRuleType`。不做 decode / 默认值 / 进程内索引；`global → strategy` 的 fallback 选择仍属服务策略（2026-11-11 裁决） |
| `ErrInvalidRuleType` | var | stable | `"rule type is not in the frozen enum"`（文案与 risk 逐字一致） |
| `ErrInvalidScope` | var | stable | `"scope is not in the frozen enum"` |
| `ErrInvalidParams` | var | stable | `"rule params are invalid"` |
| `ErrSnapshotMismatch` | var | stable | `"snapshot hash does not match content"` |
| `ParameterBounds` | struct | stable | `parameter_bounds` 族的 params 形状（V-33.P2 / ADR-046 D1）。必填 7 键：`max_position_weight` / `max_leverage` / `stop_loss_min` / `stop_loss_max` / `industry_exposure_cap` / `style_exposure_cap` / `bounds_version`；**可选**三键（`v0.13.0`，I-V36.P2 / ADR-046 D5）：`max_drawdown_limit` / `daily_loss_limit`（`*float64`，`(0,1]`）、`consecutive_loss_limit`（`*int`，`>= 1`）。指针 = 三态：缺键 / `null` = **未登记**（消费方按保守默认并告警），显式 `0` 是**非法值**（比例阈值的 0 = 一有亏损就熔断，与「停用」正好相反）。**`daily_turnover_cap` 自 `v0.17.0` 起是 `*float64` 且 fail-closed（AD-10）**：nil = 未配置 ⇒ **拒跑**（`Validate` 返回 `ErrInvalidParams`），**禁止读成「不限」**；`> 0` = 生效上限；`0` / 负数 / NaN / Inf = 非法。**可选 `participation_cap`（`v0.22.0`，I-V34 流动性门的上限来源）**：`*float64`，`(0,1]`；缺键 / `null` = **未登记**（流动性门不在适用集，消费方不得启用它，**也不得读成「参与率无限」**，但**不是**配置缺失、不拒跑）；显式 `0` / 负数 / NaN / Inf / `> 1` = 非法。它**不能**用 `daily_turnover_cap` 顶替：一个占自己净值、一个占市场成交量，量纲不同。键集合由 `TestParameterBoundsFrozenParamKeys` 钉死 |
| `ParameterBounds.Validate` | method | stable | 校验边界自洽：缺 `bounds_version` / 权重类不在 `(0,1]` / 杠杆 `<1` / 止损区间倒序 / 换手 `<=0` / 熔断阈值越界 / `participation_cap` 显式越界 ⇒ `ErrInvalidParams`。纯函数 |
| `ParameterBounds.MissingCircuitThresholds` | method | stable | 纯函数（`v0.13.0`）：返回**未登记**的熔断阈值键名，按冻结顺序（`max_drawdown_limit` → `daily_loss_limit` → `consecutive_loss_limit`），全登记时 `nil`。消费方据此落实「阈值缺失→默认保守并告警」；契约**不**在此拍默认常数值（默认松紧属消费侧策略） |
| `ParseParameterBounds` | func | stable | 严格解码 `parameter_bounds` 的 params：`DisallowUnknownFields` + 尾部内容检查 + `Validate`；未知键 / 缺键 / 非对象 / 尾部多余一律 `ErrInvalidParams`（fail-closed） |
| `RuleTypeParameterBounds` | const | stable | `"parameter_bounds"`（见上 `RuleTypeParameterBounds` 行） |
| `DomainBlacklistListHash` | const | **frozen** | `"tellurion.risk_blacklist_list.v1"`（`v0.13.0`）。名单内容 `list_version_hash` 的域标签；改它 = 已登记 hash 全部作废（core 的名单解析会一律「哈希不符」→ fail-closed 拒单），要改须 ADR 级裁决并升 v2 |
| `BlacklistEntry` | struct | stable | 名单条目 9 字段（`symbol` / `reason` / `source` / `announce_time` / `effective_from` / `expires_at` / `severity` / `reviewer` / `status`）。**字段顺序即字节顺序**：`BlacklistList.Hash` 按本结构体固定字段序编码，重排或加字段会改变已登记的 `list_version_hash` |
| `BlacklistList` | struct | stable | 一份按 `list_version_hash` 内容寻址的名单内容：`ListID` + `Entries`。`ListID` **不参与** `Hash()`（内容寻址的对象是条目本身，`list_id` 由快照 params 单独钉住并由消费方比对） |
| `BlacklistList.Hash` | method | stable | 由名单内容派生 `list_version_hash`（64 位小写 hex）：条目按 `symbol` 升序 → 每条按固定字段序 `json.Marshal`（三个时间先折 UTC）→ `len(key):key=len(value):value\n` 长度前缀帧，首帧为域标签裸写一行。畸形内容（缺 symbol/reason/source、缺公告时间或有效期、有效期倒序、未知状态、重复 symbol）⇒ `ErrInvalidParams`（**畸形名单不得被当成「没有名单」**）。黄金向量 `c25143ab…` 取自 core `pkg/risk.BlacklistList.Hash()` 实测 |
| `BlacklistStatusActive` | const | stable | `"active"`（冻结词表，与 risk / core 同词）。`removed` 之外的状态一律拒 |
| `BlacklistStatusRemoved` | const | stable | `"removed"`：复核/申诉后的显式移除态，不再拦截 |

### `run/` — 包 `run`（编排 wire 面四份形状；2026-11-07 CT-04 新建，`v0.8.0`；`v0.24.0` 加测试窗锁）

> **字段名 / 可空性 / 声明顺序逐字冻结**：前三份形状分别对应
> `tellurion-orchestration:internal/httpapi/workers.go` 的 `claimView`、
> `internal/httpapi/provenance.go` 的 `provenanceView`、`internal/httpapi/parents.go` 的提交请求族。
> 改任一处 = breaking（已上 wire 的字节改变）。语义与对拍判据见 §5.7。
> 第四份是测试窗锁的签发 / 复判载荷（`v0.24.0`，V-27.P3）：**算法只有 core 一份**
> （`walkforward.LockTestWindows` / `(*OOSLock).Verify`），本仓只收形状与必填判据 ——
> 不切窗、不解析默认值、不算 `digest`、不判某折是否泄漏。
> **不迁**（按 CT-04 ④）：`RunRecord` / `ParentRecord` / `WorkerRecord`（队列与租约状态机）、
> `jobView` / `parentView` / `parentChildView` / `parentCountsView`（编排读面投影）、
> `ArtifactStore`（带写语义）、`run_artifacts` 的 DDL。包内**零 I/O、零时钟、零 decode**。

| 符号 | 类别 | 稳定性 | 错误语义 / 判据 |
|---|---|---|---|
| `ClaimView` | type | stable | 7 字段：`RunID` / `RunSpec`（`json.RawMessage`，完整 RunSpec 原样字节）/ `Attempts` / `MaxAttempts` / `LeaseUntil`（`*time.Time`，出 `null`）/ `CancelRequested` / `ParentJobID`（**`omitempty`**：普通 run 不出现该键） |
| `ProvenanceView` | type | stable | 15 字段（`run_id` … `created_at`）。`ArtifactURI` / `ArtifactHash` / `VersionHash` / `Seed` / `ResultStatus` / `CreatedAt` 为指针，**出 `null` 而不是省略键**；`RiskRulesHash` 空串 = 未登记，不是「无规则」 |
| `ParentSubmitRequest` | type | stable | `IdempotencyKey` / `Kind` / `Batch` / `WalkForward`；两个载荷都非 `nil` 或都 `nil` = 歧义请求，由服务侧 400（契约不猜） |
| `ParentBatchRequest` | type | stable | `BaseRunSpec`（`json.RawMessage`）+ `Grid map[string][]json.RawMessage` |
| `ParentWalkForwardRequest` | type | stable | `BaseRunSpec` + `Windows` + `TradingDays []string`（调用方传入的交易日历，契约不自造）+ **`PurgeEmbargo`（`v0.24.0`，必填）**：tag 带 `omitempty`，缺省时**整个键不出现** ⇒ 旧报文字节零改动；缺了由 `Validate` 拒 |
| `ParentWalkForwardRequest.Validate` | method | stable | `v0.24.0` 新增（纯加法，此前无调用方）：`Windows.Validate` + 隔离带必填（nil 即拒）且合计 ≥1；错误由父作业服务映射成 400 |
| `ParentWindows` | type | stable | `TrainDays` / `TestDays` / `StepDays` / `MinTrainDays`。**AD-5（`v0.17.0`）**：四个字段是 **`*int`**，与 `domain.WalkForwardParams` 同口径 —— nil = 未提供（按默认）；显式 `0` / 负数非法（`Validate` 拒） |
| `ParentWindows.Validate` | method | stable | nil 放行（按默认），非 nil 必须 `> 0`；错误由父作业服务映射成 400 |
| `PurgeEmbargoSpec` | type | stable | `purge_days` + `embargo_days`（均按**交易日**计）。**零值不是「未配置」而是「没有隔离带」**：走本包载荷的路径必须显式给出且合计 ≥1。与 core `walkforward.PurgeEmbargoSpec` 同名同义同字节，本包是唯一共享定义 |
| `PurgeEmbargoSpec.Gap` | method | stable | `purge_days + embargo_days`：训练末尾与测试开头之间应当空出的交易日总数 |
| `PurgeEmbargoSpec.Validate` | method | stable | 负数拒（两项分别点名）；合计 `< 1` 拒 —— 没有隔离带的计划不能当样本外证据（V-27.P2 的失败条件） |
| `LockedFold` | type | stable | 锁定下来的一折：`fold` / `train_start` / `train_end` / `test_start` / `test_end`（日期一律 `2006-01-02`；时间戳精度在折边界上没有意义） |
| `WindowParams` | type | stable | **解析后**的切窗生效值（四个 `int`，默认值已折进来）。与请求侧 `ParentWindows` / `domain.WalkForwardParams` 的 `*int` 三态刻意不同：锁档里不存在「未提供」——「锁定用默认」与「锁定用显式 250」是同一份口径、同一个指纹 |
| `OOSLock` | type | stable | 锁定档四件套：`walk_forward_params` + `purge_embargo` + `folds` + `digest`。契约层**不复算 `digest`**：复算是签发方 `Verify` 的算法，在这里再造一份就会在算法变更时留下「契约说自洽、签发方说被改写」的锁 |
| `WindowLockRequest` | type | stable | 签发 / 复判请求：`trading_days`（**非空**）+ `walk_forward_params`（nil 字段 = 按默认）+ `purge_embargo`（**必填**，nil 即拒）+ `test_window_lock`（`omitempty`：省略 = **签发新锁**，非空 = **复判既有锁**） |
| `WindowLockRequest.Validate` | method | stable | 日历非空、切窗参数按 AD-5 口径（显式 `0` / 负数拒）、隔离带必填且合法。默认值合并与关系式（`min_train_days <= train_days`）仍归签发方的 `ResolveWindowParams`，契约层不替它猜 |
| `WindowLockResponse` | type | stable | 回执：`test_window_lock` + `oos_status`（`locked` / `unlocked`）+ `oos_valid` + `issued_at`（RFC3339）。**两个判据由签发方写入，不由调用方自评**；只有 `locked` + `true` 的报告才可以当样本外证据 |
| `ChildKeyPrefix` | const | **frozen** | `"parent"`：子 run 幂等键的保留前缀；调用方自造键不得使用 |
| `ChildKeySeparator` | const | **frozen** | `":"`：改它 = 全部子 run 的幂等身份改变（MAJOR） |
| `ChildIdempotencyKey` | func | **frozen** | 纯函数 `parent:<parent_job_id>:<child_index>`；逐字节对齐 `tellurion-orchestration:internal/parents/service.go`。改规则 = MAJOR |
| `DataDependency` | struct | stable | V2.0 W0 (see file comments and section 5) |
| `FeatureRequirement` | struct | stable | V2.0 W0 (see file comments and section 5) |
| `ParamSchema` | struct | stable | V2.0 W0 (see file comments and section 5) |
| `ParamType` | type | stable | V2.0 W0 (see file comments and section 5) |
| `ParamType.String` | method | stable | — |
| `ParamType.Valid` | method | stable | — |
| `ParamTypeBool` | const | stable | — |
| `ParamTypeNumber` | const | stable | — |
| `ParamTypeString` | const | stable | — |
| `StrategyManifest` | struct | stable | V2.0 W0 (see file comments and section 5) |
| `StrategyManifest.FeatureNames` | method | stable | — |
| `StrategyManifest.FeatureRequirement` | method | stable | — |
| `StrategyManifest.Validate` | method | stable | — |

### `broker/` — 包 `broker`（订单 / 成交 / 账户 wire 面；2026-11-07 CT-05 新建，`v0.9.0`）

> **字段名 / 可空性 / 声明顺序逐字冻结**：形状逐字取自
> `tellurion-broker:internal/gateway/model.go`，期望字节由生产类型 `json.Marshal` 打出后逐字节抄入
> `broker/wire_test.go` 与 `conformance/broker_cases.json`。改任一处 = breaking（已上 wire 的字节改变）。
> **不迁**（按 CT-05 ④）：XTP 适配器内部类型（`BusinessType` / `XTPConfig` / `XTPDeps`）、
> `OrderRequest.Fingerprint`（幂等指纹是 broker 的仓储规则，不是 wire 形状）、12 个契约哨兵
> （进程内错误值，HTTP 消费方只看 wire code）。包内**零 I/O、零时钟、零 decode**。
> **三处与 `domain` 的形状差异**见 `api-schema.md` §3.2，**禁止**用类型别名把两侧等同。
>
> **本次是「有意扩张」，不是形状漂移（v0.12.0，MINOR）**：`OrderRequest` / `OrderState` 各加一个
> **可选**字段 `arrival_price`（`*float64` + `omitempty`，指针三态：缺键 / `null` = 未覆盖，显式 `0` = 提供了 0）。
> 判据 —— 缺省该字段时 wire 字节与 `v0.11.0` **逐字节一致**（`broker/wire_test.go` 的 13 条向量零改动），
> `docs/api-surface.txt` 只动了这**两行**结构体指纹、符号数仍为 576（不是新增符号）。
> 加它的理由与消费方见 §5.8；需求来源 `tellurion-broker:docs/TASKS.md` `BROKER-V17-ARRIVAL-PRICE-PASSTHROUGH`。

| 符号 | 类别 | 稳定性 | 错误语义 / 判据 |
|---|---|---|---|
| `Side` | type | stable | **两值** `buy` / `sell`；不是 `domain.Direction` 四值 |
| `SideBuy` | const | stable | `"buy"` |
| `SideSell` | const | stable | `"sell"` |
| `Side.Valid` | method | stable | 是否两值之一；零值 → false |
| `OrderType` | type | stable | **两值** `market` / `limit`；broker 刻意不收 `stop` / `trailing` |
| `OrderMarket` | const | stable | `"market"` |
| `OrderLimit` | const | stable | `"limit"` |
| `OrderType.Valid` | method | stable | 是否两值之一；零值 → false |
| `OrderStatus` | type | stable | **八值**（`pending` / `accepted` / `partially_filled` / `filled` / `cancelled` / `rejected` / `expired` / `unknown`）；不是 run 三值 |
| `OrderPending` | const | stable | `"pending"` |
| `OrderAccepted` | const | stable | `"accepted"`（**受理 ≠ 成交**） |
| `OrderPartiallyFilled` | const | stable | `"partially_filled"` |
| `OrderFilled` | const | stable | `"filled"` |
| `OrderCancelled` | const | stable | `"cancelled"` |
| `OrderRejected` | const | stable | `"rejected"` |
| `OrderExpired` | const | stable | `"expired"` |
| `OrderUnknown` | const | stable | `"unknown"`：**未决**状态，不是拒绝；调用方只能查单 / 对账，禁止重发 |
| `OrderStatus.Valid` | method | stable | 是否八值之一；零值 → false |
| `OrderStatus.Terminal` | method | stable | `filled` / `cancelled` / `rejected` / `expired` → true；`unknown` **不是**终态 |
| `OrderRequest` | type | stable | 8 字段；`quantity` 是**整股 `int`**；`limit_price` 自 `v0.17.0` 起是 **`*float64`**（`omitempty`）：nil = 本单没有限价（市价单必须 nil），非 nil 必须 > 0；`arrival_price` 是**可选指针**（缺键 = 未覆盖，**不写 0 冒充**）。**AD-1 交叉校验**：限价单缺价 400、市价单带价也 400（静默忽略会让人以为有价格保护），见 `Validate` |
| `OrderRequest.Validate` | method | stable | 校验 side / order_type 词表、`quantity > 0`、限价与市价单的 `limit_price` 交叉规则（AD-1）、`arrival_price` 非 nil 时必须有限正数 |
| `OrderAck` | type | stable | 7 字段；`broker_order_id` / `code` / `reason` **`omitempty`**；`accepted_at` 恒出现（非指针） |
| `CancelRequest` | type | stable | 2 字段，都 **`omitempty`**：至少一个非空，优先按 `client_order_id` 幂等 |
| `OrderState` | type | stable | 10 字段；`filled_quantity` / `remaining_quantity` **无 omitempty**（零也出现）；`avg_fill_price` 自 `v0.17.0` 起是 **`*float64`**（`omitempty`）：nil = 尚未成交，非 nil 必须 > 0 且只出现在 `partially_filled` / `filled`（AD-2）；`arrival_price` 同 `OrderRequest`（可选，缺键 = 未覆盖） |
| `OrderState.Validate` | method | stable | 状态与成交价交叉校验（AD-2）：`partially_filled` / `filled` 必须带 `avg_fill_price > 0`；其余状态必须 nil（未成交不是均价 0） |
| `Fill` | type | stable | 11 字段；`broker_order_id` **`omitempty`**；`stamp_tax` 零值也出现 |
| `Position` | type | stable | 7 字段；`quantity` / `available_quantity` 是**整股 `int`**（不是 `domain.Position.Quantity` 的 `float64`） |
| `Cash` | type | stable | `total` / `available`（float64） |
| `Fees` | type | stable | `commission` / `stamp_tax` / `transfer_fee`（float64，零值也出现） |
| `AccountSnapshot` | type | stable | 6 字段；`positions` 空时出 `[]` **不是 `null`**（生产侧恒非 nil） |
| `FlattenedPosition` | type | stable | 7 字段；只放**已真实提交并确认**的平仓成交 |
| `SkippedPosition` | type | stable | 4 字段；未提交 / 被拒 / 状态未知的一律进这里，不得计入 `sold` |
| `EmergencyFlattenResult` | type | stable | 6 字段；`sold` / `skipped` 空时出 `[]`；`sold_total` 是整股 |

### `evidence/` — 包 `evidence`（V2 晋级证据的两类载荷 + 证据包三态；2026-12-01 新建，`v0.18.0`；`v0.27.0` 扩 bundle 类目与聚合形状）

> **为什么在这里**（`CONTRACTS-V2-V43-EVIDENCE-PACK`）：`shadow_comparison` 由
> `tellurion-analytics` 构造、由 `tellurion-orchestration` 校验入账；`oos` 的入账口在
> orchestration、消费方是 core。此前两仓各写一份键名与校验（analytics 的构造器 +
> orch 的 `validate*`），改一边另一边不会红 —— 这就是 ADR 0007 否决方案 A 时记下的
> 「两套真相」风险。形状收进本包后两边引用同一份 `Validate`。
> **不迁**：证据账本行（`run_evidence` 的存储形状与主体校验）、HTTP 状态码与三态到
> 状态码的映射（读面在 orch，消费在 core，B3）；本包只定「什么是合格证据」与
> 「三态各长什么样」。包内**零 I/O、零时钟、零存储**（ADR-0004）。
>
> **三态口径（B2）**：`present` = 读到（ref + hash 齐全）；`absent` = 查到了、没有；
> `unavailable` = 读不到。**禁止**用「200 + 空数组」表示「没有」——`Pack.Validate`
> 直接拒空 items，谁把 `unavailable` 降级成空数组、或把 `absent` 渲染成
> `unavailable`，都会在字段互斥那几条判据上红。

| 符号 | 类别 | 稳定性 | 错误语义 / 判据 |
|---|---|---|---|
| `BasisOutOfSample` | const | stable | `"out_of_sample"`，影子对照的默认口径（与 strategy / core 同词） |
| `BasisInSample` | const | stable | `"in_sample"`：可入账，但闸门不得据此晋级 |
| `ShadowComparisonPayload` | type | stable | 12 字段（`candidate_run_id` / `baseline_run_id` / `baseline_run_spec_hash` / `shadow_spec_hash` / `candidate_version_hash` / `baseline_version_hash` / `report_ref` / `report_hash` / `basis` / `complete` / `metrics_total` / `metrics_failed`）。两个 `*_version_hash` 是**策略身份**版本（B4 新增；run id / run_spec 指纹答不了「是哪一版策略」）。**字段名即证据账本 `kind=shadow_comparison` 的键**，改任一处 = breaking |
| `ShadowComparisonPayload.Validate` | method | stable | 入参 = 证据主体 run。缺字段（含两个版本哈希）/ 裸 `report_ref` / `basis` 词表外 / `complete=false` / `metrics_total<=0` / `metrics_failed` 越界 / 候选 run 与主体不一致 ⇒ 报错（半成品不能冒充结论） |
| `OOSPayload` | type | stable | 12 字段（`candidate_run_id` / `candidate_version_hash` / `basis` / `report_ref` / `report_hash` / `completed` / `passed` / `windows` / `isolation_gap_days` / `train_days` / `test_days` / `step_days`）。**`completed` 与 `passed` 分开**：`completed=true/passed=false` 是合格的失败证据；`candidate_version_hash` 与 `basis` 是 B4 新增 |
| `OOSPayload.Validate` | method | stable | 入参 = 证据主体 run。缺坐标 / 缺候选版本 / `basis` 词表外 / 裸 `report_ref` / `completed=false` / 五个窗口参数任一 `<=0` ⇒ 报错。**0 不是「未提供」**，没有隔离带的样本外结论不是结论 |
| `Status` | type | stable | 三态词表（`string` 底层）：`present` / `absent` / `unavailable` |
| `StatusPresent` | const | stable | `"present"`：读到，必须带 `ref` + `hash` |
| `StatusAbsent` | const | stable | `"absent"`：查询成功、确实没有；必须带 `reason`，不得带 `ref`/`hash` |
| `StatusUnavailable` | const | stable | `"unavailable"`：读不到；必须带 `reason`，不得带 `ref`/`hash`（半读的坐标不得冒充证据） |
| `Status.Valid` | method | stable | 是否三值之一；零值 `""` → false |
| `Class` | type | stable | 证据类别冻结词表（`string` 底层）：`v0.27.0` 起 **8 值闭集**，分两层 —— **run 级四类**（E-V43-1 原口径：`strategy_identity` / `shadow_comparison` / `oos_conclusion` / `v1_elements`）+ **bundle 专有四类**（`batch_event_diff` / `investment_validation` / `technical_validation` / `trial_counts`）。词表合法 ≠ 这一层收它：`Pack` 只收原四类、`Bundle` 只收 7 类 |
| `ClassStrategyIdentity` | const | stable | `"strategy_identity"`（来源 core `run_provenance`，B3 由 core 合并） |
| `ClassShadowComparison` | const | stable | `"shadow_comparison"`（账本 `kind=shadow_comparison`） |
| `ClassOOSConclusion` | const | stable | `"oos_conclusion"`（账本 `kind=oos`；类名与 kind 名不同是既有口径） |
| `ClassV1Elements` | const | stable | `"v1_elements"`（文件报告，B3 由 core 合并）。**run 级专用**：不进 `BundleClasses()`，`Bundle.Validate` 收到即拒 |
| `ClassBatchEventDiff` | const | stable | `"batch_event_diff"`（Batch/Event 差异归因结论，analytics T6a 产出）。**bundle 专有**：`Pack.Validate` 收到即点名拒绝 |
| `ClassInvestmentValidation` | const | stable | `"investment_validation"`（投资验证报告，analytics T6b 产出）。bundle 专有 |
| `ClassTechnicalValidation` | const | stable | `"technical_validation"`（技术验证报告，analytics T6b 产出）。bundle 专有 |
| `ClassTrialCounts` | const | stable | `"trial_counts"`（试验/修订计数快照，orchestration T2 产出）。bundle 专有 |
| `Class.Valid` | method | stable | 是否 8 值之一；零值 `""` → false。注意：`Valid()` 收 8 值，但「哪一层收它」由 `Pack.Validate` / `Bundle.Validate` 分别判 |
| `BundleClasses` | func | stable | `func() []Class`：返回 **bundle 类目的固定顺序拷贝（7 类）** —— `strategy_identity, shadow_comparison, oos_conclusion, batch_event_diff, investment_validation, technical_validation, trial_counts`。返回副本（改它不污染冻结顺序）；**不排序**（顺序本身是契约） |
| `Coverage` | type | stable | bundle 覆盖结论（`string` 底层）三值：`complete` / `incomplete` / `unavailable`。优先级 `unavailable > incomplete > complete` |
| `CoverageComplete` | const | stable | `"complete"`：7 类全 present |
| `CoverageIncomplete` | const | stable | `"incomplete"`：无 unavailable，但至少一类 absent |
| `CoverageUnavailable` | const | stable | `"unavailable"`：至少一类读不到（优先级最高，不得降级成 absent/incomplete） |
| `Coverage.Valid` | method | stable | 是否三值之一；零值 `""` → false |
| `TrialCounts` | type | stable | 7 字段（`source_ref` / `attempts` / `failed` / `inconclusive` / `environment_failed` / `uncovered` / `amendments`）。计数语义是「各状态各几次」，包不派生比率 |
| `TrialCounts.Validate` | method | stable | `source_ref` 非空、各项 `>= 0`、**其余各项之和 `<= attempts`**（同一次试验不得记进两个状态） |
| `Bundle` | type | stable | bundle 读模型 9 字段（`evidence_id` / `content_hash` / `strategy_ref` / `definition_hash` / `protocol_ref` / `items` / `counts` / `coverage` / `unresolved`）。**不落表**（实时聚合） |
| `Bundle.Validate` | method | stable | 身份（`strategy_ref` / `definition_hash` 64 hex / `protocol_ref`）→ `counts` → `coverage` 词表 → `items`（非空、逐条过 `PackItem.Validate`、只收 7 类、**缺类/重复均点名**）→ `coverage` 与 items **机械一致**（不一致即「状态互借」）→ `evidence_id` 等于 `ComputeEvidenceID` → `content_hash` 等于复算值 → `unresolved` 去重升序 |
| `Bundle.ComputeContentHash` | method | stable | 域标签 `tellurion.evidence.bundle_content/v1`；canonical 字段序 `definition_hash, protocol_ref, counts, items`；`items` 按**类名升序**、每条 `class,status,ref,hash,reason`（空值写 `""`）；**排除** `evidence_id` / `content_hash` 自身；返回 64 位小写 hex |
| `ComputeEvidenceID` | func | stable | `func(definitionHash, protocolRef string) (string, error)`：域标签 `tellurion.evidence.bundle_id/v1` + canonical `{"definition_hash","protocol_ref"}`，返回 **32 位小写 hex**（sha256 前 32 字符）。入参为空即拒 |
| `PackItem` | type | stable | 一类证据的读取结论：`class` / `status` / `ref` / `hash` / `reason` + 结论本体 `shadow` / `oos`（B4）。状态与字段互斥（present 要坐标、absent/unavailable 要理由且不得带坐标/结论） |
| `PackItem.Validate` | method | stable | 校验类别与状态词表 + 三者互斥；present 的 `ref` 必须是 `scheme://` 坐标；非 present 不得带结论本体 |
| `PackItem.ValidateConclusion` | method | stable | B4：`present` 的 `shadow_comparison` / `oos_conclusion` **必须**带结论且过各自 `Validate(runID)`，结论的 `report_ref`/`report_hash` 必须与条目 `ref`/`hash` 一致；其余类别不得夹带结论。缺字段即点名，不留给消费方补默认值 |
| `Pack` | type | stable | 证据包读面响应：`run_id` + `items`。**items 不得为空**（空数组无法区分「没有」与「读不到」）；不强制覆盖四类，但列出的每一类都必须带状态 |
| `Pack.Validate` | method | stable | `run_id` 必填、items 非空、同类不得重复、逐项 `PackItem.Validate` + `PackItem.ValidateConclusion(run_id)`。**`v0.27.0` 兼容约束**：`Pack` 是 run 级读面，收到 bundle 专有类（`batch_event_diff` / `investment_validation` / `technical_validation` / `trial_counts`）必须**点名拒绝** —— 词表扩到 8 值不等于 run 包放宽 |

### `promotion/` — 包 `promotion`（8 级晋级阶梯 + 迁移行形状；2026-12-07 新建，`v0.27.0`）

> **为什么在这里**（V3 M2 T1a，设计 `v3-0-m2-implementation-design.md` §3.2）：迁移账本归
> orchestration（新 `run.strategy_promotions`，append-only），但「阶梯有几级、顺序是什么、
> 一条迁移行长什么样、指纹怎么算」是**两个及以上仓必须共享**的形状（orchestration 写账本、
> strategy / core 读面按阶梯渲染）。放在任一服务仓 = 另一仓复制一份阶梯 = 两套真相。
>
> **本包刻意不实现准入（门禁）**：进入每一级需要哪些证据、谁有权批准、回退要不要审计，
> 全部归 orchestration T3。`Validate` 只判形状，**不**判 `from → to` 是否被许可；
> 相邻性由 `Next` / `Prev` 表达给调用方用 —— 在契约层实现门禁会让
> 「契约能过 ⟹ 可晋级」这个假判据成立。
>
> 包内**零 I/O、零时钟、零存储**（ADR-0004）：`DecidedAt` 由调用方给，包不读时钟。

| 符号 | 类别 | 稳定性 | 错误语义 / 判据 |
|---|---|---|---|
| `LadderVersion` | const | stable | `"promotion-ladder/v1"`：阶梯口径版本，写进账本主键 `(definition_hash, ladder_version)`。换阶梯 = 新版本号，不得就地改 |
| `Stage` | type | stable | 晋级阶段（`string` 底层）8 值闭集 |
| `StageDraft` | const | stable | `"draft"`（草稿） |
| `StageResearchReady` | const | stable | `"research_ready"`（研究就绪） |
| `StageEventValidated` | const | stable | `"event_validated"`（事件口径已验证） |
| `StageIndependentlyChallenged` | const | stable | `"independently_challenged"`（已被独立挑战） |
| `StageShadow` | const | stable | `"shadow"`（影子对照） |
| `StageForwardPaper` | const | stable | `"forward_paper"`（前瞻 Paper） |
| `StageChampionCandidate` | const | stable | `"champion_candidate"`（冠军候选） |
| `StageFrozenChampion` | const | stable | `"frozen_champion"`（冻结冠军，终态） |
| `Stages` | func | stable | `func() []Stage`：**8 级固定顺序拷贝**（改副本不污染阶梯） |
| `Stage.Valid` | method | stable | 是否 8 级之一；零值 `""` → false |
| `Stage.Rank` | method | stable | 阶梯序号（`draft`=0 … `frozen_champion`=7）；**非法返回 -1** |
| `Next` | func | stable | `func(Stage) (Stage, bool)`：相邻**下一级**；终态或非法返回 `("", false)`。不得跨级 |
| `Prev` | func | stable | `func(Stage) (Stage, bool)`：相邻**上一级**；首级或非法返回 `("", false)` |
| `Transition` | type | stable | 迁移行 9 字段（`definition_hash` / `from` / `to` / `actor` / `reason` / `evidence_id` / `evidence_hash` / `evidence_refs` / `decided_at`），append-only：回退也是一条新行 |
| `Transition.Validate` | method | stable | **只判形状**：`definition_hash` 64 hex、`from`/`to` 合法且 `from != to`、`actor`/`reason` 非空、`evidence_id` 32 hex、`evidence_hash` 64 hex、`evidence_refs` 非空且每项 `scheme://` 且去重升序、`decided_at` 为 RFC3339 **UTC 秒级 `Z` 结尾** |
| `Transition.ContentHash` | method | stable | 域标签 `tellurion.promotion.transition/v1`；canonical 字段序 = 结构体声明序（`…, evidence_refs, decided_at`）；返回 64 位小写 hex。不排序、不改值 |

### `review/` — 包 `review`（双重复核声明；2026-12-07 新建，`v0.28.0`）

> **为什么在这里**（V3 M2 T1b，设计 `v3-0-m2-implementation-design.md` §3.3）：复核声明入
> `run.promotion_reviews`（orchestration 写），读面与准入判定散在 orchestration / strategy，
> 两仓各写一份「声明长什么样」就是两套真相。声明是「声明 + 证据坐标」，**不是 RBAC**：
> 角色只有 `reviewer` / `approver`，同一人不得兼任的**分离规则归 T3 / T4**，
> 本包只判形状（链 / 角色 / 决策闭集、报告与挑战坐标按决策必填、时刻口径）。
> 包内**零 I/O、零时钟、零存储**（ADR-0004）。

| 符号 | 类别 | 稳定性 | 错误语义 / 判据 |
|---|---|---|---|
| `Chain` | type | stable | 复核链（`string` 底层）两值闭集 |
| `ChainInvestment` | const | stable | `"investment"`（投资验证链） |
| `ChainTechnical` | const | stable | `"technical"`（技术验证链） |
| `Chain.Valid` | method | stable | 是否两值之一；零值 `""` → false |
| `Role` | type | stable | 声明者角色（`string` 底层）两值闭集；分离规则不在本包判 |
| `RoleReviewer` | const | stable | `"reviewer"`（按链签结论的复核人） |
| `RoleApprover` | const | stable | `"approver"`（对整体晋级做人类批准） |
| `Role.Valid` | method | stable | 是否两值之一；零值 `""` → false |
| `Decision` | type | stable | 复核结论（`string` 底层）四值闭集 |
| `DecisionApproved` | const | stable | `"approved"`（通过；必须带报告坐标，理由可空） |
| `DecisionRejected` | const | stable | `"rejected"`（否决；必须带报告坐标与理由） |
| `DecisionChallenged` | const | stable | `"challenged"`（挑战；必须带 ≥1 挑战坐标与理由） |
| `DecisionIncomplete` | const | stable | `"incomplete"`（未完成；报告坐标可空，理由必填） |
| `Decision.Valid` | method | stable | 是否四值之一；零值 `""` → false |
| `Attestation` | type | stable | 复核声明 12 字段（`review_id` / `chain` / `definition_hash` / `evidence_id` / `reviewer` / `role` / `decision` / `reason` / `report_ref` / `report_hash` / `challenge_refs` / `decided_at`）。append-only：同一 `(definition_hash, chain, role)` 的最新声明是当前结论 |
| `Attestation.Validate` | method | stable | 词表 → `review_id` 32 hex / `definition_hash` 64 hex / `evidence_id` 32 hex / `reviewer` 非空 → 报告（`approved`/`rejected` 必填且 `report_ref` 含 `://`、`report_hash` 64 hex）→ 理由（除 `approved` 外必填）→ 挑战坐标（`challenged` ≥1、`scheme://`、去重升序；其余决策不得夹带）→ `decided_at` RFC3339 UTC 秒级 `Z` → 复算 `review_id` 一致性。**不判角色分离** |
| `Attestation.ComputeReviewID` | method | stable | 用声明自身的七项身份字段委托包级函数 |
| `ComputeReviewID` | func | stable | `func(chain, definitionHash, evidenceID, reviewer string, role, decision, decidedAt string) (string, error)`：域标签 `tellurion.review.attestation_id/v1`，canonical **字母序** `chain, decision, decided_at, definition_hash, evidence_id, reviewer, role`，返回 **32 位小写 hex**。词表非法 / 身份为空 / 时刻不合口径即拒；`reason` 与报告坐标不进身份 |

### `forwardpaper/` — 包 `forwardpaper`（前瞻 Paper 预注册 / 状态 / 日循环行；2026-12-07 新建，`v0.28.0`）

> **为什么在这里**（V3 M2 T1b，设计 §3.4）：`run.forward_paper_specs` / `run.forward_paper_runs`
> 归 orchestration，但 spec 与日循环行是 orchestration 写、core / 读面共用的 wire 形状。
> **本包不实现日循环、不做幂等、不判回退**：按日调度、`(paper_id, trading_day)` 唯一、
> 停止只触发一次、中断回退到 `shadow` 全归 T7 / T8。`Spec.Validate` 只判「预注册是否填齐、
> 阈值是否在量纲内」，**不**判策略是否有资格开跑。包内**零 I/O、零时钟、零存储**。

| 符号 | 类别 | 稳定性 | 错误语义 / 判据 |
|---|---|---|---|
| `State` | type | stable | 前瞻 Paper 状态（`string` 底层）五值闭集 |
| `StateRegistered` | const | stable | `"registered"`（已注册、未开跑） |
| `StateRunning` | const | stable | `"running"`（日循环运行中） |
| `StateStopped` | const | stable | `"stopped"`（按预注册条件停止，等待人类确认完成或中止） |
| `StateCompleted` | const | stable | `"completed"`（正常完成，人类确认） |
| `StateAborted` | const | stable | `"aborted"`（中止，带原因；不得自动回 `running`） |
| `State.Valid` | method | stable | 是否五值之一；零值 `""` → false |
| `StopKind` | type | stable | 停止条件类别（`string` 底层）六值闭集 |
| `StopMaxDrawdown` | const | stable | `"max_drawdown"`（阈值 ∈ (0,1]） |
| `StopTrackingError` | const | stable | `"tracking_error"`（阈值 ∈ (0,1]） |
| `StopDataGapDays` | const | stable | `"data_gap_days"`（阈值 ≥ 1 且整数天） |
| `StopCostDrift` | const | stable | `"cost_drift"`（阈值 ∈ (0,1]） |
| `StopMaxCalendarDays` | const | stable | `"max_calendar_days"`（阈值 ≥ 1 且整数天） |
| `StopManual` | const | stable | `"manual"`（人工停止，**threshold 必须为 0**） |
| `StopKind.Valid` | method | stable | 是否六值之一；零值 `""` → false |
| `StopCondition` | type | stable | 一条停止条件：`kind` / `threshold` / `note`（`note` 可空） |
| `StopCondition.Validate` | method | stable | 类别合法、阈值有限（NaN / Inf 拒）；`manual` 必须 0；比率类 ∈ (0,1]；天数类 ≥ 1 且 `math.Trunc == v` |
| `Spec` | type | stable | 预注册 spec 15 字段（身份 / 账户 / 窗口 / 七个引用 / `stop_conditions` / 注册人与时刻 / `spec_hash`）。未注册（`spec_hash` 空 / 停止条件空）不得启动 |
| `Spec.Validate` | method | stable | 9 项引用与身份非空 → `definition_hash` 64 hex → 日期 `YYYY-MM-DD` 且 `start <= end` → `registered_at` RFC3339 UTC 秒级 `Z` → 停止条件 ≥1、逐条 `Validate`、类别不重复 → `spec_hash` 64 hex 且等于复算值 |
| `Spec.ComputeSpecHash` | method | stable | 域标签 `tellurion.forwardpaper.spec/v1`；canonical **字段序 = 声明序**（不含 `spec_hash` 自身）；`stop_conditions` 按 `kind` **升序排副本**（集合语义，不改原切片、书写顺序不改变指纹）；每条 `kind, threshold, note`（空备注写 `""`）；返回 64 位小写 hex |
| `RunRecord` | type | stable | 日循环一行：`paper_id` / `trading_day` / `state` / `run_id` / `decision_id` / `filled` / `error_code` / `error_message`。`(paper_id, trading_day)` 唯一由 T7 保证 |
| `RunRecord.Validate` | method | stable | `paper_id` 非空、`trading_day` 为 `YYYY-MM-DD`、`state` 五值、`filled >= 0`；`stopped` / `completed` / `aborted` 时 `error_code` / `error_message` 至少一个非空（停止条件触发可用 `error_code="stop_condition"`） |

### `frozen/` — 包 `frozen`（冠军冻结点；2026-12-07 新建，`v0.28.0`）

> **为什么在这里**（V3 M2 T1b，设计 §3.5）：`frozen_champions` 归 strategy（只追加），
> 但冻结节同时被 orchestration 的晋级门禁与 core 的读面引用。「哪些字段齐全、
> 两个指纹怎么算」是 ≥2 仓共享的形状。**本包不做冻结期写入拒绝与解冻审计**：
> 那需要存储状态，归 strategy T4；本包零 I/O、零时钟、零存储。

| 符号 | 类别 | 稳定性 | 错误语义 / 判据 |
|---|---|---|---|
| `Champion` | type | stable | 冻结节 11 字段（`freeze_id` / `definition_hash` / `artifact_hash` / `version_hash` / `protocol_ref` / `evidence_id` / `evidence_hash` / `review_refs` / `approved_by` / `approved_at` / `set_hash`）。只追加；解冻是另一条审计 |
| `Champion.Validate` | method | stable | `freeze_id` 32 hex → 四个内容 hash 64 hex → `protocol_ref` / `approved_by` 非空 → `evidence_id` 32 hex → `review_refs` **≥2**、每项 `scheme://`、去重升序 → `approved_at` RFC3339 UTC 秒级 `Z` → `set_hash` 64 hex 且等于复算值 → `freeze_id` 等于复算值 |
| `Champion.ComputeSetHash` | method | stable | 域标签 `tellurion.champion.frozen_set/v1`；canonical **字母序** `approved_at, approved_by, artifact_hash, definition_hash, evidence_hash, evidence_id, protocol_ref, review_refs, version_hash`（不含 `set_hash` 自身）；`review_refs` 排副本；返回 64 位小写 hex |
| `ComputeFreezeID` | func | stable | `func(setHash, approvedBy, approvedAt string) (string, error)`：域标签 `tellurion.champion.freeze_id/v1`，canonical **字母序** `approved_at, approved_by, set_hash`，返回 **32 位小写 hex**。`set_hash` 必须 64 hex、批准人与时刻非空且合口径 |

### `shadow/` — 包 `shadow`（影子对照的五项口径锁；2026-12-01 自 core 下沉，`v0.23.0`）

> **为什么在契约里**：这个指纹有三个跨仓消费方 —— orchestration 搬运、core 闸门校验、
> analytics 装证据。任一仓私有一份实现就是两套真相；而两仓的 `go.mod` 只有
> contracts/kit，反向 import core 会破坏依赖方向，所以唯一落点是契约。
>
> **编码逐字节冻结（v1）**：`Lock` 产出的 `Hash` 是五项渲染串（`window:…;universe:…;cost:…;matching:…;turnover:…;`）
> 的直接 sha256，**不带域标签**。与 `engine.Canonical` 的域标签纪律刻意不同：core 在换手门
> 接线前已用同一编码产出过锁档（黄金向量 `2779306d…`），加域标签 = 全量作废，必须升 `v2`
> 并双跑过渡，不能就地改。
>
> **换手项是显式状态，不是指针 nil**：`attached`（带队上限）/ `not_attached`（本部署未接换手门）
> 两种合法表态；零值（未表态）、`attached` 缺上限、`0` / 负数 / NaN / Inf、`not_attached` 却带上限
> 一律拒绝。**未接入不折成 0、也不折成无穷** —— 那会把「没有这道门」与「门开到某档」混成同一个指纹。

| 符号 | 类别 | 稳定性 | 错误语义 / 判据 |
|---|---|---|---|
| `Caliber` | type | stable | 口径输入：`RunSpec`（`engine.RunSpecInput`，五项里除换手外都从这里读）+ `Turnover`（换手项，不在 run_spec 里，单独显式给） |
| `Spec` | type | stable | 锁定的五项（`time_window` / `universe` / `cost` / `matching` / `turnover`）+ `hash`。值语义：`Lock` 存副本，发出后改不动 |
| `Spec.Verify` | method | stable | 先用锁内五项重算并比对 `hash`（不符 ⇒ 「锁档后被改写」，**先于**逐项比对发现），再用新口径 `Lock` 并逐项点名（时间窗/标的池/成本/撮合/换手上限）；空 `hash` ⇒ 不是「同口径证明」 |
| `Turnover` | type | stable | 换手项值对象：`state` + `cap`（仅 `attached` 时非 nil）。四态见上文 |
| `TurnoverState` | type | **frozen** | 表态词表（`string` 底层）。新增取值 = MINOR，改既有取值语义 = breaking |
| `TurnoverAttached` | const | **frozen** | `"attached"` |
| `TurnoverNotAttached` | const | **frozen** | `"not_attached"`：本部署回测路径未接换手门 —— 显式事实，不是缺失值 |
| `AttachedTurnover` | func | stable | 构造「已接入 + 上限」；非法值不在此拒、不钳制，由 `Lock` 统一点名 |
| `NotAttachedTurnover` | func | stable | 构造「未接入」显式状态 |
| `Lock` | func | stable | 锁口径：缺时间窗 / 缺标的池 / 换手未表态 ⇒ 拒绝（口径未定义 ≠ 口径相同）；成功则写入 `hash` |

### `research/` — 包 `research`（V3 M0 研究协议的四对象 + refs/context + canonical/hash；2026-12-06 新建，`v0.25.0`）

> **纯形状 + canonical/hash + 严格校验**：ResearchSpec / UniverseSpec / LabelSpec /
> ResearchProtocol 的最小字段，以及 ProtocolRef / ResearchContext 坐标。WFA 计划复用
> `domain.WalkForwardParams`，隔离带复用 `run.PurgeEmbargoSpec`，指标名与 core
> WalkForwardReport 逐字一致；**不复制**切窗、锁档、purge/embargo、指标或证据账算法。
>
> **M0 诚实口径**：`registration_mode` 只允许 `retrospective_replay`，
> `evidence_eligibility` 只允许 `research_only`，Universe 的 `pit_assertion` 只允许
> `not_asserted`。未知字段 / 未知枚举 / 非 `v1` 版本 / `content_hash` 缺失或不符一律
> fail-closed（严格解码 + Validate）。语义与黄金向量见 §5.12。

| 符号 | 类别 | 稳定性 | 错误语义 / 判据 |
|---|---|---|---|
| `DomainResearchSpecHash` | const | **frozen** | `"tellurion.research.research_spec/v1"`。改它 = 已登记 ResearchSpec hash 全部作废；要改须升 v2 |
| `DomainUniverseSpecHash` | const | **frozen** | `"tellurion.research.universe_spec/v1"` |
| `DomainLabelSpecHash` | const | **frozen** | `"tellurion.research.label_spec/v1"` |
| `DomainResearchProtocolHash` | const | **frozen** | `"tellurion.research.research_protocol/v1"` |
| `DomainProtocolRefHash` | const | **frozen** | `"tellurion.research.protocol_ref/v1"`：ProtocolRef 三元组自身身份 hash 的域标签（不写回 `content_hash`） |
| `VersionV1` | const | **frozen** | `"v1"`：M0 唯一允许的 spec/ref/protocol 版本；空串、v2、latest 一律拒 |
| `RegistrationMode` | type | stable | 注册方式词表（`string` 底层）；M0 只有 retrospective_replay |
| `RegistrationRetrospectiveReplay` | const | **frozen** | `"retrospective_replay"`：事后协议化重放，**不是**事前预注册 |
| `EvidenceEligibility` | type | stable | 证据资格词表；M0 只有 research_only |
| `EvidenceResearchOnly` | const | **frozen** | `"research_only"`：研究证据，不具备 champion 资格 |
| `MembershipRule` | type | stable | 票池成员规则词表；M0 只有 explicit_symbols |
| `MembershipExplicitSymbols` | const | **frozen** | `"explicit_symbols"`：成员由显式 symbols 逐票给出；显式≠PIT 合格 |
| `PITAssertion` | type | stable | Universe 的 PIT 自我声明词表；M0 只有 not_asserted |
| `PITNotAsserted` | const | **frozen** | `"not_asserted"`：不得冒充历史 Universe PIT 合格；bar 读取仍走 data 的 ReadBarsAsOf |
| `LabelType` | type | stable | 标签用途词表；M0 只有 rule_strategy_evaluation |
| `LabelRuleStrategyEvaluation` | const | **frozen** | `"rule_strategy_evaluation"`：规则策略**评估**标签，不是训练标签 |
| `LabelWindow` | type | stable | 标签窗口词表；M0 只有 train_test_fold |
| `LabelWindowTrainTestFold` | const | **frozen** | `"train_test_fold"`：逐折 test 窗 |
| `CountingRuleAttempts` | const | **frozen** | `"attempts"`：trial 预算计数规则唯一取值 —— `max_trials` 计入 attempt/提交次数（含失败与重试），不是仅 `trial_id` 去重数 |
| `MaxDecimalPlaces` | const | **frozen** | `6`：数字标量最大小数位数；超出即拒，**不四舍五入** |
| `MetricName` | type | stable | 评估指标名字词表；与 core WalkForwardReport 字段名逐字一致 |
| `MetricAvgTestSharpe` | const | **frozen** | `"avg_test_sharpe"` |
| `MetricAvgTestReturn` | const | **frozen** | `"avg_test_return"` |
| `MetricAvgDegradation` | const | **frozen** | `"avg_degradation"` |
| `MetricOverallPass` | const | **frozen** | `"overall_pass"`（core 的总体通过布尔） |
| `ErrInvalidSpec` | var | stable | 形状不自洽（缺字段、日期倒序、重复 symbol、refs 不完整等） |
| `ErrInvalidVersion` | var | stable | 版本缺失或不在 M0 冻结版本（仅 v1） |
| `ErrInvalidEnum` | var | stable | 枚举值不在冻结词表 |
| `ErrHashMissing` | var | stable | `content_hash` 缺失或不是 64 位小写 hex |
| `ErrHashMismatch` | var | stable | 声称的 `content_hash` 与重算值不一致 |
| `ErrUnknownField` | var | stable | 严格解码遇到未登记字段（`DisallowUnknownFields`） |
| `ResearchSpec` | struct | stable | 20 字段：id / version / owner / 问题 / 经济假设 / 反例 / 资产/账户/基准 / 期限 / 容量/风险预算 / 禁止范围 / 数据/决策权 / 审批策略 / 注册方式 / 证据资格 / content_hash。`counter_hypotheses` ≥1 且 canonical 升序；`asset_scope` 保持声明顺序；`forbidden_scope` 可空但 nil 拒 |
| `ResearchSpec.CanonicalBytes` | method | stable | 返回固定字段序、无空白的 canonical JSON 字节（不含 `content_hash`）；形状不自洽即错误 |
| `ResearchSpec.Hash` | method | stable | 派生 `content_hash`：`lower_hex(sha256(domain_tag + "\n" + canonical))` 的纯函数；**不读**声称值 |
| `ResearchSpec.Validate` | method | stable | 形状 + `content_hash` 比对；缺 hash / 非 hex / 不符分别归 ErrHashMissing / ErrHashMismatch |
| `UniverseMember` | struct | stable | 逐票成员：`symbol` / `inclusion_reason` / `source_ref` / `listed_on` / `delisted_on`（`*string`，nil = 未退市，wire 出 null；空串拒；退市日不得早于上市日） |
| `UniverseSpec` | struct | stable | 18 字段：id / version / membership_rule / 生效区间 / symbols / 七类逐票规则 / members / PIT 声明 / 注册方式 / 证据资格 / content_hash。`symbols` 升序去重，`members` 按 symbol 升序且与 symbols 一一对应；生效区间结束不得早于开始 |
| `UniverseSpec.CanonicalBytes` | method | stable | canonical JSON 字节；symbols 与 members 按 symbol 升序，七类规则保持声明顺序 |
| `UniverseSpec.Hash` | method | stable | 派生 64 位小写 hex；不读声称值 |
| `UniverseSpec.Validate` | method | stable | 形状 + hash 比对；缺 listing/来源/原因、成员集合不一致、版本非 v1、未知枚举均拒 |
| `LabelSpec` | struct | stable | 20 字段：id / version / label_type / return_definition_ref（core 现有指标口径 ID，如 `ashare-metric-v1`）/ metric_caliber_ref / primary_metrics / benchmark_ref（`*string`，nil = 无基准，非 null 必须版本化）/ 预测/持有期 / signal_time / execution_time（**复用 `engine.FillTiming`**：`same_close` / `next_open`）/ label_window / 五类策略 / 注册方式 / 证据资格 / content_hash。primary_metrics 至少 1 且 canonical 升序 |
| `LabelSpec.CanonicalBytes` | method | stable | canonical JSON 字节；primary_metrics 升序、benchmark_ref nil 出 null |
| `LabelSpec.Hash` | method | stable | 派生 64 位小写 hex；不读声称值 |
| `LabelSpec.Validate` | method | stable | 形状 + hash 比对；未知指标 / 未版本化 ref / 空 benchmark 指针均拒 |
| `BaseRunSpec` | struct | stable | 重放冻结输入：`strategy` / `strategy_params`（`map[string]Scalar`，键升序）/ start_date / end_date / initial_capital（>0）/ commission_rate / slippage_rate（≥0）/ fill_timing（复用 `engine.FillTiming`）/ seed（0 合法）；数字均 ≤6 位小数 |
| `WFAPlan` | struct | stable | 协议冻结的四项正整数切窗参数（`train_days` / `test_days` / `step_days` / `min_train_days`），**不是 `domain.WalkForwardParams` 的 `*int` 请求形态**；不得让 core 用默认补齐 |
| `TrialBudget` | struct | stable | `max_trials`（>0）+ `counting_rule`（固定 `attempts`）。计数执行（超预算 409）归 orchestration |
| `SnapshotRef` | struct | stable | 数据集坐标：`dataset_identity`（非空）+ `data_version`（`*string`，nil = 未提供，出 `null`）+ `source`（非空）。**不是快照 hash**：逐窗实际快照 hash 由 run provenance / OOS 证据记录，协议不伪造单一逐窗 hash |
| `Scalar` | struct | stable | 冻结标量值：字符串 / 十进制数字 / 布尔。数字 ≤6 位小数、去尾 0、无前导 0、无 `+`/`-0`/科学计数法；零值非法。JSON 解码拒绝 `null` / 数组 / 对象 |
| `Scalar.Kind` | method | stable | 返回 `string` / `number` / `bool`；零值返回空串 |
| `Scalar.Text` | method | stable | 返回规范化文本（字符串原文、数字定点文本、布尔 `true`/`false`） |
| `Scalar.Valid` | method | stable | 标量自洽校验；零值 / 空串 / 越界数字 ⇒ `ErrInvalidSpec` |
| `Scalar.MarshalJSON` | method | stable | 输出标量本体（字符串带引号、数字/布尔裸写） |
| `Scalar.UnmarshalJSON` | method | stable | 只接受字符串 / 数字 / 布尔；`null` / 数组 / 对象 / 越界精度 ⇒ `ErrInvalidSpec` |
| `NewStringScalar` | func | stable | 构造字符串标量；空串拒 |
| `NewNumberScalar` | func | stable | 构造十进制数字标量；NaN/Inf/超 6 位小数拒 |
| `NewBoolScalar` | func | stable | 构造布尔标量 |
| `SnapshotRef.Validate` | method | stable | hash 与来源缺一即拒 |
| `SpecRef` | struct | stable | 三元组 `{id, version, content_hash}`：owner 仓读回与 hash 比对归各 owner；本包只校验形状 |
| `SpecRef.Validate` | method | stable | id 形状 / version 仅 v1 / content_hash 64 位小写 hex |
| `ProtocolRef` | struct | stable | 协议坐标 `{protocol_id, version, content_hash}`；`content_hash` 指向协议，不承载结论/订单/审批 |
| `ProtocolRef.Validate` | method | stable | 三元组形状校验（不解析目标协议） |
| `ProtocolRef.CanonicalBytes` | method | stable | 三元组 canonical JSON 字节 |
| `ProtocolRef.Hash` | method | stable | 三元组自身身份 hash（域标签 `DomainProtocolRefHash`），不写回 `content_hash` |
| `ResearchContext` | struct | stable | `protocol_ref` / `trial_id`（32 位小写 hex）/ 注册方式 / 证据资格；写入 agent experiment params，只作坐标 |
| `ResearchContext.Validate` | method | stable | 坐标形状 + M0 词表 |
| `ResearchProtocol` | struct | stable | 24 字段：id / version / 三个 SpecRef / snapshot_ref（数据集坐标）/ baseline_ref（可空、版本化外部引用）/ base_run_spec / wfa_plan（`WFAPlan`，四参数必须显式正整数）/ purge_embargo（复用 `run.PurgeEmbargoSpec`，合计 ≥1）/ parameter_space（`map[string]Scalar`，键升序）/ trial_budget / 主指标 / 次指标（升序、与主指标互斥）/ 风险约束 / 成本模型 ref / 执行假设 / random_seeds（升序）/ stopping_rules（≥1，保持声明顺序）/ 三态规则 / 注册方式 / 证据资格 / frozen_at（RFC3339 UTC 秒级 `Z`，**不参与 hash**）/ content_hash |
| `ResearchProtocol.CanonicalBytes` | method | stable | canonical JSON 字节；升序字段排序、参数空间按 key 排序；**不含 `content_hash` 与 `frozen_at`** |
| `ResearchProtocol.Hash` | method | stable | 派生 64 位小写 hex；不读声称值 |
| `ResearchProtocol.Validate` | method | stable | 形状 + hash 比对；缺 WFA 参数、零隔离带、nil 数组、主次指标重复、非 UTC 时间均拒 |
| `ParseResearchSpec` | func | stable | 严格解码：`DisallowUnknownFields` + 尾部内容检查 + `Validate`（含 hash 比对） |
| `ParseUniverseSpec` | func | stable | 同上 |
| `ParseLabelSpec` | func | stable | 同上 |
| `ParseResearchProtocol` | func | stable | 同上 |
| `ParseProtocolRef` | func | stable | 严格解码 + 三元组形状校验 |
| `ParseResearchContext` | func | stable | 严格解码 + 坐标形状校验 |

### `canonical/` — 包 `canonical`（跨仓共享的 canonical 字节原语；2026-12-07 新建，`v0.26.0`）

> **只有字节原语，没有业务算法**（ADR-053 D4 的裁定正文见 V3 M1 设计 §3.4）：
> `definition_hash` 的字段集合 / 域标签 / 派生归 strategy 仓；`policy_hash` /
> `rebalance_hash` / `portfolio_snapshot_hash` 归 core。本包**不定义任何域标签**。
> `research/` 的编码函数全部改为委托本包（薄封装、语义与报错文本不变），
> 5 条研究 golden 逐字节不变。

| 符号 | 类别 | 稳定性 | 错误语义 / 判据 |
|---|---|---|---|
| `ErrInvalidNumber` | var | stable | `canonical: 数字不符合 canonical 口径`：NaN / Inf / 科学计数法 / 超过 6 位小数；`errors.Is` 可判 |
| `Field` | struct | stable | 已编码字段 `{Key, Value string}`；Key 由调用方保证是 `[a-z0-9_]`，本包**不转义 Key** |
| `Object` | func | stable | `Object([]Field) string`：按传入顺序拼无空白 JSON 对象（`{}` / `{"k":v,...}`） |
| `String` | func | stable | JSON 标准转义 + `SetEscapeHTML(false)` + 去掉 Encode 尾换行（`<`/`>`/`&` 原样） |
| `Number` | func | stable | 有限浮点 → 十进制定点；≤6 位小数（**超出报错、不四舍五入**）、`-0` → `"0"`、禁科学计数法 |
| `Float` | func | stable | `Number` 的别名（`research` 里 `canonFloat` 的语义），同错同字节 |
| `StringArray` | func | stable | 字符串数组编码；**不排序**（排序责任在调用方） |
| `ObjectArray` | func | stable | 把已经编码好的对象串拼成数组 |
| `IntArray` | func | stable | 整数数组编码；**不排序** |
| `Hash` | func | stable | `Hash(domainTag string, canonicalBytes []byte) string` = `lower_hex(sha256(tag + "\n" + bytes))`；域标签归调用方 |
| `SortStrings` | func | stable | 返回升序副本，**不改入参** |
| `SortInt64` | func | stable | 返回升序副本，**不改入参** |

### `strategy/` — 包 `strategy`（V3 M1 策略聚合的纯形状；2026-12-07 新建，`v0.26.0`）

> **纯形状 + Validate，零派生方法**（ADR-053 D4）：`definition_hash` 的字段集合、
> 域标签 `tellurion.strategy.definition/v1` 与派生时机全部归 strategy 装配仓。
> 本包不得出现 `ContentHash()` / `DefinitionHash()` / `Hash()` 之类的方法
> （`TestShapeHasNoHashMethod` 反射钉住）。字段集逐字冻结，改字段 = 换 hash。

| 符号 | 类别 | 稳定性 | 错误语义 / 判据 |
|---|---|---|---|
| `SignalRef` | struct | stable | 信号引用 `{factor_id, version}`：两项都非空白；同一 `factor_id` 不得重复（重复即拒，避免权重合并歧义） |
| `PolicyRef` | struct | stable | 组合策略引用三元组 `{policy_id, version, content_hash}`；与 `research.SpecRef` 同构，单独成类型是为了域标签/错误码能区分「引用 policy 而非 spec」 |
| `PolicyRef.Validate` | method | stable | 三元组缺一即拒；`content_hash` 必须 64 位小写 hex |
| `StrategyDefinition` | struct | stable | 13 字段：strategy_id / version（`v1`）/ protocol_ref / universe_ref / label_ref / signal_refs（≥1）/ portfolio_ref / risk_policy_ref（`*string`，nil = 未绑定）/ execution_ref / cost_model_ref / code_artifact_hash（`""` = builtin 无独立字节码）/ version_hash / config_hash / definition_hash。**无任何 hash 派生方法** |
| `StrategyDefinition.Validate` | method | stable | 形状 + 取值域：三个 ref 调各自 `Validate()`、signal_refs 非空且 factor_id 不重复、execution/cost 非空、version_hash/config_hash 必须 64 位小写 hex、`definition_hash` 空或 64 位小写 hex |
| `StrategyDefinition.ValidateSealed` | method | stable | `Validate()` + `definition_hash` 非空（未密封的定义不得进入身份链） |

### `portfolio/` — 包 `portfolio`（V3 M1 组合策略与调仓决策的纯形状；2026-12-07 新建，`v0.26.0`；`v0.26.1` 补两列输入身份 + `Validate` 条件耦合）

> **纯形状 + Validate，零派生方法**（ADR-053 D4）：`policy_hash` / `rebalance_hash` /
> `portfolio_snapshot_hash` 的算法全部归 core。本包**不排序**：`Validate` 只断言
> 「已按 symbol / leg_index 升序」，两份排序逻辑 = 第二权威。
> `failure_reason != ""` 时 `orders` 必须为空（只允许整笔成立或整笔不成立）。
> **六项决策身份**（`definition_hash` / `policy_hash` / `dataset_snapshot_hash` /
> `info_set_hash` / `from_portfolio_hash` / `target_portfolio_hash`）按 `failure_reason`
> **条件耦合**：只有 `missing_definition` / `missing_policy` 分别放行对应那一项为空，
> 其余原因（含 `""`）六项全部合法；`dataset_snapshot_hash` / `info_set_hash` 是**输入身份**，
> 不得由组合 hash 顶替（那是伪造身份）。

| 符号 | 类别 | 稳定性 | 错误语义 / 判据 |
|---|---|---|---|
| `WeightRule` | type | stable | 目标权重规则词表（`string` 底层） |
| `WeightRuleEqual` | const | **frozen** | `"equal"` |
| `WeightRuleScoreProportional` | const | **frozen** | `"score_proportional"` |
| `WeightRuleRiskBudget` | const | **frozen** | `"risk_budget"` |
| `WeightRule.Valid` | method | stable | 是否在冻结词表内 |
| `ScoreTransform` | type | stable | 分数变换词表 |
| `ScoreTransformNone` | const | **frozen** | `"none"` |
| `ScoreTransformRank` | const | **frozen** | `"rank"` |
| `ScoreTransformZScore` | const | **frozen** | `"zscore"` |
| `ScoreTransform.Valid` | method | stable | 是否在冻结词表内 |
| `FallbackMode` | type | stable | 确定性兜底词表 |
| `FallbackHoldCash` | const | **frozen** | `"hold_cash"` |
| `FallbackHoldCurrent` | const | **frozen** | `"hold_current"` |
| `FallbackEqualWeight` | const | **frozen** | `"equal_weight"` |
| `FallbackMode.Valid` | method | stable | 是否在冻结词表内 |
| `PortfolioPolicy` | struct | stable | 16 字段：policy_id / version（`v1`）/ weight_rule / score_transform / max_positions（0 = 不限）/ min_cash_ratio / max_single_weight / top_n + max_top_n_weight（成对：0/0 = 不设）/ sector_cap（`*float64`，nil = 不限）/ vol_target（`*float64`，nil = 不设）/ buffer_band / max_turnover / cost_aware / fallback / content_hash。**无任何 hash 派生方法** |
| `PortfolioPolicy.Validate` | method | stable | 词表 + 范围：`equal` 只接受 `none` 变换（等权不接受分数变换）、`min_cash_ratio ∈ [0,1]`、`max_single_weight ∈ (0,1]`、`max_turnover ∈ (0,1]`、`buffer_band ≥ 0`、`top_n>0 ⇒ max_top_n_weight ∈ (0,1]` / `top_n=0 ⇒ max_top_n_weight=0`、`sector_cap ∈ (0,1]`、`vol_target > 0`、NaN/Inf 拒、`content_hash` 空或 64 位小写 hex |
| `LegSide` | type | stable | 订单腿方向词表 |
| `LegSideBuy` | const | **frozen** | `"buy"` |
| `LegSideSell` | const | **frozen** | `"sell"` |
| `LegSide.Valid` | method | stable | 是否在冻结词表内 |
| `LegReasonCode` | type | stable | 逐标的调仓原因词表 |
| `LegReasonOpen` | const | **frozen** | `"open"` |
| `LegReasonIncrease` | const | **frozen** | `"increase"` |
| `LegReasonReduce` | const | **frozen** | `"reduce"` |
| `LegReasonClose` | const | **frozen** | `"close"` |
| `LegReasonHoldInBand` | const | **frozen** | `"hold_in_band"` |
| `LegReasonExcludedNotInUniverse` | const | **frozen** | `"excluded_not_in_universe"` |
| `LegReasonExcludedNoPrice` | const | **frozen** | `"excluded_no_price"` |
| `LegReasonExcludedRank` | const | **frozen** | `"excluded_rank"` |
| `LegReasonCode.Valid` | method | stable | 是否在冻结词表内 |
| `FailureReason` | type | stable | 决策级失败原因词表；`""` = 成功 |
| `FailureReasonNone` | const | **frozen** | `""`：决策成立 |
| `FailureReasonMissingPolicy` | const | **frozen** | `"missing_policy"` |
| `FailureReasonMissingDefinition` | const | **frozen** | `"missing_definition"` |
| `FailureReasonEmptyTarget` | const | **frozen** | `"empty_target"` |
| `FailureReasonWeightSumExceedsOne` | const | **frozen** | `"weight_sum_exceeds_one"` |
| `FailureReasonNoPrice` | const | **frozen** | `"no_price"` |
| `FailureReasonTurnoverExceeded` | const | **frozen** | `"turnover_exceeded"` |
| `FailureReasonUniverseEmpty` | const | **frozen** | `"universe_empty"` |
| `FailureReason.Valid` | method | stable | 是否在冻结词表内（`""` 合法） |
| `OrderLeg` | struct | stable | `{symbol, side, delta_weight, to_weight}`：delta ∈ [-1,1]、to ∈ [0,1]、side 词表校验 |
| `LegReason` | struct | stable | `{symbol, reason}`：每标的一条，symbol 唯一 |
| `RiskRejection` | struct | stable | `{leg_index, gate, reason}`：风控回写，`gate` 取 `GateOrderSteps()` 既有 Gate 值 |
| `RebalanceDecision` | struct | stable | 17 字段：decision_id（32 位小写 hex，**内容派生**：`canonical.Hash("tellurion.portfolio.decision_id/v1", {run_id, definition_hash, policy_hash, as_of, from_portfolio_hash, target_portfolio_hash})` 前 32 字符，**不用随机数**）/ run_id / definition_hash / policy_hash / **dataset_snapshot_hash（输入数据快照身份）** / **info_set_hash（信息集身份）** / as_of（RFC3339 UTC `Z`）/ from_portfolio_hash / target_portfolio_hash / orders（**须已按 symbol 升序**）/ reasons / rejected（**须已按 leg_index 升序**）/ est_cost / est_turnover / failure_reason / content_hash。字段序即 canonical 序：`policy_hash` 之后、`as_of` 之前插入两列输入身份。**输入身份（数据快照 / 信息集）与组合身份（from_/target_portfolio_hash）是两回事，禁止互相顶替**。**无任何 hash 派生方法** |
| `RebalanceDecision.Validate` | method | stable | 身份 hex（**条件耦合**：`failure_reason == ""` ⇒ 六项身份全部 64 位小写 hex；`missing_definition` ⇒ 只放行 `definition_hash` 空；`missing_policy` ⇒ 只放行 `policy_hash` 空；其余任何非空原因仍须六项合法 —— 失败原因不是跳过校验的后门）+ as_of UTC + 排序只断言 + 枚举 + 范围 + **`failure_reason != ""` 时 `orders` 必须为空**；`content_hash` 空或 64 位小写 hex |

### `dualrun/` — 包 `dualrun`（双跑预注册 / 容差表 / 日账 / 权威切换；2026-12-08 新建，V3 M3 T1a，`v0.29.0`）

> **为什么在这里**（V3 M3 T1a，设计 `tellurion-docs:docs/design/v3-0-m3-implementation-design.md` §4.1 / §5）：
> 双跑控制面归 orchestration（`run.dual_run_specs` / `run.dual_run_days` / `run.authority_switches`），
> 但 spec、容差表、日账行、切换记录是 orchestration 写、core 执行上报、analytics 装报告三方共用的
> wire 形状；放任一服务仓 = 另一仓复制一份 = 两套真相。
>
> **本包刻意不实现状态机、不做调度、不做 I/O**：`(dual_run_id, trading_day)` 唯一与幂等、
> 候选失败隔离、「未注册不启动」、「切换先要求 `champion_candidate` 且必须人类批准」
> 全部归 orchestration T2 / core T3。`Validate` 只判形状，**不**判候选资格、不判双跑是否
> 该切换 —— 在契约层实现门禁会让「契约能过 ⟹ 可以切换」这个假判据成立。
>
> **四条域标签**（逐字节冻结，换标签 = 换 hash 语义）：`tellurion.dualrun.spec/v1`、
> `tellurion.dualrun.tolerance/v1`、`tellurion.dualrun.daily/v1`、
> `tellurion.dualrun.authority_switch/v1`；canonical 字段序 = 结构体声明序（各对象**不含自己的
> hash 字段**）；集合字段（容差条目 / 决策号 / 超差条目 / 归因）编码前先排**副本**，
> 书写顺序不改变指纹、不改调用方切片。数字 ≤6 位小数、超界即拒（不四舍五入）；
> 时刻 UTC 秒级 `Z`、日期 `YYYY-MM-DD`；集合去重（`Validate` 拒重复）。
> 包内**零 I/O、零时钟、零存储**（ADR-0004）：`registered_at` / `decided_at` 由调用方给。

| 符号 | 类别 | 稳定性 | 错误语义 / 判据 |
|---|---|---|---|
| `Spec` | type | stable | 双跑预注册 17 字段（`dual_run_id` / 两链 `*_definition_hash` / `candidate_paper_id` / `authority_freeze_id` / 窗口 / `calendar_ref` / `universe_ref` / `cost_model_ref` / `risk_policy_ref` / `baseline_ref` / `tolerance_ref` / `shadow_spec_hash` / `registered_by` / `registered_at` / `spec_hash`）。窗口 / 股票池 / 成本 / 风险 / 基线 / 口径锁各只有**一份**：形状上就没有「两链各带一套」的余地 |
| `Spec.Validate` | method | stable | 8 项引用与 Paper 身份非空 → `dual_run_id` 32 hex、两定义 hash + `shadow_spec_hash` 64 hex、`authority_freeze_id` 32 hex（缺冻结点即拒）→ 窗口 `YYYY-MM-DD` 且 `start <= end` → `registered_at` RFC3339 UTC 秒级 `Z` → `spec_hash` 64 hex 且等于复算值。**不判**候选是否有资格开跑（归 T2 / T3） |
| `Spec.ComputeSpecHash` | method | stable | 域标签 `tellurion.dualrun.spec/v1`；canonical 字段序 = 声明序（不含 `spec_hash` 自身），返回 64 位小写 hex |
| `ToleranceVersion` | const | **frozen** | `"v1"`：容差表形状版本；未知版本一律拒（不得按 v1 解释） |
| `ToleranceItem` | type | stable | 一条容差：`dimension` / `metric` / `abs_tolerance` / `rel_tolerance` / `min_samples` |
| `ToleranceItem.Validate` | method | stable | 维度五值 → `metric` 非空 → 两容差为 ≤6 位小数有限数 → 均 ≥ 0 且**不能同时为 0**（那不是容差，是要求逐位相等）→ `min_samples >= 1` |
| `Tolerance` | type | stable | 容差表：`tolerance_id` / `version` / `items` / `content_hash`。五维**每维至少一条**；`(dimension, metric)` 不得重复 |
| `Tolerance.Validate` | method | stable | `tolerance_id` 非空 → `version == "v1"` → items 非空、逐条 `Validate`、键唯一 → 五维齐全（缺维即拒：没查与没超差不得混成一个结论）→ `content_hash` 64 hex 且等于复算值 |
| `Tolerance.ComputeContentHash` | method | stable | 域标签 `tellurion.dualrun.tolerance/v1`；canonical `tolerance_id, version, items`（不含 `content_hash` 自身）；`items` 按 `(dimension, metric)` 升序排**副本**；返回 64 位小写 hex |
| `Dimension` | type | stable | 容差 / 监控维度（`string` 底层）五值闭集；双跑（M3a）与五维监控（M3b）共用同一张词表 |
| `DimensionReturns` | const | **frozen** | `"returns"` |
| `DimensionExposure` | const | **frozen** | `"exposure"` |
| `DimensionFills` | const | **frozen** | `"fills"` |
| `DimensionRisk` | const | **frozen** | `"risk"` |
| `DimensionStability` | const | **frozen** | `"stability"` |
| `Dimension.Valid` | method | stable | 是否五值之一；零值 `""` → false |
| `ChainStatus` | type | stable | 一条链当日的可用状态（`string` 底层）三值闭集 |
| `ChainStatusOK` | const | **frozen** | `"ok"`（当日正常运行并产出结果） |
| `ChainStatusFailed` | const | **frozen** | `"failed"`（当日运行失败） |
| `ChainStatusUnavailable` | const | **frozen** | `"unavailable"`（输入读不到 / 当日未开跑；**不得**降级为 `failed` 或 `ok`） |
| `ChainStatus.Valid` | method | stable | 是否三值之一；零值 `""` → false |
| `ChainDay` | type | stable | 一条链的当日事实：`chain_id` / `run_id` / `decision_ids` / `equity` / `fill_count` / `status` / `reason`。`equity` 是 `*float64`：`null` = 读不到（**不折 0**） |
| `ChainDay.Validate` | method | stable | `chain_id` 非空 → `status` 三值 → `ok` 必须带 `run_id` 与 `equity`；非 `ok` **必须** `equity = null` 且 `reason` 非空（不得用 0 / 上一日净值冒充）→ `equity` ≤6 位小数有限数 → `fill_count >= 0` → `decision_ids` 非空白且不重复 |
| `DiffConclusion` | type | stable | 双跑日结论：`conclusion` / `exceed_items` / `attributed_to` / `reason` |
| `DiffConclusion.Validate` | method | stable | 结论四值 → 超差条目逐条合法、`(dimension, metric)` 不重复 → 归因四类且不重复 → 耦合：`consistent` 不得带超差条目/归因；`inconsistent_attributed` 必带归因；`inconclusive` 必写原因且不得带归因；`unavailable` 必写原因且不得带归因 |
| `Conclusion` | type | stable | 双跑日结论（`string` 底层）四值闭集；只有前两值可进入切换候选 |
| `ConclusionConsistent` | const | **frozen** | `"consistent"`（差异在声明容差内） |
| `ConclusionInconsistentAttributed` | const | **frozen** | `"inconsistent_attributed"`（超差但已归因） |
| `ConclusionInconclusive` | const | **frozen** | `"inconclusive"`（超差且无法归因，必须写原因） |
| `ConclusionUnavailable` | const | **frozen** | `"unavailable"`（任一链不可用 / 输入读不到，必须写原因） |
| `Conclusion.Valid` | method | stable | 是否四值之一；零值 `""` → false |
| `Attribution` | type | stable | 差异归因（`string` 底层）四值闭集（沿用 M1 四类） |
| `AttributionCost` | const | **frozen** | `"cost"` |
| `AttributionTiming` | const | **frozen** | `"timing"` |
| `AttributionConstraint` | const | **frozen** | `"constraint"` |
| `AttributionApproximation` | const | **frozen** | `"approximation"` |
| `Attribution.Valid` | method | stable | 是否四值之一；零值 `""` → false |
| `ExceedItem` | type | stable | 一条超出容差的指标：`dimension` / `metric` / `actual` / `expected` / `delta`（三值均为 ≤6 位小数有限数） |
| `ExceedItem.Validate` | method | stable | 维度五值、`metric` 非空、三个数值符合 canonical 口径 |
| `DailyRecord` | type | stable | 日账一行：`dual_run_id` / `trading_day` / `candidate` / `authority` / `diff`。`(dual_run_id, trading_day)` 唯一与幂等归 orchestration T2；本对象**不自带 hash 字段** |
| `DailyRecord.Validate` | method | stable | `dual_run_id` 32 hex → `trading_day` `YYYY-MM-DD` → 两条链 `Validate` → 结论 `Validate` → **任一链 `status != ok` ⇒ 结论必须是 `unavailable`**（不得判一致） |
| `DailyRecord.ComputeHash` | method | stable | 域标签 `tellurion.dualrun.daily/v1`；canonical `dual_run_id, trading_day, candidate, authority, diff`（链字段序 `chain_id, run_id, decision_ids, equity, fill_count, status, reason`）；`decision_ids` / `exceed_items` / `attributed_to` 排副本；返回 64 位小写 hex |
| `AuthoritySwitch` | type | stable | 权威切换 13 字段（`switch_id` / `from_definition_hash` / `to_definition_hash` / `from_freeze_id` / `dual_run_id` / `diff_ref` / `diff_hash` / `candidate_evidence_id` / `approver` / `decided_at` / `rollback_to` / `reason` / `switch_hash`）。append-only 单行事实；**没有触发条件字段**（「容差内」与「该切换」是两件事） |
| `AuthoritySwitch.Validate` | method | stable | `switch_id` 32 hex → 两定义 hash 64 hex 且不相等 → `from_freeze_id` / `dual_run_id` 32 hex → `diff_ref` 含 `://` → `diff_hash` 64 hex → `candidate_evidence_id` 32 hex → `approver` 非空且**不得以 `agent:` 开头** → `decided_at` UTC 秒级 `Z` → `rollback_to` 32 hex 且**等于 `from_freeze_id`** → `reason` 非空 → `switch_hash` 64 hex 且等于复算值。**不判准入**（候选阶段 / 双跑结论 / 未决项归 T2） |
| `AuthoritySwitch.ComputeSwitchHash` | method | stable | 域标签 `tellurion.dualrun.authority_switch/v1`；canonical 字段序 = 声明序（不含 `switch_hash` 自身），返回 64 位小写 hex |
| `ErrUnknownField` | var | stable | `errors.New("dualrun: 未知字段")`：严格解码遇到未登记字段（`DisallowUnknownFields`），错误文本点名键名 |
| `ErrInvalidPayload` | var | stable | `errors.New("dualrun: 报文不合形状")`：类型错误 / 尾部多余内容 / 非对象报文 |
| `ParseSpec` | func | stable | `func([]byte) (Spec, error)`：严格解码 + `Validate`（含 `spec_hash` 复算）；错误用中文点名字段 |
| `ParseTolerance` | func | stable | `func([]byte) (Tolerance, error)`：严格解码 + `Validate`（含 `content_hash` 复算） |
| `ParseDailyRecord` | func | stable | `func([]byte) (DailyRecord, error)`：严格解码 + `Validate`（含链状态与结论耦合；日账行不自带 hash） |
| `ParseAuthoritySwitch` | func | stable | `func([]byte) (AuthoritySwitch, error)`：严格解码 + `Validate`（含 `switch_hash` 复算） |

### `monitor/` — 包 `monitor`（五维「实际 vs 预期」纯形状；2026-12-08 新建，V3 M3 T7，`CT-V3-M3-MONITOR-SHAPES`）

> **为什么在这里**（V3 M3 T7，设计 `tellurion-docs:docs/design/v3-0-m3-implementation-design.md` §4.2 / §5 / §6）：
> 五维快照是 core 计算上报（T8）、orchestration 落 `run.run_evidence` kind `actual_vs_expected`（T10）、
> analytics 装报告（T9）三方共用的 wire 形状；放任一服务仓 = 另一仓复制一份 = 两套真相。
>
> **本包刻意不算任何指标、不读库、不读时钟、不持状态**（ADR-0004）：actual = core 执行账、
> expected = ForwardPaper spec / 基线，两侧都由调用方给；五维计算归 core T8，TCA / 漂移 / 归因
> 报告归 analytics T9。在契约层算指标会让「契约能过 ⟹ 数字可信」成立。
>
> **两条域标签**（逐字节冻结，换标签 = 换 hash 语义）：`tellurion.monitor.actual_expected_id/v1`（`snapshot_id`，
> 64 位 hash 的**前 32 位**）与 `tellurion.monitor.actual_expected/v1`（`content_hash`，64 位）；
> 两者同源 —— `body` = 去掉 `snapshot_id` 与 `content_hash` 两个派生字段后的 canonical 字节。
> canonical 字段序 = 结构体声明序；集合字段（dimensions / metrics / unresolved）编码前先排**副本**，
> 书写顺序不改变指纹、不改调用方切片；`dimensions` 仍要求按 name 升序**书写**（`Validate` 判定）。
> 数字 ≤6 位小数、超界即拒（不四舍五入）；日期 `YYYY-MM-DD`；包内零 I/O、零时钟、零存储。
>
> **三条实施选择**（设计只给了形状，这里是落笔时定下的机械判据）：
> 1. **`absent` / `unavailable` 必须空 `metrics`**：该维形状上就不带任何数值，读不到不得用 0 顶替；
>    空集必须写成 `[]`（`nil` 在 wire 上是 `null`，对端会把「空」读成「没上报」，`Validate` 点名拒绝）。
> 2. **`delta` 自洽**：两侧都有值时 `delta` 必填且必须等于 `actual - expected`（容差 `1e-9`，浮点减法误差，
>    不是业务容差）；缺一侧时 `delta` 必须为 null，且该指标必须登记进 `unresolved`（否则缺输入会被
>    coverage 读成完整）。
> 3. **`tolerance_status` 闭集**：`within` / `exceeded` / `unavailable` 三值，本包定义并冻结
>    （双跑 `dualrun.Conclusion` 是日级四值结论，粒度不同，不复用）。
>
> 维度名沿用 `dualrun.Dimension` 的五值词表（与双跑共用同一张表）；三态 `present / absent / unavailable`
> 与 M2 证据包同口径，本包不另造第二套。

| 符号 | 类别 | 稳定性 | 错误语义 / 判据 |
|---|---|---|---|
| `Coverage` | type | stable | 五维快照顶层覆盖状态（`string` 底层）三值闭集 |
| `CoverageComplete` | const | **frozen** | `"complete"`：只有「五维全 `present` 且 `unresolved` 为空」才允许 |
| `CoverageIncomplete` | const | **frozen** | `"incomplete"`：有维度 `absent`，或有未决项 |
| `CoverageUnavailable` | const | **frozen** | `"unavailable"`：任一维 `unavailable`（缺输入不得写成 complete / incomplete） |
| `Coverage.Valid` | method | stable | 是否三值之一；零值 `""` → false |
| `DimensionStatus` | type | stable | 单维可用状态（`string` 底层）三值闭集（与 M2 证据包同口径） |
| `DimensionPresent` | const | **frozen** | `"present"`：两侧都有坐标与数值 |
| `DimensionAbsent` | const | **frozen** | `"absent"`：该维不该有（例如本期没有成交），必须写 `reason` 且不带任何数值 |
| `DimensionUnavailable` | const | **frozen** | `"unavailable"`：输入读不到（**不得**降级为 `absent`，也不得用 0 顶替） |
| `DimensionStatus.Valid` | method | stable | 是否三值之一；零值 `""` → false |
| `ToleranceStatus` | type | stable | 单个指标对与声明容差的关系（`string` 底层）三值闭集（本包定义） |
| `ToleranceWithin` | const | **frozen** | `"within"`（差异在声明容差内） |
| `ToleranceExceeded` | const | **frozen** | `"exceeded"`（差异超出声明容差） |
| `ToleranceUnavailable` | const | **frozen** | `"unavailable"`（没有可比的两侧，不得判 within） |
| `ToleranceStatus.Valid` | method | stable | 是否三值之一；零值 `""` → false |
| `MetricPair` | type | stable | 一个指标的成对取值：`name` / `actual` / `expected` / `delta` / `tolerance_status`。三个数值都是 `*float64`：`null` = 未产出（**不折 0**） |
| `MetricPair.Validate` | method | stable | `name` 非空 → `tolerance_status` 三值 → 两侧三态耦合（只有一侧或两侧都空 ⇒ `tolerance_status` 必须 `unavailable` 且 `delta` 为 null；两侧都有值 ⇒ `delta` 必填、`tolerance_status` 不得 `unavailable`）→ 数值 ≤6 位小数有限数 → `delta == actual - expected`（容差 `1e-9`） |
| `Dimension` | type | stable | 一维：`name`（五值闭集）/ `status` / 两侧 `*_ref` + `*_hash` / `metrics` / `reason` |
| `Dimension.Validate` | method | stable | 维度名五值 → `status` 三值 → `metrics` 必须非 nil（空集写 `[]`）、逐条 `Validate`、指标名不重复 → `present`：两侧坐标都含 `://`、两侧 hash 64 hex、`metrics` 至少 1 条（`reason` 可空）；`absent` / `unavailable`：`reason` 必填、`metrics` 必须为空、四个坐标 / hash 必须为空 |
| `ActualVsExpected` | type | stable | 五维快照：`snapshot_id`（32 hex，派生）/ `definition_hash`（64 hex）/ `dual_run_id`（可空，非空时 32 hex）/ `period_start` / `period_end`（`YYYY-MM-DD` 闭区间，`end >= start`）/ `dimensions`（**恰好 5 条**，按 name 升序）/ `coverage` / `unresolved`（`维度名.指标名`，升序去重，空集写 `[]`）/ `content_hash`（64 hex，派生） |
| `ActualVsExpected.Validate` | method | stable | 定义身份 → 周期 → 五维（恰好 5 条、升序且不重复、逐维 `Validate`）→ `coverage` 耦合（任一维 `unavailable` ⇒ 必须 `unavailable`；只有五维全 `present` 且 `unresolved` 为空才允许 `complete`；其余只能是 `incomplete`）→ `unresolved` 格式 / 升序 / 与指标对互证（`unavailable` 维可不出现，其余维必须点名存在；非两侧有值的指标必须登记）→ `snapshot_id` / `content_hash` 64·32 hex 且等于复算值。**不判指标算得对不对**（归 core T8） |
| `ActualVsExpected.ComputeSnapshotID` | method | stable | 域标签 `tellurion.monitor.actual_expected_id/v1`；`body` 字段序 = 声明序（不含两个派生字段），返回 64 位 hash 的**前 32 位**小写 hex |
| `ActualVsExpected.ComputeContentHash` | method | stable | 域标签 `tellurion.monitor.actual_expected/v1`；同一份 `body`，返回 64 位小写 hex；`dimensions` 按 name、`metrics` 按 name、`unresolved` 升序排**副本** |
| `ErrUnknownField` | var | stable | `errors.New("monitor: 未知字段")`：严格解码遇到未登记字段（`DisallowUnknownFields`），错误文本点名键名 |
| `ErrInvalidPayload` | var | stable | `errors.New("monitor: 报文不合形状")`：类型错误 / 尾部多余内容 / 非对象 / 空报文 |
| `ParseActualVsExpected` | func | stable | `func([]byte) (ActualVsExpected, error)`：严格解码 + `Validate`（含两个派生字段复算）；错误用中文点名字段 / 维度 |

### `lifecycle/` — 包 `lifecycle`（退役八态 + 边表 + 迁移 / 触发纯形状；2026-12-08 新建，V3 M3 T11，`CT-V3-M3-LIFECYCLE-SHAPES`）

> **为什么在这里**（V3 M3 T11，设计 `tellurion-docs:docs/design/v3-0-m3-implementation-design.md` §4.3 / §5 / §6 / §8.3 / §8.4）：
> 退役迁移行是 strategy 写账（`strategy.lifecycle_transitions`，D-6）、再验证触发是 orchestration 产
> `run_evidence(kind=revalidation_trigger)`、core / analytics 引其 hash 装证据 —— 三方共用的 wire 形状；
> 放任一服务仓 = 另一仓复制一份 = 两套边表。
>
> **本包不做状态机执行、不持状态、不读库、不读时钟**（ADR-0004）：当前态由 strategy 从最新迁移行派生，
> 「`from` 是否真的等于当前态」「`rollback_to` 是否真的在历史上出现过」需要读迁移账 —— 归 strategy T12。
> 本包只判**形状 + 边**。再验证触发只产事件：`Trigger` 形状上**没有 `to`**，从形状上排除「触发即迁移」。
>
> **两条域标签**（逐字节冻结，换标签 = 换 hash 语义）：`tellurion.lifecycle.transition/v1`（`transition_hash`，owner = strategy）、
> `tellurion.lifecycle.trigger/v1`（`trigger_hash`，owner = orchestration）。canonical 字段序 = 结构体声明序
> （两个对象都不含自己的 hash 字段）；`evidence_refs` 编码前排**副本**升序（书写顺序不改变指纹）；
> 时刻 UTC 秒级 `Z`；包内零 I/O、零时钟、零存储。
>
> **两条分层声明**（设计只给了形状，边界在这里写死）：
> 1. **`rollback_to` 的历史性校验不在本包**：设计 §4.3 规则 5 要求「必须是该定义历史上出现过的状态」，
>    那需要读迁移账；本包只判「合法且非终态」，历史性归 strategy T12。
> 2. **`superseded` 的新定义引用不加字段**：v1 用 `evidence_refs` 里的 `strategy-definition://` 坐标携带
>    后继定义，`freeze_id` 是**新定义**的冻结点（与 `frozen.ComputeFreezeID` 同口径的 32 位小写 hex）。
>
> **边表是唯一真相**（§8.3 的 18 条，逐条冻结）：`retired` / `superseded` 无出边；跳级（如
> `suspended → active`）、跨级、同态自环、终态出边一律拒。回退也必须走合法边。

| 符号 | 类别 | 稳定性 | 错误语义 / 判据 |
|---|---|---|---|
| `State` | type | stable | 退役生命周期状态（`string` 底层）八值闭集 |
| `StateActive` | const | **frozen** | `"active"`：正常在役 |
| `StateWatch` | const | **frozen** | `"watch"`：观察态（仍在役） |
| `StateReduced` | const | **frozen** | `"reduced"`：降权态（仍在役） |
| `StateSuspended` | const | **frozen** | `"suspended"`：暂停态（等再验证） |
| `StateRevalidating` | const | **frozen** | `"revalidating"`：再验证进行中 |
| `StateReactivated` | const | **frozen** | `"reactivated"`：再验证通过、等显式确认 |
| `StateRetired` | const | **frozen** | `"retired"`：终态（永久可读，无出边） |
| `StateSuperseded` | const | **frozen** | `"superseded"`：终态（被新定义取代，无出边） |
| `State.IsValid` | method | stable | 是否八值之一；零值 `""` → false |
| `State.IsTerminal` | method | stable | 是否 `retired` / `superseded` |
| `AllowedTransitions` | func | stable | `func(State) []State`：§8.3 出边，按字符串升序、返回**拷贝**；终态 / 非法状态返回**空切片**（不是 nil） |
| `IsAllowedTransition` | func | stable | `func(State, State) bool`：边表判定；同态自环 / 跳级 / 跨级 / 终态出边 / 任一非法状态 → false |
| `TriggerKind` | type | stable | 再验证触发类型（`string` 底层）八值闭集 |
| `TriggerSnapshotChanged` | const | **frozen** | `"snapshot_changed"` |
| `TriggerLabelChanged` | const | **frozen** | `"label_changed"` |
| `TriggerDefinitionChanged` | const | **frozen** | `"definition_changed"` |
| `TriggerExecutionSemanticsChanged` | const | **frozen** | `"execution_semantics_changed"` |
| `TriggerDriftDetected` | const | **frozen** | `"drift_detected"` |
| `TriggerCostCapacityInvalid` | const | **frozen** | `"cost_capacity_invalid"` |
| `TriggerDependencyUpgraded` | const | **frozen** | `"dependency_upgraded"` |
| `TriggerDormantRestart` | const | **frozen** | `"dormant_restart"` |
| `TriggerKind.IsValid` | method | stable | 是否八值之一；零值 `""` → false |
| `TriggerStatus` | type | stable | 触发观测结论（`string` 底层）三值闭集 |
| `TriggerFired` | const | **frozen** | `"fired"`：判据命中（**不表示状态迁移**） |
| `TriggerNotFired` | const | **frozen** | `"not_fired"`：读到了源、判据跑过、结论是不触发 |
| `TriggerUnavailable` | const | **frozen** | `"unavailable"`：源读不到；必须带 `reason`，**不得**当 `not_fired` |
| `TriggerStatus.IsValid` | method | stable | 是否三值之一；零值 `""` → false |
| `Transition` | type | stable | 迁移行 12 字段：`transition_id`（32 hex）/ `definition_hash`（64 hex）/ `from` / `to` / `reason` / `evidence_refs` / `actor` / `approver` / `rollback_to` / `freeze_id` / `decided_at` / `transition_hash`（派生）。append-only；当前态不物化 |
| `Transition.Validate` | method | stable | 身份格式 → 两态八值 → **§8.3 边表（缺边即拒）** → `reason` / `actor` / `approver` 非空且 `approver` 不得以 `agent:` 开头 → `evidence_refs` ≥1、每条 `scheme://`、不得重复 → `to` 为终态时 `freeze_id` 必填（非空时 32 hex）→ `rollback_to` 非空时必须是合法**非终态** → `decided_at` UTC 秒级 `Z` → `transition_hash` 64 hex 且等于复算值。**不判**当前态与历史（归 T12） |
| `Transition.ComputeHash` | method | stable | 域标签 `tellurion.lifecycle.transition/v1`；canonical 字段序 = 声明序（不含 `transition_hash` 自身）；`evidence_refs` 排副本升序；返回 64 位小写 hex |
| `Trigger` | type | stable | 触发事件：`trigger_id`（32 hex）/ `definition_hash`（64 hex）/ `kind` / `state` / `source_ref` / `observed_at` / `reason` / `trigger_hash`（派生）。**形状上没有 `to`**（带 `to` 的报文被未知字段门拒） |
| `Trigger.Validate` | method | stable | 身份格式 → `kind` 八类 → `state` 三值 → `source_ref` 含 `scheme://` 且 scheme 与之后均非空 → `observed_at` UTC 秒级 `Z` → `state=unavailable` 时 `reason` 必填 → `trigger_hash` 64 hex 且等于复算值。**不判**判据算得对不对（归 T13） |
| `Trigger.ComputeHash` | method | stable | 域标签 `tellurion.lifecycle.trigger/v1`；canonical 字段序 = 声明序（不含 `trigger_hash` 自身），返回 64 位小写 hex |
| `ErrUnknownField` | var | stable | `errors.New("lifecycle: 未知字段")`：严格解码遇到未登记字段（`DisallowUnknownFields`），错误文本点名键名 |
| `ErrInvalidPayload` | var | stable | `errors.New("lifecycle: 报文不合形状")`：类型错误 / 尾部多余内容 / 非对象 / 空报文 |
| `ParseTransition` | func | stable | `func([]byte) (Transition, error)`：严格解码 + `Validate`（含 `transition_hash` 复算）；错误用中文点名字段 |
| `ParseTrigger` | func | stable | `func([]byte) (Trigger, error)`：严格解码 + `Validate`（含 `trigger_hash` 复算）；带 `to` 的报文 ⇒ `ErrUnknownField` |

### `model/` — 包 `model`（可选模型与 challenger 的五个纯形状；2026-12-08 新建，V3 M4 T1，`CONTRACTS-V3-M4-MODEL-SHAPES`）

> **为什么在这里**（V3 M4 T1，设计 `tellurion-docs:docs/design/v3-0-m4-implementation-design.md` §5 / §6 / D-2 / D-7）：
> 制品 / 校准 / 服务配置归 strategy 存储、评估结论走 orchestration 的 `run.run_evidence(kind=model_evaluation)`、
> 扣费后增量归 analytics、确定性基线与推理宿主归 core —— 多仓共用的 wire 形状；放任一服务仓 = 另一仓复制一份 = 两套身份。
>
> **本包不做训练 / 推理 / 评估 / 回退执行、不持状态、不读库、不读时钟**（ADR-053 / ADR-0004）：
> 只冻结形状 + `Validate` + canonical；「该不该上线 / 该不该回退」归各 owner。
>
> **五条域标签**（逐字节冻结，换标签 = 换 hash 语义）：`tellurion.model.artifact/v1`（`artifact_hash`，owner = strategy）、
> `tellurion.model.calibration/v1`（`calibration_hash`，strategy）、`tellurion.model.serving/v1`（`serving_id`，strategy）、
> `tellurion.model.evaluation/v1`（`content_hash`，orchestration）、`tellurion.model.fallback/v1`（`content_hash`，strategy）。
> canonical 字段序 = 结构体声明序（每个对象都**排除自己的派生字段**）；`extension` / `params` 按键名、`oos_metrics` 按 name 排副本升序。
>
> **不预造族内字段**：GBDT 的树 / 权重、生成式的抽取器、路由的隐私参数一律留在 `extension`（族内严格解码）。
> `format` **不得**含 `plugin`（Windows 不支持 `-buildmode=plugin`，不可验证的路径不配当主链路）。

| 符号 | 类别 | 稳定性 | 错误语义 / 判据 |
|---|---|---|---|
| `Family` | type | stable | 模型族类（`string` 底层）五值闭集 |
| `FamilyGBDT` | const | **frozen** | `"gbdt"` |
| `FamilyDL` | const | **frozen** | `"dl"` |
| `FamilyGenerativeFeature` | const | **frozen** | `"generative_feature"` |
| `FamilyRouter` | const | **frozen** | `"router"` |
| `FamilyDistilled` | const | **frozen** | `"distilled"` |
| `Family.Valid` | method | stable | 是否五值之一；零值 `""` → false |
| `CalibrationMethod` | type | stable | 校准方法（`string` 底层）三值闭集 |
| `CalibrationMethodPlatt` | const | **frozen** | `"platt"` |
| `CalibrationMethodIsotonic` | const | **frozen** | `"isotonic"` |
| `CalibrationMethodNone` | const | **frozen** | `"none"`：显式「不校准」（不是缺失） |
| `CalibrationMethod.Valid` | method | stable | 是否三值之一；零值 `""` → false |
| `Verdict` | type | stable | 评估结论（`string` 底层）四值闭集 |
| `VerdictPassed` | const | **frozen** | `"passed"`：必带扣费后增量与非空 OOS 指标 |
| `VerdictFailed` | const | **frozen** | `"failed"`：合法结论，不是缺证据 |
| `VerdictInconclusive` | const | **frozen** | `"inconclusive"`：必须写 `reason`，不得折成 failed / absent |
| `VerdictUnavailable` | const | **frozen** | `"unavailable"`：不得带任何数值（不得折成 failed） |
| `Verdict.Valid` | method | stable | 是否四值之一；零值 `""` → false |
| `FallbackBaseline` | const | **frozen** | `"baseline"`：回确定性基线（推荐默认） |
| `FallbackReject` | const | **frozen** | `"reject"`：直接拒绝（fail-closed） |
| `FallbackLastKnownGoodPrefix` | const | **frozen** | `"last_known_good:"`：其后必须紧跟 64 位小写 hex 版本锚 |
| `OOSMetric` | type | stable | OOS 指标点：`name`（`[a-z0-9_]`）+ `value`（≤6 位小数有限数） |
| `Extension` | type | stable | 族内扩展（`map[string]string`，键只允许 `[a-z0-9_]`；复杂参数由族代码 JSON 编码成字符串） |
| `ModelArtifactRef` | type | stable | 制品引用 10 字段：`artifact_id`（32 hex）/ `definition_hash`（64 hex）/ `artifact_hash`（派生 64 hex）/ `model_family` / `code_ref` / `weights_ref` / `format` / `train_data_ref` / `trained_at` / `extension` |
| `ModelArtifactRef.Validate` | method | stable | 身份格式 → 五族 → 三坐标 `scheme://` → `format` 非空且不含 `plugin` → 训练时刻 UTC 秒级 `Z` → 扩展键 → `artifact_hash` 64 hex 且等于复算值 |
| `ModelArtifactRef.ComputeArtifactHash` | method | stable | 域标签 `tellurion.model.artifact/v1`；字段序 = 声明序（不含 `artifact_hash` 自身），`extension` 按键升序排副本 |
| `CalibrationRecord` | type | stable | 校准记录 5 字段：`calibration_id`（32 hex）/ `artifact_hash`（64 hex）/ `method` / `params` / `calibration_hash`（派生 64 hex） |
| `CalibrationRecord.Validate` | method | stable | 身份格式 → 三值方法 → 参数键 → `calibration_hash` 64 hex 且等于复算值 |
| `CalibrationRecord.ComputeCalibrationHash` | method | stable | 域标签 `tellurion.model.calibration/v1`；字段序 = 声明序（不含 `calibration_hash` 自身），`params` 按键升序排副本 |
| `ServingConfig` | type | stable | 服务配置 5 字段：`serving_id`（派生 64 hex）/ `artifact_hash`（64 hex）/ `calibration_id`（32 hex）/ `fallback_policy_ref` / `determinism_seed`（int64，0 是合法显式 seed） |
| `ServingConfig.Validate` | method | stable | 制品 / 校准身份 → `fallback_policy_ref` 必须是 `model-fallback://<32hex>/<64hex>` → `serving_id` 64 hex 且等于复算值 |
| `ServingConfig.ComputeServingID` | method | stable | 域标签 `tellurion.model.serving/v1`；字段序 = 声明序（不含 `serving_id` 自身） |
| `ModelEvaluation` | type | stable | 评估结论 9 字段：`eval_id`（32 hex）/ `artifact_hash`（64 hex）/ `baseline_ref` / `protocol_ref` / `oos_metrics` / `net_of_cost_increment`（`*float64`）/ `verdict` / `reason` / `content_hash`（派生 64 hex） |
| `ModelEvaluation.Validate` | method | stable | 身份格式 → 两个坐标 `scheme://`（无预注册协议不得评估）→ `oos_metrics` 非 nil / 按 name 升序去重 / 数值口径 → 四值裁决与数值耦合（`passed` 必带增量与指标、`unavailable` 不带任何数值、`inconclusive` 必带 reason）→ `content_hash` 64 hex 且等于复算值 |
| `ModelEvaluation.ComputeContentHash` | method | stable | 域标签 `tellurion.model.evaluation/v1`；字段序 = 声明序（不含 `content_hash` 自身），`oos_metrics` 按 name 升序排副本 |
| `FallbackPolicy` | type | stable | 回退策略 5 字段：`policy_id`（32 hex）/ `on_unavailable` / `on_drift` / `on_retrain_fail` / `content_hash`（派生 64 hex） |
| `FallbackPolicy.Validate` | method | stable | 身份格式 → 三个去向都在闭集（baseline / reject / last_known_good:<64hex>，空值拒）→ `content_hash` 64 hex 且等于复算值 |
| `FallbackPolicy.ComputeContentHash` | method | stable | 域标签 `tellurion.model.fallback/v1`；字段序 = 声明序（不含 `content_hash` 自身） |
| `ErrUnknownField` | var | stable | `errors.New("model: 未知字段")`：严格解码遇到未登记字段（`DisallowUnknownFields`），错误文本点名键名 |
| `ErrInvalidPayload` | var | stable | `errors.New("model: 报文不合形状")`：类型错误 / 尾部多余内容 / 非对象 / 空报文 |
| `ParseModelArtifactRef` | func | stable | `func([]byte) (ModelArtifactRef, error)`：严格解码 + `Validate`（含 `artifact_hash` 复算） |
| `ParseCalibrationRecord` | func | stable | `func([]byte) (CalibrationRecord, error)`：严格解码 + `Validate`（含 `calibration_hash` 复算） |
| `ParseServingConfig` | func | stable | `func([]byte) (ServingConfig, error)`：严格解码 + `Validate`（含 `serving_id` 复算） |
| `ParseModelEvaluation` | func | stable | `func([]byte) (ModelEvaluation, error)`：严格解码 + `Validate`（含 `content_hash` 复算） |
| `ParseFallbackPolicy` | func | stable | `func([]byte) (FallbackPolicy, error)`：严格解码 + `Validate`（含 `content_hash` 复算） |

<!-- surface:end -->

---

## 5. 冻结面逐符号规格（S1 已迁入 §4；本节是权威语义口径）

> 每个冻结面只**指回** `tellurion:docs/SPEC.md` 的节标题（SPEC.md 用命名节，不用数字编号），不复制正文——
> 复制的那一份一定会漂移。改这些节本身走 `tellurion:docs/TASKS.md`「维护本文件」的**冻结 schema 变更评审（硬规则）**。

### 5.1 四契约（ADR-031 D1 —— `tellurion-docs:docs/adr/adr-031-kernel-pluggable-nt-ready.md`）

| 契约术语 | 承载符号（✅ 已在本仓 `engine/`） | 稳定性 | 冻结文本指回 |
|---|---|---|---|
| `RunSpec` | `BacktestRequest` + `BacktestRequest.ValidateRunSpec` / `EffectiveKernel` / `EffectiveFillTiming`；伴生：`SignalWeight`、`TradingConfig` + `TradingConfig.WithDefaults`、`PriceLimitConfig`、`FillTiming` | **frozen** | `tellurion:docs/SPEC.md` §「RunSpec 内核路由（K10，2026-10-12）：EngineRunner 可插拔」 |
| `SignalSpec` | `SignalWeight`（K15 目标权重流）；信号本体 `domain.Signal` 随 `domain/` 迁入；供给契约 `SignalProvider`（今天 `tellurion:pkg/strategy`，见 §5.2） | stable（**SPEC.md 无 SignalSpec 节**） | `tellurion-contracts:docs/api-schema.md` §1.2 + `tellurion:docs/design/qt-decoupling/kernel-interface-map.md` §一.4 |
| `ResultSpec` | `BacktestResponse` + `StatusCompleted` / `StatusInvalid` / `StatusFailed`；`InvalidReason` + `CheckValidity` + `InvalidReasonCodes` | **frozen** | `tellurion:docs/SPEC.md` §「ResultSpec 冻结（K9，2026-10-12）：BacktestResponse canonical schema」→ 子节「status 三值语义」「字段集（27 项，冻结）」「指标口径」 |
| `EngineRunner` | `EngineRunner` interface（+ `EngineRegistry` / `NewEngineRegistry`、`MarketRouter` / `ResolveRunTarget`） | **frozen**（签名与 fail-closed 语义） | 同 RunSpec 行：§「RunSpec 内核路由（K10）」的「接口边界」与「fail-closed（零静默回退）」两条 |

> ⚠️ **`RunSpec` / `ResultSpec` 这两个 Go 类型名今天不存在**（承载物是 `BacktestRequest` / `BacktestResponse`）。
> W0（QT-01~04）已结束、S1 按「只搬不改名」落地（2026-10-22）：改名未发生；今后若改名属破坏性变更（MAJOR）。
> 见 `docs/api-schema.md` §1.2 的提示行。看到本表左边是术语、右边是符号名，不是笔误。

### 5.2 port 接口（方法集即形状）

| 接口 | 方法（导出面计入 `Iface.Method`） | 实现方 | 稳定性 | 错误语义 / 判据 |
|---|---|---|---|---|
| `EngineRunner` | `RunBacktest(ctx, BacktestRequest) (*BacktestResponse, error)` | core | **frozen** | 返回值里的 `Status` 是唯一成功判据；error 只装真实故障（§3.5） |
| `EngineRegistry` | `Register` / `Resolve` / `Names` | core（装配期） | stable | 未注册内核 → `ErrKernelNotRegistered`，**绝不静默回退 go**；`Resolve` 可并发，`Register` 仅装配期 |
| `MarketRouter` | `ResolveKernel` / `Markets` | core | stable | 未登记市场 → `ErrMarketNotRegistered`；路由表未装配 → 创建即拒绝、job 不落库 |
| `BacktestRunner` | `RunBacktest(ctx, strategyName, stockPool, startDate, endDate) (*domain.BacktestResult, error)` | core / agent 适配器 | stable | 与 `EngineRunner` **刻意分离**（五参 + 返回 domain 结果，AI 管线端口）；签名不动是 K10 明文约束 |
| `SignalProvider` | `Signals(ctx, Scope, asOf) ([]Signal, error)` | core（`tellurion:pkg/strategy`） | stable（**不住本仓**：QT-05 只搬 `domain` / `engine` / `fees`，接口留 core 至策略资产拆分） | 返回 `as_of > asOf` 的信号即违约：`RejectFutureSignals` fail-loud，不静默跳过 |
| `Provider`（`domain/market`） | `GetOHLCV` / `GetFundamental` / `GetStocks` / `GetLatestPrice` / `GetIndexConstituents` | **无**（实测 0 实现 / 0 消费：core 除定义外 0 引用，`pkg/marketdata` 用的是它自己的同名接口） | **experimental**（原标 stable，2026-10-22 落码时按实测下调——没人实现的 port 没有稳定性可言；§4 已同步） | **今天返回未分类 error**；QT-10 ③-② 落地后缺数据须包成 `ErrDataGap`（跳过当天 + 写 `invalid_reasons`），不是 fault —— 见 §5.4 的「⬜ 目标」行 |
| `RiskManager`（`domain/`） | `CheckStopLoss` / `CalculatePosition` / `DetectRegime` | core | stable | 裁决失败必须可归因；禁止把拒绝伪装成空信号 |
| `BrokerGateway` | **未定形**（形态见 `tellurion:docs/design/qt-decoupling/broker-gateway-design.md`） | `tellurion-broker` | ⬜ 设计中，S1 不落 | 见 `api-schema.md` §1.1「状态」列——今天源码 0 命中，**别当已存在接口去 import** |
| `DataPort` / `ExecutionPort` | **未定形** | `tellurion-data` / core | ⬜ 设计中，S1 不落 | 同上 |

### 5.3 状态与无效 Code（frozen 的取值集）

| 符号 | 取值 | 不变量（判据） | 指回 |
|---|---|---|---|
| `StatusCompleted` | `completed` | `invalid_reasons` 空、`error` 空 | SPEC §「status 三值语义」 |
| `StatusInvalid` | `invalid` | `invalid_reasons` **必填**、`error` 必空；指标照常给出，但**不得**当成功观测 | 同上 |
| `StatusFailed` | `failed` | `error` **必填**、`invalid_reasons` 空 | 同上 |
| `InvalidEmptyUniverse` 等 `Invalid*` 常量 | `empty_universe` / `zero_trades` / `zero_start_date` / `garbage_metric` / `exec_algo_unknown_style` / `exec_algo_attach_failed` | 稳定 Code；`InvalidReason.Detail` 才可改。新增 Code = 契约变更 | SPEC §「status 三值语义」的 Code 列表 |
| `CodeDataGapSkipped` | `data_gap_skipped` | ✅ **已落（2026-10-23，QT-10 ③-①）**。生产者：core 在 `ErrDataGap` 跳天分支上挂进 `invalid_reasons`；映射是 `status=invalid`，**不是第四值** | `tellurion:docs/TASKS.md` QT-10 ③-④ |
| （QT-15 的 Code，**未迁本仓**）| `session_terminated` | ⬜ 本仓源码里没有。今天它定义在 **core** `pkg/sandbox/wasm/replay.go:42`（`CodeSessionTerminated`，QT-15 落沙箱层时自带），映射同为 `status=invalid`。要不要收进本仓与 `CodeDataGapSkipped` 同处，属 core 侧收编时的裁决，**不在 QT-10 ③-① 范围内** | `tellurion:docs/TASKS.md` QT-15 ⑤、`tellurion-agent:docs/TASKS.md` REV-01-A |

> **禁止第四值**已两次明文（QT-10 ③-④、QT-63 ④）。`Failures[]` 只作诊断明细，**不是状态来源**——status 的唯一透传点是 `Engine.ResponseFromState`。

### 5.4 哨兵错误族

| 族 | 符号 | 稳定性 | 消费方行为 |
|---|---|---|---|
| 三分法（**QT-10 ③-①，✅ 2026-10-23 已落在 `engine/execution_errors.go`**） | `ErrDataGap` | stable | 跳过当天 + 写 `invalid_reasons`（`CodeDataGapSkipped`），run 继续、终态 `invalid`。三类里唯一不终止 run 的 |
| 三分法 | `ErrStrategyFault` | stable | **终止 run** → `status=failed` + `error`；不得当可重试的成功 |
| 三分法 | `ErrContractBreach` | stable | **终止 run** → `status=failed`；同时是「无法归类」的兜底类（§3.4） |
| ↑ 上面两行的**归类**（`ErrDataGap` 与两类的分界、provider 侧往哪一类包）在 core 执行（QT-10 ③-②/③-③）。本仓只保证：三类互斥、`errors.Is` 可判、`%w` 保链——钉子是 `execution_errors_test.go` 的六条 | — | — | 归类今天还没人做：core 的 provider 仍可能返回未分类 error（§3 的注） |
| 内核路由 | `ErrKernelNotRegistered`、`ErrMarketNotRegistered` | stable（✅ 已在 `engine/`） | 请求期 400；异步 job 终态 `failed`。**零静默回退** |
| 成交口径 | `ErrFillTimingMissing`、`ErrFillTimingUnknown`、`ErrFillTimingMismatch` | stable | 引擎永远不猜口径；口径不符是错误不是结果差异 |
| abi / artifact 校验 | `ErrAbiVersionUnknown`、`ErrAbiVersionMismatch`、`ErrAbiFamilyMissing`、`ErrAbiFamilyMixed`、`ErrImportNotWhitelisted`、`ErrImportSignatureMismatch`、`ErrHostRegionMissing`、`ErrHostRegionInvalid`、`ErrParamsTooLarge`、`ErrScopeUnknown`、`ErrScopeMarketV1` | stable（✅ 已在 `engine/`；`errors/` 不独立成包见 §8 #1） | 归 `ErrContractBreach` 语义：装载期拦下，不进 run |
| 信号校验 | `ErrActionIllegal`、`ErrStrengthOutOfRange`、`ErrTargetWeightOutOfRange`、`ErrEmitSourcesMixed`、`ErrEmitSourceUnknown`、`ErrSignalBudgetExceeded`、`ErrStateBudgetExceeded` | stable | 归 `ErrStrategyFault`（非法信号 / 预算超限 = 策略故障，终止 run） |
| provenance / hash | `ErrCanonicalUnsupported`、`ErrStrategyRefMalformed` | stable | 输入身份不可 canonical 编码 → 当场失败，禁止退化成「猜一个 hash」 |
| 策略编译 / 资产（**QT-41b ④，✅ 2026-10-24 已落在 `engine/execution_errors.go`**） | `ErrCompileFailed`、`ErrCompileUnavailable`、`ErrSourceTooLarge`、`ErrArtifactTooLarge` | stable | **跨仓消费方必须能识别**（agent 生成闭环 / core 取 artifact / orchestration 终态）：编译失败 → 反馈给模型；编译端口未配置 → 配置错 / 可重试；超限 → 不可重试。四条身份互斥，`errors.Is` 判定、`%w` 保链。**本仓（资产服务）私有哨兵不迁**（`ErrStrategyNotFound` / `ErrInvalidTransition` / `ErrJobNotFound` 等只看 wire code） |

### 5.5 数据协议面（`dataprotocol/`，QT-40 X1a——✅ 2026-10-24 新建，**stable 不是 frozen**）

| 判据 | 口径 | 证据 |
|---|---|---|
| 形状来源 | 三份已在漂的副本收成一份：data 镜像（带 `VisibleAt`、注入时钟）、core `source`（有 `DeduplicateKey`、构造器读墙钟）、core `storage`（因 import 成环另抄）。字段 = 三者并集，不多不少 | `tellurion-contracts:docs/design/qt40-x1a-dataprotocol-decision-material.md` §1 |
| `VisibleAt` 必进 | 它是 data 写入路径依赖的字段；不进类型，data 就得继续留镜像，迁移等于没做 | 同上 §3 判据 2 |
| 零时钟 / 零 I/O | 不提供构造器：`IngestTime` 由调用方注入，保证「同输入同字节」 | ADR-0004；同上 §3 判据 3 |
| 不重复 `TimeSemantics` | 时间语义词表已住 `domain/market`，本包只承载点位本身 | `docs/API.md` §8 #4 |
| 不落 `Aggregator` | 今天无实现、无消费方；接口随 X1b 定形，不许在契约仓造空 port | 同上 |
| 去重坐标 | `Symbol\|DataType\|TradeTime(UTC, RFC3339Nano)`，`Source` 不入键；向量由 `dataprotocol_test.go` 钉死（与 core `pkg/data/source/unified.go` 同式） | `dataprotocol/dataprotocol_test.go` |

> **迁移边界（如实）**：本仓只交付类型与登记。core 删两份副本、data 镜像改 import 是**各自仓的单**；
> 在那之前三份形状仍并存，且 `storage` 的列布局与共享字段的**对表测试**尚未补（`bulk_insert_ddl_test.go` 只核表名）——
> 这是 core 侧迁移单的验收项，不是本仓可以代做的。

### 5.6 风控快照面（`risk/`，CT-03——✅ 2026-11-07 新建，**hash 算法 frozen**）

| 判据 | 口径 | 证据 |
|---|---|---|
| 编码必须逐字节搬运 | `Snapshot.Hash()` 与 risk 的 `SnapshotHash` **产出同一字节流**：域标签裸写一行 + `\n`、长度前缀帧 `len(key):key=len(value):value\n`、按 `rule_id` 升序且重复即拒、参数 `UseNumber` 解码后 `json.Marshal` | `tellurion-risk:internal/rule/{snapshot.go:57-104,hash.go:52-55,model.go:150-174}` |
| **禁止**换 `engine.NewCanonical` | 两套编码器三处不同：帧结构（文本长度前缀 vs 二进制 uvarint + 类型标签）、域标签（带换行 vs 无换行首帧）、参数规范化（`UseNumber` 全收 vs 显式拒 `json.Number`）。换 = 全历史 `risk_rules_hash` 作废，且 `quant.run_provenance` 与 `run.run_artifacts` 两处锚点同时失效 | `engine/canonical.go:70-74`、`:83-91`、`:185-197`；`tellurion-contracts:docs/design/shape-packages-decision-material.md` §1.2 |
| 固定向量 | `14ecab865bebaef54052354b63caa5d351f533ab112e1a29a9dcad3707955c5b`（两条规则：`zz_guard` 乱序在前 + `aa_stop`；首条 params 带多余空白）。该 hex 由 `tellurion-risk` 内真实调用 `rule.SnapshotHash` 取得（2026-11-07，退出码 0），**不是按本仓实现反推** | `risk/snapshot_test.go` 的 `TestGoldenVector_SnapshotHash` |
| 跨仓对拍腿 | 测试里逐行重建 risk 侧编码器（独立实现，不调本包编码辅助函数），断言两侧同 hex；排序或帧格式任一漂移先红 | 同上 `TestSnapshotHash_MatchesRiskRepoEncoding` |
| 两个撞名坑 | `MaxParamsBytes`（本包 65536 vs `engine/` 4096）与 `ScopeSymbol`（`Scope` 取值 vs `StrategyScope` 取值）**同名不同义**，禁类型别名互转 | §4 `risk/` 表；材料 §1.3 |
| 熔断阈值（`v0.13.0`） | 承载在 `parameter_bounds` 的**可选**字段里，不另立族（I-V36.P2 / ADR-046 D5）：`max_drawdown_limit` / `daily_loss_limit`（`(0,1]`）/ `consecutive_loss_limit`（`>= 1`）。**未登记 ≠ 0**：缺键/`null` 是 nil，消费方按保守默认并告警；写 `0` 是非法值。口径不做第二套：回撤 = core `pkg/backtest/metrics`（ADR-048 D1/D2），日亏 = 组合状态机按相邻两日权益 | `risk/parameter_bounds.go`；`TestCircuitParams`（E-V36-1 的 contracts 腿） |
| 名单内容 hash（`v0.13.0`） | `BlacklistList.Hash()` 是 `list_version_hash` 的**唯一**规范化编码：`symbol` 升序 → 固定字段序 JSON（时间折 UTC）→ 长度前缀帧。**换条目顺序 / 换时区表示 / 换源 JSON 键顺序都必须同 hash；改一位内容必须变**（`BlacklistList` 的 `severity` / `reviewer` 也参与）。域标签 `tellurion.risk_blacklist_list.v1` 逐字节冻结。golden `c25143ab…` 由 core 现实现产出后抄入，**不是按本仓反推** | `risk/blacklist.go`；`risk/blacklist_test.go` |
| 不迁清单 | `Bundle` / `ParseBundle` / `ForScope` + 7 个服务私有哨兵 | §4 `risk/` 表注；CT-03 ③ |

> **迁移边界（如实）**：本单只交付契约形状、向量与登记。risk 侧改别名与 `tellurion-risk:docs/ARCHITECTURE.md:85`
> 的判据订正**归 risk 仓**；core 的 `bundle → risk.Policy` 接线归 `tellurion:SVC-CORE-RISK-RETIRE`。
> ⇒ **本节落地的真实消费方今天仍为零**（risk 的 F3 未接、core 全仓 `ParseBundle` 零调用点）。
> 这是「先冻结形状、后续线」的有意取舍（与 `dataprotocol` 落库时同型）；代价是这段时间契约里多一个没人 `import` 的包。

### 5.7 编排 wire 面（`run/`，CT-04——✅ 2026-11-07 新建，**stable 不是 frozen**）

三份形状的来源与判据（证据为 2026-11-07 实测）：

| 判据 | 口径 | 证据 |
|---|---|---|
| claim 形状 | 7 字段，`parent_job_id` 带 `omitempty`；`run_spec` 是完整 RunSpec 原样字节 | `tellurion-orchestration:internal/httpapi/workers.go`；core 镜像 `tellurion:internal/orchestrationworker/client.go` |
| provenance 形状 | 15 字段；6 个可空字段**显式 `null`**，键不得省略；字段顺序即字节顺序 | `tellurion-orchestration:internal/httpapi/provenance.go`；core `tellurion:docs/openapi.yaml` 的 `BacktestProvenance`（原文 `must not drift`） |
| 子 run 入队形状 | `parentSubmitRequest` 族四个类型；`kind` 决定 `batch` / `walkforward` 二选一 | `tellurion-orchestration:internal/httpapi/parents.go`；analytics 镜像 `tellurion-analytics:internal/upstream/sensitivity.go` |
| 子 run 幂等键 | `parent:<parent_job_id>:<child_index>`；父 id 是计划身份的行 id，重放派生出同一批键 | `tellurion-orchestration:internal/parents/service.go` 的 `ChildIdempotencyKey` |
| 对拍腿 | 三份形状的 wire 字节由生产侧形状**独立重建**（字面量），与本包实现逐字节比对；改 `omitempty` 或分隔符立即红 | `run/run_test.go` 的三个 `Test*_MatchesOrchestration*` |
| 跨仓语料 | `conformance/run_cases.json`（与 `cases.json` 同形，但**单独文件**：core / agent 的加载器只认三侧，混入新侧会卡住下游 pin 升级）；期望值由本仓实现产出后写死，生产仓断言相同 | `conformance/run_conformance_test.go` |
| 不迁清单 | `RunRecord` / `ParentRecord` / `WorkerRecord` / `jobView` / `parentView` / `parentChildView` / `parentCountsView` / `ArtifactStore` / `run_artifacts` DDL | §4 `run/` 表注；材料 §2.2 |

> **迁移边界（如实）**：本单只交付契约形状、向量与语料。orchestration 改别名、core `orchestrationworker`
> 改用契约类型、analytics 提交报文改用契约类型，**都是各自仓的单**（CT-04 ⑥）；本单落地时三处仍各自持有副本。
> `docs/ARCHITECTURE.md` 与 README 兼容矩阵同步登记本包。

### 5.8 交易通道 wire 面（`broker/`，CT-05——✅ 2026-11-07 新建，**stable 不是 frozen**）

形状来源与判据（证据为 2026-11-07 实测）：

| 判据 | 口径 | 证据 |
|---|---|---|
| 订单三件套 | `OrderRequest`（8）/ `OrderAck`（7）/ `OrderState`（10）逐字段对齐；`limit_price` / `broker_order_id` / `code` / `reason` / `arrival_price` 带 `omitempty`，其余零值也出现 | `tellurion-broker:internal/gateway/model.go`；`tellurion-broker:docs/api-schema.md` §1.5 逐字段表 |
| `arrival_price` 语义（v0.12.0，**本次有意扩张**） | **未覆盖 ≠ 0**：类型是 `*float64` + `omitempty`，**缺键 / `null` = 未覆盖**（消费方只能标「不可判定」，不得拿 0 当成本）；「未提供」与「提供了 0」在序列化与反序列化两侧都可区分，但 `0` 不是合法到达价（非 nil 必须 > 0 且有限）。语义与 core `pkg/ledger.PriceObservation` 的 `captured` 同义（`uncovered` 必须带原因，原因走账本侧，不塞进 wire） | 消费方 `tellurion:pkg/ledger`（订单账 `OrderLedgerEntry.ArrivalPrice`，滑点分解）；回传方 `tellurion-broker`（`BROKER-V17-ARRIVAL-PRICE-PASSTHROUGH`）；语料 `conformance/broker_cases.json` 的 `limit-with-arrival-price` / `filled-with-arrival-price` |
| 账户族 | `Fill`（11）/ `Position`（7）/ `Cash`（2）/ `Fees`（3）/ `AccountSnapshot`（6）；空持仓出 `[]` 不是 `null` | 同上；`internal/httpapi` 的键集合用例 |
| 紧急清仓 | `EmergencyFlattenResult`（6）+ `FlattenedPosition`（7）/ `SkippedPosition`（4）；未确认成交一律进 `skipped`，不得计入 `sold` | 同上；`SVC-BROKER-G1` 端点清单 |
| 与 `domain` 的三处差异 | `quantity` 整股 `int`（vs `float64`）、`Side` 两值（vs `Direction` 四值）、`OrderType` 两值（vs 四值）；**禁止**类型别名等同 | `docs/api-schema.md` §3.2；`domain/types.go` 对照 |
| 对拍腿 | 期望字节由 `tellurion-broker` 生产类型 `json.Marshal` 打出后逐字节抄入；改字段名 / tag / 顺序立即红 | `broker/wire_test.go` |
| 跨仓语料 | `conformance/broker_cases.json`（10 例，单独文件，理由同 §5.7） | `conformance/broker_conformance_test.go` |
| 不迁清单 | XTP 适配器内部类型、`OrderRequest.Fingerprint`、12 个契约哨兵、`broker.order_acks` DDL | §4 `broker/` 表注；材料 §3.3 / CT-05 ④ |

> **迁移边界（如实，2026-11-07）**：本单交付契约形状、向量与语料；`tellurion-broker` 删本地形状改引本包
> （CT-05 ⑤③ 的后半条）**未执行**——`v0.9.0` tag 未推远端（本机纪律只 commit 不 push），
> `go get …@v0.9.0` 解析不到，broker 切 `go.mod` 会破坏单仓可构建。解除前置后由 broker 一笔做，
> 判据是「同一条报文快照改前 / 改后逐字节一致」。

### 5.9 费率与滑点口径（`fees/`，CONTRACTS-V2-V40-SLIPPAGE-DEFAULT-SINGLE-TRUTH——✅ 2026-12-01，**单一口径**）

> 一句话：**全系统只有一个滑点默认值**。回测（core `pkg/backtest`）、paper / 模拟盘（本包 `DefaultAShareFees` / `ApplyDefaults`）、agent 的 YAML 生成器都取同一个数，没有「回测默认」与「paper 默认」两套说法。

| 判据 | 口径 | 证据 |
|---|---|---|
| 单一滑点默认 | `DefaultSlippageRate` = `FixedSlippageRate` = **`0.001`（0.1%）**；`DefaultAShareFees().SlippageRate` 与 `ApplyDefaults` 填的也是它。旧值 `0.0001` 已**废止**，不得复活；也**不许**新增 `PaperSlippageRate` / `BacktestSlippageRate` 把「两边不一样」变成合法常态 | `fees/ashare.go` 的常量（前者派生自后者）；`fees/ashare_test.go` 的 `TestSlippageDefault_SingleTruth`：同时断言 `== 0.001`、`== FixedSlippageRate`、`DefaultAShareFees` 与 `ApplyDefaults` 同值 |
| 与引擎默认对拍 | core `pkg/backtest.DefaultSlippageRate` 是 `fees.FixedSlippageRate` 的别名。本仓不 import core（跨仓只认版本号），所以把引擎默认值 `0.001` 写成测试里的字面量：任一侧改值都会红，逼两边同一批改 | `tellurion:pkg/backtest/constants.go`；`tellurion:pkg/backtest/constants_drift_test.go`；`tellurion:pkg/backtest/slippage_caliber_test.go` |
| 要不同值怎么办 | 调用方**显式**配置（`AShareFees.SlippageRate` 或回测配置的 `SlippageRate`）。**不新增**第三个默认常量，不靠第二个默认值暗示分域 | `AShareFees` 的零值语义（§4 `fees/` 表注：零值 = 免费，调用方必须显式构造）；`ApplyDefaults` 只逐字段填零 |
| 行为影响（如实登记） | paper / 模拟盘的**成本估算**滑点从 0.01% 提到 0.1%（10 倍），是可见的行为变更；回测引擎默认值**不变**（本来就是 0.1%） | `CHANGELOG.md` v0.14.0；`conformance/cases.json` 的 `fee-defaults/*` 与 `fee-defaults-yaml/*` 期望值同步为 `0.001` |
| 版本与留账 | 改 frozen const 的**值** = 语义变更。按 0.x 阶段规则 bump **MINOR**，且在 CHANGELOG 条目里写明「破坏性：`0.0001` → `0.001`」——**不得静默改 frozen 值** | `README.md`「版本规则」；`CHANGELOG.md` v0.14.0 |
| 零改动面 | 既有 hash / 黄金向量**不动**：`risk` 的 `14ecab86…` 与 `873523e7…`、`broker` 的 13 条 wire 向量、`run` 的 run_spec 向量全部未改断言仍绿（滑点默认不进任何 hash 口径） | `go test ./... -count=1` 实测（2026-12-01） |

### 5.10 wire 结构体的 json tag 纪律与守卫（CONTRACTS-REQ-01——✅ 2026-12-01，`v0.15.0`）

> **一条纪律**：进 wire 的结构体，每个导出字段必须带**显式** json tag，且键名不得等于 Go 字段名；不进 wire 的导出字段写 `json:"-"`。
> 缺 tag 时 `encoding/json` 写出 Go 名，snake_case 对端把未知键**静默丢弃** —— 字段看起来发了，其实落成零值/默认值
> （`domain.WalkForwardParams` 就这么让「自定义 walk-forward 窗口」近一年没生效，且无报错、无日志）。

| 判据 | 口径 | 证据 |
|---|---|---|
| 守卫入口 | `go test ./conformance -run TestWireStructsHaveJSONTags`（随 CI 的 `go test ./...` 一起跑；零匹配不算绿） | `conformance/wire_tags_test.go` |
| 覆盖范围 | 登记的 wire 根类型 + **传递闭包**：指针 / 切片 / 数组 / 映射元素 / 匿名嵌入都会走；实现 `json.Marshaler` 的类型跳过（字段由自定义编码决定） | 同上，`wireRoots` / `walkWireType` |
| 失败信息 | 给**完整字段路径**（`engine.BacktestRequest.WalkForwardParams.TrainDays` 这一级），点名字段与原因（缺 tag / 只有选项没键名 / 键名等于 Go 名） | 同上 |
| 根清单可审计 | `wireRoots()` 是显式登记表，新增 wire 类型必须登记。**未登记也不放过**：全仓 AST 审计要求「有导出字段缺 tag 的结构体」要么在闭包里、要么在 `nonWireStructs` 白名单（每条必须写理由），否则红 | `wireRoots` / `nonWireStructs` / `auditRepoStructs` |
| 白名单纪律 | 只收「明确不进 wire」的类型（canonical hash 输入 / YAML·mapstructure 配置 / 自定义编码 / wire 形态是别的类型），**不允许**以「历史遗留」整块豁免；过期条目（已进闭包 / 已无缺 tag 字段 / 类型不存在）同样红 | 同上反向核对 |
| 反判据 ①（加无 tag 字段） | 在任一 wire 结构体加 `Foo int` ⇒ 红，信息带路径 | 破坏验证见 CHANGELOG v0.15.0 |
| 反判据 ②（嵌入无 tag 结构体） | 在 wire 结构体里嵌入一个字段全无 tag 的结构体 ⇒ 红（闭包走嵌入字段，逐字段报） | 同上 |
| 反判据 ③（tag 等于 Go 名） | 把 `json:"train_days"` 改成 `json:"TrainDays"` ⇒ 红（「加了 tag 但等于没加」不算 tag） | 同上 |
| 本次落地面 | 20 个缺 tag 结构体分级：**2 个真进 wire 已补 tag**（`domain.ContractVersion`、`dataprotocol.UnifiedDataPoint`）；**18 个内部类型进白名单并写明理由**（canonical hash 输入 / mapstructure 配置 / wasm abi 进程内形状 / 自定义编码投影） | `conformance/wire_tags_test.go` 的 `nonWireStructs` |
| 不改 wire 现值 | 已发布字段名一个未改；补 tag 的两类型此前无 JSON 消费方（全仓无直接 `json.Marshal` 调用点），所以是「把潜在坑填上」，不是改已发报文 | `v0.15.0` CHANGELOG「潜在破坏」段 |

### 5.11 「可缺失」的数值/时间字段必须能表达缺失（CONTRACTS-REQ-02——✅ 2026-12-01，`v0.16.0` 建守卫 / `v0.17.0` 落 AD-1…AD-11 裁决）

> **一条纪律**：wire 里的数值 / 时间字段，**语义上可缺失就必须用三态表达**（`*T` 或 `market.Optional[T]`），
> 不得用值类型的 0 / 零时刻冒充；确实必填的，必须在登记表里写明「为什么 0 是合法值」。
> 事故原型是 `ArrivalPrice`：未捕获时写 0，下游拿 0 参与成本计算，报告里看不出来 —— 换个字段名就会重犯。
>
> **裁决原则（2026-12-01，主任）**：**「没填」与「填了零」是两件事**。只要两者在业务上可能不同，
> 就必须能区分；**「0 = 取默认」这种便利一律不准留** —— 它会把用户显式写的 0 悄悄吞掉，
> 与 walk-forward 那次窗口参数失效是同一类静默兜底。

| 判据 | 口径 | 证据 |
|---|---|---|
| 守卫入口 | `go test ./conformance -run TestWireScalarFieldsDeclared`（随 CI `go test ./...`） | `conformance/wire_presence_test.go` |
| 覆盖范围 | wire 根类型闭包内**全部** `int*` / `uint*` / `float*` / `time.Time` 字段（指针与 `market.Optional[T]` 视为已可缺失，递归进值类型） | 同上，`walk` + `isScalarOrTime` |
| 二选一（三选一已废止） | 每个字段只能落在：① 可选表达（`*T` / `market.Optional[T]`）；② `requiredScalarFields`（按结构体登记，组内写「0 是合法值」的理由）。**两处都没有 = 红**。原第三档 `pendingScalarFields`（「已知待裁决」）已随 AD-1…AD-11 裁决整体删除 —— **「待裁决」不是终态，留着等于给静默失真发长期居留证** | 同上 |
| 过期登记 | 字段改成指针后登记仍留着、字段删/改名、结构体已移出 wire 闭包 —— 同样红（防止登记表变成历史垃圾） | 同上反向核对 |
| 不自动推断 | 守卫**不做**「看起来像不像可缺失」的启发式：那会把 `TotalTrades=0` 这类合法零值全部误报。可缺失与否是业务判断，由登记表承载 | 同上文件头注释 |
| 本次分级 | wire 闭包内 **124** 个必填数值/时间字段（38 组，已登记理由）；**17** 个字段由待裁决改成三态（见下表）；其余既有字段本来就用的指针（`Fundamental.PE`、`IndexDaily.Open` 等设计如此） | `requiredScalarFields` |
| 未定义指标 | 回测指标「未定义」**不**用 `*float64` 逐字段表达，沿用 `undefined_metrics`（`UndefinedMetric`）登记 —— 那是已裁决的等价三态 | §6 `domain.UndefinedMetric`；`domain/walkforward_json.go` |

**AD-1…AD-11 裁决落地（2026-12-01，`v0.17.0`）**

| AD | 字段 | 裁决 | 落点（`Validate` / 交叉校验） |
|---|---|---|---|
| AD-1 | `broker.OrderRequest.LimitPrice` | **三态** | `*float64`；限价单必须 `> 0`，市价单必须 `nil`。交叉校验：限价单缺价 ⇒ 400、市价单带价 ⇒ 400（静默忽略会让人以为有价格保护） |
| AD-2 | `broker.OrderState.AvgFillPrice` | **三态** | `*float64`；未成交 `nil`；`partially_filled` / `filled` 必须 `> 0`，其余状态必须 `nil`（状态与值交叉校验） |
| AD-3 | `engine.BacktestRequest.InitialCapital` | **必填**（不用指针） | 保持 `float64`；`Validate` 判 `<= 0` 非法 —— 没填与填 0 都拒（资金 0 的回测无意义，「不填就 1e6」是最该消失的默认） |
| AD-4 | `engine.BacktestRequest.RiskFreeRate` | **三态** | `*float64`；`nil` = 未提供（引擎按默认口径）；显式 `0` = 0%（合法配置，不得再被读成「取默认 3%」）；非 nil 必须落在 `[0,1)` |
| AD-5 | `domain.WalkForwardParams.*` / `run.ParentWindows.*` | **可选指针** | 8 个字段改 `*int`；`nil` = 按默认（250/60/60）；**显式 `0` / 负数 ⇒ 400**（窗口 0 非法），`Validate` 判。**「0 = 未提供」这个说法已删除** |
| AD-6 | `market.Dividend.PayDate` | **三态** | `*time.Time`；`nil` = 方案未实施（无派息日），不再是零时刻 |
| AD-7 | `market.Stock.MarketCap` | **三态** | `*float64`；`nil` = 拿不到（次新股/停牌期/缺源）。指标类字段的 0 会污染加权计算，不能与「拿不到」同形 |
| AD-8 | `domain.BacktestResult.MaxDrawdownDate` | **三态** | `*time.Time`；`nil` = 无回撤（或未计算），零时刻既不是合法交易日，也会被导出侧当真实日期渲染 |
| AD-9 | `domain.MarketRegime.Sentiment` | **三态** | `*float64`；显式 `0` = **中性**（确切含义），`nil` = 未计算 —— 两者必须分开 |
| AD-10 | `risk.ParameterBounds.DailyTurnoverCap` | **三态 + fail-closed** | `*float64`；`nil` = **未配置 ⇒ 拒跑**（`Validate` 返回 `ErrInvalidParams`）；`> 0` = 上限；`0`/负数 ⇒ **非法**。**禁止用 0 表示「不限」**：那等于把换手风控关掉 |
| AD-11 | `market.IndexConstituent.OutDate` | **三态** | `*time.Time`；`nil` = 仍在指数内（无调出日），不再用零时刻冒充「一万年前调出」 |

> ⚠️ **AD-10 是 fail-closed，不是「可选」**（写给下游实现者）：`daily_turnover_cap` 缺键 / `null`
> **不是**「不限换手」，而是**配置缺失 ⇒ 必须拒跑**。任何把 `nil` 映射成「不限制 / 无穷大 / 跳过该风控」
> 的实现在契约上都是错的，`TestDailyTurnoverCap_FailClosed_AD10` 与 `docs/API.md` 这段一起挡它。

> ⚠️ **`participation_cap`（`v0.22.0`）的 nil 不走 AD-10 的「拒跑」**（写给下游实现者）：
> 换手门对任何策略都适用，所以它 nil = 配置缺失；流动性门**只在 preset 声明适用时才入集**，
> 所以 `participation_cap` 缺键 / `null` = **未登记**，消费方据此**不启用流动性门**，门保持在
> 适用集之外（形态是「本部署没声明这道门」）。仍禁止把 nil 读成「参与率无限 / 不限制」——
> 「未声明」与「无上限」是两件事。三种状态必须分清：
> `not_configured`（未登记，门不在适用集）／`not_evaluated`（声明适用但 ADT 不可判）／
> `reject`（超限）。把 `nil` 做成 503 会把「治理面没登记一个值」变成「每张手工单都停机」，
> 与 AD-10 的 fail-closed 不是同一种失败。
> 显式 `0` / 负数 / NaN / Inf / `> 1` 仍是**非法值**（写它一律拒，0 不是「不限」）。

**`parameter_bounds` 的读侧清单（加字段前先看这张表）**

`ParseParameterBounds` 带 `DisallowUnknownFields`：读侧没升 pin 的仓会把带**新键**的
`parameter_bounds` 规则**整条拒**（不是忽略字段，是整条不认）。所以契约加字段的安全顺序是
**所有读侧先升 pin**，再让治理面登记新键。下表是当前唯一真相（改 pin / 新增读侧时同步更新）：

| 仓 | contracts pin | 读 `parameter_bounds` 的位置 | 结论 |
|---|---|---|---|
| `tellurion-contracts` | 源头（tag `v0.22.0`） | `risk/parameter_bounds.go`（定义 + 严格解码 + `Validate`） | 已发版 |
| `tellurion`（core） | `v0.22.0` | `pkg/risk/policy.go` 的 `ParseParameterBounds`（薄转发） | 已升（`ee81cf9`） |
| `tellurion-risk` | `v0.22.0` | `internal/rule/bounds.go`（薄转发） | 已升（`80ab909`） |
| `tellurion-agent` | `v0.17.0` | 无（全仓无 `contracts/risk` 引用） | 非读侧；落后 pin |
| `tellurion-broker` | `v0.17.0` | 无 | 非读侧；落后 pin |
| `tellurion-analytics` | `v0.19.0` | 无（仅注释提到参数名） | 非读侧；落后 pin |
| `tellurion-orchestration` | `v0.19.0` | 无 | 非读侧；落后 pin |
| `tellurion-strategy` | `v0.11.0` | 无 | 非读侧；落后 pin |
| `tellurion-data` | `v0.20.0` | 无 | 非读侧；落后 pin |

**规则**：**开始消费 risk 快照的仓必须先升 pin，再上治理面**。上表六个「无」的仓里五个 pin
落后，它们只是恰好还没读 —— 一旦开始读快照（或用契约做快照严格解码），旧 pin 会把新字段
所在的那条规则整条拒掉，故障形态是「治理面登记成功、消费方拿不到策略参数」，不是编译错误。

**wire 影响（如实登记，逐条）**

| 字段 | `v0.16.0` 报文 | `v0.17.0` 报文 |
|---|---|---|
| `broker.OrderRequest.limit_price` | 有 `omitempty`，值 0 时**键省略** | `nil` 省略键；显式 `0` 现在发出 `"limit_price":0`（随后被 `Validate` 拒） |
| `broker.OrderState.avg_fill_price` | 无 `omitempty`，未成交时恒发 `"avg_fill_price":0` | `nil` 时**键省略**；未成交不再出现 0 |
| `engine.BacktestRequest.risk_free_rate` | 无 `omitempty`，恒发 `"risk_free_rate":0` | `nil` 时**键省略**；显式 0 发 `"risk_free_rate":0`（run_spec 黄金向量因此少这一段，见 CHANGELOG） |
| `domain.WalkForwardParams.train_days` 等 4 键 | 值类型，无 `omitempty`，恒发数字 | 仍无 `omitempty`：`nil` 发 `null`，显式 0 发 `0`（随后被 `Validate` 拒） |
| `run.ParentWindows.train_days` 等 4 键 | 同上 | 同上 |
| `market.Dividend.pay_date` | 无权省略，未实施时发 `0001-01-01T00:00:00Z` | `nil` 时**键省略** |
| `market.Stock.market_cap` | 无权省略，缺源时发 `0` | `nil` 时**键省略** |
| `market.IndexConstituent.out_date` | 恒发零时刻 | `nil` 时**键省略** |
| `domain.MarketRegime.sentiment` | 恒发 `0`（未计算与中性同形） | `nil` 时**键省略**；中性发 `0` |
| `domain.BacktestResult.max_drawdown_date` | 恒发零时刻 | `nil` 时**键省略** |
| `risk.ParameterBounds.daily_turnover_cap` | 无权省略，未配置时发 `0` | `nil` 时**键省略**（且 `Validate` 拒跑） |
| `dataprotocol.UnifiedDataPoint.visible_at` | （`v0.16.0` 已改）发零时刻 | `nil` 时发 `null` |

> canonical hash / 既有黄金向量：`engine.NewCanonical` 逐字段手写字节、`risk.Snapshot.Hash` 哈希原始
> `Params` JSON —— 类型改成指针不改变这两处编码，`14ecab86…` / `873523e7…` / `63d60b0f…` 零改动。
> 唯一的黄金向量变更是 `engine` run_spec 存量请求（少 `,"risk_free_rate":0`），见 `v0.17.0` CHANGELOG。

---

### 5.12 研究协议面（`research/`，V3 M0-01——✅ 2026-12-06 新建，`v0.25.0`）

> 设计事实源：`tellurion-docs:docs/design/v3-0-m0-implementation-design.md` §2–§3 / §9.1。
> 本仓只落**四对象 + refs/context 的形状、冻结词表、严格 Validate 与 canonical/hash**；
> 存储、API、trial 计数、三态结论映射归 orchestration / data / analytics / agent。
> **零 I/O、零时钟、零存储**（ADR-0004）。

**canonical 与 hash（逐字节冻结）**

```text
content_hash = lower_hex(sha256(domain_tag + "\n" + canonical_bytes))
```

| 对象 | 域标签 | 黄金 canonical 长度 / hash |
|---|---|---|
| `ResearchSpec` | `tellurion.research.research_spec/v1` | `4a420e86…d57`（见 `research/golden_test.go`） |
| `UniverseSpec` | `tellurion.research.universe_spec/v1` | `641b4995…81b` |
| `LabelSpec` | `tellurion.research.label_spec/v1` | `1ff3d5c9…922` |
| `ResearchProtocol` | `tellurion.research.research_protocol/v1` | `9b45df22…4ee` |
| `ProtocolRef` | `tellurion.research.protocol_ref/v1` | `01e0767e…ce1`（三元组自身身份，不写回 `content_hash`） |

**hash 排除字段**：`content_hash` 自身与 `frozen_at`（服务端创建时刻）**不进入
canonical_bytes**；客户端按同一排除规则计算，服务端重算并比对。`created_at` 属 owner
仓存储列，不在契约对象里。

canonical 规则：UTF-8、无 BOM、无空白；对象字段按结构体声明顺序；字符串标准 JSON 转义、
不做 HTML 转义；数字只允许整数/十进制定点（禁科学计数法、NaN、Inf），**最多 6 位小数**
（超出即拒、不四舍五入），去掉末尾 0 / 前导 0，不允许 `+` 与 `-0`（`0.00030` 与 `0.0003`
归一成同一字节）；日期 `YYYY-MM-DD`、时间戳 RFC3339 UTC **秒级、`Z` 结尾**（不带小数秒）；
可空字段统一写 `null`，不省略键；空数组写 `[]`。

**引用分型（不能互相顶替）**

| 角色 | 字段 | 规则 |
|---|---|---|
| 对象引用 | `research_ref` / `universe_ref` / `label_ref` / `protocol_ref` | `{id, version, content_hash}` 三元组，缺一即拒，必须能在 owner 仓读回 |
| 版本化外部引用 | `snapshot_ref` / `return_definition_ref` / `metric_caliber_ref` / `cost_model_ref` | 非空、带命名空间/版本（`.../v1` 或 core 现有 ID 如 `ashare-metric-v1`）；不按对象读回 |
| 可空外部引用 | `baseline_ref` / `benchmark_ref` | `null` = 无基线 / 无基准；非 null 按版本化外部引用校验；空串拒 |
| 来源引用 | `members.source_ref` | 非空 URI/文本，不参与对象身份 |

**数组排序逐字段定义**

| 升序（canonical 排序，输入顺序不影响 hash） | 保持声明顺序（换序 = 内容变 = hash 变） |
|---|---|
| `ResearchSpec.counter_hypotheses` / `forbidden_scope` | `ResearchSpec.asset_scope` |
| `UniverseSpec.symbols`（同时去重）/ `members`（按 symbol） | `ResearchProtocol.stopping_rules` |
| `LabelSpec.primary_metrics` | 其余未列出的对象数组 |
| `ResearchProtocol.secondary_metrics` / `random_seeds` / `strategy_params` 与 `parameter_space` 键 | |

**必填 / 可空语义**

- 必填数组用 nil 与 `[]` 区分：nil = 未提供 ⇒ 拒；`[]` = 显式空集合（仅
  `forbidden_scope` / `secondary_metrics` / `random_seeds` / `parameter_space` 允许空）。
- 可空字符串用 `*string`：nil = 未提供，wire 出 `null`；空串不是「没有」⇒ 拒。
  M0 的 `benchmark_ref` / `baseline_ref` / `delisted_on` / `snapshot_ref.data_version`
  都按这条执行。
- `UniverseSpec.symbols` 与 `members` 必须同一集合、逐票一一对应；`members` 的
  `listed_on` 必填、`delisted_on` 不得早于 `listed_on`。
- `ResearchProtocol.wfa_plan` 是 `WFAPlan`，四个参数在协议里**必须全部显式正整数**
  （不是 `domain.WalkForwardParams` 的 `*int` 请求形态），不得让 core 用默认补齐；
  `purge_embargo` 复用 `run.PurgeEmbargoSpec`，合计 `< 1` 拒。
- `trial_budget.counting_rule` 固定 `attempts`：`max_trials` 计入 attempt/提交次数
  （含失败与重试），不是仅 `trial_id` 去重数。
- `parameter_space` / `strategy_params` 的值是 `Scalar`（字符串 / 数字 / 布尔），
  数字执行 §3.2.4 的小数纪律。
- `base_run_spec.fill_timing` 复用 `engine.FillTiming`（`next_open` / `same_close`）；
  `LabelSpec.signal_time` / `execution_time` **同样复用**该词表，不新增 `close` 等未登记值。

**严格解码与破坏判据**

`Parse*` 一律：`DisallowUnknownFields` → 尾部内容检查 → `Validate`（含 hash 重算比对）。
未知字段 → `ErrUnknownField`；未知枚举 → `ErrInvalidEnum`；非 v1 → `ErrInvalidVersion`；
`content_hash` 缺失/非 hex → `ErrHashMissing`；内容改动但保留旧 hash → `ErrHashMismatch`。
四条破坏验证（已随 `v0.25.0` 实测）：

1. 协议字节改动但不换 hash ⇒ `Parse*` / `Validate` 报 `ErrHashMismatch`；
2. 数组换序：升序字段同 hash，声明顺序字段不同 hash；
3. 非 UTC `frozen_at` / 未知枚举 / 非 v1 版本 ⇒ 拒；
4. 删掉 `content_hash` 或写成空串 ⇒ `ErrHashMissing`。

**明确不做**：标签生成、训练/验证切分、purge/embargo 计算、切窗/锁档、指标计算、
trial 计数、第二证据账、存储与 HTTP API。core 的 `overall_pass` 与指标原样消费，
不得在契约层重算。

**边界（归别的仓，不随本包下沉）**：

- `parent_job_id` 与 `attempt` 只出现在 orchestration 的 `run.research_trials` 行
  （replay 时才产生）；协议对象**不含** `parent_job_id`，也不承载 trial 计数。
- `overall_pass` 取 core `POST /api/walkforward/metrics`（或同一次
  `POST /api/walkforward` 响应的等价值）；**逐折成交数**取 `POST /api/walkforward`
  逐窗 `test_result.total_trades`（或子 run 结果）——both 由 orchestration 读取，
  契约只认指标名，不重算、不推导。
- 三态结论（`passed` / `failed` / `inconclusive` / `environment_failed` /
  `uncovered`）与「`environment_failed` 优先于 `inconclusive`」的映射归
  orchestration；`unavailable`（账本可达但单条证据残缺）vs 连接失败
  （`environment_failed`）的边界同样在消费侧，契约层不建第二证据账。

---

## 6. 值对象面（`domain/`，S1 整包迁入——✅ 2026-10-22 已落）

来源与再生成：**本仓内**跑 `go run ./tools/check_api_surface -list`（逐符号清单以该命令当场输出为准，本节不抄数字——一抄就会漂）。`engine` 的符号见 §4/§5。
**逐符号清单不在这里手抄**——抄一份就会漂；落码时用上面这条命令生成 §4 的表，再按下面分组填稳定性。

| 组 | 代表符号 | 稳定性 | 备注 |
|---|---|---|---|
| 回测输入输出 | `BacktestResult`、`PortfolioValue`、`Trade`、`WalkForward*` | stable（`BacktestResult` 的**指标口径**受 SPEC 冻结节约束） | `BacktestResult` **没有也不该有 `Status`**——三值属响应层，见 `tellurion-agent:docs/TASKS.md` OBS-01-R2-A 的 core 裁决 (b)。`BacktestParams` / `RiskMetrics` 只有 core 使用，已按 CT-06-B 迁回 `tellurion:pkg/domain` |
| 仪器域行情（已移出本包） | ~~`OHLCV`、`Stock`、`Fundamental`、`IndexDaily`、`Dividend`、`Split`~~（原 `market/` 的类型别名） | — | **CT-06-ALIAS-EXIT（2026-11-11；随 MINOR `v0.10.0` 发布（2026-11-11，tag 已推 origin，7 仓已 pin））已删除这 6 个根别名**：实体一直在 `domain/market`，请直接 `import ".../domain/market"`。`FundamentalData` / `IndexConstituent` 根别名早前已按 CT-06-B 删除 |
| 时间/频率语义 | `Frequency`、`FrequencySpec`、`TimeSemantics`、`AsiaShanghai`、`Visible*`、`DailyVisibleAt` | **frozen** | PIT 红线：`tellurion:docs/SPEC.md` §「时间语义（PIT 红线）」。⚠️ 说清来源——core「冻结 schema 变更评审」点名的名单是三契约（RunSpec/ResultSpec/SignalSpec），这一行的 frozen 是**本文件按 §2 定义给的标注**，依据是它已有注册期闸门（D2）与逐源钉子（`tellurion:pkg/data/source/registry_rev05_test.go` 等把每个 connector 的 `TimeSemantics` 钉死）；改语义同样要先让那些测试红 |
| 信号与订单 | `Direction`（4 个常量）、`MarketRegime` | stable | `Signal` / `Order` / `OrderType` 族 / `Position` / `Portfolio` / `RiskMetrics` / `TargetPosition` / `PositionSize` / `StopLossEvent` / `RiskManager` 只有 core 使用，已按 CT-06-B 迁回 `tellurion:pkg/domain` |
| 因子族 | `FactorType` + 名册常量、`ParseFactorType`、`FactorSource*`、`FactorHypothesis`、`BuiltinFactorHypotheses` | stable（名册词表扩展 = 加名 + 定义 + 同步 SPEC） | 其余因子形状（`FactorKernel` / `FactorCaliber` / `FactorDefinition` / `FactorRegistration` / `FactorMiningRecord` / `FactorOutput` / `FactorCacheEntry` / `FactorReturn` / `ICEntry` / `BuiltinFactorDefinitions`）只有 core 使用，已按 CT-06-B 迁回 `tellurion:pkg/domain`；`BuiltinFactorHypotheses` 因 core + agent 两个使用方留本仓 |
| 配置形状 | ~~`Config`、`ServiceConfig`、`DatabaseConfig`、`RedisConfig`、`TushareConfig`~~（**已按 §8 #2 裁决删除：零引用 + 含 `Password`**）、~~`StrategyConfig`~~（CT-06-B 删除：0 使用方）、`ExecutionConfig`（CT-06-B 迁回 core） | — | 本节已无 `*Config` 登记行；`engine/` 的 `TradingConfig` / `PriceLimitConfig` 另按「冻结面伴生名」保留（[`adr/0002`](adr/0002-config-族的边界处置.md) ③） |
| 单使用方残留（已清零） | ~~5 个 market 别名（`OHLCV` / `Stock` / `IndexDaily` / `Split` / `Dividend`）+ `Fundamental`~~ | — | **CT-06-ALIAS-EXIT（2026-11-11；随 MINOR `v0.10.0` 发布（2026-11-11，tag 已推 origin，7 仓已 pin））已删除全部 6 个根别名**，改用 `domain/market.*`；删除前 11 仓重跑实测真实残留 0。逐名处置见 §6.1 |

> **公司行为族已删除（CT-06，2026-11-07）**：`CorporateAction` / `ActionType` / `CashDividend` / `BonusShare` / `CorporateActionSplit` / `RightsIssue` / `Placement` / `ActionEngine` / `ApplyResult` / `ApplyOutcome` 及构造函数共 68 个符号，连同旧名别名 `MarketDataProvider`（1 个符号），11 仓重跑均 0 使用方，已从 §4 与代码中删除。破坏性记录见 `CHANGELOG.md`。

### 6.1 CT-06 重跑处置清单（2026-11-07，119 个根名）

> **取证命令**（PowerShell，11 个同级仓 `C:\Users\ruoxi\Workspace\tellurion*`，排除本仓；`*.go` 含测试；只统计导入 `github.com/ruoxizhnya/tellurion-contracts/domain` 的文件里的选择器）：
> `Get-ChildItem <repo> -Recurse -Filter *.go | ForEach-Object { Select-String -Path $_ -Pattern '\bdomain\.<Name>\b' }`
> 下表每条的证据列 = 代表性 `repo:path:line` + 该仓命中数（`nontest` / `test` 单列）。「0」= 11 仓全部 0 命中。基线 `go run ./tools/check_api_surface -list` 当日 `domain/` 根包 176 符号 / 119 根名。
>
> **复核口径**：先 grep 初筛，再用 Go AST（`go/parser`）只数 `SelectorExpr`，排除字符串 / 注释里的 `domain.X`。AST 复核后只有 5 个根名从「2 仓」降为「1 仓」：`OHLCV` / `OrderType` / `OrderTypeLimit` / `OrderTypeMarket` / `Portfolio`——agent 侧命中全部位于 `tellurion-agent:pkg/ai/prompts.go` 的提示词代码示例字符串，不是编译使用方；处置已改判为迁回。
>
> **处置统计**：删除 22 个根名（69 个符号，含 `MarketDataProvider`）；保留 36 个根名（34 个 ≥2 使用方 + `CaliberRank` / `CaliberRaw` 两个封闭词表成员）；迁回建议 61 个根名（均只有 1 个使用方：`tellurion` 60 + `tellurion-agent` 1，本轮因跨仓边界不执行）。删除后 `domain/` 根包 107 符号 / 97 根名。
>
> **CT-06-A 已执行（2026-11-09）**：`tellurion-agent` 侧唯一使用方 `BuiltinHypothesisFor` 1 个符号已迁回该仓（`pkg/ai/tools/builtin` 内私有 `builtinHypothesisFor`），本仓同步删除；`domain/` 根包变为 **106 符号 / 96 根名**，迁回待办剩 **60 个根名（全部属 core）**。内置表 `BuiltinFactorHypotheses` 因 core + agent 两个使用方，留在本仓不迁。
>
> **CT-06-B 已执行（2026-11-10，补裁 #12）**：60 个 core-only 根名处理完毕。下表「处置」列保留 2026-11-07 判定原貌（历史证据不追改），实际落地以本块为准，分三类：
> 1. **迁回 core**：本仓已删同名导出，实类型迁入 `tellurion:pkg/domain`（core 新建包承载；market 别名在 core 侧同形重建，不重导出共享符号）。本仓对应删掉 `domain/` 13 个文件，并收缩 `types.go` / `backtest.go` / `factor.go`。
> 2. **删除且不在 core 重建（11 仓实测 0 编译使用方）**：`StrategyConfig`；`Sector` / `StockSector` / `StockIndustry`（`domain/sector.go` 整文件删除）；`IndexConstituent` / `FundamentalData` 两个**根别名**（实体仍在 `domain/market/`，需要时直接 import 该包）。
> 3. **留本仓**：6 个 market 别名（`Fundamental` 仍被 `tellurion-data` 直接使用；其余是同一类型别名）；`FactorMarketActivity`（`FactorType` 名册成员，随 `ParseFactorType` 留）；`MacroSeries` / `MarketActivity`（core + `tellurion-data`）；`BuiltinFactorHypotheses`（core + agent）。
>
> 破坏性记录见 `CHANGELOG.md`；core 侧调用点已同批切至 `tellurion/pkg/domain`（见 core 仓同笔 commit 与 `internal/repoguard/contract_identity_test.go` 的腿 A/C 口径）。
>
> **CT-06-ALIAS-EXIT 已执行（2026-11-11；随 MINOR `v0.10.0` 发布（2026-11-11，tag 已推 origin，7 仓已 pin））**：上表 CT-06-B 块第 3 类「留本仓」的 **6 个 market 别名自本块起作废**——`OHLCV` / `Stock` / `IndexDaily` / `Split` / `Dividend` / `Fundamental` 已从 `domain/` 根包删除（`market_alias_test.go` 整文件删除；`types.go` 只剩 `Direction` 族与 `MarketRegime`）。删除前置与实测：
> 1. **11 仓重跑（2026-11-11）**：六名经**根包别名**的真实编译残留 = **0**（core 188 / agent 48 / data 3 / contracts 7 个文件 import 根 `domain`，但均未使用六名）；dot-import = 0；本地再别名 = 0。字符串字面量命中（`"OHLCV"` 等，用于错误分类与测试数据）不依赖类型别名，不构成阻塞。
> 2. **先修后删**：`tellurion-agent` 的 6 处非归档引用已于同日改指 `market.*` / core 的 `domain.Portfolio`（`tellurion-agent:a6e7d02`）；`tellurion-data` 更早已改 `market.Fundamental`。
> 3. **护栏**：本仓 `go build ./...`、`go vet ./...`、`go test ./...` 与 `check_api_surface` / `check_surface_freeze` / `check_contract_shape` / `check_release_matrix` 全部通过（实测输出记在 `docs/TASKS.md` 的收口记录）。
> 4. **下游 pin**：`tellurion` / `tellurion-agent` / `tellurion-data` 仍 pin `v0.9.0`；因已不使用六名，升 pin 前仍可编译。升 pin 是发版后的独立 PR（需远端 tag）。

| 根名 | 使用方仓数 | 处置 | grep 出处（repo:path:line / 命令 + 命中数） |
|---|---|---|---|
| `ActionBonusShare` | 0 | 删除 | 11 仓 grep `\bdomain\.ActionBonusShare\b` → 0 命中（含测试） |
| `ActionCashDividend` | 0 | 删除 | 11 仓 grep `\bdomain\.ActionCashDividend\b` → 0 命中（含测试） |
| `ActionEngine` | 0 | 删除 | 11 仓 grep `\bdomain\.ActionEngine\b` → 0 命中（含测试） |
| `ActionPlacement` | 0 | 删除 | 11 仓 grep `\bdomain\.ActionPlacement\b` → 0 命中（含测试） |
| `ActionRegister` | 1 | 迁回（待跨仓单） | tellurion:pkg/data/factor_governance.go:129 (6 hits, nontest=2, test=4) |
| `ActionRightsIssue` | 0 | 删除 | 11 仓 grep `\bdomain\.ActionRightsIssue\b` → 0 命中（含测试） |
| `ActionRollback` | 1 | 迁回（待跨仓单） | tellurion:pkg/data/factor_governance.go:162 (5 hits, nontest=2, test=3) |
| `ActionSplit` | 0 | 删除 | 11 仓 grep `\bdomain\.ActionSplit\b` → 0 命中（含测试） |
| `ActionType` | 0 | 删除 | 11 仓 grep `\bdomain\.ActionType\b` → 0 命中（含测试） |
| `ApplyOutcome` | 0 | 删除 | 11 仓 grep `\bdomain\.ApplyOutcome\b` → 0 命中（含测试） |
| `ApplyResult` | 0 | 删除 | 11 仓 grep `\bdomain\.ApplyResult\b` → 0 命中（含测试） |
| `BacktestParams` | 1 | 迁回（待跨仓单） | tellurion:cmd/analysis/handlers_backtest_readpath_test.go:56 (34 hits, nontest=13, test=21) |
| `BacktestResult` | 2 | 保留 | tellurion:cmd/analysis/handlers_backtest_readpath_test.go:57 (72 hits, nontest=23, test=49) ; tellurion-agent:cmd/ai/handlers_explore.go:381 (99 hits, nontest=38, test=61) |
| `BonusShare` | 0 | 删除 | 11 仓 grep `\bdomain\.BonusShare\b` → 0 命中（含测试） |
| `BuiltinFactorDefinitions` | 1 | 迁回（待跨仓单） | tellurion:cmd/analysis/handlers_factor.go:195 (27 hits, nontest=3, test=24) |
| `BuiltinFactorHypotheses` | 2 | 保留 | tellurion:pkg/storage/factor_hypothesis.go:55 (2 hits, nontest=2, test=0) ; tellurion-agent:pkg/ai/tools/builtin/factor_hypothesis_tool.go:191 (9 hits, nontest=6, test=3) |
| `BuiltinHypothesisFor` | 1 | ✅ 已迁回 agent（CT-06-A，2026-11-09） | 原 `tellurion-agent:pkg/ai/tools/builtin/factor_hypothesis_tool.go:156`；现为本仓外的 `builtinHypothesisFor`，本仓已删除 |
| `CaliberRank` | 0 | 保留（封闭词表） | 11 仓 grep → 0 命中；`domain/factor_output.go:19` 词表成员，`FactorCaliber.Valid()` 依赖 |
| `CaliberRaw` | 0 | 保留（封闭词表） | 11 仓 grep → 0 命中；`domain/factor_output.go:21` 词表成员，`FactorCaliber.Valid()` 依赖 |
| `CaliberZScore` | 1 | 迁回（待跨仓单） | tellurion:cmd/data/mining_cmd_test.go:105 (14 hits, nontest=1, test=13) |
| `CashDividend` | 0 | 删除 | 11 仓 grep `\bdomain\.CashDividend\b` → 0 命中（含测试） |
| `CorporateAction` | 0 | 删除 | 11 仓 grep `\bdomain\.CorporateAction\b` → 0 命中（含测试） |
| `CorporateActionSplit` | 0 | 删除 | 11 仓 grep `\bdomain\.CorporateActionSplit\b` → 0 命中（含测试） |
| `DefaultExecutionConfig` | 1 | 迁回（待跨仓单） | tellurion:pkg/backtest/execution/execution_test.go:13 (17 hits, nontest=2, test=15) |
| `Direction` | 2 | 保留 | tellurion:cmd/analysis/alert_loop_test.go:71 (62 hits, nontest=40, test=22) ; tellurion-agent:pkg/ai/yaml/config.go:59 (3 hits, nontest=3, test=0) |
| `DirectionClose` | 2 | 保留 | tellurion:cmd/analysis/handlers_export_test.go:51 (126 hits, nontest=32, test=94) ; tellurion-agent:pkg/ai/yaml/config.go:62 (1 hits, nontest=1, test=0) |
| `DirectionHold` | 2 | 保留 | tellurion:pkg/backtest/engine.go:1671 (13 hits, nontest=9, test=4) ; tellurion-agent:pkg/ai/yaml/config.go:62 (1 hits, nontest=1, test=0) |
| `DirectionLong` | 2 | 保留 | tellurion:cmd/analysis/handlers_execution.go:184 (414 hits, nontest=50, test=364) ; tellurion-agent:cmd/ai/handlers_explore_test.go:59 (5 hits, nontest=1, test=4) |
| `DirectionShort` | 2 | 保留 | tellurion:cmd/dualrun/diff.go:63 (75 hits, nontest=33, test=42) ; tellurion-agent:pkg/ai/yaml/config.go:62 (1 hits, nontest=1, test=0) |
| `Dividend` | 1 | 迁回（待跨仓单） | tellurion:cmd/data/sync_dates_rev24_test.go:42 (26 hits, nontest=18, test=8) |
| `ETFConstituent` | 1 | 迁回（待跨仓单） | tellurion:cmd/analysis/handlers_industry_test.go:280 (19 hits, nontest=12, test=7) |
| `ExecutionConfig` | 1 | 迁回（待跨仓单） | tellurion:pkg/backtest/aliases.go:155 (41 hits, nontest=24, test=17) |
| `FactorCacheEntry` | 1 | 迁回（待跨仓单） | tellurion:cmd/data/handlers_factor.go:36 (39 hits, nontest=21, test=18) |
| `FactorCaliber` | 1 | 迁回（待跨仓单） | tellurion:pkg/mining/mining.go:83 (1 hits, nontest=1, test=0) |
| `FactorContractLiabilityRatio` | 2 | 保留 | tellurion:pkg/data/factor_equitydeep.go:476 (7 hits, nontest=1, test=6) ; tellurion-agent:pkg/ai/tools/builtin/factor_hypothesis_tool_test.go:151 (1 hits, nontest=0, test=1) |
| `FactorDefinition` | 1 | 迁回（待跨仓单） | tellurion:cmd/analysis/handlers_factor_registration.go:68 (62 hits, nontest=30, test=32) |
| `FactorGrossMarginTrend` | 2 | 保留 | tellurion:cmd/data/handlers_factor_test.go:86 (13 hits, nontest=1, test=12) ; tellurion-agent:pkg/ai/tools/builtin/factor_hypothesis_tool_test.go:151 (1 hits, nontest=0, test=1) |
| `FactorGrowth` | 2 | 保留 | tellurion:pkg/data/factor_registry_test.go:27 (3 hits, nontest=0, test=3) ; tellurion-agent:pkg/ai/tools/builtin/factor_hypothesis_tool_test.go:150 (1 hits, nontest=0, test=1) |
| `FactorHypothesis` | 2 | 保留 | tellurion:pkg/storage/factor_hypothesis.go:23 (6 hits, nontest=6, test=0) ; tellurion-agent:pkg/ai/tools/builtin/factor_hypothesis_tool.go:34 (24 hits, nontest=13, test=11) |
| `FactorInventoryTurnoverDelta` | 2 | 保留 | tellurion:pkg/data/factor_equitydeep.go:568 (6 hits, nontest=1, test=5) ; tellurion-agent:pkg/ai/tools/builtin/factor_hypothesis_tool_test.go:153 (1 hits, nontest=0, test=1) |
| `FactorKernel` | 1 | 迁回（待跨仓单） | tellurion:pkg/data/factor_registry_test.go:45 (1 hits, nontest=0, test=1) |
| `FactorMarketActivity` | 1 | 迁回（待跨仓单） | tellurion:pkg/data/factor_market_activity_governance_test.go:22 (16 hits, nontest=0, test=16) |
| `FactorMiningRecord` | 1 | 迁回（待跨仓单） | tellurion:cmd/data/mining_cmd.go:63 (29 hits, nontest=10, test=19) |
| `FactorMomentum` | 2 | 保留 | tellurion:cmd/data/handlers_factor_test.go:97 (101 hits, nontest=3, test=98) ; tellurion-agent:pkg/ai/prompts.go:59 (2 hits, nontest=1, test=1) |
| `FactorOCFToNetProfit` | 2 | 保留 | tellurion:pkg/data/factor_equitydeep.go:504 (6 hits, nontest=1, test=5) ; tellurion-agent:pkg/ai/tools/builtin/factor_hypothesis_tool_test.go:152 (1 hits, nontest=0, test=1) |
| `FactorOutput` | 1 | 迁回（待跨仓单） | tellurion:e2e/guard/spec_drift_test.go:218 (2 hits, nontest=0, test=2) |
| `FactorQuality` | 2 | 保留 | tellurion:pkg/backtest/cache/factor_cache.go:229 (14 hits, nontest=3, test=11) ; tellurion-agent:pkg/ai/prompts.go:59 (2 hits, nontest=1, test=1) |
| `FactorRegistration` | 1 | 迁回（待跨仓单） | tellurion:cmd/analysis/handlers_factor_registration.go:12 (43 hits, nontest=22, test=21) |
| `FactorReturn` | 1 | 迁回（待跨仓单） | tellurion:pkg/data/factor_attribution.go:23 (11 hits, nontest=9, test=2) |
| `FactorROEDuPontLeverage` | 2 | 保留 | tellurion:pkg/data/factor_equitydeep.go:532 (6 hits, nontest=1, test=5) ; tellurion-agent:pkg/ai/tools/builtin/factor_hypothesis_tool_test.go:152 (1 hits, nontest=0, test=1) |
| `FactorSize` | 2 | 保留 | tellurion:pkg/data/factor_governance_test.go:149 (11 hits, nontest=0, test=11) ; tellurion-agent:pkg/ai/tools/builtin/factor_hypothesis_tool_test.go:150 (1 hits, nontest=0, test=1) |
| `FactorSourceAdHoc` | 2 | 保留 | tellurion:pkg/mining/mining.go:61 (2 hits, nontest=2, test=0) ; tellurion-agent:pkg/ai/tools/builtin/factor_hypothesis_tool.go:170 (4 hits, nontest=2, test=2) |
| `FactorSourceAI` | 2 | 保留 | tellurion:cmd/data/mining_cmd_test.go:110 (4 hits, nontest=1, test=3) ; tellurion-agent:pkg/ai/tools/builtin/factor_hypothesis_tool_test.go:82 (5 hits, nontest=0, test=5) |
| `FactorSourceLiterature` | 2 | 保留 | tellurion:pkg/mining/mining.go:60 (1 hits, nontest=1, test=0) ; tellurion-agent:pkg/ai/tools/builtin/factor_hypothesis_tool_test.go:54 (2 hits, nontest=0, test=2) |
| `FactorSourceSupplyChain` | 2 | 保留 | tellurion:pkg/mining/mining.go:61 (1 hits, nontest=1, test=0) ; tellurion-agent:pkg/ai/tools/builtin/factor_hypothesis_tool_test.go:68 (2 hits, nontest=0, test=2) |
| `FactorType` | 2 | 保留 | tellurion:cmd/analysis/handlers_factor_registration.go:78 (98 hits, nontest=59, test=39) ; tellurion-agent:pkg/ai/prompts.go:57 (14 hits, nontest=7, test=7) |
| `FactorValue` | 2 | 保留 | tellurion:pkg/backtest/engine_accessors_test.go:155 (23 hits, nontest=3, test=20) ; tellurion-agent:pkg/ai/prompts.go:59 (3 hits, nontest=1, test=2) |
| `FactorVolatility` | 2 | 保留 | tellurion:pkg/data/factor_registry_test.go:27 (3 hits, nontest=0, test=3) ; tellurion-agent:pkg/ai/tools/builtin/factor_hypothesis_tool_test.go:150 (1 hits, nontest=0, test=1) |
| `Fundamental` | 2 | 保留 | tellurion:pkg/backtest/engine_accessors_test.go:25 (82 hits, nontest=57, test=25) ; tellurion-data:internal/ingest/tushare_adapter.go:187 (3 hits, nontest=3, test=0) |
| `FundamentalData` | 1 | 迁回（待跨仓单） | tellurion:cmd/data/handlers_factor_test.go:40 (45 hits, nontest=21, test=24) |
| `FundamentalsDetailRow` | 1 | 迁回（待跨仓单） | tellurion:cmd/data/handlers_equitydeep_ingest.go:104 (37 hits, nontest=9, test=28) |
| `ICEntry` | 1 | 迁回（待跨仓单） | tellurion:pkg/data/factor_attribution.go:24 (12 hits, nontest=10, test=2) |
| `IndexConstituent` | 1 | 迁回（待跨仓单） | tellurion:cmd/data/sync_index_constituents_persist_test.go:43 (28 hits, nontest=13, test=15) |
| `IndexDaily` | 1 | 迁回（待跨仓单） | tellurion:e2e/guard/spec_drift_test.go:228 (17 hits, nontest=11, test=6) |
| `IndustryVitality` | 1 | 迁回（待跨仓单） | tellurion:cmd/analysis/handlers_industry_test.go:232 (17 hits, nontest=8, test=9) |
| `KernelCode` | 1 | 迁回（待跨仓单） | tellurion:pkg/data/factor.go:369 (10 hits, nontest=4, test=6) |
| `KernelFormula` | 1 | 迁回（待跨仓单） | tellurion:cmd/analysis/handlers_factor_registration_test.go:49 (16 hits, nontest=5, test=11) |
| `KernelLeaf` | 1 | 迁回（待跨仓单） | tellurion:cmd/analysis/handlers_factor_registration_test.go:49 (7 hits, nontest=4, test=3) |
| `KernelPending` | 1 | 迁回（待跨仓单） | tellurion:pkg/data/factor.go:389 (9 hits, nontest=4, test=5) |
| `MacroSeries` | 2 | 保留 | tellurion:cmd/analysis/handlers_macro_test.go:122 (33 hits, nontest=14, test=19) ; tellurion-data:internal/ingest/transport.go:37 (1 hits, nontest=1, test=0) |
| `MarketActivity` | 2 | 保留 | tellurion:cmd/data/handlers_factor_test.go:49 (49 hits, nontest=16, test=33) ; tellurion-data:internal/ingest/transport.go:42 (1 hits, nontest=1, test=0) |
| `MarketDataProvider` | 0 | 删除 | 11 仓 grep `\bdomain\.MarketDataProvider\b` → 0 命中（含测试） |
| `MarketRegime` | 2 | 保留 | tellurion:cmd/analysis/handlers_risk.go:92 (73 hits, nontest=35, test=38) ; tellurion-agent:pkg/ai/client/risk_client.go:62 (20 hits, nontest=5, test=15) |
| `NewActionEngine` | 0 | 删除 | 11 仓 grep `\bdomain\.NewActionEngine\b` → 0 命中（含测试） |
| `NewBonusShare` | 0 | 删除 | 11 仓 grep `\bdomain\.NewBonusShare\b` → 0 命中（含测试） |
| `NewCashDividend` | 0 | 删除 | 11 仓 grep `\bdomain\.NewCashDividend\b` → 0 命中（含测试） |
| `NewPlacement` | 0 | 删除 | 11 仓 grep `\bdomain\.NewPlacement\b` → 0 命中（含测试） |
| `NewRightsIssue` | 0 | 删除 | 11 仓 grep `\bdomain\.NewRightsIssue\b` → 0 命中（含测试） |
| `NewSplit` | 0 | 删除 | 11 仓 grep `\bdomain\.NewSplit\b` → 0 命中（含测试） |
| `OHLCV` | 1 | 迁回（待跨仓单） | tellurion:cmd/analysis/handlers_risk.go:43 (795 hits, AST 复核 nontest=262, test=533)；agent 侧仅 `pkg/ai/prompts.go:43` 的提示词代码示例字符串，**非编译使用方** |
| `Order` | 1 | 迁回（待跨仓单） | tellurion:pkg/backtest/engine_daily.go:836 (147 hits, nontest=51, test=96) |
| `OrderType` | 1 | 迁回（待跨仓单） | tellurion:cmd/analysis/alert_loop_test.go:71 (23 hits, AST 复核 nontest=16, test=7)；agent 侧仅 `pkg/ai/prompts.go:34` 的提示词代码示例字符串，**非编译使用方** |
| `OrderTypeLimit` | 1 | 迁回（待跨仓单） | tellurion:cmd/analysis/wiring/live_trader_port_test.go:80 (42 hits, AST 复核 nontest=12, test=30)；agent 侧仅 `pkg/ai/prompts.go:34-35` 的提示词代码示例字符串，**非编译使用方** |
| `OrderTypeMarket` | 1 | 迁回（待跨仓单） | tellurion:cmd/analysis/handlers_execution.go:181 (96 hits, AST 复核 nontest=19, test=77)；agent 侧仅 `pkg/ai/prompts.go:34` 的提示词代码示例字符串，**非编译使用方** |
| `OrderTypeStop` | 1 | 迁回（待跨仓单） | tellurion:pkg/live/engine.go:338 (8 hits, nontest=3, test=5) |
| `OrderTypeTrailing` | 1 | 迁回（待跨仓单） | tellurion:pkg/live/engine.go:281 (13 hits, nontest=4, test=9) |
| `ParseFactorType` | 2 | 保留 | tellurion:cmd/analysis/handlers_factor.go:19 (7 hits, nontest=6, test=1) ; tellurion-agent:pkg/ai/tools/builtin/factor_hypothesis_tool.go:127 (2 hits, nontest=1, test=1) |
| `Placement` | 0 | 删除 | 11 仓 grep `\bdomain\.Placement\b` → 0 命中（含测试） |
| `Portfolio` | 1 | 迁回（待跨仓单） | tellurion:cmd/analysis/handlers_risk.go:91 (125 hits, AST 复核 nontest=42, test=83)；agent 侧仅 `pkg/ai/prompts.go:43` 的提示词代码示例字符串，**非编译使用方** |
| `PortfolioValue` | 2 | 保留 | tellurion:cmd/analysis/handlers_compare_test.go:79 (31 hits, nontest=21, test=10) ; tellurion-agent:cmd/ai/handlers_explore_test.go:51 (24 hits, nontest=5, test=19) |
| `Position` | 1 | 迁回（待跨仓单） | tellurion:cmd/analysis/handlers_risk.go:235 (117 hits, nontest=54, test=63) |
| `PositionSize` | 1 | 迁回（待跨仓单） | tellurion:pkg/backtest/engine.go:1859 (30 hits, nontest=24, test=6) |
| `RegistrationAction` | 1 | 迁回（待跨仓单） | tellurion:pkg/data/factor_governance_test.go:102 (1 hits, nontest=0, test=1) |
| `RegistrationActive` | 1 | 迁回（待跨仓单） | tellurion:cmd/analysis/handlers_factor_registration.go:108 (11 hits, nontest=3, test=8) |
| `RegistrationAuditEntry` | 1 | 迁回（待跨仓单） | tellurion:pkg/data/factor_governance.go:56 (11 hits, nontest=11, test=0) |
| `RegistrationRolledBack` | 1 | 迁回（待跨仓单） | tellurion:pkg/data/factor_governance.go:149 (3 hits, nontest=2, test=1) |
| `RegistrationStatus` | 1 | 迁回（待跨仓单） | tellurion:cmd/analysis/handlers_factor_registration.go:81 (1 hits, nontest=1, test=0) |
| `RelationIndustryMember` | 1 | 迁回（待跨仓单） | tellurion:cmd/analysis/handlers_industry_test.go:196 (10 hits, nontest=1, test=9) |
| `RightsIssue` | 0 | 删除 | 11 仓 grep `\bdomain\.RightsIssue\b` → 0 命中（含测试） |
| `RiskManager` | 1 | 迁回（待跨仓单） | tellurion:pkg/risk/interfaces.go:9 (15 hits, nontest=9, test=6) |
| `RiskMetrics` | 1 | 迁回（待跨仓单） | tellurion:pkg/backtest/metrics/performance.go:13 (4 hits, nontest=4, test=0) |
| `ScreenFilters` | 1 | 迁回（待跨仓单） | tellurion:pkg/storage/fundamentals.go:504 (19 hits, nontest=4, test=15) |
| `ScreenRequest` | 1 | 迁回（待跨仓单） | tellurion:cmd/data/handlers_stocks.go:316 (5 hits, nontest=4, test=1) |
| `ScreenResult` | 1 | 迁回（待跨仓单） | tellurion:pkg/storage/fundamentals.go:504 (34 hits, nontest=11, test=23) |
| `Sector` | 1 | 迁回（待跨仓单） | tellurion:pkg/data/sector_sync.go:19 (4 hits, nontest=4, test=0) |
| `Signal` | 1 | 迁回（待跨仓单） | tellurion:cmd/analysis/handlers_risk.go:90 (171 hits, nontest=74, test=97) |
| `Split` | 1 | 迁回（待跨仓单） | tellurion:cmd/data/sync_dates_rev24_test.go:56 (28 hits, nontest=18, test=10) |
| `Stock` | 1 | 迁回（待跨仓单） | tellurion:cmd/analysis/signals_e2e_test.go:104 (110 hits, nontest=60, test=50) |
| `StockIndustry` | 1 | 迁回（待跨仓单） | tellurion:pkg/data/sector_sync.go:18 (4 hits, nontest=4, test=0) |
| `StockSector` | 1 | 迁回（待跨仓单） | tellurion:pkg/data/sector_sync.go:20 (4 hits, nontest=4, test=0) |
| `StopLossEvent` | 1 | 迁回（待跨仓单） | tellurion:cmd/analysis/handlers_risk_execution_test.go:302 (16 hits, nontest=15, test=1) |
| `StrategyConfig` | 1 | 迁回（待跨仓单） | tellurion:cmd/analysis/handlers_strategy.go:51 (18 hits, nontest=12, test=6) |
| `SupplyChainEdge` | 1 | 迁回（待跨仓单） | tellurion:cmd/analysis/handlers_industry_test.go:195 (20 hits, nontest=13, test=7) |
| `SWIndustryNode` | 1 | 迁回（待跨仓单） | tellurion:cmd/analysis/handlers_industry_test.go:129 (24 hits, nontest=13, test=11) |
| `TargetPosition` | 1 | 迁回（待跨仓单） | tellurion:pkg/backtest/engine.go:842 (12 hits, nontest=7, test=5) |
| `Trade` | 2 | 保留 | tellurion:cmd/analysis/handlers_export_test.go:49 (120 hits, nontest=47, test=73) ; tellurion-agent:cmd/ai/handlers_explore_test.go:58 (14 hits, nontest=3, test=11) |
| `WalkForwardParams` | 2 | 保留 | tellurion:pkg/backtest/batch/batch.go:260 (18 hits, nontest=3, test=15) ; tellurion-agent:cmd/ai/http_runner.go:189 (11 hits, nontest=5, test=6) |
| `WalkForwardReport` | 2 | 保留 | tellurion:pkg/backtest/batch/batch.go:44 (35 hits, nontest=16, test=19) ; tellurion-agent:cmd/ai/http_runner.go:190 (19 hits, nontest=7, test=12) |
| `WalkForwardResult` | 2 | 保留 | tellurion:pkg/backtest/walkforward/walkforward.go:156 (31 hits, nontest=6, test=25) ; tellurion-agent:pkg/ai/tools/builtin/walkforward_tool_test.go:56 (4 hits, nontest=0, test=4) |

---

## 7. abi 常量族（`engine/` 内，✅ QT-05 已迁入）

来源：`tellurion:pkg/backtest/contracts/abi.go`（v2 修订见 `tellurion:docs/design/qt-decoupling/adr-029-amendment-host-api-v2.md`）。

| 组 | 符号 | 稳定性 | 判据 |
|---|---|---|---|
| host 函数名 | **v1 家族 8 个**：`HostFnGetBar` / `HostFnGetSeriesLen` / `HostFnGetSymbolCount` / `HostFnGetCrossSection` / `HostFnGetState` / `HostFnSetState` / `HostFnEmitSignal` / `HostFnLog`<br>**v2 家族 4 个**：`HostFnGetBar2` / `HostFnGetSeriesLen2` / `HostFnGetDate2` / `HostFnEmitTarget2`<br>合计 **12**（`HostFnCount()` = `len(hostFnContracts)`，返回枚举结果而非文档里的字面数） | **frozen** | 名字与签名成对冻结，`HostABIContract` / `HostABIContracts` 是唯一名单源（每条带 `Since: HostAbiV1/V2`）。artifact 导入表不符 ⇒ `ErrImportSignatureMismatch`；两族都不导 ⇒ `ErrAbiFamilyMissing`；混用 ⇒ `ErrAbiFamilyMixed`。<br>⚠️ 旧文档的「13 个」是**已被 core 订正的错数**（2026-10-21，QT-01 落代码时实测枚举为 12；见 `tellurion:docs/design/qt-decoupling/adr-029-amendment-host-api-v2.md` §2.1 的订正条）。真要加第 13 个：先改那张表、走一次 abi 冻结 |
| abi 版本 | `HostAbiV1` / `HostAbiV2` / `HostAbiVersion` / `HostAbiVersionFromName` / `HostFnCount` | **frozen** | `HostAbiVersion.Valid()` 只认 1/2；`HostAbiVersionFromName` 解析 `on_bar/N` 失败 ⇒ `ErrAbiVersionUnknown`；声明与导入段矛盾 ⇒ `ErrAbiVersionMismatch`；两族混用 ⇒ `ErrAbiFamilyMixed` |
| 内存区所有权 | `ExportHostParamsPtr` / `ExportHostScratchPtr` / `ExportHostScratchSize` / `MinHostParamsPtr` / `MinHostScratchSize` / `HostRegionExports` / `HostRegionAlignment` / `HostRegionDeclaration` / `ValidateParamsWrite` | **frozen** | 所有权写死在常量里；缺失 ⇒ `ErrHostRegionMissing`，非法 ⇒ `ErrHostRegionInvalid` |
| 预算上限 | `MaxParamsBytes` / `MaxScratchPerBar` / `MaxSignalsPerBar` / `MaxStateKeys` / `MaxStateValueBytes` / `MaxInstanceStateBytes` | **frozen** | 超限是 `Err*BudgetExceeded` / `ErrParamsTooLarge`，不是静默截断 |
| 值类型 / 字段号 | `HostI32` / `HostI64` / `HostF64` / `HostValueType` / `FieldClose`…`FieldVolume` / `FieldID` / `Action`…`ActionClose` / `Actions` / `FieldIDs` | **frozen** | **数字位就是线上协议**：错一位是「把 volume 当 close 用」——不报错、结果还看着合理（`abi.go` 里 FieldID 注释的原话）。非法值判据分三种，别混：`FieldID.Valid()` / `Action.Valid()` 只返回 **bool**（无哨兵）；`Action` 经 `String()` / `Direction()` 越界才给 `ErrActionIllegal`；`HostValueType` **没有** `Valid()`，它越不越界由导入签名比对拦（`ErrImportSignatureMismatch`） |
| scope | `ScopeMarket` / `ScopeSymbol` / `StrategyScope` / `ResolveScope` | **frozen** | v1 给 market scope ⇒ `ErrScopeMarketV1`（**目标** D25「M0 市场级先行」要解开这一约束，但今天代码是拒的） |

---

## 8. 不登记的东西（边界与非目标）

- **`dto/`**：跨进程 DTO 是 `tellurion:docs/openapi.yaml` 的**生成物**（`oapi-codegen`），真相在 core，本仓只收生成物且**禁手改**（CI 重生成 diff 必须为空）。见 `tellurion:docs/design/qt-decoupling/repo-inventory.md` §3。所以本文件不列 DTO 字段。
- **`schemas/`**：数据契约资产，不是 Go 包，不产生导出符号。
- **内部函数 / 未导出符号 / 结构体字段**：不是导出面（§1 粒度）。
- **默认实现、mock、测试替身**：`api-schema.md` §5 已禁（契约仓被测试代码污染）。

### 待裁决（#1~#3 已于落码时裁决；#4 已登记为 X1a 待办）

| # | 事项 | 现状 |
|---|---|---|
| 1 | `errors/` 与 `abi/` 是否独立成包 | ✅ **已裁决（2026-10-22，落码时实测）：不独立成包，随 `engine/` 走**（[`adr/0003`](adr/0003-哨兵与-abi-不独立成包.md)）。<br>**据实测而非估计**：`contracts.Err*` 消费方 10 个文件（非测试 4 + 测试 6），`contracts.Host*` 消费方 4 个文件（全在 `tellurion:pkg/sandbox/wasm`）；**没有任何一个消费方只想要其中一组**——每个文件同时用到 ≥2 个其它 `contracts.*` 符号（最少 2、最多 35）。⇒ 拆包不会让任何调用点少 import 一个包。<br>**代价**：`engine/` 成为 10 文件 / 2542 行（非测试，本仓拷贝实测）、194 个导出符号的包（占本仓 429 的 45%）。判据是「包内是否有真实的独立演化需求」——今天没有；等有（例如 abi 要独立发给 artifact 加载器）再拆，拆包本身是可排期的独立变更。<br>⚠️ **旧估计已作废**：前期笔记里的「约 61 个 core 文件」没有来源，实测是 4+6；结论不变，理由从「改动太大」换成「改了没人受益」 |
| 2 | `*Config` 命名族要不要进本仓 | ✅ **已裁决（2026-10-22，落码时实测）：[`adr/0002`](adr/0002-config-族的边界处置.md) 按「类型在边界上的角色」分三条，不按名字分**。<br>① **零引用的部署配置不迁**：`Config` / `DatabaseConfig` / `RedisConfig` / `ServiceConfig` / `TushareConfig` —— core 与 agent 实测 **0 引用**（连 core 自己都不用），且 `Config` 带 `Password`，描述的是 core 的部署 YAML。留在 core，由切换依赖那次 commit 一并删除（0 调用点）。本仓**已删除**它们（`domain/types.go`），支撑它们的恒真测试 `TestConfig_Types` 同删。<br>② **core-only 但随整包迁的两条按原名保留，标 experimental**：`StrategyConfig`（core 4 文件）、`ExecutionConfig`（core 21 文件）——进 ③-⑨ 回收清单；不就地改名的理由是它们本就要搬走（`StrategyConfig` → 最可能 `tellurion-strategy`；`ExecutionConfig` → 大概率回 core，因为执行留 core），改名是给即将搬走的类型付一次破坏性变更的账。<br>③ **冻结面伴生名保留**：`TradingConfig` / `PriceLimitConfig`（随 `engine/` 落地）已写在 SPEC 的 RunSpec 冻结文本里，改名 = 改冻结文本 + 弄红 core 的 `spec_drift_test.go`——冻结面优先于命名规范。<br>判据（以后照此判）：名字是否已在冻结文本 / 跨语言契约里 → 是则保留；否则看它是否 core-only 搭车 → 是则不迁或迁后回收；只有「长期留在本仓 + 名字泄漏实现细节」才改名（破坏性，走 ADR） |
| 3 | `fees/` 的取舍 | ✅ **已裁决（2026-10-22，落码时实测）：整包迁入，`StampTaxRateFor` / `ApplyDefaults` / `Validate` 一起进**。<br>**裁决依据是「④ 那句在今天的源码里没有对应物」**：`tellurion:pkg/fees` 一共 2 个文件 533 行（非测试 1 文件 250 行），**零算术**——导出面只有 7 个常量 + 1 个日期 var + 1 个结构体 + 4 个纯函数（取档选择器 / 默认值构造 / 零值填充 / 区间校验），全是 ③-① 说的「费率/滑点/成本模型的定义与枚举」。真正算钱的两处都在 core：`tellurion:pkg/backtest/tracker/tracker.go:145`（成交额 × 费率 + 最低佣金兜底，并且是 `StampTaxRateFor` 的**唯一生产调用方**）与 `tellurion:pkg/live/mock_trader.go`。<br>**为什么不把 `StampTaxRateFor` 留 core**：它与 `StampTaxCutDate` 是一对——源码注释自己写着「This is the ONLY place the cut date may be compared」（削减日只许在这一个地方比较）。把常量放本仓、比较点放 core，等于把这条不变量拆到两个仓，以后改档期的人只会看到其中一半。<br>**代价**：本仓因此有一个「看起来像行为」的函数（`StampTaxRateFor`）。判据是它**不读任何状态、不做算术、只按日期在两个给定值里选一个**，属"取值集的定义"而非"算钱"；`ApplyDefaults`/`Validate` 同理（填零值 / 判区间）。真出现按费率算成本的函数，那才越界，按 ADR-0001 ② 打回 |
| 4 | `dataprotocol` 是否独立成包（QT-40 对表 T2，2026-10-22 登记） | ✅ **已裁决（2026-10-24，QT-40 X1a 落码）：走 (a) 先迁** —— 包已落地（七字段 + `ToJSON` / `DeduplicateKey` + 15 个 `DataType*` 常量；无构造器 / 无时钟 / 无 `Aggregator`，见 §4 + §5.5）。判据是「第二份独立实现已经存在」，不是「第二个 import」。**未随本单落（如实）**：core 删两份副本 / data 镜像改 import / storage 列布局对表测试，归各自仓的单。**以下是裁决前的材料（保留来历）**：**落点已定名**：`contracts/dataprotocol`（包名 `dataprotocol`）——不叫 `data/`（包名要能自证「这是协议不是实现」，与 #1 的 `errors/`/`abi/` 之争同型），不叫 `dataset`（那是 X1b 的 aggregator 面，形状还没定）。依据 `tellurion:docs/design/qt-decoupling/data-service-contract-and-ownership.md` §4.1 A 组注 ①。**要裁的是迁入时机，而且两份上游文档给的判据并不一致**：「只有单个仓使用的类型不许提前迁」对应的是 ①「本仓只放被 ≥2 个仓使用的类型」（[AGENTS.md](../AGENTS.md) §3 把它写成「只有单个仓使用的类型属泄漏」）；对表注 ② 与本仓下游的 `tellurion-data:docs/api-schema.md` §4 **原先都把它引成 ③**（③ 管的是 `Config`/`Options`/`Impl` 命名），两处引用已于 2026-10-22 同步订正。**但同一份 ADR 的「代价」节明写 S1 整包迁时接受 core-only 类型临时进来、输出一份清单、S2 后回收**，而本仓台账已把这条落成硬要求（`docs/TASKS.md` QT-05 ③-⑨：`screen`/`sector`/`supply_chain`/`macro`/`mining` 在 agent 侧各 0 命中，仍整包迁）。于是有两条都自洽的走法：(a) `dataprotocol` 不适用那条容忍（它是**名单外的新建包**，不是整包迁的附带品）⇒ 挂 X1b 第一 commit，`tellurion-data` 一 import，两个使用方立刻成立；(b) 把它当同类容忍处理，随 S1 一起落、进那份 core-only 清单（③-⑨ 那份名单今天不含它，选 (b) 就要把它加进去）。**X1a 待办已由 QT-40 X1a 收口（2026-10-24）**：选 (a)；本仓 §4 / §5.5 已写回，`tellurion:docs/design/qt-decoupling/data-service-contract-and-ownership.md` §4.1 注 ② 的回写归 core 侧协调者（本仓不改 core 文档）；X1a 的施工序在 `tellurion-data:docs/TASKS.md` 施工序表。冻结前要先定形状的三处实测：① `UnifiedDataPoint` 今天有**两份同名同字段副本**（`tellurion:pkg/data/source/unified.go:16` 与 `pkg/storage/bulk_insert.go:17`，后者注释自述「storage 不能 import source（会成环）」）⇒ 进 contracts 后成环理由消失，**必须删副本改引用**，否则协议加一列时 `BulkInsert` 的列布局会静默少写一列（`bulk_insert_ddl_test.go` 只核「目标表在 DDL 里」，核不到字段）；② **没有 `DataType` 类型**——`ConnectorDeclaration.DataType` 与 `UnifiedDataPoint.DataType` 都是裸 `string`，取值集靠 `DataType*` 常量；③ **没有 `Aggregator` 接口**（§5.2 的 port 表里只有未定形的 `DataPort`，标着「⬜ 设计中，S1 不落」）：aggregator 今天只有 HTTP 形状，要么随 X1b 实现定、要么先不落 port，**不许在文档里造一个无实现的接口**（§8 已禁默认实现/mock 进本仓）。另：`TimeSemantics` 枚举定义在 `tellurion:pkg/domain/market/visibility.go:61`，**已随 QT-05 ③-① 整包迁入 `domain/market/`（2026-10-22，见 §4）**，`dataprotocol` 里**不再重复定义**——同一次迁移出现两份 `TimeSemantics`，等于把 #1 与 #4 合成一个真事故 |

---

## 9. 与其他文档的互锁

| 文档 | 关系 |
|---|---|
| `api-schema.md` | 规则源（错误分类 / 幂等 / 兼容 / 不提供什么）；§1.1 的 port「状态」列与本文件 §5.2 一致，§1.3 的三分法与 §1.4 的 abi 计数都由本文件 §5.4/§7 逐条回源码核对（2026-10-21 自审时改掉过那两处的「写得像事实」：哨兵零定义、host 函数 13→12） |
| `ARCHITECTURE.md` §2 | 包布局与本文件 §8 待裁决 #1 有关 |
| `tellurion:docs/SPEC.md` | **冻结文本的唯一源**；本文件只指节标题。改冻结面 = 先破坏 core 合规测试 → 更新 SPEC → 变更评审 → 才动代码（`tellurion:docs/TASKS.md`「维护本文件」硬规则） |
| `tellurion:docs/design/qt-decoupling/kernel-interface-map.md` | 现状接口面清单的来源（M6 的「散在几处」即指它）；本文件不是它的替代，是**随仓可核对**的那一份 |
