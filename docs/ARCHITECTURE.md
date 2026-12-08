---
status: active
last-verified: 2026-11-30
verified-by: 2026-11-30 文档复核（新增 v2 目标指针 / 目标增量节与本次治理修复；仅文档复核，未重验代码现状）；此前：CT-06-ALIAS-EXIT（2026-11-11：`domain/` 根包 6 个 market 类型别名删除，§2 基线 40 → 34、§3 `domain/` 行去掉「兼容别名」；未发版，见 `CHANGELOG.md` `[Unreleased]`）；代码-文档对齐审计（2026-11-11：§2 导出面计数按 `docs/api-surface.txt` 基线校正 —— domain 40 / market 41 / engine 210；§3 ADR-0002 的 core-only 例外已由 CT-06-B 收口；v0.7~v0.9 tag 推送与下游 pin 状态复核）；QT-05 ③-① 落码完成本仓侧（§2 订正「只依赖 kit」为实测零依赖 + 四个包均标已落 + errors//abi/ 按 adr/0003 并入 engine；§3 四行按实测收紧；§5 依赖图同步订正；§6 ADR 索引补 0002~0004；§8 S1 补推送结论：6 个 commit 已进 `origin/main`（该批 HEAD = `fbe9a2d`），`go get` 实测可解析，下游腿待 core/agent 执行）
---

# 架构 — tellurion-contracts

## 1. 定位

跨仓唯一缝隙：**port 接口 · DTO/值对象（含 `domain`）· 四个引擎契约 · 哨兵错误 · abi 常量**。

它的存在意义是让"改契约"成为一次**显式发布**，而不是某天某人顺手改了 core 里的一个 struct。

## 2. 分层

```
（被所有 Go 仓依赖）

  domain/     值对象：Signal / Order / Position / Portfolio / 因子名册 / BacktestResult（✅ 2026-10-22 已落地；CT-06-A/B 回收 + CT-06-ALIAS-EXIT 删 6 个别名后按 `docs/api-surface.txt` 基线 34 条）
  domain/market/  行情值对象 + 频率/时间语义词表 + Provider（✅ 2026-10-22 已落地；按 `docs/api-surface.txt` 基线 41 条）
  engine/     四契约：RunSpec→BacktestRequest / SignalSpec→SignalWeight /
              ResultSpec→BacktestResponse / EngineRunner + MarketRouter（✅ 2026-10-22 已落地；v0.9.0 后按 `docs/api-surface.txt` 基线 210 条）
              + 三类哨兵与 abi 常量：**已裁决不独立成包**，随本包走（[`adr/0003`](adr/0003-哨兵与-abi-不独立成包.md)）
  dataprotocol/  数据面共享协议：UnifiedDataPoint（七字段）+ DataType 取值集（✅ 2026-10-24 新建，18 个导出符号）
  risk/       风控规则快照：Snapshot / SnapshotRule / Scope / RuleType + hash 纯函数 + 4 哨兵（✅ 2026-11-07 新建，22 个导出符号）
  run/        编排 wire 面：ClaimView / ProvenanceView / 父作业提交请求族 + 子 run 幂等键（✅ 2026-11-07 新建，9 个导出符号）
  broker/     交易通道 wire 面：订单 / 成交 / 账户形状 + 三词表（✅ 2026-11-07 新建，31 个导出符号）
  shadow/     影子对照五项口径锁：Spec / Caliber / Turnover（✅ 2026-12-01 下沉，10 个导出符号）
  research/   V3 M0 研究协议：四对象 + refs/context + Scalar/WFAPlan + canonical/hash + 严格解码（✅ 2026-12-06 新建，76 个导出符号）
  promotion/  V3 M2 晋级阶梯：Stage 8 级 + LadderVersion + Stages/Valid/Rank/Next/Prev + Transition/ContentHash（✅ 2026-12-07 新建，18 个导出符号）
  review/     V3 M2 双重复核声明：Chain/Role/Decision 三词表 + Attestation/Validate/ComputeReviewID（✅ 2026-12-07 新建，18 个导出符号）
  forwardpaper/  V3 M2 前瞻 Paper：State/StopKind 词表 + StopCondition + Spec/ComputeSpecHash + RunRecord（✅ 2026-12-07 新建，22 个导出符号）
  frozen/     V3 M2 冠军冻结节：Champion/Validate/ComputeSetHash + ComputeFreezeID（✅ 2026-12-07 新建，4 个导出符号）
  dualrun/   V3 M3 双跑纯形状：Spec/Tolerance/DailyRecord/DiffConclusion/AuthoritySwitch + 四域标签 canonical + 严格 Parse*（2026-12-08 新建，51 个导出符号，待发版）
  monitor/   V3 M3 五维实际 vs 预期纯形状：ActualVsExpected/Dimension/MetricPair + 三词表 + 两域标签 canonical + 严格 Parse*（2026-12-08 新建，26 个导出符号，待发版）
  fees/       费率 / 滑点 / 成本模型的**定义**（算钱留在 core）
```

