---
status: active
last-verified: 2026-12-06
verified-by: 2026-12-06 `CONTRACTS-V3-M0-RESEARCH`（V3 M0-01：新增 `research/` 包 —— 四对象 + refs/context + Scalar/WFAPlan + 冻结词表 + 严格 `Parse*` + 五条域标签 canonical/hash；导出面 630 → 706、基线 +76 行、既有向量零改动；随 MINOR `v0.25.0` + PATCH `v0.25.1` 发出；下游四路并行接线，本仓不改消费者 pin）；此前：2026-12-01 `CONTRACTS-V2-V43-EVIDENCE-PACK`（新增 `evidence/` 包 —— 两类结论证据载荷 + 证据包三态；导出面 588 → 609、`api-surface.txt` +21 行、既有向量零改动；随 MINOR `v0.18.0` 发出；原文已归档到 `docs/archive/tasks-archive-2026-12.md`）；此前：2026-12-01 `CONTRACTS-REQ-02 / AD-1…AD-11 裁决`（主任逐条裁定「没填 ≠ 填了零，禁止 0 = 取默认」：10 条改三态共 17 个字段、`InitialCapital` 保持必填但 `Validate` 拒零；新增 5 个 `Validate` 方法（`OrderRequest` / `OrderState` / `BacktestRequest` / `WalkForwardParams` / `ParentWindows`）；**AD-10 `daily_turnover_cap` fail-closed**（nil = 未配置 ⇒ 拒跑，禁止读成「不限」）；删除 `pendingScalarFields`，守卫变「可选 / 必填」二选一（38 组 / 124 字段）；随 MINOR `v0.17.0` 发出；导出面 583 → 588、`api-surface.txt` 16 增 11 删、canonical hash 与既有向量零改动（唯一向量变更 = run_spec 少 `,"risk_free_rate":0`）；五条破坏验证改坏即红、还原复绿）；此前：2026-12-01 `CONTRACTS-REQ-02`（「可缺失」数值/时间字段不得用值类型 + 登记式守卫 `TestWireScalarFieldsDeclared`：可选表达 / 必填 37 组 123 字段 / 待裁决 18 字段，清单外新增字段默认红；`UnifiedDataPoint.VisibleAt` 改 `*time.Time`（未填写 = `null`）；随 MINOR `v0.16.0` 发出；导出面 583 不变、`api-surface.txt` 1 行形状变更、hash 与 connector 语料零改动；18 个语义待裁决项 AD-1…AD-11 挂起待主任裁决）；此前：2026-12-01 `CONTRACTS-REQ-01`（wire json tag 纪律 + 守卫 `TestWireStructsHaveJSONTags`：wire 根清单 + 传递闭包 + 全仓 AST 审计 + 白名单反向核对；20 个缺 tag 结构体分级 —— `dataprotocol.UnifiedDataPoint` / `domain.ContractVersion` 补 tag，18 个内部类型进白名单；随 MINOR `v0.15.0` 发出；导出面 583 不变、`api-surface.txt` 零改动、hash 向量零改动；四条反判据改坏即红）；此前：2026-12-01 `CONTRACTS-V2-V40-SLIPPAGE-DEFAULT-SINGLE-TRUTH`（滑点默认单一化：`fees.DefaultSlippageRate` `0.0001` → `0.001` 并派生自 `FixedSlippageRate`，随 MINOR `v0.14.0` 发出，破坏性按 0.x 规则记账；导出面 583 不变、`api-surface.txt` 1 行、四条守卫 0、旧向量零改动；破坏验证改回 `0.0001` 即红、逐字节还原复绿）；此前：2026-12-01 `VR-29`（v0.13.0 三笔契约缺口：熔断可选阈值 / 名单内容 hash 下沉 / 切窗参数 json tag；导出面 576 → 583，四条守卫 0，旧向量零改动，破坏验证三处改坏即红且逐字节还原）；此前：2026-12-01 V2.0 W0 契约增量（`VR-28`）落地——导出面 391 → 574，`check_api_surface` / `check_surface_freeze` / `check_contract_shape` / `check_release_matrix` 全 0，`go build/vet/test ./... -count=1` 全 0；此前：2026-11-13 `CT-COVERAGE-FLOOR` 收口 ✅——本机全量实测 **79.3%**（不带 DSN 的全套件），CI 门取「实测 - 5 点」= **74%**，执法步骤 `go test ./... -coverprofile=coverage.out` + `go tool cover -func`（语句加权）；破坏验证：删 `tools/check_release_matrix/main_test.go` ⇒ 实测 69.3% **门红 EXIT=1**，还原 ⇒ 79.3% EXIT=0；`AGENTS.md` §2 已写明阈值与来源；原文与施工记录移入归档。此前： 2026-11-13 五角审查档 4 立单（只立单不施工）——新立 `CT-COVERAGE-FLOOR`；`X-OPENAPI-INGEST` 原文逐字移入归档；此前：2026-11-12 `X-OPENAPI-INGEST` 作废登记（主任裁决 A：维持 core 唯一真相、本仓零 spec；不计完成，理由见该条）；2026-11-12 `X-LOW-CLEANUP` contracts 腿——`fees/ashare.go` 三处指向已删 `tellurion:pkg/live` 的死示例注释清理（`pkg/live` 与 `mock_trader.go` 实测不存在），只改注释、不动字段与导出面；2026-11-12 跨仓伞两条腿——`X-CI-RACE-STATICCHECK`（CI 补 `-race` 与 `staticcheck` v0.8.2；存量 1 条 `domain/market/types_test.go:325` SA4023 恒假比较改为断言动态类型；`-race` 用 Docker golang:1.26 全量跑通 EXIT=0）、`X-DEP-BUMP-CONSUMERS`（本仓为契约生产方，无 kit/pgx pin 可抬；只补 `govulncheck` 门并把 CI `go-version` 升到 1.26.11，`go` directive 保持 1.25）；2026-11-11 DDD 边界审查确认 `contracts/risk` 为风控快照形状的**唯一真相**（ADR-040）：本仓只承载形状/编码/四个跨仓哨兵，`Bundle`/`ParseBundle`/`ForScope` 属 risk 服务策略、明确不迁入；采用方迁移登记在 risk 仓；CT-06-ALIAS-EXIT 收口（2026-11-11：删除 `domain/` 根包 6 个 market 类型别名，11 仓重跑实测经根包别名的真实残留 0；本仓 `go build/vet/test ./... -count=1` + `gofmt -l` 全绿，`check_api_surface` 387/387、`check_surface_freeze` 380 = 380、`check_contract_shape` / `check_release_matrix` 0；**已发版 `v0.10.0`**（2026-11-11，release commit `3a3b9de`，annotated tag `v0.10.0` → `3a3b9de` 已 push；tag 后四护栏复跑 `10 / 11 / 11` 全绿），下游 pin 链 data → agent → core 与 broker / orchestration / strategy 六仓已升 `v0.10.0` 并 push；原文与实测输出归档在 `docs/archive/tasks-archive-2026-11.md` 末节）；CT-06 收口（2026-11-10：CT-06-A/B 已执行；余下 6 个 market 别名按「别名不是重复真相」豁免留仓，**代裁·待主任追认**；跨 11 仓实测引用：`OHLCV` core+agent、`Fundamental` core+data，`Stock`/`IndexDaily`/`Split`/`Dividend` 仅 core；本仓 `go build/vet/test ./... -count=1` 与 `check_api_surface` / `check_surface_freeze` / `check_contract_shape` / `check_release_matrix` 全 0）；CT-05 收编完成（2026-11-09：`tellurion-broker` 删本地 DTO 改引 `contracts/broker` 类型别名 + 13 组报文改前/改后逐字节 golden；broker build/vet/test 全 0）+ CT-04 编排 wire 契约腿（2026-11-07：新建 `run/` 包 —— `ClaimView` 七字段 / `ProvenanceView` 十五字段 / 父作业提交请求族 + `ChildIdempotencyKey` 纯函数；三份形状逐字节对拍编排仓 + `conformance/run_cases.json` 七用例；`contractRoots` 五根 → 六根；导出面 418 → 427、基线 408 → 417；本地 tag `v0.8.0` **未 push**，三仓改类型与 pin **未执行**；§4 口径代裁为 A、第六轮 #9 解除；施工记录见「一、本仓任务」）+ CT-03 契约腿（2026-11-07：新建 `risk/` 包 —— 快照形状 + 冻结词表 + `Snapshot.Hash()`/`Verify()`/`Clone()` + 4 哨兵；编码逐字节搬运、固定向量 `14ecab86…` + 跨仓对拍腿；`contractRoots` 四根 → 五根；导出面 465 → 487、基线 448 → 470；本地 tag `v0.7.0` **未 push**，三仓 pin **未执行**；施工记录见「一、本仓任务」）+ A 组三个形状包决策材料（2026-10-26：只出材料、0 代码、三单未立；六条派工前提逐条复现 + 破坏验证实跑；施工记录见「一、本仓任务」）+ QT-40 X1a 契约腿（2026-10-24：新增 `dataprotocol/` 包 —— `UnifiedDataPoint` 七字段（含 `VisibleAt`）+ `ToJSON`/`DeduplicateKey` + 15 个 `DataType*` 常量；无构造器、不读时钟；`v0.6.0` 已打 tag **且已 push**（2026-10-26 实测 `git ls-remote --tags origin` 有 `refs/tags/v0.6.0` → peel `5ee7fae`；此前记的「待 push」是 2026-10-24/25 的旧账。⚠️ 但本仓 `main` 领先 `origin/main` **1 笔**（`3055b6e` 未推）——tag 在远端 ≠ 分支已同步）；施工记录见「一、本仓任务」）+ G4 执行组（2026-10-24：core / agent / data / strategy 四仓升 pin `v0.5.0`；`check_contract_pin` GREEN 6 pin、conformance 2/2 零跳过；施工记录见「一、本仓任务」）+ G2 执行组（2026-10-24：QT-22 契约腿 `StrategyVersionInput` 六项 + `DomainStrategyVersionHash`，`v0.5.0` 已发版；施工记录见「一、本仓任务」）+ G0 执行组（2026-10-24：QT-20 契约腿 + QT-41b ④ 错误族，`v0.4.0` 已发；施工记录见「一、本仓任务」）+ G0D 裁决材料（QT-22 / QT-40 X1a / 服务 DTO 三份，只出材料、0 代码）；QT-09 本仓侧交接（2026-10-23：② examples/ + ③ conformance 语料与契约侧自检腿 + ④ PR 模板/check_pr_body + ⑤ check_contract_shape + surface 冻结 check_surface_freeze/api-surface.txt，全部接进 CI；三条工具另补表驱动单测）；QT-05 ③-① 本仓侧收官（四包 429/429 + §8 #1~#3 裁决 + 下游腿交接单）+ 自审订正（ADR 文件名死链、方法类别、EngineRunner 返回值、fees 注释失真；新增 ADR-0004）；CT-02 结案归档（版本规则表 + 兼容矩阵 + CHANGELOG + check_release_matrix 进 CI）；推送回写（2026-10-22：6 个 commit 已进 `origin/main`，该批 HEAD = `fbe9a2d`，`go get` 实测可解析，CI 429/429；§8 #4 登记为 X1a 待办）；**2026-10-25 B6-1**：QT-07 ⑥ S3 结案回写——agent 删掉 `replace tellurion => ../tellurion`（零 import / 零 require / CI 不 checkout core），core 侧同批清空 `check_contract_pin.py` 的白名单与 `check_repo_autonomy.py` 的 R1 死登记；本仓 AGENTS §3 的「唯一过渡例外」改为无豁免禁令、ADR-0001 附「例外收回记录」、QT-05 在册余项清零转 ✅
---

