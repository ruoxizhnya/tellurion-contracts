# AGENTS — tellurion-contracts

> 本文件是**本仓**的唯一入口。判据：一个 agent 只 checkout 本仓，就能知道「怎么构建、边界在哪、依赖哪版契约、活在哪、禁止什么」，**不需要读别的仓的源码**。

## 1. 这是什么仓

跨仓唯一缝隙：**port 接口 · DTO/值对象（含 domain）· 四个引擎契约 · 哨兵错误 · abi 常量**。所有跨边界的东西只能住这里。

**状态**：S1 落代码已完成并已推（QT-05 ③-①，2026-10-22：`fees` / `domain/market` / `domain` / `engine` 四包、429 个导出符号）／2026-10-23 一天四版：`v0.1.0`（QT-07 首版）→ `v0.1.1`（把 `conformance/` 语料打进 tag）→ `v0.2.0`（429→435）→ `v0.3.0`（435→439，QT-10 三类执行错误哨兵）／`v0.4.0`（2026-10-24：QT-20 参数投递入口 `StrategyRef`/`StrategyParams` + `BacktestParams.Params`；QT-41b ④ 编译 / 资产四哨兵；439→443）／`v0.5.0`（2026-10-24：QT-22 `version_hash` canonical 六项 `StrategyVersionInput` + `DomainStrategyVersionHash`；443→447）——core / agent 已于 2026-10-24 由 **G13** 切至 `v0.4.0`（strategy 同日更早切）；`v0.5.0` 于同日由 **G4** 回写：core / agent / data / strategy 四仓 `go.mod` 实测已切，矩阵 `v0.5` 行已改「已切」／`v0.6.0`（2026-10-24：QT-40 X1a 新增 `dataprotocol/` 包 —— `UnifiedDataPoint` 七字段 + `ToJSON`/`DeduplicateKey` + 15 个 `DataType*` 常量；447→465，**`main` 与 tag 均已推远端（2026-10-25）**）／`v0.7.0`（2026-11-07：CT-03 新增 `risk/` 包 —— `Snapshot`/`SnapshotRule`/`Scope`/`RuleType` + 冻结词表 + `Hash()`/`Verify()`/`Clone()` + 4 个跨仓哨兵；**编码逐字节搬运 risk 的 `SnapshotHash`，禁换 `NewCanonical`**；465→487，tag 已推远端（2026-11-11 `git ls-remote --tags` 复核）；risk 由 core 消费，pin 随 v0.9.0 覆盖）／`v0.8.0`（2026-11-07：CT-04 新增 `run/` 包 —— `ClaimView` 七字段 / `ProvenanceView` 十五字段 / 父作业提交请求族 + `ChildIdempotencyKey` 纯函数；三份 wire 形状逐字节对拍编排仓；418→427，tag 已推远端；orchestration 已 pin `v0.9.0` 并改用 `contracts/run`（CT-04 收编，2026-11-09））／`v0.9.0`（2026-11-07：CT-05 新增 `broker/` 包 —— `Side`/`OrderType`/`OrderStatus` 三词表 + `OrderRequest`/`OrderAck`/`CancelRequest`/`OrderState`/`Fill`/`Position`/`Cash`/`Fees`/`AccountSnapshot`/`FlattenedPosition`/`SkippedPosition`/`EmergencyFlattenResult` 十二个 struct；期望字节由 broker 生产类型 `json.Marshal` 打出后逐字节抄入；427→458，tag 已推远端（2026-11-08）；core / agent 已 pin `v0.9.0`，broker 已删本地形状改引 `contracts/broker`（CT-05 收编，2026-11-09））／`v0.12.0`（2026-12-01：`broker/` 的 `OrderRequest` / `OrderState` 各加**可选** `ArrivalPrice *float64`（`omitempty` 指针三态：缺键 / `null` = 未覆盖，显式 `0` 与「未提供」可区分但 0 不是合法到达价，禁止用 0 冒充；语义对齐 core `pkg/ledger.PriceObservation`）；**纯加法**，导出面 576 不变、`docs/api-surface.txt` 只动 2 行结构体指纹、缺省时 wire 与 golden 向量零改动；解锁 `BROKER-V17-ARRIVAL-PRICE-PASSTHROUGH`，tag 打在 `main`）／`v0.13.0`（2026-12-01，**有意扩张**：`risk` 的 `parameter_bounds` 补三个**可选**熔断阈值 `max_drawdown_limit` / `daily_loss_limit` / `consecutive_loss_limit` + `MissingCircuitThresholds()`（I-V36.P2，不新增第四族，未登记 ≠ 0）；新增 `BlacklistList.Hash()` 作为名单内容 `list_version_hash` 的**唯一**规范化编码（域标签 `tellurion.risk_blacklist_list.v1`，黄金向量取自 core 现实现）；`domain.WalkForwardParams` 补 snake_case json tag（无 tag 时 `walk_forward_params` 被整段静默丢弃）；576 → 583，旧向量 `14ecab86…` / `873523e7…` 与 broker wire 13 条零改动，tag 打在 `main`）／2026-12-01 → 2026-12-06：`v0.14.0` → `v0.25.0`（`evidence/` 证据包、`shadow/` 影子口径锁、`run/` 测试窗锁、`broker` arrival-price 等，详见 `CHANGELOG.md`）／`v0.25.0`（2026-12-06：**V3 M0-01 研究协议**新增 `research/` 包 —— `ResearchSpec` / `UniverseSpec` / `LabelSpec` / `ResearchProtocol` + `ProtocolRef` / `ResearchContext` + `Scalar` / `WFAPlan` + 冻结词表 + 严格 `Parse*` + 五条版本化域标签 canonical/hash（排除 `content_hash` / `frozen_at`）；复用 `run.PurgeEmbargoSpec` / `engine.FillTiming`，不复制切窗 / 锁档 / 指标算法；M0 只允许 `retrospective_replay` + `research_only` + `pit_assertion=not_asserted`；导出面 630 → 706）／`v0.25.1`（同日 PATCH：删除 `research/validate.go` 一处未使用的内部 helper，导出面 / 基线 / wire / 黄金向量零改动；`main` 与 annotated tag 均已推远端）／`v0.26.0`（2026-12-07：**V3 M1 T1** 新增 `canonical/` 导出包 —— 把研究包私有的字节规则原语化（`Object`/`String`/`Number`/`Float`/`StringArray`/`ObjectArray`/`IntArray`/`Hash`/`SortStrings`/`SortInt64` + `ErrInvalidNumber`），`research` 的 12 个编码函数改为委托、5 条既有 golden `4a420e86…`/`641b4995…`/`1ff3d5c9…`/`9b45df22…`/`01e0767e…` **逐字节不变**；新增 `strategy/`（`StrategyDefinition`/`SignalRef`/`PolicyRef`）与 `portfolio/`（`PortfolioPolicy`/`RebalanceDecision`/`OrderLeg`/`LegReason`/`RiskRejection` + 四个词表）**纯形状**，按 ADR-053 D4 裁定**不含任何 hash 派生方法**（`definition_hash` 归 strategy、`policy_hash`/`rebalance_hash`/`portfolio_snapshot_hash` 归 core）；导出面 706 → 770，四道护栏绿，仓外 `go get @v0.26.0` 实测通过；`main` 与 annotated tag 均已推远端）／`v0.26.1`（2026-12-07，**PATCH，V3 M1 施工期形状修正**：`portfolio.RebalanceDecision` 补两列**输入身份** `dataset_snapshot_hash` / `info_set_hash`（**插入**在 `policy_hash` 之后、`as_of` 之前，其余字段名 / 类型 / 相对顺序零改动），`Validate` 加**条件耦合** —— `failure_reason == ""` 时六项身份（definition / policy / dataset / info_set / from / target）全部 64 位小写 hex；`missing_definition` 只放行 `definition_hash` 空、`missing_policy` 只放行 `policy_hash` 空，其余任何非空原因六项仍须合法（失败原因不是跳过身份校验的后门）。**为什么是 PATCH**：`v0.26.0` 的既有形状缺字段 ⇒ `missing_definition` / `missing_policy` 这类失败决策过不了自己的 `Validate`（表示不出来），落账时只能拿组合 hash 顶替数据快照身份（伪造身份）—— 是形状刚落地就撞出来的缺陷，不是能力扩张；改动为**纯加法两字段 + 校验收紧**，导出面符号数 **770 不变**、`api-surface.txt` 仅 `RebalanceDecision` 1 行指纹变更，`research` golden 与 fixtures 零改动；`decision_id` 注释同步纠正为**内容派生**口径（随机 ID 破坏可重放）；新增 `TestRebalanceFailureAllowsOnlyCorrespondingEmptyIdentity` / `TestRebalanceInputIdentityRequired` / `TestRebalanceDecisionJSONFieldOrder`，既有 `TestRebalanceFailedDecisionHasNoOrders` 期望值未改；2 条破坏验证真跑（条件耦合放开成「非空原因全跳过」⇒ 用例红；`DatasetSnapshotHash` 挪到 `AsOf` 之后 ⇒ 字段序用例红）后逐字节还原；四道护栏绿，仓外 `go get @v0.26.1` 实测通过；**下游：core 必须升 `v0.26.1` 并重算六项身份 golden，strategy 不消费该形状可留 `v0.26.0`**）／`v0.27.0`（2026-12-07：**V3 M2 T1a —— `evidence/` bundle 类目与聚合形状 + 新包 `promotion/` 8 级阶梯**（设计 `tellurion-docs:docs/design/v3-0-m2-implementation-design.md` §3.1/§3.2/§4；纯加法，导出面 **770 → 804（+34）**）。`Class` 闭集 **4 → 8 值**（新增 `batch_event_diff` / `investment_validation` / `technical_validation` / `trial_counts`，原四类字符串值一字未动）、`BundleClasses()` 固定 7 类序、`Coverage` 三值、`TrialCounts`+`Validate`、`Bundle`+`Validate`/`ComputeContentHash`/`ComputeEvidenceID`；**兼容约束**：`Pack.Validate` 仍只收原四类，bundle 专有类点名拒绝（`PackItem.Validate` 才收 8 类）；新包 `promotion/`（`Stage` 8 级 + `LadderVersion`=`promotion-ladder/v1` + `Stages`/`Valid`/`Rank`/`Next`/`Prev` + `Transition`+`Validate`/`ContentHash`），**只判形状不判准入**（门禁归 orchestration T3）。canonical 全部委托 `canonical/`（无第二套）；`evidence_id` 32 hex、`content_hash`/迁移行 64 hex，均排除自引用。`api-surface.txt` **+34 行、既有 0 改**；新增 2 个测试文件（2 条 bundle golden + 1 条迁移行 golden，期望 hex 由手工 canonical 串独立复算）；4 条破坏验证真跑（缺类检查 / coverage 互借 / run 包放宽 / `Next` 跨级）后逐字节还原；四道护栏与全量 build/vet/test 全 0；仓外 `go get @v0.27.0` 实测通过；**下游：orchestration T2/T3 按需升 `v0.27.0`，其余仓旧 pin 不受影响（旧符号签名零改动）**）／`v0.28.0`（2026-12-07：**V3 M2 T1b —— 复核声明 / 前瞻 Paper / 冠军冻结节三个纯形状包**（设计 `tellurion-docs:docs/design/v3-0-m2-implementation-design.md` §3.3/§3.4/§3.5/§4；纯加法，导出面 **804 → 848（+44）**）。新包 `review/`：`Chain`（investment/technical）+ `Role`（reviewer/approver）+ `Decision`（approved/rejected/challenged/incomplete）+ `Attestation` + `Validate`/`ComputeReviewID`，`review_id` 32 hex、字母序 canonical、`reason` 与报告坐标不进身份，**不做角色分离判定**（归 T3/T4）；新包 `forwardpaper/`：`State` 5 值 + `StopKind` 6 值 + `StopCondition`+`Validate`、`Spec`+`Validate`/`ComputeSpecHash`（声明序 + 停止条件按 kind 升序排副本）、`RunRecord`+`Validate`，**不实现日循环**（归 T7/T8）；新包 `frozen/`：`Champion`+`Validate`/`ComputeSetHash`（字母序、`review_refs` ≥ 2）+ `ComputeFreezeID`（32 hex），**不做冻结期写入与解冻审计**（归 T4）。`api-surface.txt` +44 行、既有行零改动；`conformance` 四结构体登记为 wire 根 + `StopCondition.Threshold`/`RunRecord.Filled` 登记为必填；3 条破坏验证真跑（report_ref 必填 / `max_drawdown=0` / `ComputeSetHash` 字段序）后逐字节还原；四道护栏与全量 build/vet/test 全 0；仓外 `go get @v0.28.0` 实测通过；**下游：orchestration T7 / strategy T4 按需升 pin，其余仓旧 pin 不受影响**）

