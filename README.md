# tellurion-contracts

> 5 分钟了解本服务：[SERVICE.md](SERVICE.md)

> module: `github.com/ruoxizhnya/tellurion-contracts` ｜ 状态：**S1 落码已完成（QT-05 ③-①，2026-10-22：`fees` / `domain/market` / `domain` / `engine/` 四个包，当时 429 个导出符号）／已发版至 `v0.28.0`（2026-12-07，MINOR，**V3 M2 T1b：三个纯形状包 —— `review/` 复核声明、`forwardpaper/` 前瞻 Paper、`frozen/` 冠军冻结节** —— `review` 的 `Chain` / `Role` / `Decision` 三词表 + `Attestation` + `Validate` / `ComputeReviewID`（`review_id` 32 hex，**不做角色分离判定**）；`forwardpaper` 的 `State` / `StopKind` + `StopCondition` + `Spec` + `Validate` / `ComputeSpecHash` + `RunRecord` + `Validate`（**不实现日循环**）；`frozen` 的 `Champion` + `Validate` / `ComputeSetHash` + `ComputeFreezeID`（`review_refs` ≥ 2，**不做冻结期写入 / 解冻审计**）；纯加法，导出面 804 → 848）**（此前 `v0.27.0`（2026-12-07，MINOR，**V3 M2 T1a：`evidence/` bundle 类目与聚合形状 + 新包 `promotion/` 8 级阶梯** —— `Class` 闭集 4 → 8 值、`BundleClasses()` 7 类固定序、`Coverage` 三值、`TrialCounts`、`Bundle` + `Validate` / `ComputeContentHash` / `ComputeEvidenceID`；`promotion` 的 `Stage` / `LadderVersion` / `Stages` / `Valid` / `Rank` / `Next` / `Prev` / `Transition` + `Validate` / `ContentHash`，**只判形状不判准入**；`Pack.Validate` 仍是 run 级、只收原四类；纯加法，导出面 770 → 804）**（此前 `v0.26.1`（2026-12-07，PATCH，**V3 M1 施工期形状修正**：`portfolio.RebalanceDecision` 补两列输入身份 `dataset_snapshot_hash` / `info_set_hash`（**插入**在 `policy_hash` 与 `as_of` 之间）+ `Validate` 条件耦合（`missing_definition` / `missing_policy` 只放行对应项为空）；导出面 770 不变、`api-surface.txt` 仅 1 行结构体指纹变更；既有形状缺列导致失败决策无法表示、身份只能伪造 ⇒ 按缺陷修正发 PATCH）**（此前 `v0.26.0`（2026-12-07，**V3 M1 T1：canonical 字节规则原语化到新 `canonical/` 包 + `strategy/` / `portfolio/` 纯形状——零 hash 派生方法、`portfolio` 不排序，导出面 706 → 770**）（此前 `v0.25.1`（2026-12-06，`v0.25.0` 引入 **V3 M0-01 研究协议**四对象 + `ProtocolRef` / `ResearchContext` 下沉到新 `research/` 包 —— `ResearchSpec` / `UniverseSpec` / `LabelSpec` / `ResearchProtocol`、冻结词表、严格 `Validate`、canonical bytes 与版本化域标签 hash、严格解码；导出面 630 → 706；**存储 / trial 计数 / 三态结论仍归 orchestration / data / analytics / agent，切窗 / 锁档 / 指标算法仍只在 core 一份**）**（此前 `v0.24.0`（2026-12-01，**纯加法**：测试窗锁的签发 / 复判载荷下沉到 `run` 包（V-27.P3）—— `PurgeEmbargoSpec` / `LockedFold` / `WindowParams` / `OOSLock` / `WindowLockRequest` / `WindowLockResponse` + `ParentWalkForwardRequest.purge_embargo`（必填但 `omitempty`，旧报文逐字节不变），导出面 620 → 630；**算法仍只在 core 一份**）**（此前 `v0.23.0`（2026-12-01）：`shadow/` 影子对照五项口径锁下沉，导出面 610 → 620；`v0.13.0`（2026-12-01，**有意扩张**：`parameter_bounds` 补熔断可选阈值（I-V36.P2）+ 名单内容 `list_version_hash` 规范化编码下沉 + `WalkForwardParams` 补 snake_case json tag，导出面 576 → 583；旧编码与既有向量零改动）；`v0.12.0`（2026-12-01）：`broker/` 两结构各加可选 `arrival_price`，导出面 576；`v0.11.0`（2026-12-01）：V2.0 W0 契约增量 + `risk` 三族齐备，391 → 576；`v0.10.0`（2026-11-11，CT-06-A / CT-06-B / CT-06-ALIAS-EXIT 三笔破坏性导出面收缩 + `risk/` 同步 scope 契约纯加法，导出面 387）**（此前 `v0.9.0`（2026-11-07）：CT-05 新增 `broker/` 包，427→458，`main` 与 tag 已于 2026-11-08 推远端；`v0.6.0`（2026-10-24）：QT-40 X1a 新增 `dataprotocol/` 包，447→465，`main` 与 tag 已于 2026-10-25 推远端；`v0.5.0` 同日：QT-22 `version_hash` canonical 六项，443→447；`v0.4.0` 同日：QT-20 参数投递入口 + QT-41b ④ 编译/资产四哨兵，439→443；2026-10-23 一天四版：`v0.1.0` S2-b 首版 → `v0.1.1` 把 `conformance/` 语料打进 tag → `v0.2.0` 429→435 → `v0.3.0` 435→439，QT-10 三类执行错误哨兵）**

跨仓唯一缝隙：**port 接口 · DTO/值对象（含 domain）· 四个引擎契约 · 哨兵错误 · abi 常量**。所有跨边界的东西只能住这里。

## 目录