> **依赖 kit 那句已订正（2026-10-22，QT-05 落码时实测）**：本节原先写「自己只依赖 tellurion-kit 的 decimal / errors」。
> 对迁移输入的四个 core 包实测（`tellurion:pkg/fees`、`pkg/domain`、`pkg/domain/market`、`pkg/backtest/contracts` —— 即本仓的 `fees` / `domain` / `domain/market` / `engine`）：
> 非标准库 import **只有 `github.com/stretchr/testify`（仅测试）**，仓内 import **只在这四个包彼此之间**，kit 符号 **0 命中**。
> 证据命令：`go list -f '{{join .Imports "\n"}}' ./pkg/{fees,domain,backtest/contracts}/...`（另取 `.TestImports`），过滤标准库后逐条看过。
> 所以本仓 `go.mod` 落码后**不 require kit**；真要用（例如把 `float64` 换成 `kit/decimal`）是一次显式的 MINOR + 一条 ADR，不是默认前提。
> `AGENTS.md` §4 那张表已按此订正（testify 已登记为**仅测试**依赖）。

## 3. 组件职责

| 包 | 职责 | 不该做什么 |
|---|---|---|
| `domain/` | 跨边界值对象（信号 / 订单 / 组合 / 因子名册 / 回测结果）；**不再含 `domain/market` 的别名**（6 个根别名已由 CT-06-ALIAS-EXIT（2026-11-11）删除，改用 `market.*`；已随 `v0.10.0`（2026-11-11）发布，见 `CHANGELOG.md`） | 不做计算、不读配置；**部署配置形状不进来**（[`adr/0002`](adr/0002-config-族的边界处置.md)：零引用的 5 个 `*Config` 已删；ADR 里 core-only 的 2 个例外已由 CT-06-B（2026-11-10）收口——`StrategyConfig` 删除、`ExecutionConfig` 迁回 core，ADR 正文不追改） |
| `domain/market/` | 行情值对象 + 频率/时间语义词表 + `Provider` 接口 | 不做计算；`OHLCV`/`Fundamental` 的字段集与 core `docs/SPEC.md` 互锁（加字段 = core 侧红），见 `docs/API.md` §4 |
| `engine/` | 回测四契约 + 路由接口 + **三类哨兵 + abi 常量**（同一包、`package contracts`） | 不含引擎实现；不把哨兵 / abi 拆成独立包（[`adr/0003`](adr/0003-哨兵与-abi-不独立成包.md)：拆了没有调用点能少 import 一个包） |
| `dataprotocol/` | 数据面共享协议：`UnifiedDataPoint`（七字段，含 `VisibleAt`）+ `DataType*` 取值集 + 去重坐标 | 零 I/O、零时钟（无构造器，`IngestTime` 由调用方注入）；不放聚合器 / 端口；不重复 `TimeSemantics`（住 `domain/market`）；迁移期 core / data 的副本由各自单删除（见 `docs/API.md` §5.5） |
| `risk/` | 风控规则快照的形状与 hash 纯函数：`Snapshot` / `SnapshotRule` / `Scope` / `RuleType` + 4 个跨仓哨兵 | 零 I/O、零时钟；**编码逐字节冻结**（禁换 `engine.NewCanonical`）；不迁 `Bundle` / `ParseBundle` / `ForScope` 与服务私有 7 哨兵；不做裁决、不连库（见 `docs/API.md` §5.6） |
| `run/` | 编排 wire 面的三份共享形状：`ClaimView` / `ProvenanceView` / 父作业提交请求族 + 子 run 幂等键纯函数 | 零 I/O、零时钟、零 decode；**字段名 / 可空性 / 顺序逐字冻结**；不迁 `RunRecord` / `ParentRecord` / `WorkerRecord` / `jobView` / `parentView` / `ArtifactStore` / DDL；不做幂等判定（见 `docs/API.md` §5.7） |
| `broker/` | 交易通道 wire 面：`Side` / `OrderType` / `OrderStatus` 三词表 + 订单 / 成交 / 账户 / 紧急清仓十二个 struct | 零 I/O、零时钟、零 decode；**字段名 / 可空性 / 顺序逐字冻结**；不迁 XTP 适配器内部类型、`OrderRequest.Fingerprint`、12 个契约哨兵、`broker.order_acks` DDL；`quantity` 整股 `int` 与 `domain` 的 `float64` **禁止**别名等同（见 `docs/API.md` §5.8、`docs/api-schema.md` §3.2） |
| `fees/` | 成本模型的形状 | 不算钱（成交额 × 费率、最低佣金兜底在 core 的 tracker / mock_trader；本包实测零算术，见 `docs/API.md` §8 #3 的裁决依据） |
| `research/` | V3 M0 研究协议的纯形状：`ResearchSpec` / `UniverseSpec` / `LabelSpec` / `ResearchProtocol` + `ProtocolRef` / `ResearchContext` + `Scalar` / `WFAPlan` + 冻结词表 + 严格 `Validate` / `Parse*` + 五条域标签 canonical/hash | 零 I/O、零时钟、零存储；**不复制**切窗 / 锁档 / purge-embargo / 指标 / 证据账算法；不做 refs 解析、trial attempt 计数、HTTP API；M0 只允许 `retrospective_replay` + `research_only` + `pit_assertion=not_asserted`（见 `docs/API.md` §5.12） |
| `promotion/` | V3 M2 晋级阶梯的纯形状：`Stage` 8 级闭集 + `LadderVersion` + `Stages` / `Valid` / `Rank` / `Next` / `Prev`（只相邻一步）+ `Transition` + `Validate` / `ContentHash` | 零 I/O、零时钟、零存储；**不判准入**（哪一级需要哪些证据、谁批准、回退审计归 orchestration T3）；`Validate` 只判 `from != to` 与字段自洽，不判相邻性（由 `Next`/`Prev` 表达给调用方）；不落账本 DDL（见 `docs/API.md` `promotion/` 节） |
| `review/` | V3 M2 双重复核声明的纯形状：`Chain` / `Role` / `Decision` 三词表 + `Attestation` + `Validate` / `ComputeReviewID`（声明身份 32 hex，字母序 canonical） | 零 I/O、零时钟、零存储；**不做角色分离判定**（投资 / 技术 / 批准三者不得同人归 T3 / T4）；`Validate` 只判词表与「决策 ↔ 报告 / 理由 / 挑战坐标」耦合，不判准入、不判「第几条声明生效」；不落 `run.promotion_reviews` DDL（见 `docs/API.md` `review/` 节） |
| `forwardpaper/` | V3 M2 前瞻 Paper 的纯形状：`State` / `StopKind` 词表 + `StopCondition` + `Validate`、`Spec` + `Validate` / `ComputeSpecHash`、`RunRecord` + `Validate` | 零 I/O、零时钟、零存储；**不实现日循环**（按日调度 / `(paper_id, trading_day)` 幂等 / 停止只触发一次 / 回退 shadow 归 T7 / T8）；`Spec.Validate` 只判预注册是否填齐与阈值量纲，不判策略资格；不落 `forward_paper_*` DDL（见 `docs/API.md` `forwardpaper/` 节） |
| `frozen/` | V3 M2 冠军冻结点的纯形状：`Champion` + `Validate` / `ComputeSetHash` + `ComputeFreezeID`（`set_hash` 64 hex 字母序、`freeze_id` 32 hex） | 零 I/O、零时钟、零存储；**不做冻结期写入拒绝与解冻审计**（归 strategy T4，需存储状态）；`review_refs` 只判 ≥ 2 与坐标形态，不判两份报告是否覆盖投资 / 技术两链（归 T4）；不落 `frozen_champions` DDL（见 `docs/API.md` `frozen/` 节） |
| `dualrun/` | V3 M3 双跑的纯形状：`Spec` / `Tolerance` + `ToleranceItem` / `DailyRecord` + `ChainDay` + `DiffConclusion` / `AuthoritySwitch` + 四个词表 + `Validate` / `Compute*Hash` + 严格 `Parse*`（四条域标签 `tellurion.dualrun.*/v1`） | 零 I/O、零时钟、零存储；**不做状态机、不做调度**（按日幂等 / 候选失败隔离 / 未注册不启动 / 切换准入归 orchestration T2 与 core T3）；`Validate` 不判候选资格、不判能否切换；不落 `run.dual_run_*` / `run.authority_switches` DDL（见 `docs/API.md` `dualrun/` 节） |
| `monitor/` | V3 M3 五维「实际 vs 预期」的纯形状：`ActualVsExpected` / `Dimension` / `MetricPair` + `Coverage` / `DimensionStatus` / `ToleranceStatus` 三词表 + `Validate` / `ComputeSnapshotID` / `ComputeContentHash` + 严格 `ParseActualVsExpected`（两条域标签 `tellurion.monitor.*/v1`） | 零 I/O、零时钟、零存储；**不算任何指标**（五维计算归 core T8、报告归 analytics T9）；`Validate` 只判形状、三态耦合与指纹复算，不判数字对不对、不判能否晋级；不落任何 DDL（见 `docs/API.md` `monitor/` 节） |