## 2. 构建 / 测试（必须单仓可跑）

```bash
go build ./...
go vet ./...
go test ./...
go run ./tools/check_api_surface      # 导出面与 docs/API.md 登记区一一对应（CI 同款，CT-01 护栏）
go run ./tools/check_release_matrix   # 版本规则表 + 兼容矩阵 ↔ CHANGELOG ↔ tag（CI 同款，CT-02 护栏）
go run ./tools/check_contract_shape   # 无 *Config/*Options/*Impl 形状名、无 DB/驱动 import（CI 同款，QT-09 ⑤）
go run ./tools/check_surface_freeze   # 导出面形状 ↔ docs/api-surface.txt 逐行一致（CI 同款，QT-09 冻结）
go test ./conformance                 # 跨仓契约语料的自检腿（QT-09 ③；core/agent 侧读同一份 cases.json）
go test ./conformance -run TestWireStructsHaveJSONTags   # wire json tag 守卫（CONTRACTS-REQ-01；根清单 + 传递闭包 + 全仓审计）
go test ./conformance -run TestWireScalarFieldsDeclared   # 可缺失数值/时间字段守卫（CONTRACTS-REQ-02；登记式，清单外默认红）
```

- 前三条是 R1/R2 的判据：**单独 checkout 就能绿**；其余各条是本仓的随仓护栏（CI 同款步骤）。
- `conformance/cases.json` 是跨仓契约一致性的**唯一真相**：改用例或期望值要三仓同测，且期望值只能来自本仓实现（不许按某一侧反推）。本包刻意零导出符号，别往里加导出类型/函数。
- 导出面签名改了：先登记 `docs/API.md` §4，再 `go run ./tools/check_surface_freeze -update`；只改基线不登记，`check_api_surface` 会挡住新增符号。
- PR 正文模板（`.github/PULL_REQUEST_TEMPLATE.md`）的四段必填项由 `tools/check_pr_body` 在 `pull_request` 事件里核对，其他事件显式跳过。
- 若某一步需要别的仓的源码目录才过，那是**边界画错了**——停下来修边界，**不要**加 `replace ../xxx` 绕过。
- 本机同时改多个仓时可用 `go.work` 联调，但**它不入库**（`.gitignore` 已挡）。
- CI（`.github/workflows/ci.yml`，单 job `go`）：`gofmt` → `go build` → `go vet` → `govulncheck@latest ./...`（依赖漏洞门，X-DEP-BUMP-CONSUMERS）→ 四条 `tools/check_*` 护栏 + PR 正文核对 → `go test ./... -count=1 -coverprofile=coverage.out` + 覆盖率门（CT-COVERAGE-FLOOR）→ `go test -race ./... -count=1`（竞态门，X-CI-RACE-STATICCHECK）→ `staticcheck@v0.8.2 ./...`（`go run`，版本已钉）。
- 覆盖率门阈值 **74%**（语句加权，`go tool cover -func` 的 `total`）：来源 = 2026-11-13 本机全量实测 `79.3%` 减 5 点，先测后设、不猜数（跨仓口径见 `tellurion:docs/TASKS.md` → `X-COVERAGE-FLOOR`）。低于阈值 CI `exit 1`；**不许**用空壳测试抬覆盖。破坏验证基线：移除 `tools/check_release_matrix/main_test.go` ⇒ `69.3%` 门红，还原 ⇒ `79.3%` 绿。
- **私有化前提**：本仓一旦被设为 private，构建与全部 CI 环境必须配 `GOPRIVATE=github.com/ruoxizhnya/*` **加** git 凭证（PAT / SSH），否则 `go get` 走公共 proxy 必然拉不到（风险注见 `tellurion:docs/design/qt-decoupling/repo-inventory.md` §1.1/§5；现状 12 仓全 public）。细则与发版流程在 `README.md`「拉取前提」「发版流程」。