# TASKS — tellurion-contracts 未完成项

> **归档说明（2026-11-11）**：本文件已瘦身为「只装未做的事」。2026-11-10 及以前已收口（✅）的任务原文、施工记录、验收输出与破坏验证，已逐字移入 [`docs/archive/tasks-archive-2026-11.md`](archive/tasks-archive-2026-11.md)；该文件顶部有「检索索引」表（ID / 标题 / 收口日期 / commit / 证据链接）。检索：`grep -n "<任务ID或commit>" docs/archive/tasks-archive-2026-11.md`。
>
> 状态：`⬜ 待做` / `🔶 进行中` / `⛔ 阻塞（有未解除前置）` / `⏸ 挂起（外部依赖或已裁决暂不实施；**不计入开放项**，重开须另立单并满足该条「重开条件」）` / `❌ 作废（主任裁决不做或前提证伪；**不计完成、不计入开放项**，留裁决记录）` / `✅ 完成（附日期，随即移入归档）`

## 一、未做 / 挂起 / 外部依赖

> **活跃层无开放项**（2026-11-13：`CT-COVERAGE-FLOOR` 已收口 ✅，原文与施工记录见归档「2026-11-13 收口」节）。`X-OPENAPI-INGEST` 已按主任裁决 A **作废（不计完成）并逐字移入归档**（索引见 [`docs/archive/tasks-archive-2026-11.md`](archive/tasks-archive-2026-11.md) 顶部表，原文在末节）；`CT-06-ALIAS-EXIT`（2026-11-11：删除 6 个 `domain` 根别名，随 `v0.10.0` 发版）的原文与实测输出亦在归档末节。
>
> **2026-12-01 收口**：`VR-29`（v0.13.0 三笔契约缺口：`parameter_bounds` 熔断可选阈值 / 名单内容 hash 下沉 / `WalkForwardParams` 补 json tag）原文与施工记录见 [`docs/archive/tasks-archive-2026-12.md`](archive/tasks-archive-2026-12.md)（不占活跃层）。`CONTRACTS-V2-V40-SLIPPAGE-DEFAULT-SINGLE-TRUTH`（滑点默认单一化，随 MINOR `v0.14.0` 发出）、`CONTRACTS-REQ-01`（wire json tag 守卫，随 MINOR `v0.15.0` 发出）与 `CONTRACTS-REQ-02`（可缺失字段三态，随 MINOR `v0.16.0` 发出）与其收尾腿 `AD-1…AD-11 裁决`（随 MINOR `v0.17.0` 发出，17 字段改三态 + AD-10 fail-closed）同日收口，原文见同一归档文件。唯一仍在进行的条目是下面的 `VR-28`。

