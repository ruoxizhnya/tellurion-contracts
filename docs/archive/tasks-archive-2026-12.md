# tasks-archive-2026-12 — 已完成任务（2026-12）

> 归档规则见 [`README.md`](README.md)：完成即归档，活跃层（[`../TASKS.md`](../TASKS.md)）只留未完成项。
> 本文件按月份合并（2026-11 起的约定），**不参与**任何 CI 校验。

## 检索索引

| ID | 标题 | 收口日期 | commit | 证据 |
|---|---|---|---|---|
| `CONTRACTS-V2-V40-SLIPPAGE-DEFAULT-SINGLE-TRUTH` | 滑点默认单一化（paper 与引擎同取 0.001，随 MINOR `v0.14.0`） | 2026-12-01 | `eea84ad` + 台账 commit | 本文件同节「施工记录」 |
| `VR-29` | v0.13.0 契约缺口补丁（熔断阈值 / 名单 hash 下沉 / 切窗参数 tag） | 2026-12-01 | `9b9f687` / `ea01b65` / `ec5b37d` + 发版账 commit | 本文件同节「施工记录」 |

---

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