| 路径 | 内容 |
|---|---|
| `fees/` | **已落地的库包**：A 股费率模型的数据形状（常量 / 档位 / 结构体 / 纯校验）。导出面见 `docs/API.md` §4，边界裁决见 §8 #3 |
| `domain/market/` | **已落地的库包**：行情值对象（`OHLCV` / `Stock` / `Fundamental` / `IndexDaily` …）+ 频率 / 时间语义词表（PIT 红线）+ `Provider` 接口。46 个导出符号见 `docs/API.md` §4；`OHLCV`/`Fundamental` 的字段集与 core 的 `docs/SPEC.md` 互锁 |
| `domain/` | **已落地的库包**：信号 / 订单 / 回测结果 / 因子名册 / 市场状态 34 个导出符号（`docs/API.md` §4；CT-06-B 迁回 core-only 根名后）。**不含** `domain/market` 的别名——`OHLCV` / `Stock` / `IndexDaily` / `Split` / `Dividend` / `Fundamental` 六个根别名已由 CT-06-ALIAS-EXIT（2026-11-11）删除，改用 `market.*`；5 个零引用部署配置按 [`adr/0002`](docs/adr/0002-config-族的边界处置.md) 不迁 |
| `engine/` | **已落地的库包**：四契约（`BacktestRequest` / `BacktestResponse` / `SignalWeight` / `EngineRunner`）+ 内核路由 + 成交口径 + canonical/provenance hash + 三类哨兵 + abi 常量，共 194 个导出符号。**目录名 `engine/`、包名仍是 `contracts`**（调用点前缀不变） |
| `canonical/` | **已落地的库包**（`v0.26.0`，V3 M1 T1）：跨仓共享的 canonical **字节原语**（`Object` / `String` / `Number` / `Float` / `StringArray` / `ObjectArray` / `IntArray` / `Hash` / `SortStrings` / `SortInt64`）+ `ErrInvalidNumber`。**不定义域标签、不出业务算法**：`definition_hash` 归 strategy，`policy_hash` / `rebalance_hash` / `portfolio_snapshot_hash` 归 core（ADR-053 D4）。`research/` 的编码函数全部委托本包 |
| `strategy/` | **已落地的库包**（`v0.26.0`，V3 M1 T1）：`StrategyDefinition`（13 字段）+ `Validate` / `ValidateSealed`、`SignalRef`、`PolicyRef`。**纯形状 + 校验，零 hash 派生方法**（`TestShapeHasNoHashMethod` 反射钉住） |
| `portfolio/` | **已落地的库包**（`v0.26.0`，V3 M1 T1；`v0.26.1` 补输入身份两列 + `Validate` 条件耦合）：`PortfolioPolicy` + `Validate`、`RebalanceDecision`（17 字段，含 `dataset_snapshot_hash` / `info_set_hash` 输入身份）+ `Validate`、`OrderLeg` / `LegReason` / `RiskRejection`、六族枚举 + `Valid()`。**不排序、不派生 hash**：`Validate` 只断言已按 symbol / leg_index 升序，`failure_reason != ""` 时 `orders` 必须为空；六项决策身份按 `failure_reason` 条件耦合（只有 `missing_definition` / `missing_policy` 放行对应项为空） |
| `docs/` | 本仓文档：台账 / 边界 / 决策 / 归档 —— 从这里进：`docs/README.md` |
| `docs/API.md` | 导出面清单（符号 × 稳定性 × 错误语义）；登记区由 CI 核对 |
| `docs/api-surface.txt` | 导出面**形状指纹**冻结基线（一行一个导出符号的签名/字段/底层类型），由 `tools/check_surface_freeze` 比对；改签名 = 改这份基线，必须进评审 |
| `CHANGELOG.md` | 版本账本：每个发版一节，breaking 逐条写明「旧 → 新」 |
| `tools/check_api_surface/` | 导出面 AST 扫描护栏（`go run ./tools/check_api_surface`） |
| `tools/check_release_matrix/` | 版本纪律护栏：矩阵 ↔ CHANGELOG ↔ tag 三件套不一致即红（`go run ./tools/check_release_matrix`） |
| `tools/check_contract_shape/` | 契约形状护栏：`domain/` `engine/` `fees/` `dataprotocol/` `risk/` 出现 `*Config`/`*Options`/`*Impl` 形状名或任何 DB/驱动 import 即红（`go run ./tools/check_contract_shape`；例外只认 [`adr/0002`](docs/adr/0002-config-族的边界处置.md) 登记的那几个） |
| `tools/check_surface_freeze/` | 导出面签名冻结护栏：形状指纹与 `docs/api-surface.txt` 任何一行增删改即红（`go run ./tools/check_surface_freeze`；`-update` 重生成基线） |
| `tools/check_pr_body/` | PR 模板必填段核对（仅 `pull_request` 事件，CI 用 `if:` 控制） |
| `examples/` | 跨仓 port 的**最小可编译用法**（`market.Provider` / `EngineRunner`），只演示调用形状、不进导出面；清单见 `examples/README.md` |
| `conformance/` | 跨仓契约一致性语料（`cases.json`，33 条 / 9 kind）+ 契约侧自检腿：同一组用例分别喂给契约、core、agent 三侧，任一侧语义漂移即红。本包**刻意零导出符号**（导出会撞登记区与冻结基线），理由见 `conformance/cases.go` 头注释 |
| `.github/PULL_REQUEST_TEMPLATE.md` | 契约仓 PR 模板：使用方 / 变更类型与 bump / 登记区与冻结基线 / Config·DB 确认，四段必填 |
| `AGENTS.md` | 本仓入口（构建、边界、禁止、依赖版本、拉取前提） |
| `doc.go` | 根包（仅 `doc.go`，无导出符号；代码一律住子包） |

## 快速开始

```bash
go build ./...
go vet ./...
go test ./...
go run ./tools/check_api_surface      # 导出面 ↔ docs/API.md 登记区一一对应
go run ./tools/check_release_matrix   # 版本规则表 + 兼容矩阵 ↔ CHANGELOG ↔ tag
go run ./tools/check_contract_shape   # 无 *Config/*Options/*Impl 形状名、无 DB/驱动 import
go run ./tools/check_surface_freeze   # 导出面形状 ↔ docs/api-surface.txt 逐行一致
go run ./tools/check_pr_body          # 仅 PR 事件用（stdin 传 PR 正文；本地无正文应报错，不是通过）
```

本仓**单独 checkout 就能跑通**上面前七条。需要别的仓源码才过 → 边界错了，不是加 `replace` 能解决的问题。

## 边界

**可以**：被 core / agent / 各服务 `require`；只放**被 ≥2 个仓使用**的跨边界类型与接口

**不可以**：任何实现、业务规则、DB 访问（值对象自带的纯函数方法按 [`adr/0004`](docs/adr/0004-值对象上的纯函数行为随类型走.md) 判定）；`Config` / `Options` / `Impl` 命名（契约泄漏实现细节的形状）；只有单个仓使用的类型（那条属于泄漏，应留在使用方）

## 版本规则