#### 2026-12-08 V3.0 M3 契约增量（三单，已授权施工）

> 来源：`tellurion-docs:docs/design/v3-0-m3-implementation-design.md` §4（字段级契约）、§5（身份与 canonical）、§9（T1 / T7 / T11）；用户 2026-12-08 授权 M3 施工（D-1~D-7 按设计落笔）。三单均只加纯形状 + `Validate` + canonical，不持状态、不写 DB、不改 M2 既有 golden。

##### `CT-V3-M3-DUALRUN-SHAPES` ｜ 双跑 Spec / Tolerance / DailyRecord / DiffConclusion / AuthoritySwitch [P0] ✅ 2026-12-08（`v0.29.0`）

- **① 目标**：新增 `dualrun/` 包，冻结双跑五组纯形状 + `Validate` + canonical/hash，供 orchestration / core / analytics 共用（设计 §4.1）。
- **② 上下文**：M2 已发 `v0.28.0`；canonical 复用仓内既有原语（不新写第二套）；域标签：`tellurion.dualrun.spec/v1`、`tellurion.dualrun.tolerance/v1`、`tellurion.dualrun.daily/v1`、`tellurion.dualrun.authority_switch/v1`（设计 §5）。
- **③ 要求**：① `Spec` 16 必填字段，`dual_run_id` 32 hex、两定义 hash 64 hex、`authority_freeze_id` 缺失即拒，`spec_hash` 不入自身 canonical；② `Tolerance` 五维（returns/exposure/fills/risk/stability）每维 ≥1 条、`abs/rel` 不同时为 0、`min_samples ≥1`、`(dimension,metric)` 不重复且升序入 canonical；③ `DailyRecord` 的 `DiffConclusion` 四值闭集，`inconsistent_attributed` 必带四类归因（cost/timing/constraint/approximation，去重升序），`inconclusive` 必带 reason，`consistent` 不得带 `exceed_items`，任一链 `status != ok` ⇒ `unavailable`；④ `AuthoritySwitch` append-only 形状：`from/to` hash + `from_freeze_id` + `dual_run_id` + `diff_ref/hash` + `candidate_evidence_id` + 人类 approver + `rollback_to == from_freeze_id`。
- **④ 约束与非目标**：不引业务依赖、不持状态、不写 DB；不改 `evidence/bundle.go` 的 7 类与既有 golden；不建第二套 canonical；未知枚举 / 未知字段 / 非 v1 一律拒。
- **⑤ 验收**：`go build ./...`、`go vet ./...`、`gofmt -l .`（空）、`go test ./... -count=1 -p 1` 全绿；golden 向量手工 canonical 对拍；`spec_hash` / `tolerance.content_hash` / `switch_hash` 可复算；发 tag 前跑仓内四道护栏（api surface / release matrix / contract shape / surface freeze）。破坏验证 3 条（容差改值不换 hash / 未知结论放行 / `unavailable` 折 `absent`），独立 worktree 真做。
- **⑥ 边界**：只做 `tellurion-contracts/dualrun`；orchestration / core / analytics 的消费接线各自单，本仓不改消费者 pin。
- **收口（2026-12-08，`v0.29.0`）**：`dualrun/` 6 源文件 + 5 测试文件落地；导出面 848 → 899（+51），`api-surface.txt` 既有行零改动；四条 golden 由独立手写 canonical 串复算后写死；破坏验证 3 条在隔离 worktree 真做真还原。与设计的三处实施选择（`equity *float64`、集合排副本、`inconclusive/unavailable` 均强制 reason + `from != to`）已写入 `docs/API.md` 包节。下游消费接线：orchestration T2 / core T3 / analytics T4 各自单。