## 4. 三份契约（功能的边界就在这三份文件里）

| 维度 | 文件 | 回答什么问题 |
|---|---|---|
| 数据形状 | [`db-schema.md`](db-schema.md) | 本仓拥有哪些表？谁能写？ |
| 接口形状 | [`api-schema.md`](api-schema.md) | 对外暴露什么？错误码与幂等怎么做？ |
| 流向与顺序 | [`dataflow.md`](dataflow.md) | 数据怎么流？哪里 fail-closed？ |

## 5. 依赖方向

```
（今天无内部依赖：本仓不 require tellurion-kit，见 §2 的实测订正；
  未来若要用 kit/decimal，是一次显式 MINOR + 一条 ADR，不是默认前提）

tellurion-contracts
        ↑            ↑            ↑
      core        agent        各服务
```

## 6. 关键决策

- [`adr/0001-契约只增不破且零实现.md`](adr/0001-契约只增不破且零实现.md)
- [`adr/0002-config-族的边界处置.md`](adr/0002-config-族的边界处置.md) —— `*Config` 族的三条例外判据
- [`adr/0003-哨兵与-abi-不独立成包.md`](adr/0003-哨兵与-abi-不独立成包.md) —— 哨兵 / abi 随 `engine/`
- [`adr/0004-值对象上的纯函数行为随类型走.md`](adr/0004-值对象上的纯函数行为随类型走.md) —— 「零实现」不按「零方法体」解释，四条判据