规则口径的唯一源头是 `tellurion:docs/TASKS.md` **QT-19 ③**（跨仓决策）；本节是它落在本仓的执行形态，改口径先去那张单，不要在这里另起一套。

<!-- rules:begin -->
| 位 | 何时 bump | 例子（符号名是设计术语或本仓符号） |
|---|---|---|
| `MAJOR` | **删符号**、**改签名**、**改语义**（默认值、错误语义、单位与口径都算语义） | 去掉 `RunSpec` 的字段；`CheckOrder` 的返回含义翻转；哨兵错误的判定条件变松 |
| `MINOR` | **新增向后兼容的能力**：新包、新类型、新导出符号、struct 新增字段 | 新增 `domain.Interval`；给 DTO 加一个可选字段 |
| `PATCH` | **文档 / 注释 / 无行为修正** | `docs/API.md` 措辞订正、CHANGELOG 补条目、README 加前提说明 |
<!-- rules:end -->

**PATCH 判定补充（`v0.26.1` 登记，2026-12-07）**：给 struct 补**必需列**以让 owner 能表达
既有合法状态（例：`RebalanceDecision` 缺输入身份两列 ⇒ `missing_definition` / `missing_policy`
这类失败决策过不了自己的 `Validate`，落账只能拿组合 hash 顶替数据身份），按**形状缺陷修正**
计入 PATCH，与「能力扩张」区分开：不新增语义、不新增导出符号、既有字段名 / 类型 / 相对顺序
零改动。若补列是**能力扩张**，或使用方存在**位置化字面量**（`T{a, b}`）会编译不过 ⇒ 仍按
MINOR / MAJOR 处理。每次这样判定都必须在 CHANGELOG 条目里写明「为什么是 PATCH」。

**0.x 阶段（现在到 1.0 前）**：允许 breaking，但**必须 bump MINOR + 写 CHANGELOG 条目**，条目里写明「破坏性：<旧 → 新>」。
**1.0 之后**才启用「`deprecated` 的旧接口至少保留 1 个 MINOR 周期」——0.x 阶段没有这条义务，但也没有「随便删」的豁免：删一样要留账。

**判定补充（Go 特有的两个坑，容易误判成 MINOR）**：

- 给已发布的 **interface 加方法 = breaking**（1.0 之后是 MAJOR；0.x 期间按上面 bump MINOR，但 CHANGELOG 条目必须写成「破坏性」）：所有实现方立刻编不过。
- 给 struct **加字段**通常是 MINOR，但**只要使用方存在无字段名的位置化字面量**（`T{a, b}`）就是 MAJOR —— 不确定就当 breaking 记。

**不参与 semver 的东西**：内容寻址标识 `strategy_ref` / `artifact_hash` / `run_spec_hash` 自带版本语义（同一个 hash = 同一份内容，变了就是新对象），**不映射到版本号**，也不因它们的变化而 bump。

**tag 规范**：一律 annotated tag（`git tag -a`），message 首行 `vX.Y.Z: <类型>`，类型取 `feat` / `fix` / `breaking`；tag 必须打在 `main` 上并 push —— 不 push 的 tag 无法 `go get`，等于没发版。

## 兼容矩阵

每一行 = 一个**版本序列** `vX.Y`（同序列的补丁版共用一行，口径来自 QT-19 ③-③ 的 `vX.Y`），写清该序列同时被哪些上游版本验证过。
**每次发版更新这张表**：新的 `vX.Y` 加一行，同序列的 `vX.Y.Z` 更新那一行 —— 漏更新 → `go run ./tools/check_release_matrix` 当场红（不是提醒）；矩阵里留一个没有账的序列同样红。
「三个仓的 require 版本是否都落在矩阵声明的范围内」是跨仓核对，归 `tellurion:docs/TASKS.md` QT-09 的 CI 步骤（本仓 checkout 不到别的仓，脚本只核对**仓内**三件套的一致性）。