##### `CT-V3-M3-MONITOR-SHAPES` ｜ 五维实际 vs 预期纯形状 [P1] ✅ 2026-12-08（`v0.30.0`）

- **① 目标**：新增 `monitor/` 包：`ActualVsExpected` / `Dimension` / `MetricPair`，恰好五维（设计 §4.2）。
- **② 上下文**：指标计算归 core（ADR-048），本仓只冻结跨仓形状；三态 `present/absent/unavailable` 与 M2 bundle 同口径；域标签 `tellurion.monitor.actual_expected/v1` 与 `…actual_expected_id/v1`（设计 §5）。
- **③ 要求**：`dimensions` 恰好 5 条按名升序，缺维即拒（组装腿 bug，不是 `absent`）；`present` 每维 `actual_ref` + `expected_ref` 必须带 `scheme://` 与 hash；`unavailable` 不得带任何数值；`coverage` 三值 `complete/incomplete/unavailable`；`snapshot_id` 由 canonical 派生，`content_hash` 排除自身与 `snapshot_id`。
- **④ 约束与非目标**：不算指标、不写库、不改 EvidenceBundle v1；不新增第二套三态。
- **⑤ 验收**：build / vet / gofmt / test 全绿；golden；破坏验证 2 条（缺维补 0 / `unavailable` 降 `absent`）。
- **⑥ 边界**：只做 `tellurion-contracts/monitor`；core 计算与 analytics 报告各自单。
- **收口（2026-12-08，`v0.30.0`）**：`monitor/` 2 源文件 + 2 测试文件落地；导出面 899 → 925（+26），`api-surface.txt` 既有行零改动；golden 由手写 canonical 串独立复算后写死；`conformance` 登记三个 wire 根；破坏验证 2 条在隔离 worktree 真做真还原。实施选择（`absent`/`unavailable` 必须空 metrics、`delta` 自洽、`ToleranceStatus` 三值由本包定义、维度名复用 `dualrun.Dimension` 词表）已写入 `docs/API.md` 包节。下游消费：core T8 / analytics T9 / orchestration T10 各自单。