## 7. 非目标（明确不做）

- 不做实现、不做默认实现（值对象自带的纯函数方法按 [`adr/0004`](adr/0004-值对象上的纯函数行为随类型走.md) 的四条判据判定）
- 不做 HTTP / gRPC 服务（跨进程协议是 OpenAPI，归 core；本仓只管进程内形状）
- 不持有任何表
- 不做策略执行（那是 core 的 WASM host）

## 8. 分期与状态

| 阶段 | 内容 | 状态 |
|---|---|---|
| S1（QT-05） | `pkg/domain` + `pkg/backtest/contracts` 搬入本仓，core/agent 改 `require` 伪版本 | 🔶 **本仓侧已完成并已推（2026-10-22，6 个 commit 已进 `origin/main`，该批 HEAD = `fbe9a2d`）**：`fees/` ✅（13）、`domain/market/` ✅（46）、`domain/` ✅（176，5 个零引用部署配置按 [`adr/0002`](adr/0002-config-族的边界处置.md) 不迁）、`engine/` ✅（194，哨兵/abi 按 [`adr/0003`](adr/0003-哨兵与-abi-不独立成包.md) 不拆包）——导出面 429/429，两条护栏绿；仓外空模块 `go get github.com/ruoxizhnya/tellurion-contracts@fbe9a2d` 实测解析为 `v0.0.0-20261022191510-fbe9a2d0df17`。**剩下的是下游那条腿（core/agent 切依赖，③-③④⑤⑦⑨）**，由下游仓执行，③-④ 仍禁 `replace`。窗口期内 core 的 `pkg/domain` 与本仓的 `domain/` **并存（双份真相）**，两边都不许改，直到 core 侧 sed 落地并删掉旧包 |
| S2（QT-07） | 打 `v0.1.0`，下游换 tag | ✅ `v0.1.0` 已打在 `main` 上并 push（2026-10-23）；`v0.1.1` 同日发出（把 `conformance/` 语料打进 tag，PATCH 级）。下游升 pin（C2）待执行 |
| QT-19 | 版本规则表 + 兼容矩阵 + CHANGELOG | ✅ 已随 CT-02 落地（2026-10-22，护栏 `tools/check_release_matrix` 进 CI） |
| QT-40 X1a | `dataprotocol/` 新包（`UnifiedDataPoint` 收编；§8 #4 选 (a) 先迁） | ✅ 已落（2026-10-24，`v0.6.0`）：导出面 447 → 465，冻结基线 430 → 448 行；**下游腿未做**——core 删两份副本、data 镜像改 import 归各自仓的单 |
| CT-03 | `risk/` 新包（快照形状 + 冻结词表 + hash 纯函数 + 4 哨兵；第三轮裁决 ②） | ✅ 已落（2026-11-07，本地 tag `v0.7.0`，**未 push**）：导出面 465 → 487，冻结基线 448 → 470 行；**下游腿未做**——risk 改别名归 risk 仓、core `bundle → RiskPolicy` 接线归 `SVC-CORE-RISK-RETIRE`、三仓 pin 升级待 tag 推远端 |
| CT-04 | `run/` 新包（claim / provenance / 父作业提交三份 wire 形状 + 子 run 幂等键；§4 口径 A + 第六轮 #9 解除） | ✅ 已落（2026-11-07，本地 tag `v0.8.0`，**未 push**）：导出面 418 → 427，冻结基线 408 → 417 行；**下游腿未做**——orchestration 改别名、core `orchestrationworker` 改用契约类型、analytics 提交报文改用契约类型归各自仓的单 |
| CT-05 | `broker/` 新包（订单 / 成交 / 账户 wire 形状 + 三词表；材料 §3 窗口期收编） | 🔶 契约侧已落（2026-11-07，本地 tag `v0.9.0`，**未 push**）：导出面 427 → 458，冻结基线 417 → 448 行；**下游腿未做**——broker 删本地形状改引本包待 tag 推远端，判据是报文快照逐字节一致 |
| V3 M0-01 | `research/` 新包（研究协议四对象 + refs/context + canonical/hash + 严格解码；M0 只允许 retrospective_replay + research_only） | ✅ 已落（2026-12-06，`v0.25.0` + PATCH `v0.25.1` 已打标并 push）：导出面 630 → 706，冻结基线 619 → 695 行；四条护栏与全量 build/vet/test 全 0；下游四路（data / analytics / orchestration / agent）并行接线中，本仓**不改消费者 pin** |
| V3 M2 T1a | `evidence/` 扩 bundle 类目与聚合形状（`BundleClasses` 7 类 / `Coverage` / `TrialCounts` / `Bundle` + `ComputeContentHash` / `ComputeEvidenceID`）+ 新包 `promotion/`（`Stage` 8 级 + `Transition`，只判形状不判准入） | ✅ 已落（2026-12-07，`v0.27.0` 已打标并 push）：导出面 770 → 804（+34，纯加法），冻结基线 759 → 793 行（`api-surface.txt` 既有一行未改）；**兼容护栏**：`Pack.Validate` 仍只收 run 级原四类；四条护栏与全量 build/vet/test 全 0；下游 orchestration T2/T3 按需升 pin，其余仓旧 pin 不受影响 |
| V3 M2 T1b | 三个新包：`review/`（`Chain` / `Role` / `Decision` + `Attestation`，只判形状不判角色分离）、`forwardpaper/`（`State` / `StopKind` + `StopCondition` + `Spec` + `ComputeSpecHash` + `RunRecord`，不实现日循环）、`frozen/`（`Champion` + `ComputeSetHash` + `ComputeFreezeID`，不做冻结期写入 / 解冻审计） | ✅ 已落（2026-12-07，`v0.28.0` 已打标并 push）：导出面 804 → 848（+44，纯加法），冻结基线 793 → 837 行（既有行零改动）；`conformance` 三包结构体登记为 wire 根 + `StopCondition.Threshold` / `RunRecord.Filled` 登记为必填；三条破坏验证（report_ref 必填 / max_drawdown=0 / `ComputeSetHash` 字段序）改坏即红、还原复绿；四道护栏与全量 build/vet/test 全 0 |