<!-- matrix:begin -->
| 契约版本 | 状态 | 支持的 core（`tellurion`） | 支持的 agent（`tellurion-agent`） |
|---|---|---|---|
| `v0.32` | 已发版（2026-12-08 已推送 `main` 与 tag `v0.32.0`；下游可 `go get`）。内容：**V3 M4 T1 —— `model/` 可选模型与 challenger 纯形状包**（纯加法，导出面 **963 → 1008（+45）**）：`ModelArtifactRef` / `CalibrationRecord` / `ServingConfig` / `ModelEvaluation` / `FallbackPolicy` + `Validate` 与各自的 `Compute*` 派生身份、`OOSMetric` / `Extension`、四个词表（`Family` 5 值 / `CalibrationMethod` 3 值 / `Verdict` 4 值 / 回退动作 `baseline` / `reject` / `last_known_good:<64hex>`）、五个严格 `Parse*` + 两个哨兵；五条域标签（artifact / calibration / serving / evaluation / fallback）；`extension` / `params` / `oos_metrics` 排副本升序；`format` 拒 `plugin`、`unavailable` 不带数值、`passed` 必带扣费后增量、`inconclusive` 必带 reason；`api-surface.txt` **+45 行、既有行零改动**。**不做训练 / 推理 / 评估 / 回退执行** —— 存储归 strategy T2、预注册归 orchestration T3、报告归 analytics T5、基线与推理宿主归 core T4 | 未切（2026-12-08 发版；T2 / T3 / T4 消费时升 pin） | 未切（2026-12-08 发版；无消费点） |
| `v0.31` | 已发版（2026-12-08 已推送 `main` 与 tag `v0.31.0`；下游可 `go get`）。内容：**V3 M3 T11 —— `lifecycle/` 退役生命周期纯形状包**（纯加法，导出面 **925 → 963（+38）**）：`State` 8 值 + `IsValid` / `IsTerminal`、`AllowedTransitions` / `IsAllowedTransition`（§8.3 的 **18 条边逐条冻结**，跳级 / 跨级 / 自环 / 终态出边一律拒）、`Transition` + `Validate` / `ComputeHash`、`Trigger` + `Validate` / `ComputeHash`、`TriggerKind` 8 类 + `TriggerStatus` 3 值（各带 `IsValid`）、严格 `ParseTransition` / `ParseTrigger` + 两个哨兵；两条域标签（`transition` / `trigger`）；`evidence_refs` 排副本升序；退役 / 取代必带 `freeze_id`、agent 不得作 `approver`、`unavailable` 必带 `reason`；`Trigger` 形状上**无 `to`**（带 `to` ⇒ `ErrUnknownField`）；`api-surface.txt` **+38 行、既有行零改动**；3 条破坏验证（跳级放行 / 缺 reason 放行 / 触发带 `to` 放行）改坏即红、还原复绿。**不做状态机执行、不持状态、不读时钟** —— 当前态与历史归 strategy T12、八类可观测源归 orchestration T13 | **未切（2026-12-08 发版；T12 / T13 / T14 消费时升 pin）** | 未切（2026-12-08 发版；无消费点） |
| `v0.30` | 已发版（2026-12-08 已推送 `main` 与 tag `v0.30.0`；下游可 `go get`）。内容：**V3 M3 T7 —— `monitor/` 五维「实际 vs 预期」纯形状包**（纯加法，导出面 **899 → 925（+26）**）：`ActualVsExpected` + `Validate` / `ComputeSnapshotID` / `ComputeContentHash`、`Dimension` + `Validate`、`MetricPair` + `Validate`，三个词表（`Coverage` 3 值 / `DimensionStatus` 3 值 / `ToleranceStatus` 3 值）；两条域标签（`actual_expected_id` / `actual_expected`，同源 `body`）；`ParseActualVsExpected` + 两个哨兵；`dimensions` 恰好 5 维且按名升序（缺维即拒）、`present` 必带两侧坐标与 hash、`absent`/`unavailable` 必写 reason 且不得带数值、单侧指标必须进 `unresolved`、`delta` 自洽；`api-surface.txt` **+26 行、既有行零改动**；2 条破坏验证（缺维补 0 / `unavailable` 降 `absent`）改坏即红、还原复绿。**不算指标、不读库、不持状态** —— 五维计算归 core T8、报告归 analytics T9、调度归 orchestration T10 | **未切（2026-12-08 发版；T8 消费时升 pin）** | 未切（2026-12-08 发版；无消费点） |
| `v0.29` | 已发版（2026-12-08 已推送 `main` 与 tag `v0.29.0`；下游可 `go get`）。内容：**V3 M3 T1a —— `dualrun/` 双跑纯形状包**（纯加法，导出面 **848 → 899（+51）**）：`Spec` + `Validate` / `ComputeSpecHash`、`Tolerance` + `ToleranceItem` + `Validate` / `ComputeContentHash`、`DailyRecord` + `ChainDay` + `DiffConclusion` + `Validate` / `ComputeHash`、`AuthoritySwitch` + `Validate` / `ComputeSwitchHash`，四个词表（`Dimension` 5 值 / `ChainStatus` 3 值 / `Conclusion` 4 值 / `Attribution` 4 值），四个严格 `Parse*` + 两个哨兵；四条域标签（spec / tolerance / daily / authority_switch）；`api-surface.txt` **+51 行、既有行零改动**；`conformance` 登记四个 wire 根 + 三处必填数值登记；3 条破坏验证（容差改值不换 hash / 未知结论放行 / 链不可用折成一致）改坏即红、还原复绿。**不做状态机 / 调度 / I/O** —— 控制面归 orchestration T2、执行归 core T3 | **未切（2026-12-08 发版；M3a T3 消费时升 pin）** | 未切（2026-12-08 发版；无消费点） |
| `v0.28` | 已发版（2026-12-07 已推送 `main` 与 tag `v0.28.0`；下游可 `go get`）。内容：**V3 M2 T1b —— 复核声明 / 前瞻 Paper / 冠军冻结节三个纯形状包**（纯加法，导出面 **804 → 848（+44）**）：新包 `review/`（`Chain` 2 值 / `Role` 2 值 / `Decision` 4 值 + `Attestation` + `Validate` / `ComputeReviewID`；`review_id` 32 hex、字母序 canonical、`reason` 与报告坐标不进身份；`approved` / `rejected` 必带报告坐标、`challenged` 必带 ≥1 挑战坐标、`incomplete` 报告可空但理由必填；**不做角色分离判定**——归 T3 / T4）、新包 `forwardpaper/`（`State` 5 值 / `StopKind` 6 值 + `StopCondition` + `Validate`、`Spec` + `Validate` / `ComputeSpecHash`、`RunRecord` + `Validate`；`spec_hash` 64 hex、声明序 + 停止条件按 kind 升序排副本；比率类 ∈ (0,1]、天数类 ≥1 整数、`manual` 必须 0；**不实现日循环**——归 T7 / T8）、新包 `frozen/`（`Champion` + `Validate` / `ComputeSetHash` + `ComputeFreezeID`；`set_hash` 64 hex 字母序、`freeze_id` 32 hex、`review_refs` ≥ 2；**不做冻结期写入与解冻审计**——归 T4）。`api-surface.txt` **+44 行、既有行零改动**；`conformance` 四结构体登记为 wire 根 + 两处必填数值登记；3 条破坏验证（report_ref 必填 / `max_drawdown=0` / `ComputeSetHash` 字段序）改坏即红、还原复绿 | **无需强制升 pin**（2026-12-07 发版；纯加法，旧符号签名零改动）：orchestration T7 / strategy T4 按需升 `v0.28.0` | 未切（2026-12-07 发版；无消费点） |
| `v0.27` | 已发版（2026-12-07 已推送 `main` 与 tag `v0.27.0`；下游可 `go get`）。内容：**V3 M2 T1a —— bundle 类目/聚合形状 + 8 级晋级阶梯**（纯加法，导出面 **770 → 804（+34）**）：`evidence/` 的 `Class` 闭集 4 → **8 值**（新增 `batch_event_diff` / `investment_validation` / `technical_validation` / `trial_counts`，原四类字符串值一字未动）、`BundleClasses()`（7 类固定序）、`Coverage` 三值、`TrialCounts` + `Validate`（各项之和 `<= attempts`）、`Bundle` + `Validate` / `ComputeContentHash`（7 类必齐、coverage 与 items 机械一致、`evidence_id` 32 hex / `content_hash` 64 hex 均内容派生、排除自引用）+ `ComputeEvidenceID`；新包 `promotion/`（`Stage` 8 级 + `LadderVersion` + `Stages` / `Valid` / `Rank` / `Next` / `Prev` + `Transition` + `Validate` / `ContentHash`），**只判形状、不判准入**（门禁归 orchestration T3）。**兼容护栏**：`Pack.Validate` 仍是 run 级、只收原四类，bundle 专有类点名拒绝。`api-surface.txt` **+34 行、既有行零改动**；4 条破坏验证（缺类 / coverage 互借 / run 包放宽 / `Next` 跨级）改坏即红、还原复绿 | **无需强制升 pin**（2026-12-07 发版；纯加法，旧符号签名零改动）：消费 bundle / 阶梯的下游（orchestration T2 / T3）按需升 `v0.27.0` | 未切（2026-12-07 发版；无消费点） |
| `v0.26` | 已发版（2026-12-07 已推送 `main` 与 tag `v0.26.0`，同日 PATCH `v0.26.1` 已推送 `main` 与 tag；下游可 `go get`）。内容：**V3 M1 T1 —— canonical 字节规则原语化 + `strategy/` / `portfolio/` 纯形状**（纯加法，导出面 **706 → 770**）：新增 `canonical/`（`Object` / `String` / `Number` / `Float` / `StringArray` / `ObjectArray` / `IntArray` / `Hash` / `SortStrings` / `SortInt64` / `Field` / `ErrInvalidNumber`，**不定义域标签**）、`strategy/`（`StrategyDefinition` + `Validate` / `ValidateSealed`、`SignalRef`、`PolicyRef`）、`portfolio/`（`PortfolioPolicy` + `Validate`、`RebalanceDecision` + `Validate` + 六族枚举与 `Valid()`）。`research` 的 12 个编码函数改为委托 `canonical`（薄封装，5 条 golden 逐字节不变）。**ADR-053 D4 按字面执行**：三形状零 hash 派生方法，`definition_hash` 归 strategy、`policy_hash` / `rebalance_hash` / `portfolio_snapshot_hash` 归 core；`portfolio` 不排序（只断言已排序）。**`v0.26.1` 施工期形状修正（PATCH，导出面仍 770）**：`RebalanceDecision` 补 `dataset_snapshot_hash` / `info_set_hash`（插入 `policy_hash` 与 `as_of` 之间）+ `Validate` 条件耦合（`missing_definition` / `missing_policy` 只放行对应项为空，其余原因六项身份仍须合法）—— 既有形状缺列使失败决策无法表示、身份只能伪造，按缺陷修正发同一序列的补丁版 | **必须后升到 `v0.26.1`**（2026-12-07：core T4 现 pin `v0.26.0` 且消费该形状，两列输入身份必须落账；升 pin 后重算 `TestRebalanceGolden` / 六项身份 golden） | 未切（2026-12-07 发版；无消费点，不消费 `portfolio` 形状 ⇒ 可留在 `v0.26.0`，下次 bump 自然带上） |
| `v0.25` | 已发版（2026-12-06 已推送 `main` 与 tag `v0.25.0`；同日 PATCH `v0.25.1` 已推送 `main` 与 tag，只删除一处未使用的内部 helper，导出面/基线/wire 零改动；下游可 `go get`）。内容：**V3 M0-01 研究协议四对象下沉 `research/` 包**（纯加法，导出面 **630 → 706**）：`ResearchSpec` / `UniverseSpec` / `LabelSpec` / `ResearchProtocol` + `ProtocolRef` / `ResearchContext` + `Scalar` / `WFAPlan`；复用 `run.PurgeEmbargoSpec` / `engine.FillTiming`，不复制切窗/锁档/指标算法。M0 只允许 `retrospective_replay` + `research_only`；Universe 只允许 `pit_assertion=not_asserted`。版本化域标签 canonical/hash（排除 `content_hash` 与 `frozen_at`）+ 黄金向量；数字 ≤6 位小数、时间戳 UTC 秒级 `Z`；`Parse*` 严格解码（未知键/未知枚举/非 v1/hash 缺失或不符一律 fail-closed）。**存储、trial attempt 计数、三态结论**归 orchestration / data / analytics / agent，契约层零 I/O | 未切（2026-12-06 发版；本次不改 core，M0 e2e 只读 core 指标） | 未切（2026-12-06 发版；`ResearchContext` 消费归 agent 的 M0 单） |
| `v0.24` | 已发版（2026-12-01 已推送 `main` 与 tag `v0.24.0`：`refs/tags/v0.24.0` → `3f614fc`，下游可 `go get`）。内容：**测试窗锁的签发 / 复判载荷下沉 `run` 包**（V-27.P3）。新增 `PurgeEmbargoSpec`（`Gap` / `Validate`）/ `LockedFold` / `WindowParams` / `OOSLock` / `WindowLockRequest`（`Validate`）/ `WindowLockResponse` + `ParentWalkForwardRequest.PurgeEmbargo`（**必填**，`omitempty` ⇒ 旧报文逐字节不变）与 `ParentWalkForwardRequest.Validate`。**只收形状与必填判据**：切窗、锁档、`digest` 复算仍在 core 一份；`purge_embargo` 合计 `< 1` 一律拒（零值不是「未配置」而是「没有隔离带」）。导出面 **620 → 630**、`api-surface.txt` 11 增 1 改 | **必须后升**（core 算法面端点改为取本包形状，签发/复判仍调 `walkforward.LockTestWindows` / `(*OOSLock).Verify`，不复制算法） | 未切（2026-12-01 发版；无消费点） |
| `v0.23` | 已发版（2026-12-01 已推送 `main` 与 tag `v0.23.0`：`refs/tags/v0.23.0` → `a539887`，下游可 `go get`）。内容：**影子对照五项口径锁下沉契约**（V-25.P2 / E-V25-1），新增 `shadow/` 包（纯加法，导出面 **610 → 620**）：`Caliber` / `Spec` / `Lock` / `Spec.Verify` + 换手项显式状态对象（`Turnover` / `TurnoverState` / `AttachedTurnover` / `NotAttachedTurnover`）。**未接入（`not_attached`）是显式状态**，不折成 0、也不折成无穷；`0`/负数/NaN/Inf/零值未表态一律拒。编码 v1 逐字节冻结（无域标签，黄金向量 `2779306d…` 取自 core 旧实现实跑）。此前该指纹在 orchestration / core / analytics **三处都没有生产者** | **已同批升**（2026-12-01：core / orchestration 的 pin 均已收在 `v0.23.0`；core 的 `walkforward.LockShadowCaliber` 委托本包并在 run 执行点用实际生效值产出锁档） | 未切（2026-12-01 发版；无消费点） |
| `v0.22` | 已发版（2026-12-01，**参与率上限进 `parameter_bounds`**，I-V34 流动性门的上限来源）。`ParameterBounds` 增可选 `ParticipationCap *float64`（json `participation_cap,omitempty`）：`nil` = **未登记**（门不在适用集，不启用、不拒跑、不 503，也禁止读成「无限」）、`(0,1]` = 生效上限、显式 `0`/负/NaN/Inf/`>1` = 非法；**不得用 `daily_turnover_cap` 顶替**（量纲不同）。旧四类快照 hash `873523e7…` 与 `14ecab86…` 零改动；导出面 **610 不变**、`api-surface.txt` **1 行形状指纹** | **必须后升**（**先打标推送本仓，再升 core pin**；`DisallowUnknownFields` 下读侧未升 pin 会把带新键的报文整条拒） | 未切（2026-12-01 发版；无消费点） |
| `v0.21` | 已发版（2026-12-01，**冷静期触发判据进 run 身份**，V-35.P6）。`RunSpecInput` 增可选 `RiskCooldownIdentity`（判据版本 / 冷却窗口 / 亏损统计窗口 / 阈值 bps / 权益口径的规范串，由 core `risk.CooldownTriggerPolicy.Identity()` 产出）；**空值不写帧** ⇒ 未接判据的 run `run_spec_hash` 与黄金向量逐字节不变，接了判据才多一帧。导出面 **610 不变**、`api-surface.txt` **1 行形状指纹** | **必须同批升**（2026-12-01；core 侧 V-35.P6 同批把判据参数写进 run spec，pin 落后 ⇒ 编译面缺字段） | 未切（2026-12-01 发版；无消费点） |
| `v0.20` | 已发版（2026-12-01，**OHLCV 成交额/交易日数改三态**，`DATA-OHLCV-NULLABLE-FIELDS`）。**破坏性（类型）**：`OHLCV.Turnover` `float64` → `*float64`、`TradeDays` `int` → `*int`（`omitempty`，nil = 缺，0 = 确为 0）；读面禁止 `COALESCE(…,0)` 兜底，消费侧禁止把 nil 当 0。导出面 **611 不变**、`api-surface.txt` **1 行形状指纹**、hash 与黄金向量零改动；顺带补齐漏登的 `v0.19` 矩阵行 | **必须同批升**（2026-12-01；data 读面去 `COALESCE` 与 core 消费点 nil 语义同批，任一消费者把 nil 当 0 ⇒ 红） | 未切（2026-12-01 发版；无 `OHLCV.Turnover` / `TradeDays` 编译消费点，升 pin 随下次批量） |
| `v0.19` | 已发版（2026-12-01，**证据包携带结论本体**，`CONTRACTS-V2-V43-EVIDENCE-CONCLUSION`）。`ShadowComparisonPayload` / `OOSPayload` 增版本绑定与口径字段（必填，`Validate` 逐项点名）；`PackItem` 增结论本体 + `ValidateConclusion(runID)`（present 必须带结论、非 present 不得夹带）。导出面 **609 → 611** | 未切（2026-12-01 发版；证据包端点接线在 orchestration，core 的消费面归 B3 单） | 未切（2026-12-01 发版；无消费点） |
| `v0.18` | 已发版（2026-12-01，**V2 晋级证据收口到契约层**，`CONTRACTS-V2-V43-EVIDENCE-PACK`）。新增 `evidence/` 包（纯加法，导出面 **588 → 609**）：两类结论证据载荷 `ShadowComparisonPayload` / `OOSPayload` + `Validate(runID)`（`report_ref` 必须 `scheme://`、`report_hash` 必填、`complete`/`completed` 必须 true、OOS 五个窗口参数必须 > 0）+ 证据包三态 `Status` / `Class` / `PackItem` / `Pack`（`Pack.Validate` 拒空 items、拒同类重复、状态与字段互斥）。`api-surface.txt` **+21 行**、既有行与 hash 向量零改动 | 未切（2026-12-01 发版；证据包端点接线在 orchestration，core 的消费面归 B3 单） | 未切（2026-12-01 发版；无消费点） |
| `v0.17` | 已发版（2026-12-01，**AD-1…AD-11 裁决落地**：10 条改三态 / `InitialCapital` 保持必填但拒零；`pendingScalarFields` 删除，守卫变「可选 / 必填」二选一 38 组 124 字段）。**破坏性（类型）**：`LimitPrice` / `AvgFillPrice` / `RiskFreeRate` / `WalkForwardParams.*` / `ParentWindows.*` / `PayDate` / `MarketCap` / `MaxDrawdownDate` / `Sentiment` / `DailyTurnoverCap` / `OutDate` 共 17 字段改指针；**新增 5 个 `Validate`**（`OrderRequest` / `OrderState` / `BacktestRequest` / `WalkForwardParams` / `ParentWindows`）；**AD-10 fail-closed**：`daily_turnover_cap` 未配置 ⇒ 拒跑，禁止读成「不限」。导出面 **583 → 588**、`api-surface.txt` 16 增 11 删、hash 向量零改动，唯一向量变更 = run_spec 少 `,"risk_free_rate":0` | **必须同批升**（2026-12-01 发版；AD-4/AD-5 会动同一份报文，`walkforward` / `batch` / `orchestrationworker` / `handlers_walkforward` 的「0 = 取默认」分支要同步删） | **必须同批升**（同上；`walkforward_tool.go` / `validate_l4.go` / `market_regime_tool.go` 的窗口与情绪字段改指针） |
| `v0.16` | 已发版（2026-12-01，**可缺失数值/时间字段不得用值类型**，`CONTRACTS-REQ-02`；守卫 `TestWireScalarFieldsDeclared`：登记式三选一 —— 可选表达 / 必填 37 组 123 字段 / 待裁决 18 字段，清单外新增字段默认红）。`dataprotocol.UnifiedDataPoint.VisibleAt` `time.Time` → `*time.Time`（未填写 = `null`，不再用 `0001-01-01` 冒充）；18 个拿不准的字段列 AD-1…AD-11 待主任裁决。导出面 **583 不变**、`api-surface.txt` **1 行形状变更**、hash 与 connector 语料零改动 | 未切（2026-12-01 发版；无本类型调用点，升 pin 随下次批量） | 未切（2026-12-01 发版；同上） |
| `v0.15` | 已发版（2026-12-01，**wire json tag 纪律 + 守卫**，`CONTRACTS-REQ-01`；守卫 `TestWireStructsHaveJSONTags`：根清单 + 传递闭包 + 全仓 AST 审计 + 白名单反向核对）。两处补 tag：`dataprotocol.UnifiedDataPoint` 七字段、`domain.ContractVersion`（`major`/`minor`）；其余 **18 个**缺 tag 结构体确认为内部类型并进白名单（canonical hash 输入 / mapstructure 配置 / wasm abi 进程内形状 / 进程内判定 / 构造输入）。导出面 **583 不变**、`api-surface.txt` 零改动、hash 向量零改动；全仓实测无该两类型的直接 `json.Marshal` 调用点 | 未切（2026-12-01 发版；纯守卫，无编译/报文变化，升 pin 随下次批量） | 未切（2026-12-01 发版；本单即 agent 缺陷 `AGENT-DEFECT-WIRE-JSON-TAG` 的对侧，升 pin 后可关闭） |
| `v0.14` | 已发版（2026-12-01，**滑点默认单一化**：`fees.DefaultSlippageRate` `0.0001` → `0.001` 并改为派生自 `FixedSlippageRate`；全系统只有一个滑点默认，回测与 paper 同值。**破坏性（0.x 按 MINOR 记账）**：paper/模拟盘成本估算滑点提高 10 倍，回测引擎默认不变）。导出面 **583 不变**，`api-surface.txt` 仅 1 行值指纹；`14ecab86…` / `873523e7…` / broker 13 条 wire 向量 / run_spec 向量全部零改动 | 未切（2026-12-01 发版；升 pin 后 `constants_drift_test.go` 的「两套默认」守卫需反转为单一口径断言） | 未切（2026-12-01；升 pin 后 YAML 生成器默认变 0.001，`generator_test.go` 断言同步） |
| `v0.13` | 已发版（2026-12-01，**本次是有意扩张**：三笔契约缺口补齐；纯加法 + 一处 tag 修正，导出面 **576 → 583**）。`risk` 的 `parameter_bounds` 补三个**可选**熔断阈值（`max_drawdown_limit` / `daily_loss_limit` / `consecutive_loss_limit`，I-V36.P2，**不新增第四族**）+ `MissingCircuitThresholds()`；新增 `BlacklistList.Hash()`（名单内容 `list_version_hash` 的唯一规范化编码，域标签 `tellurion.risk_blacklist_list.v1`）；`domain.WalkForwardParams` 补 snake_case json tag（无 tag 时 `walk_forward_params` 会被整段静默丢弃）。旧编码零变化：`14ecab86…` / `873523e7…` / broker 13 条 wire 向量全部零改动 | 未切（2026-12-01 实测 pin `v0.12.0`；升 pin 归 core 的 `pkg/risk` 与 `cmd/analysis` 单，**读侧先行**；随 `v0.14.0` 一并升） | 未切（2026-12-01 实测 pin `v0.11.0`；随 core 同批升） |
| `v0.12` | 已发版（2026-12-01，`broker/` 解 `BROKER-V17-ARRIVAL-PRICE-PASSTHROUGH` 的契约腿；纯加法，导出面 **576** 不变）。`OrderRequest` / `OrderState` 各加**可选** `arrival_price`（`*float64` + `omitempty`：缺键 / `null` = 未覆盖，显式 `0` 与「未提供」可区分但 0 不是合法到达价，**禁止用 0 冒充**）。缺省该字段时 wire 字节与 `v0.11.0` 逐字节一致（`broker/wire_test.go` 零改动）、`docs/api-surface.txt` 只动 2 行结构体指纹；`14ecab86…` golden 向量零改动。**读侧需先升 pin 再产带该键的报文**（严格解码会拒未知字段） | 已切 `v0.12.0`（2026-12-01 实测；`go.mod` 命中） | 未切（2026-12-01 实测 pin `v0.11.0`；agent 无消费点，随 core 同批升） |
| `v0.11` | 已发版（2026-12-01，V2.0 W0 契约增量 + W1-01 三族齐备；纯加法，导出面 **576**）。`risk` 的 `RuleType` 增 `parameter_bounds` / `governance_blacklist` / `overnight_budget` 三族**可选**规则，旧四类语义与 `tellurion.risk_snapshot_hash.v1` 域标签一字未动（golden 向量 `14ecab86…` 零改动）。pin 链实测（2026-12-01）：data `8ffb707` / agent `22480f6` / core `a284ebc` / risk `ee83fc4` / broker `201928b` / orchestration `f67d5ab` / strategy `2a70445` 七仓已切并 push | 已切 `v0.11.0`（2026-12-01，`a284ebc`；`go mod graph` 实测命中；全量测试仅 e2e 两条环境腿红，已用旧 pin 复跑证实升级前同样红） | 已切 `v0.11.0`（2026-12-01，`22480f6`；由伪版本改回正式 tag） |
| `v0.10` | 已发版（2026-11-11，CT-06-A + CT-06-B + CT-06-ALIAS-EXIT 三笔破坏性导出面收缩 + `risk/` 同步 scope 契约；导出面 387）。**破坏性**：删 6 个 market 根别名、60 个 core-only 根名迁回 `tellurion:pkg/domain`、删 `domain.BuiltinHypothesisFor`。pin 链实测（2026-11-11）：data `ac7e04f` / agent `8c8e822` / core `b368c87`+`9cfa86c` / broker `c00d9b1` / orchestration `b45a44d` / strategy `f4750b7` 六仓已切并 push | 已切 `v0.10.0`（2026-11-11，pin `b368c87` + 两处滞后测试对齐 `9cfa86c`；全量测试全绿后已 push） | 已切 `v0.10.0`（2026-11-11，`8c8e822`；`go.mod` 实测） |
| `v0.9` | 已发版（2026-11-07，CT-05；**tag `v0.9.0` 与 `main` 已于 2026-11-08 推远端**）。`broker` 消费方 `tellurion-broker` 今天 `go.mod` 无 contracts 依赖（按裁决 #9 本轮零 contracts）⇒ 未切是**有意**，不是欠账 | 已切 `v0.9.0`（2026-11-08，裁决 #6；`go.mod` 实测） | 已切 `v0.9.0`（2026-11-08，裁决 #6；`go.mod` 实测） |
| `v0.8` | 已发版（2026-11-07，CT-04；**tag `v0.8.0` 与 `main` 已于 2026-11-08 推远端**）。`analytics` / `orchestration` 今天无 contracts 依赖（裁决 #9 延后到各自 G1/G3 接线），core 经 `v0.9.0` 已覆盖 `run/` 包 | 已覆盖（`v0.9.0` ⊃ `v0.8.0`；`run/` 包暂无调用点） | 已覆盖（`v0.9.0` ⊃ `v0.8.0`） |
| `v0.7` | 已发版（2026-11-07，CT-03；**tag `v0.7.0` 与 `main` 已于 2026-11-08 推远端**）。`risk` 包由 core / agent 经 `v0.9.0` 消费；`tellurion-risk` 今天 `go.mod` 无 contracts 依赖 ⇒ 无可切 | 已覆盖（`v0.9.0` ⊃ `v0.7.0`；`risk/` 包暂无调用点） | 已覆盖（`v0.9.0` ⊃ `v0.7.0`） |
| `v0.6` | 已发版（2026-10-24，`main` + tag 已于 2026-10-25 推远端）；**core / data / agent 三仓已切**（2026-10-25 实测；`dataprotocol` 三处本地副本已收编）。strategy / risk / analytics / orchestration / broker 未切（无消费点） | 已切 `v0.6.0`（`go.mod` 实测；`pkg/data/source/unified.go` 与 `pkg/storage/bulk_insert.go` 两份副本改别名，构造器留 core） | 已切 `v0.6.0`（`go.mod` 实测；`replace tellurion` 在册期间与 core 同批升） |
| `v0.5` | 已发版（2026-10-24）；core / agent / data / strategy **四仓已切**（G4，2026-10-24 实测；agent 的 `replace tellurion` 在册期间与 core 同批升） | 已切 `v0.5.0`（`go.mod` 实测；QT-22 新增符号，core 暂无消费点） | 已切 `v0.5.0`（`go.mod` 实测；`replace tellurion` 在册不改） |
| `v0.4` | 已发版（2026-10-24） | 已切 `v0.4.0`（G13，2026-10-24 实测；QT-20 的请求字段消费属 core G1，QT-41b 的错误族消费属 strategy 仓） | 已切 `v0.4.0`（G13 同批切，2026-10-24 实测；`replace tellurion` 在册期间与 core 同批升） |
| `v0.3` | 已发版（2026-10-23） | 已切 `v0.3.0`（core `go.mod` 2026-10-24 实测） | 已切 `v0.3.0`（agent `go.mod` 2026-10-24 实测；`replace tellurion` 在册不改） |
| `v0.2` | 已发版（2026-10-23） | `v0.2.0`（QT-62 wasm 腿随同批切 pin；QT-16 契约腿同批收编） | `v0.2.0`（`replace tellurion` 在册期间与 core 同批升） |
| `v0.1` | 已发版（2026-10-23） | `v0.1.1`（QT-07 ⑤ 切 pin；`v0.1.0` 为 S2-b 首版） | `v0.1.1`（同批切；`replace tellurion` 在册期间与 core 同批升） |
| `main`（未发版） | 开发基线，**不做兼容承诺**。`v0.22.0` 已发版；`main` 在其上多两笔：`docs/API.md` 的「`parameter_bounds` 读侧清单」文档补记，以及 `shadow/` 包（`v0.23.0` 的代码，**tag 未推送**） | 已切 `v0.12.0`（`v0.13.0` … `v0.21.0` 待升，`v0.22.0` 已升 pin；`v0.17.0` 必须与 agent 同批，`v0.18.0`/`v0.19.0` 由证据包 B3 单消费，`v0.20.0` 必须与 data 同批） | 已切 `v0.11.0`（九版待升；`v0.17.0` 必须与 core 同批） |
<!-- matrix:end -->