## 3. 边界（硬约束）

**允许**

- 被 core / agent / 各服务 `require`
- 只放**被 ≥2 个仓使用**的跨边界类型与接口

**禁止**

- 任何实现、业务规则、DB 访问
- `Config` / `Options` / `Impl` 命名（契约泄漏实现细节的形状）
- 只有单个仓使用的类型（那条属于泄漏，应留在使用方）

> **`*Config` 族的例外判据**：不按名字判、按类型在边界上的角色判——见 [`docs/adr/0002`](docs/adr/0002-config-族的边界处置.md)。
> 简版：冻结文本 / 跨语言契约里的名字保留；core-only 的搭车类型不迁或迁后回收；只有「长期留在本仓 + 名字泄漏实现细节」才改名（破坏性）。
> **新备案的例外必须写进那条 ADR**，不许在 commit message 里口头豁免。
>
> **「零实现」的判据**：值对象自带的纯函数方法（校验 / 哈希 / 公司行为 Apply）不属禁止项；四条判据（无 I/O、依赖受限、无跨调用持久状态、不替代服务）见 [`docs/adr/0004`](docs/adr/0004-值对象上的纯函数行为随类型走.md)。回测 / 撮合 / 存储 / 调度 / 服务仍一律禁止。

下面三条对所有仓都成立：