## 9. v2.0 目标增量（目标，非现状）

> 本节只记**本仓在 v2.0 中会多做什么**，是目标而非现状；现行行为以上文与三份契约为准。v2.0 的唯一目标真相在 `tellurion-docs:docs/design/v2-0-target-architecture.md`，本仓不复制其正文；施工只认 `tellurion:docs/TASKS.md` 的工单，所需 ADR 未 `Accepted` 前不得当成已批准，未触发不建设。（2026-11-30 首增；2026-12-01 下推补齐「位置 / 契约边界 / 依赖方向 / 验收指向」四要素）

- **位置（v2 目标）**：跨仓唯一缝隙，v2 里仍是「只发形状、不发实现」。本仓承担 11 组 `V-` 的形状腿（V-02 / V-04 / V-11 / V-12 / V-18 / V-19 / V-28 / V-29 / V-31 / V-33 / V-36），共 19 个 `I-` 点，全部是「两个及以上仓必须共享同一份形状」的那些点。
- **本仓增量**：仅当**至少两个仓确需共享**时，版本化调整快照身份、验证证据或选包结果的纯形状；不加入业务实现。
- **对外契约边界**：本仓**就是**边界——`domain/`、`run/`、`engine/`、`risk/`、`broker/` 与 `conformance/`；零实现、零 DB、零配置类型。v2 目标不新增第七族，也不因「v2 需要」放宽「≥2 仓共享」的准入：只有一个使用者时形状留在 owner 仓（ADR-0001 ①）。
- **依赖方向**：今天无内部依赖（不 `require` `tellurion-kit`）；被 core / agent / 各服务 `require`。v2 不改变——若未来要用 kit 的 `decimal`，那是一次显式 MINOR + 一条 ADR，不是 v2 的默认前提。
- **验收判据指向**：11 组 `V-` / 19 个 `I-` 点 / 15 条 `E-`，逐条见 §9.1。多数 `E-` 是「形状在本仓、断言在 owner 仓」：本仓交形状与 `conformance/` 对拍，判据命令与失败条件归落点仓。
- **门禁关联**：由触发的阶段与跨仓共享需求驱动；未触发不新增形状。
- **不变边界**：只增不破、零实现、零 DB、零配置类型。