##### `CT-V3-M3-LIFECYCLE-SHAPES` ｜ 退役八态 + 边表 + Transition / Trigger 纯形状 [P1] ✅ 2026-12-08（`v0.31.0`）

- **① 目标**：新增 `lifecycle/` 包：8 态 + 合法边表 + `Transition` + `Trigger` + 八类触发词表 + `Validate` + canonical（设计 §4.3、§8.3）。
- **② 上下文**：退役账归 strategy（D-6），本仓只冻结形状与边表；触发只产事件不迁移；域标签 `tellurion.lifecycle.transition/v1`、`tellurion.lifecycle.trigger/v1`（设计 §5）。
- **③ 要求**：只允许设计 §8.3 的边，缺边即拒；`reason` / `actor` / `approver` 必填且 `agent:` 身份不得作 approver；`evidence_refs` ≥1 且均为 `scheme://`；退役 / 取代必带 `freeze_id`；`rollback_to` 必须为该定义历史上出现过的非终态；`Trigger` 形状上**不得携带 `to`**。
- **④ 约束与非目标**：不持状态、不写库、不自动迁移；不定义状态求值算法（当前态由 strategy 从最新迁移行派生）。
- **⑤ 验收**：build / vet / gofmt / test 全绿；golden；破坏验证 3 条（跳级放行 / 缺 reason 放行 / 触发带 `to` 放行）。
- **⑥ 边界**：只做 `tellurion-contracts/lifecycle`；strategy 生命周期账与 orchestration 再验证评估器各自单。
- **收口（2026-12-08，`v0.31.0`）**：`lifecycle/` 4 源文件（`lifecycle.go` / `transition.go` / `trigger.go` / `wire.go`）+
  4 测试文件落地；导出面 925 → 963（+38），`api-surface.txt` **+38 行、既有行零改动**（914 → 952 行指纹）；
  两条 golden 由**手写 canonical 串**独立复算后写死（`transition` = `1f713969…`、`trigger` = `dac895e8…`）；
  边表用「代码 18 条 ↔ 手抄 18 条」双向对拍 + 8×8 = 64 个组合穷举。
  验收：`go build ./...` / `go vet ./...` / `gofmt -l .`（空）/ `go test ./... -count=1 -p 1` 全绿，
  四道仓内护栏（`check_api_surface` / `check_surface_freeze` / `check_contract_shape` / `check_release_matrix`）全 0。
  破坏验证 3 条在**隔离 worktree** 真做真还原（跳级放行 / 缺 reason 放行 / 触发带 `to` 放行），各贴红后复绿。
- **两条分层澄清（本单落笔，后续与设计冲突以本条为准直到设计升版）**：
  1. **`rollback_to` 的历史性校验不在契约层**：设计 §4.3 规则 5 要求「必须是该定义历史上出现过的状态」，
     需要读迁移账（本包零状态）。本包只判「合法且**非终态**」；历史性（以及「回退本身也要走合法边」）
     归 strategy T12 在落账时校验 —— 契约层判不了，硬判等于伪造一份历史副本。
  2. **`superseded` 的后继定义引用 v1 不加字段**：用 `evidence_refs` 里的 `strategy-definition://<坐标>`
     携带后继定义；`freeze_id` 是**新定义**的冻结点（与 `frozen.ComputeFreezeID` 同口径的 32 位小写 hex），
     不是旧链的。若将来要结构化的 `successor_definition_hash` 字段，是一次显式 MINOR + 设计升版，不在本单夹带。