- **禁止** `replace` 指向仓外路径（单仓就不可构建了）。~~**唯一过渡例外**：`tellurion-agent` 的 `replace tellurion => ../tellurion`~~ → **例外已收回（2026-10-25，QT-07 ⑥ S3 结案）**：agent 已零 import / 零 require core，那条 replace 已从它的 `go.mod` 删除，core 侧的白名单登记同批清空。**今天没有任何豁免**，判据以 `tools/check_contract_pin.py` 的空 `LOCAL_REPLACE_WHITELIST` 为准。
- **禁止**提交 `go.work` / `go.work.sum`（本地产物；已在 `.gitignore`）。
- 新增第三方依赖前，先在第 4 节登记，再改 `go.mod`；没登记就加依赖 = 绕过评审。

## 4. 依赖的契约版本

| 依赖 | 版本 | 说明 |
|---|---|---|
| `github.com/ruoxizhnya/tellurion-kit` | **今天不 require**（2026-10-22 对 core 侧四个待迁包实测） | 原写「只用它的 decimal / errors」——实测迁移输入（`tellurion:pkg/fees`、`pkg/domain`、`pkg/domain/market`、`pkg/backtest/contracts`）**一个 kit 符号都不碰**：非标准库 import 只有 testify（测试），仓内 import 只在这四个包彼此之间。要用 kit 是一次显式 MINOR + 一条 ADR（例如把 `float64` 换成 `kit/decimal`），不是默认前提 |