### 9.1 本仓承担的 `V-` 与验收判据指向（指针，2026-12-01 下推）

> 只列 **ID 与落点**，不复述判据正文：判据原文 / 失败条件 / 命令以 `tellurion-docs:docs/design/v2-0-implementation-design.md` §3 为准，落地状态以 `tellurion-docs:docs/design/v2-0-landing-rate.md` 为准。`E-` 取自该点 `验收` 列与 §3 矩阵 `绑定 I-` 列的并集。

| V | 本仓 `I-` 点 | 验收 `E-` |
|---|---|---|
| V-02 | I-V02.P2 | E-V02-1 |
| V-04 | I-V04.P3 | E-V04-2 |
| V-11 | I-V11.P4 | E-V11-2 |
| V-12 | I-V12.P1 | E-V12-5 |
| V-18 | I-V18.P1、P4、P6 | E-V18-2 |
| V-19 | I-V19.P1 | E-V19-2 |
| V-28 | I-V28.P1、P2、P3、P5、P6 | E-V28-1、E-V28-2、E-V28-3 |
| V-29 | I-V29.P1、P4 | E-V29-1、E-V29-3 |
| V-31 | I-V31.P2 | E-V31-1 |
| V-33 | I-V33.P2、P4 | E-V33-3、E-V33-4 |
| V-36 | I-V36.P2 | E-V36-1 |