首个版本 `v0.1.0` 已于 **2026-10-23** 打在 `main` 上并 push（QT-07 ③-S2-a）；`v0.1.1` 同日发出，唯一目的（PATCH 级，导出面零变化）是把 `conformance/` 语料**打进 tag** —— `v0.1.0` 打在语料落地之前，下游按它取语料必然落空。0.x 阶段按上面的规则允许 breaking，但每一处都在 `CHANGELOG.md` 留了账。使用方一律 `require` 兼容矩阵里最新那一行（今天 `v0.32.0`），**不写 `replace`**（ADR-D31 / D29 §9 C1）。

## 发版流程

```bash
# 1. 先在 CHANGELOG.md 把本次改动记进对应版本节（标题格式 ## [vX.Y.Z] - YYYY-MM-DD）
# 2. 再更新 README 兼容矩阵：新的 vX.Y 序列加一行，同序列的补丁版改那一行
# 3. 导出面有增删改 → 同步 docs/API.md §4 登记区，再 go run ./tools/check_surface_freeze -update 重生成 docs/api-surface.txt
go run ./tools/check_api_surface && go run ./tools/check_surface_freeze && go run ./tools/check_release_matrix   # 三条都绿才继续
git tag -a v0.1.0 -m "v0.1.0: feat <一句话>"
git push origin main && git push origin v0.1.0
```