#### 2026-12-08 V3.0 M4 契约增量（单，已授权施工）

> 来源：`tellurion-docs:docs/design/v3-0-m4-implementation-design.md` §5（字段级契约）、§6（身份与 canonical）、D-2 / D-5 / D-7；用户 2026-12-08 授权 M4（D-1~D-8 已批准）。本单只加纯形状 + `Validate` + canonical，不持状态、不写 DB、不改 M2/M3 既有 golden。

##### `CT-V3-M4-MODEL-SHAPES` ｜ 模型 / 校准 / 服务 / 评估 / 回退五形状纯形状 [P1] ✅ 2026-12-08（`v0.32.0`）

- **① 目标**：新增 `model/` 包，冻结可选模型与 challenger 的五个纯形状 + `Validate` + canonical/hash，供 strategy / orchestration / analytics / core 共用（设计 §5）。
- **② 上下文**：M3 已发 `v0.31.0`；canonical 复用 `canonical/` 既有原语（不新写第二套）；五条域标签：`tellurion.model.artifact/v1`、`tellurion.model.calibration/v1`、`tellurion.model.serving/v1`、`tellurion.model.evaluation/v1`、`tellurion.model.fallback/v1`（设计 §6）。
- **③ 要求**：① `ModelArtifactRef` 绑 `definition_hash` + `artifact_hash`（派生、不与定义身份混同），`model_family` 五值闭集、`format` 拒 `plugin`、三坐标 `scheme://`；② `CalibrationRecord` 方法三值闭集、`params` 确定性、`calibration_hash` 不含自身；③ `ServingConfig` 必填 `determinism_seed`、`fallback_policy_ref` 必须指向 `policy_id + hash`；④ `ModelEvaluation` 的 `baseline_ref` / `protocol_ref` 必填（无预注册协议不得评估），`passed` 必带扣费后增量与非空 OOS 指标、`unavailable` 不带任何数值、`inconclusive` 必带 reason、`failed` 与 `passed` 分离；⑤ `FallbackPolicy` 三个 `on_*` 均落 `baseline` / `reject` / `last_known_good:<64hex>`，空值拒（禁止静默保持当前输出）。
- **④ 约束与非目标**：不训练 / 不推理 / 不评估 / 不回退执行；不持状态、不写库、不读时钟；不扩 EvidenceBundle v1 的 7 类；不建第二套 canonical；不预造族内字段（留在 `extension`）；未知枚举 / 未知字段 / 未知族一律拒。
- **⑤ 验收**：`go build ./...`、`go vet ./...`、`gofmt -l .`（空）、`go test ./... -count=1 -p 1` 全绿；五条 golden 由本包实算后写死；四道仓内护栏（`check_api_surface` / `check_surface_freeze` / `check_contract_shape` / `check_release_matrix`）全 0；破坏验证 3 条（改字节不换 hash / 未知族类放行 / `unavailable` 带数值放行）在隔离 worktree 真做真还原。
- **⑥ 边界**：只做 `tellurion-contracts/model`；strategy 存储（T2）/ orchestration 预注册与证据（T3）/ core 基线与推理宿主（T4）/ analytics 报告（T5）各自单，本仓不改消费者 pin。
- **收口（2026-12-08，`v0.32.0`）**：`model/` 4 源文件（`model.go` / `shapes.go` / `validate.go` / `canonical.go` / `wire.go`）+ 3 测试文件落地；
  导出面 963 → 1008（+45），`api-surface.txt` **+45 行、既有行零改动**（952 → 997 行指纹）；
  五条 golden（artifact `a873ef54…`、calibration `bcfd4f32…`、serving `7f0da66c…`、evaluation `702d2fb8…`、fallback `fabc59df…`）由本包实算后写死；
  `conformance` 登记五个 wire 根（闭包带出 `OOSMetric`）+ 审计包 + 两处必填数值（`model.ServingConfig.DeterminismSeed` / `model.OOSMetric.Value`）。
  验收：`go build ./...` / `go vet ./...` / `gofmt -l .`（空）/ `go test ./... -count=1 -p 1` 全绿，四道仓内护栏全 0。
  破坏验证 3 条在**隔离 worktree** 真做真还原（改字节不换 hash 放行 / 未知族类放行 / `unavailable` 带数值放行），各 `exit=1` 后复绿。