第三方依赖（QT-05 迁入时登记；**新增先改这张表，再改 `go.mod`**）：

| 依赖 | 版本 | 用途 | 引入包 |
|---|---|---|---|
| `github.com/stretchr/testify` | v1.11.1 | **仅测试**断言（随 core 的 `pkg/domain` / `pkg/backtest/contracts` 测试一起迁入；`domain` 与 `engine` 均已落地） | `domain` / `engine` 的 `_test.go` |

> testify 的间接依赖随它自动进 `go.mod`（`davecgh/go-spew`、`pmezard/go-difflib`、`gopkg.in/yaml.v3`，均 `// indirect`）；`go.sum` 里另有 `gopkg.in/check.v1`（testify 的测试依赖，不进构建）。它们不是独立决策，但**一并登记**，免得下次 tidy 时以为被谁偷偷加了。
> 版本与 core 当前 `go.mod` 对齐（v1.11.1），避免迁移期同一个库在两个仓里出现两个大版本。
> `fees` / `domain/market` 的测试只用标准库，**不引 testify**。

> 跨仓依赖**只认版本号**（伪版本或 tag），不认源码路径。契约变更走 `tellurion-contracts` 的发布，不走"顺手改一下"。

## 5. 活在哪、文档在哪

- **本仓台账**：`docs/TASKS.md`（唯一）。**没有单号别开工。**
- 文档导航：`docs/README.md`；边界与依赖方向：`docs/ARCHITECTURE.md`；决策：`docs/adr/`。
- 跨仓背景（只读，不在本仓改）：`tellurion:docs/design/qt-decoupling/repo-topology-and-naming.md`、`tellurion:docs/TASKS.md`。