使用方升级只需 `go get github.com/ruoxizhnya/tellurion-contracts@vX.Y.Z` + `go mod tidy`；契约变更**不走「顺手改一下」**，走这张表 + CHANGELOG 的账。

## 拉取前提（私有仓）

本仓一旦被设为 **private**，`go get` 默认走公共 proxy，**必然失败**——这是 `tellurion:docs/design/qt-decoupling/repo-inventory.md` §1.1/§5 登记的已知风险（现状 12 仓全为 public，转私有前必须先配好下面两条）：

1. 环境与 CI 设 `GOPRIVATE=github.com/ruoxizhnya/*`（让 module 直连 git，不经 proxy/checksum 服务）；
2. 配 git 凭证（HTTPS PAT 或 SSH key）——`GOPRIVATE` 只让 module 直连 git，**认证是另一件事**：只配前者不配后者，`go get` 会在 `git ls-remote https://github.com/ruoxizhnya/tellurion-contracts` 那一步 403。

## 文档

- 文档导航：`docs/README.md`
- 本仓台账：`docs/TASKS.md`（唯一；跨仓任务只留指针）
- 边界与依赖方向：`docs/ARCHITECTURE.md`
- 导出面清单：`docs/API.md`（CI 核对，不登记即红）
- 版本账本：`CHANGELOG.md`（与兼容矩阵、tag 由 CI 三方对拍）
- 决策记录：`docs/adr/`

## 许可

MIT（见 `LICENSE`）。