- **实施选择（本单落笔，后续与设计冲突以本条为准直到设计升版）**：
  1. **派生身份口径**：五条 `Compute*` 均按设计 §6「排除自引用字段」实现 —— `artifact_hash` / `calibration_hash` / `serving_id` / 两个 `content_hash` 都**不进自身 canonical**，由 body 派生；`Validate` 复算比对。
  2. **族内扩展用字符串键值**：`extension` / `params` 定为 `map[string]string`（键 `[a-z0-9_]`），复杂族内参数由族代码 JSON 编码成字符串 —— 保证 canonical 确定性、不随结构体猜字节。
  3. **回退动作编码**：`on_*` 为字符串，`last_known_good` 的版本锚以 `last_known_good:<64hex>` 前缀携带（设计 §5.5 未给独立字段，本单不擅自加列）；空值拒以保证「默认基线」只有一种编码。
  4. **`passed` 收紧**：除设计要求的扣费后增量外，本单额外要求 `passed` 带非空 `oos_metrics` 与非空 `reason`（「相对简单基线有预注册 OOS」在形状层的机械表达）；`failed` 不强制 reason。

#### ✅ CONTRACTS-V3-M0-RESEARCH ｜ V3 M0-01 研究协议四对象下沉（2026-12-06，`v0.25.0`）
> 已收口：新增 `research/` 包（76 符号，导出面 630 → 706），落 `ResearchSpec` /
> `UniverseSpec` / `LabelSpec` / `ResearchProtocol` + `ProtocolRef` / `ResearchContext`
> + `Scalar` / `WFAPlan` + 冻结词表 + 严格 `Validate` / `Parse*` + 五条版本化域标签
> canonical/hash（排除 `content_hash` / `frozen_at`；数字 ≤6 位小数；时间戳 UTC 秒级 `Z`）。
> 复用 `run.PurgeEmbargoSpec` / `engine.FillTiming`，**不复制**切窗 / 锁档 /
> purge-embargo / 指标 / 证据账算法；M0 只允许 `retrospective_replay` + `research_only`
> + `pit_assertion=not_asserted`。引用分四类（对象 / 版本化外部 / 可空外部 / 来源）。
> 判据：黄金向量 + 数组排序 + 数字/时间归一 + 严格解码未知键 / 未知枚举 / 非 v1 /
> hash 缺失与漂移全绿；`build` / `vet` / `test ./...` 与四条 `tools/check_*` 全 0；
> 仓外临时模块 `go get …/research@v0.25.0` + `go run` 实测可解析。下游（data /
> analytics / orchestration / agent）并行接线，本仓**不改消费者 pin**。详见
> `CHANGELOG.md` `[v0.25.0]` 与 `docs/API.md` §5.12。

#### ✅ CONTRACTS-V2-V43-EVIDENCE-PACK ｜ V2 晋级证据的两类载荷 + 证据包三态（2026-12-01，`v0.18.0`）

> 已收口并归档：原文、判据、下游与代价见
> [`docs/archive/tasks-archive-2026-12.md`](archive/tasks-archive-2026-12.md) 同 ID 节。
> 一句话：新增 `evidence/` 包（21 符号，导出面 588 → 609），把 `shadow_comparison` /
> `oos` 两类结论证据的键与校验从 analytics 与 orch 各自的实现收口到契约层，并钉死证据包三态
> （`Pack.Validate` 拒空 items）。消费接线：orchestration（入账 + 证据包读面）、
> analytics（构造器）、core（B3）。

#### 2026-11-30 v2.0 门禁：本仓不新立单（附理由）

> 来源：`tellurion-docs:docs/design/v2-0-target-architecture.md` §4/§6/§9。v2 对本仓只写「**仅当至少两仓确需共享时**，版本化调整快照身份、验证证据或选包结果的纯形状」。

- **验证证据（5+1 verdict）**：今天只有 agent 产出、UI 复刻类型（`tellurion-agent:pkg/ai/validation/aggregate.go`、`tellurion-ui:web/src/api/explore.ts`），**未达「两仓确需共享形状」门槛**（UI 走 JSON 反代，不需要 Go 类型）。不立单。
- **快照身份**：`run.ProvenanceView`（三 hash 读面）已在仓内；数据版本是否入 `dataset_snapshot_hash` **已裁「入」**（ODR-075 D2），但这是**填空**而非形状变更（`DataVersion` 早在 `engine/provenance.go:145-178` 的六项里），施工归 core `CORE-V2-P1A-REPLAY-BITWISE`；本仓不新增字段。
- **选包结果**：仅 V2 触发时才可能需要，未触发不立。
- **纪律**：只增不破、零实现、零 DB；`X-OPENAPI-INGEST` 的作废裁决（core `docs/openapi.yaml` 唯一真相）继续有效。

#### 🔶 VR-28 ｜ V2.0 W0 契约增量（MarketBar / 特征键 / 事件 / 声明 / 边界）