> 跨仓引用一律写 `repo:path` 纯文本，**不做可点击相对链接**——独立 checkout 时 `../../` 必断，R2 会永远红。

## 6. 文档真相源（改功能前先看这里）

本仓的「功能边界」由三份文件钉住，**它们是唯一真相源，不是参考读物**：

| 维度 | 文件 |
|---|---|
| 数据形状（我拥有哪些表、谁能写） | `docs/db-schema.md` |
| 接口形状（对外暴露什么、错误码、幂等） | `docs/api-schema.md` |
| 流向与顺序（数据怎么走、哪里 fail-closed） | `docs/dataflow.md` |

**本仓还有第四份**：`docs/API.md` —— 导出符号的清单（稳定性标注 + 错误语义 + 冻结面指回的 SPEC 节号）。
它与别的仓的三份不同，因为它是**机器核对**的：新增导出符号没登记，`go run ./tools/check_api_surface` 当场红（CT-01）。

**第五份是版本纪律三件套**：`README.md` 的「版本规则 / 兼容矩阵」+ `CHANGELOG.md` + `git tag`。
同样是机器核对的：发版只写 CHANGELOG 不更新矩阵（或反过来、或 tag 打在没账的版本上），`go run ./tools/check_release_matrix` 当场红（CT-02）。

**变更触发是硬约束**（完整表见 `docs/README.md` §3）：改表 → 改 `db-schema.md`；改接口 → 改 `api-schema.md`；加/改/删导出符号 → 改 `API.md` 登记区；发版 → 改兼容矩阵那一行 + `CHANGELOG.md` 那一节；改链路 → 改 `dataflow.md`；改分层 → 改 `ARCHITECTURE.md` + 一条 ADR；删档/迁移/换工具 → 一条 ODR。PR 里代码动了而对应文档没动，应被打回。