> **2026-12-01 裁决**：上条「本仓不新立单」的**前提已变**。`tellurion-docs:docs/design/v2-0-implementation-design.md` §2.2 W0 施工单把 8 个形状显式派到本仓，且每个形状都有 ≥2 消费仓（`MarketBar`/事件 = core + data；`FeatureKey`/目录 = core + agent + strategy；`StrategyManifest` = core + strategy；`parameter_bounds` = core + risk；`IntentEnvelope`/`TimedValue` = core + agent）。按上条自己写的「≥2 仓确需共享」门槛，本仓**接单**；「不新立单」只对未达门槛的 5+1/选包结果继续有效。

- **背景与依据**：V-28.P1/P2/P3/P5/P6、V-18.P1、V-19.P1、V-23.P2、V-02.P2、V-29.P1/P4、V-33.P2；ADR-044 D2（一套事件词汇）、ADR-046 D1（只增三个可选规则族）、ADR-047 D2（不改 `run_spec_hash` 口径）。
- **落点**：`domain/market/marketbar.go`、`domain/market/event.go`、`domain/market/unit.go`、`domain/feature.go`、`domain/timed.go`、`domain/version.go`、`domain/intent.go`、`run/manifest.go`、`risk/parameter_bounds.go`、`engine/provenance.go`（只加可选帧）、`conformance/cases.json` + `conformance/marketbar_test.go`。
- **判据**：`TestMarketBar` / `TestNullSemantics` / `TestStandardEvent` / `TestFeatureKey` / `TestContractVersioning` / `TestTimedValue` / `TestIntentEnvelope` / `TestManifest` / `TestParameterBounds` / `TestRunSpecHashManifest` / `TestMarketBarContract`；另 `risk/snapshot_test.go` 的 `14ecab86…` 旧向量与 `engine` 历史向量必须**不改断言仍绿**（口径未变的证据）。
- **依赖与顺序**：本仓先发（core / data / agent / strategy 的 W0 条目都 import 本仓新符号）；本仓导出面 391 → 574，`docs/api-surface.txt` 已 `-update`，`docs/API.md` 机器核对区已补齐。
- **裁决与风险**：`V-12.P1`（W2）写的是 `contracts:engine/event.go`，与 `V-18.P1`（W0）的 `domain/market/event.go` 指向同一套词汇 —— 按 ADR-044 D2「只允许一套名字」取 W0 落点，`V-12.P1` 施工时**只做消费侧接线，不得另建第二套事件类型**（W2 开工前先复核本条）。`RunSpecInput.StrategyManifestHash` 采用「空值不写帧」，历史 hash 不变；若下游要求「无声明即拒绝」，那是执行侧启动校验（core `pkg/strategy`）的职责，不在契约编码里做。
- **2026-12-01 增量（`v0.22.0`）**：`parameter_bounds` 补可选 `participation_cap`（`*float64`，`(0,1]`；I-V34 流动性门的上限来源）。三态：`nil` = **未登记**（门不在适用集，不启用、不拒跑、不 503，也禁止读成「无限」）、`(0,1]` = 上限、显式 `0`/负/NaN/Inf/`>1` = 非法；**不得用 `daily_turnover_cap` 顶替**（量纲不同）。判据 `TestParticipationCap_ThreeState_AD10`；旧向量 `873523e7…` / `14ecab86…` / `63d60b0f…` 零改动。**发布顺序**：本仓打标推送 → core 升 pin（`DisallowUnknownFields` 下不得反向）→ risk 服务零代码改动。


## 二、跨仓指针（不在本仓，勿双写）

| 事项 | 去哪 |
|---|---|
| core 侧执行闸门与消费面 | `tellurion:docs/TASKS.md` |
| data 侧参考数据形状与零写者表 | `tellurion-data:docs/TASKS.md` |
| agent / strategy 侧契约腿 | 各自 `docs/TASKS.md` |
| HTTP wire 契约（OpenAPI） | `tellurion:docs/openapi.yaml`（唯一真相，2026-11-12 主任裁决 A）；agent 组以 `tellurion-agent:docs/api-schema.md` 为准；本仓不收编（`X-OPENAPI-INGEST` 已作废） |
| `contracts/risk` 的采用方迁移（risk 仓改别名引用；`Bundle`/`ParseBundle` **不进本仓**） | `tellurion-risk:docs/TASKS.md` 的 `RISK-CONTRACTS-SNAPSHOT-MIGRATION`；裁决见跨仓 ADR-040 |

## 维护本文件

- **新增单**：写全六字段；六字段里必须显式引用**冻结契约的路径与节号**（契约仓的包路径、设计文档的节号），不许写"参考相关实现"。
- **派工前先证伪前提**：读码核对工单写的前提；不符就停下回报 + 给拆法，不硬做、不扩范围。
- **跨仓引用写 `repo:path`**（如 `tellurion:docs/TASKS.md`），不做可点击相对链接。
- **顺序纪律**：同一波次内撞同一批文件的单按单号串行，一单一 commit。
