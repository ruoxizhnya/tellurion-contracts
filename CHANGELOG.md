# CHANGELOG — tellurion-contracts

> 本仓的版本账本。**每个发版一节**，标题格式固定 `## [vX.Y.Z] - YYYY-MM-DD`（`tools/check_release_matrix` 按它和 README 兼容矩阵、`git tag` 三方对拍）。
> 未发版的改动记在 `## [Unreleased]` 下，发版时把那一节的内容搬进新版本节。
> 规则口径见 [`README.md`](README.md) 的「版本规则」（源头：`tellurion:docs/TASKS.md` QT-19 ③）。
> breaking 的条目必须写成「破坏性：<旧 → 新>」，光写「改了签名」不算留账。

## [Unreleased]

（暂无）

## [v0.32.0] - 2026-12-08

### 新增（纯加法，导出面 963 → 1008，+45）：`model/` 可选模型与 challenger 纯形状（V3 M4 T1）

设计真相：`tellurion-docs:docs/design/v3-0-m4-implementation-design.md` §5（字段级契约）、
§6（身份与 canonical 域标签）、§8（生命周期复用 / 评估结论）、D-2 / D-5 / D-7 与
`CT-V3-M4-MODEL-SHAPES`。本包只做**纯形状 + `Validate` + canonical/hash + 严格解码**：
不做训练、不做推理、不做评估、不做回退执行，不持状态、不读库、不读时钟。

- 五个形状：
  - `ModelArtifactRef`（`artifact_id` 32 hex / `definition_hash` 64 hex / `artifact_hash` 派生 64 hex /
    `model_family` / `code_ref` / `weights_ref` / `format` / `train_data_ref` / `trained_at` / `extension`）
    + `Validate` / `ComputeArtifactHash`；
  - `CalibrationRecord`（`calibration_id` / `artifact_hash` / `method` / `params` / `calibration_hash` 派生）
    + `Validate` / `ComputeCalibrationHash`；
  - `ServingConfig`（`serving_id` 派生 / `artifact_hash` / `calibration_id` / `fallback_policy_ref` /
    `determinism_seed`）+ `Validate` / `ComputeServingID`；
  - `ModelEvaluation`（`eval_id` / `artifact_hash` / `baseline_ref` / `protocol_ref` / `oos_metrics` /
    `net_of_cost_increment` / `verdict` / `reason` / `content_hash` 派生）+ `Validate` / `ComputeContentHash`；
  - `FallbackPolicy`（`policy_id` / 三个 `on_*` / `content_hash` 派生）+ `Validate` / `ComputeContentHash`。
- 四个词表：`Family`（5 值）/ `CalibrationMethod`（3 值）/ `Verdict`（4 值）/ 回退动作三选一
  （`baseline` / `reject` / `last_known_good:<64hex>`）；`Extension`（`map[string]string`，键 `[a-z0-9_]`）。
- 五条域标签（逐字节冻结，owner 见设计 §6）：`tellurion.model.artifact/v1`、
  `tellurion.model.calibration/v1`、`tellurion.model.serving/v1`、
  `tellurion.model.evaluation/v1`、`tellurion.model.fallback/v1`。canonical 字段序 = 声明序
  （每个对象都排除自己的派生字段）；`extension` / `params` 按键名、`oos_metrics` 按 name 排副本升序。
- `ParseModelArtifactRef` / `ParseCalibrationRecord` / `ParseServingConfig` /
  `ParseModelEvaluation` / `ParseFallbackPolicy` + `ErrUnknownField` / `ErrInvalidPayload`（`model:` 前缀）：
  `DisallowUnknownFields` + 尾部检查 + `Validate`（含派生身份复算）。
- fail-closed 判据：`format` 不得含 `plugin`；`unavailable` 不带任何数值 / OOS 指标且必须写 `reason`；
  `passed` 必带扣费后增量与非空 OOS 指标；`inconclusive` 必带 `reason`（不得折成 failed / absent）；
  `fallback_policy_ref` 必须是 `model-fallback://<32hex>/<64hex>`；`last_known_good` 必须带 64 位版本锚。
- `conformance`：五个结构体登记为 wire 根（闭包带出 `OOSMetric`），`model/` 进全仓 AST 审计清单；
  `model.ServingConfig.DeterminismSeed` / `model.OOSMetric.Value` 登记为必填数值。
- `docs/API.md`：新增 `model/` 包节（§4 登记区），`verified-by` 记本单；
  `docs/api-surface.txt` 重生成（963 → 1008 符号 / 997 行指纹）。

**不做**：训练 / 校准拟合 / 推理 / 评估 / 回退执行 / 状态机执行（归 strategy / orchestration / analytics / core）。

## [v0.31.0] - 2026-12-08

### 新增（纯加法，导出面 925 → 963，+38）：`lifecycle/` 退役生命周期纯形状（V3 M3 T11）

设计真相：`tellurion-docs:docs/design/v3-0-m3-implementation-design.md` §4.3（字段级契约）、
§5（身份与 canonical 域标签）、§6（三态与 fail-closed）、§8.3（8 态迁移边表）、§8.4（再验证触发）、
§9.3 的 T11 行与 `CT-V3-M3-LIFECYCLE-SHAPES`。本包只做**纯形状 + 边表 + `Validate` + canonical/hash +
严格解码**：不做状态机执行、不持状态、不读库、不读时钟、不自动迁移。

- `State` 八值闭集（`active` / `watch` / `reduced` / `suspended` / `revalidating` / `reactivated` /
  `retired` / `superseded`）+ `IsValid` / `IsTerminal`（后两者为终态）。
- 边表**逐条冻结** §8.3 的 18 条：主链六级 + `revalidating` 的三个出口 + `watch` / `reduced` 回在役 +
  `active` / `watch` / `reduced` / `suspended` 的人工裁决退役 / 取代。`AllowedTransitions`（升序、
  返回拷贝、无出边返回空切片）与 `IsAllowedTransition`；跳级（`suspended → active`）、跨级、同态自环、
  终态出边一律拒。
- `Transition`（12 字段）+ `Validate` / `ComputeHash`：`transition_id` 32 hex、`definition_hash` 64 hex、
  只允许 §8.3 的边、`reason` / `actor` / `approver` 非空且 `approver` 不得以 `agent:` 开头、
  `evidence_refs` ≥1 且每条 `scheme://` 可寻址并不得重复、`to` 为 `retired` / `superseded` 时
  `freeze_id` 必填（非空时 32 hex）、`rollback_to` 非空时必须是合法**非终态**、`decided_at` UTC 秒级 `Z`、
  `transition_hash` 不入自身 canonical 且必须等于复算值。域标签 `tellurion.lifecycle.transition/v1`。
- `Trigger`（8 字段）+ `Validate` / `ComputeHash`：`trigger_id` 32 hex、`definition_hash` 64 hex、
  `kind` 八类闭集（`snapshot_changed` / `label_changed` / `definition_changed` /
  `execution_semantics_changed` / `drift_detected` / `cost_capacity_invalid` / `dependency_upgraded` /
  `dormant_restart`）、`state` 三值（`fired` / `not_fired` / `unavailable`）、`source_ref` 必须
  `scheme://` 且 scheme 与之后均非空、`observed_at` UTC 秒级 `Z`、`state=unavailable` 时 `reason` 必填
  （读不到不得当 `not_fired`）。**形状上没有 `to`**：带 `to` 的报文被未知字段门拒（设计 §4.3 规则 6）。
  域标签 `tellurion.lifecycle.trigger/v1`。
- 词表类型：`TriggerKind`（8 值）+ `TriggerStatus`（3 值），各带 `IsValid`。
- `ParseTransition` / `ParseTrigger` + `ErrUnknownField` / `ErrInvalidPayload`（`lifecycle:` 前缀）：
  `DisallowUnknownFields` + 尾部检查 + `Validate`。

### 兼容性

**无破坏性变更（MINOR）**：纯新增包，既有 925 个导出符号的名字 / 签名 / 字段 / 语义零改动，
`docs/api-surface.txt` **+38 行、既有行零改动**（914 → 952 行指纹）。

### 基线 / 文档

- `docs/api-surface.txt`：`check_surface_freeze -update` 重生成（24 个库包 / 952 行指纹）。
- `docs/API.md`：新增 `lifecycle/` 包节（§4 登记区）+ `verified-by` 记本单。

### 分层声明（设计只给形状，边界写死）

1. **`rollback_to` 的历史性校验不在本包**：设计 §4.3 规则 5 的「必须是该定义历史上出现过的状态」需要读
   迁移账，归 strategy T12；本包只判「合法且非终态」。
2. **`superseded` 的后继定义引用不加字段**：v1 用 `evidence_refs` 里的 `strategy-definition://` 坐标携带，
   `freeze_id` 是**新定义**的冻结点（与 `frozen.ComputeFreezeID` 同口径的 32 位小写 hex）。
3. **当前态不物化**：`from` 是否等于该定义当前态由 strategy 从最新迁移行派生（设计 §4.3 规则 2 / §7）。

### 测试

- golden 向量：`transition_hash` / `trigger_hash` 的期望 hex 由**手写 canonical 串**经
  `sha256(tag + "\n" + 串)` 独立复算后写死（不调用被测函数生成）。
- 边表全量：8×8 = 64 个组合逐一与手抄的 18 条边对拍；另点名 15 条跳级 / 自环 / 终态出边。
- 指纹敏感性：逐字段改动都换 hash；`evidence_refs` 顺序颠倒、报文缩进 / 键序重排都不换 hash。
- 负例覆盖：身份位数与大小写、未知状态、跳级、自环、终态出边、缺 reason / actor / approver、
  agent 批准、证据为空 / 不可寻址 / 缺 scheme / scheme 之后为空 / scheme 非法 / 重复、
  退役与取代缺 `freeze_id`、`freeze_id` 位数、`rollback_to` 终态或非法、时刻带偏移或小数秒、
  `transition_hash` / `trigger_hash` 缺失或漂移、未知 kind、未知 state、`unavailable` 缺 reason、
  严格解码未知字段 / 尾随内容 / 类型错 / 非对象 / 空报文、`Trigger` 带 `to`。

## [v0.30.0] - 2026-12-08

### 新增（纯加法，导出面 899 → 925，+26）：`monitor/` 五维「实际 vs 预期」纯形状（V3 M3 T7）

设计真相：`tellurion-docs:docs/design/v3-0-m3-implementation-design.md` §4.2（字段级契约）、
§5（身份与 canonical 域标签）、§6（三态与 fail-closed）、§9.2 的 T7 行与 §12 的
`CT-V3-M3-MONITOR-SHAPES`。本包只做**纯形状 + `Validate` + canonical/hash + 严格解码**：
不算任何指标、不读库、不读时钟、不持状态、不写 DB。

- `ActualVsExpected`（9 字段）+ `Validate` / `ComputeSnapshotID` / `ComputeContentHash`：
  `definition_hash` 64 hex、`dual_run_id` 可空（非空时 32 hex）、周期 `YYYY-MM-DD` 闭区间、
  `dimensions` **恰好 5 条**且按 name 升序（缺维即拒：那是组装腿 bug，不是 `absent`）、
  `coverage` 三值（`complete` / `incomplete` / `unavailable`）、`unresolved` 形如 `维度名.指标名`
  且升序去重、两个派生字段必须等于复算值。域标签
  `tellurion.monitor.actual_expected_id/v1`（`snapshot_id` = 64 位 hash 前 32 位）与
  `tellurion.monitor.actual_expected/v1`（`content_hash` 64 位），两者同源（`body` 排除两个派生字段）。
- `Dimension` + `Validate`：`present` 必带两侧 `scheme://` 坐标 + 64 hex hash + 至少 1 条指标对；
  `absent` / `unavailable` 必写 `reason`、`metrics` 必须为空、四个坐标 / hash 必须为空
  （读不到不得用 0 顶替，也不得降级为 `absent`）。
- `MetricPair` + `Validate`：两侧都为空 / 只有一侧 ⇒ `delta` 必须为 null、`tolerance_status`
  必须 `unavailable`，且该指标必须登记进 `unresolved`；两侧都有值 ⇒ `delta` 必填且等于
  `actual - expected`（容差 `1e-9`）、`tolerance_status` ∈ `within` / `exceeded`。
- 三个词表：`Coverage`（3 值）、`DimensionStatus`（3 值）、`ToleranceStatus`（3 值，本包定义）。
  维度名沿用 `dualrun.Dimension` 五值词表（**不新增第二套**）。
- `ParseActualVsExpected` + `ErrUnknownField` / `ErrInvalidPayload`（`monitor:` 前缀）：
  `DisallowUnknownFields` + 尾部检查 + `Validate`。

### 守卫 / 基线

- `conformance`：`monitor.ActualVsExpected` / `monitor.Dimension` / `monitor.MetricPair`
  登记为 wire 根；`monitor` 进全仓 AST 审计清单；三个数值字段全是 `*float64`（缺输入不折 0），
  故 `requiredScalarFields` 无需新增条目。
- `docs/api-surface.txt`：**+26 行、既有行零改动**（888 → 914 行）。
- `docs/API.md`：新增 `monitor/` 包节（§4 登记区），`verified-by` 记本单。

### 测试

- golden 快照：期望 `snapshot_id` / `content_hash` 由**手写 canonical 串**经
  `sha256(tag + "\n" + 串)` 独立复算后写死（不调用被测函数生成）。
- 排序无关性：dimensions / metrics 反序书写仍得同一指纹；非升序书写仍被 `Validate` 拒。
- 负例覆盖：缺维 / 维度名重复或未知 / 非升序 / 坐标不可寻址 / hash 位数或大小写 /
  `present` 无指标对 / `absent` 带数值或坐标 / `metrics:null` / 单侧取值判 `within` /
  单侧带 `delta` / 两侧缺 `delta` / `delta` 不自洽 / 未知容差状态 / 超 6 位小数 /
  某维 `unavailable` 仍写 `complete` / 有未决项仍写 `complete` / `unresolved` 格式与顺序 /
  派生字段自报 / 严格解码未知字段与尾随内容。
- 空集合：`unavailable` / `absent` 维与空 `unresolved` 在 wire 上编码为 `[]`（不是 `null`）。

## [v0.29.0] - 2026-12-08

### 新增（纯加法，导出面 848 → 899，+51）：`dualrun/` 双跑纯形状（V3 M3 T1a）

设计真相：`tellurion-docs:docs/design/v3-0-m3-implementation-design.md` §4.1（字段级契约）、
§5（身份与 canonical 域标签）、§6（三态与 fail-closed）、§9.1 的 T1 行与 §12 的
`CT-V3-M3-DUALRUN-SHAPES`。本包只做**纯形状 + `Validate` + canonical/hash + 严格解码**：
不做状态机、不做调度、不做 I/O、不持状态、不写 DB。

- `Spec`（预注册 17 字段）+ `Validate` / `ComputeSpecHash`：`dual_run_id` 32 hex、
  两链定义 hash 与 `shadow_spec_hash` 64 hex、`authority_freeze_id` 32 hex（缺冻结点即拒）、
  窗口 `YYYY-MM-DD` 闭区间且 `start <= end`、`registered_at` RFC3339 UTC 秒级 `Z`、
  `spec_hash` 64 hex 且等于复算值。域标签 `tellurion.dualrun.spec/v1`，canonical 字段序 =
  声明序（不含 `spec_hash` 自身）。
- `Tolerance` + `ToleranceItem`（`ToleranceVersion = "v1"`）+ `Validate` / `ComputeContentHash`：
  五维（`returns` / `exposure` / `fills` / `risk` / `stability`）**每维至少一条**，缺维即拒；
  `abs` / `rel` 均 ≥ 0 且不能同时为 0、`min_samples >= 1`、同一 `(dimension, metric)` 不重复；
  `items` 按 `(dimension, metric)` 升序排**副本**。域标签 `tellurion.dualrun.tolerance/v1`。
- `DailyRecord` + `ChainDay` + `DiffConclusion` + `Validate` / `ComputeHash`：链状态三值
  （`ok` / `failed` / `unavailable`）、结论四值（`consistent` / `inconsistent_attributed` /
  `inconclusive` / `unavailable`）、归因四类（`cost` / `timing` / `constraint` /
  `approximation`）。机械耦合：**任一链 `status != ok` ⇒ 结论必须是 `unavailable`**；
  `consistent` 不得带 `exceed_items` / `attributed_to`；`inconsistent_attributed` 必带归因；
  `inconclusive` / `unavailable` 必写 `reason` 且不得带归因。`equity` 是 `*float64`：
  `null` = 读不到（非 `ok` 链必须为 null，**不折 0**）。域标签 `tellurion.dualrun.daily/v1`。
- `AuthoritySwitch`（13 字段）+ `Validate` / `ComputeSwitchHash`：两定义 hash 64 hex 且不相等、
  `from_freeze_id` / `dual_run_id` / `candidate_evidence_id` 32 hex、`diff_ref` 含 `://`、
  `diff_hash` 64 hex、`approver` 非空且不得以 `agent:` 开头（agent 不得批准）、`decided_at`
  UTC 秒级 `Z`、`rollback_to == from_freeze_id`、`reason` 非空、`switch_hash` 复算一致。
  域标签 `tellurion.dualrun.authority_switch/v1`。**不判准入**（候选阶段 / 双跑结论 /
  未决项归 orchestration T2）；append-only 由存储侧保证。

### 守卫 / 基线

- `conformance`：`dualrun.Spec` / `dualrun.Tolerance` / `dualrun.DailyRecord` /
  `dualrun.AuthoritySwitch` 登记为 wire 根（闭包带出 `ToleranceItem` / `ChainDay` /
  `DiffConclusion` / `ExceedItem`）；`ToleranceItem`（`AbsTolerance` / `RelTolerance` /
  `MinSamples`）、`ChainDay.FillCount`、`ExceedItem`（`Actual` / `Expected` / `Delta`）
  登记为必填数值字段（`equity` 已用 `*float64` 表达缺失）；`dualrun` 进全仓 AST 审计清单。
- `docs/api-surface.txt`：**+51 行、既有行零改动**（837 → 888 行）。
- `docs/API.md`：新增 `dualrun/` 包节（§4 登记区），`verified-by` 记本单。

### 测试

- 四条 golden（Spec / Tolerance / DailyRecord / AuthoritySwitch）：期望 hex 由**手写
  canonical 串**经 `sha256(tag + "\n" + 串)` 独立复算后写死（不调用被测函数生成）。
- 负例覆盖：未知枚举 / 未知 JSON 字段 / 尾部多余内容 / 非对象报文 / 缺必填 /
  `agent:` 批准人 / `rollback_to != from_freeze_id` / 容差缺维 / `abs=rel=0` /
  `(dimension, metric)` 重复 / `inconsistent_attributed` 无归因 / `inconclusive` 无原因 /
  `consistent` 带超差条目 / 链 `failed` 仍判一致 / hash 改内容不换。
- 确定性：同一输入两次编码逐字相等；容差条目与 `attributed_to` / `decision_ids` 书写顺序
  不同但指纹相同（排序副本），且不改调用方切片。

## [v0.28.0] - 2026-12-07

> **状态：已发版**。`main` 与 annotated tag `v0.28.0` 已推送；下游可
> `go get github.com/ruoxizhnya/tellurion-contracts@v0.28.0`
> （只需其中一个包的按子包分别取）。

MINOR 变更（**纯加法**，无破坏性变更）：**V3 M2 T1b —— 复核声明（`review/`）、前瞻 Paper
（`forwardpaper/`）、冠军冻结节（`frozen/`）三个纯形状包**。设计真相：
`tellurion-docs:docs/design/v3-0-m2-implementation-design.md` §3.3 / §3.4 / §3.5 / §4。

### 新增（纯加法，导出面 804 → 848，+44）

**`review/`（18 个导出符号）**：`Chain`（`investment` / `technical`）+ `Role`
（`reviewer` / `approver`）+ `Decision`（`approved` / `rejected` / `challenged` /
`incomplete`）三个词表与各自 `Valid()`；`Attestation`（12 字段）+ `Validate` /
`ComputeReviewID`；包级 `ComputeReviewID`。

- `review_id` = **32 位小写 hex**，域标签 `tellurion.review.attestation_id/v1`，
  canonical 字段序**字母序** `chain, decision, decided_at, definition_hash,
  evidence_id, reviewer, role`；`reason` / `report_*` / `challenge_refs` **不进身份**。
- `Validate` 的耦合：`approved` / `rejected` 必须带 `report_ref`（含 `://`）+ `report_hash`
  （64 hex）；`challenged` 必须带 ≥1 个挑战坐标（`://`、去重升序）且**不得**被其他决策夹带；
  `reason` 仅 `approved` 可空；`decided_at` 必须 RFC3339 UTC 秒级 `Z`。
- **不做角色分离判定**（三者不得同人）——那是 T3 / T4 的准入职责。

**`forwardpaper/`（22 个导出符号）**：`State` 5 值 + `StopKind` 6 值 + `StopCondition`
+ `Validate`、`Spec`（15 字段）+ `Validate` / `ComputeSpecHash`、`RunRecord` + `Validate`。

- `spec_hash` = 64 位小写 hex，域标签 `tellurion.forwardpaper.spec/v1`，canonical
  字段序 = 结构体声明序（不含 `spec_hash` 自身），`stop_conditions` 按 `kind`
  **升序排副本**（集合语义：书写顺序不改变指纹，且不改调用方切片）。
- 阈值量纲：`max_drawdown` / `tracking_error` / `cost_drift` ∈ (0,1]；
  `data_gap_days` / `max_calendar_days` ≥ 1 且整数（`math.Trunc == v`）；
  `manual` 必须为 0。NaN / Inf 一律拒。
- `start_date <= end_date`（`YYYY-MM-DD`）；`registered_at` RFC3339 UTC 秒级 `Z`；
  9 项身份与引用非空；`definition_hash` 64 hex。
- `RunRecord.Validate`：`state` 五值、`trading_day` 为 `YYYY-MM-DD`、`paper_id` 非空、
  `filled >= 0`；`stopped` / `completed` / `aborted` 必须带 `error_code` 或
  `error_message`（停止条件触发允许 `error_code="stop_condition"`）。
- **不实现日循环 / 幂等 / 回退**（归 orchestration T7 / core T8）。

**`frozen/`（4 个导出符号）**：`Champion`（11 字段）+ `Validate` / `ComputeSetHash`、
`ComputeFreezeID`。

- `set_hash` = 64 位小写 hex，域标签 `tellurion.champion.frozen_set/v1`，canonical
  **字母序** `approved_at, approved_by, artifact_hash, definition_hash, evidence_hash,
  evidence_id, protocol_ref, review_refs, version_hash`（不含 `set_hash` 自身）；
  `review_refs` 排副本。
- `freeze_id` = 32 位小写 hex，域标签 `tellurion.champion.freeze_id/v1`，字段序
  `approved_at, approved_by, set_hash`。
- `review_refs` **≥ 2**、每项 `scheme://`、去重升序（投资 + 技术两份复核）；
  `definition_hash` / `artifact_hash` / `version_hash` / `evidence_hash` 64 hex、
  `evidence_id` 32 hex；`approved_at` RFC3339 UTC 秒级 `Z`。
- **不做冻结期写入拒绝与解冻审计**（归 strategy T4）。

### 守卫 / 基线

- `conformance`：三包结构体登记为 wire 根（`review.Attestation` /
  `forwardpaper.Spec` / `forwardpaper.RunRecord` / `frozen.Champion`），
  `forwardpaper.StopCondition.Threshold` 与 `forwardpaper.RunRecord.Filled` 登记为
  必填数值字段（`manual` 的 0 / 当日零成交是合法取值）；三个包进全仓 AST 审计清单。
- `docs/api-surface.txt`：**+44 行、既有行零改动**（793 → 837 行）。

### 测试

- `review/attestation_test.go`：2 条 golden（手写 canonical 串复算，期望 hex 写死）；
  非法链 / 角色 / 决策各两条；`approved` 缺 `report_ref` / `report_hash` / 裸坐标；
  `rejected` 空理由；`challenged` 空 refs / 裸坐标 / 未升序 / 重复；`approved` 夹带挑战坐标；
  `incomplete` 空理由与「可空报告」正例；身份与时刻口径 8 条；`review_id` 自报不一致。
- `forwardpaper/spec_test.go`：spec golden（停止条件书写顺序与编码顺序相反，证明集合语义）；
  排序不改原切片；六类阈值边界 17 条；spec 形状 15 条（含日期窗口反向、`spec_hash` 不匹配）；
  `RunRecord` 正例 4 条 + 反例 8 条。
- `frozen/champion_test.go`：`set_hash` + `freeze_id` golden；排序不改原切片；
  `review_refs < 2` / 裸坐标 / 未升序 / 重复；身份与时刻口径；`set_hash` / `freeze_id` 不匹配。

### 破坏验证（3 条，改坏 → 指定用例红 → 逐字节还原 → 复绿）

1. `review.Validate` 去掉 `approved` / `rejected` 的 `report_ref` 必填 ⇒
   `TestAttestationValidateRejectsMissingReport/approved_缺report_ref` 红；
2. `StopCondition.Validate` 放开 `max_drawdown` 的 `threshold > 0` 下限 ⇒
   `TestStopConditionValidateThresholds/max_drawdown_零` 红；
3. `ComputeSetHash` 把 `definition_hash` 与 `evidence_hash` 换位 ⇒
   `TestChampionGolden` 红（手工 canonical 串与复算值不符）。

### 验收

`go build ./...` / `go vet ./...` / `go test ./... -count=1 -p 1` 全 0；`gofmt -l .` 无输出；
四道 `tools/check_*` 全绿；仓外 `go get @v0.28.0` 实测成功。

### 下游

纯加法、旧符号签名零改动：orchestration T7 / strategy T4 按需升 pin；其余仓旧 pin 不受影响。

## [v0.27.0] - 2026-12-07

> **状态：已发版**。`main` 与 annotated tag `v0.27.0` 已推送；下游可
> `go get github.com/ruoxizhnya/tellurion-contracts@v0.27.0`
> （只需 `evidence/` 或 `promotion/` 的可按子包分别取）。

MINOR 变更（**纯加法 + 一处兼容护栏**，无破坏性变更）：**V3 M2 T1a —— bundle 类目与聚合形状
（`evidence/`）+ 8 级晋级阶梯（新包 `promotion/`）**。设计真相：
`tellurion-docs:docs/design/v3-0-m2-implementation-design.md` §3.1 / §3.2 / §4 / §5。

### 新增（纯加法，导出面 770 → 804，+34）

**`evidence/`：策略级证据聚合读模型（`EvidenceBundle`）**

- `Class` 闭集 **4 值 → 8 值**（只加不改，原四类的字符串值一字未动）：新增
  `ClassBatchEventDiff`（`"batch_event_diff"`）/ `ClassInvestmentValidation`
  （`"investment_validation"`）/ `ClassTechnicalValidation`（`"technical_validation"`）/
  `ClassTrialCounts`（`"trial_counts"`）。`Class.Valid()` 收 8 值。
- `BundleClasses() []Class`：bundle 类目的**固定顺序拷贝（7 类）** ——
  `strategy_identity, shadow_comparison, oos_conclusion, batch_event_diff,
  investment_validation, technical_validation, trial_counts`（`v1_elements` **不**在其内）。
- `Coverage` 三值（`complete` / `incomplete` / `unavailable`）+ `Valid()`。
- `TrialCounts`（`source_ref` / `attempts` / `failed` / `inconclusive` /
  `environment_failed` / `uncovered` / `amendments`）+ `Validate()`：来源非空、各项 `>= 0`、
  **其余各项之和 `<= attempts`**。
- `Bundle`（9 字段）+ `Validate()` + `ComputeContentHash()`、`ComputeEvidenceID()`。

**`promotion/`（新包，8 符号组共 18 个导出符号）**：`Stage` 8 级闭集 +
`LadderVersion`（`"promotion-ladder/v1"`）+ `Stages()`（固定序拷贝）/ `Valid` / `Rank`
（非法 -1）/ `Next` / `Prev`（**只相邻一步**）+ `Transition` + `Validate` / `ContentHash`。

### 兼容约束（**run 包语义不得放宽**）

`Pack` 仍是 **run 级**读面，**只收原四类**：`Pack.Validate` 收到 bundle 专有类
（`batch_event_diff` / `investment_validation` / `technical_validation` / `trial_counts`）
**点名拒绝**。`PackItem.Validate` 收 8 类（词表层次），但「哪一层收哪些类」由
`Pack.Validate` 与 `Bundle.Validate` 分别判定 —— 词表合法 ≠ 这一层收它。
破坏验证：放开这条 → `TestPackRejectsBundleOnlyClasses` 红。

### bundle 的机械判据（逐条 fail-closed）

1. **7 类必齐且不重复**：空 `items` / 缺类 / 重复类各自报错并**点名**类目；
   `v1_elements` 与 8 值之外的类一律拒。
2. **`coverage` 是 items 的函数**（防「状态互借」）：任一 `unavailable` ⇒ `unavailable`；
   否则任一 `absent` ⇒ `incomplete`；否则 `complete`。不一致即报错
   （有 unavailable 却写 complete、有 absent 却写 complete、全 present 却写 incomplete 均红）。
3. **`evidence_id` 内容派生**：`ComputeEvidenceID(definition_hash, protocol_ref)`，
   域标签 `tellurion.evidence.bundle_id/v1` + canonical
   `{"definition_hash","protocol_ref"}`，返回 **32 位小写 hex**（sha256 前 32 字符）。
   `Bundle.Validate` 要求字段值等于复算值。
4. **`content_hash` 内容派生**：域标签 `tellurion.evidence.bundle_content/v1`，canonical
   字段序 `definition_hash, protocol_ref, counts, items`；`items` 按**类名升序**，
   每条字段序 `class,status,ref,hash,reason`（空值写 `""`）；**排除** `evidence_id` /
   `content_hash` 自身（避免自引用）。返回 64 位小写 hex。
   > 口径注记：本节的字段序（`counts` 在 `items` 前）按 T1a 施工单逐字执行；
   > 设计稿 §3.1 规则 4 的列举顺序写作 `items` 在前。**下游必须调用
   > `Bundle.ComputeContentHash()`**（唯一实现），不得按文档自行拼字节 ——
   > 两处文字已在 `docs/API.md` §4 按实现口径对齐，待 T0 文档回合消歧。
5. **`unresolved`** 每项非空、去重且升序（`Validate` 只判「无重复且升序」，不改值）。

### `promotion` 只判形状、不判准入

`Transition.Validate` 判：`definition_hash` 64 hex、`from`/`to` 合法且 **`from != to`**、
`actor`/`reason` 非空、`evidence_id` 32 hex、`evidence_hash` 64 hex、`evidence_refs`
非空 + 每项 `scheme://` + **去重升序**、`decided_at` 可被 `time.Parse(time.RFC3339)`
解析且 **UTC、秒级、`Z` 结尾**。**不**判「这一级需要哪些证据」（门禁归 orchestration T3）。
`ContentHash` 域标签 `tellurion.promotion.transition/v1`，canonical 字段序 =
结构体声明序（`evidence_refs` → `decided_at`），64 hex。

### 测试与破坏验证

- 新增 `evidence/bundle_test.go`：`BundleClasses` 顺序与拷贝、7 类齐全通过、
  缺类/重复/空 items 各自红并点名、`v1_elements`/未知类拒、`Pack` 兼容护栏、
  coverage 三种不一致各自红、`TrialCounts` 边界、身份字段逐条红、
  **两条 golden**（全 present / 含 absent：测试里写死手工 canonical 串 + 期望 hex，
  先用 `canonical.Hash` 独立复算再要求被测函数相等）+ `evidence_id` golden。
- 新增 `promotion/promotion_test.go`：阶梯顺序/拷贝、`Rank`/`Valid`/`Next`/`Prev`
  （含往返恒等）、未知阶段拒、迁移行 16 条红用例逐条点名、迁移行 golden。
- 破坏验证 4 条（改坏 → 指定用例红 → 逐字节还原 → 复绿，SHA256 前后一致）：
  1. `Bundle.Validate` 去掉缺类检查 ⇒ `TestBundleValidateMissingClass` 红；
  2. coverage 计算把 `unavailable` 当 `incomplete` ⇒
     `TestBundleCoverageMustMatchItems/unavailable_but_complete` 红；
  3. `Pack.Validate` 放开 bundle 专有类 ⇒ `TestPackRejectsBundleOnlyClasses` 红；
  4. `promotion.Next` 跨两级 ⇒ `TestNextPrevAreAdjacent` 红。
- `conformance`：`evidence.Bundle` / `promotion.Transition` 登记为 wire 根（json tag 守卫），
  `promotion/` 进全仓审计清单，`evidence.TrialCounts` 六项计数登记为**必填**并写明理由。

### 下游

- orchestration（T2 读面 / T3 账本）可 `go get …@v0.27.0`；**只需 `evidence/` / `promotion/`
  的仓不消费新符号时无须立即升 pin**（纯加法，旧符号签名零改动）。
- `api-surface.txt` **+34 行、既有 0 改**；`go build/vet/test ./...` 与四条 `tools/check_*` 全 0。

## [v0.26.1] - 2026-12-07

> **状态：已发版**。`main` 与 annotated tag `v0.26.1` 已推送；下游可
> `go get github.com/ruoxizhnya/tellurion-contracts/portfolio@v0.26.1`（`strategy` / `canonical` 未改动，`v0.26.0` 的 pin 仍可用）。

PATCH 变更（**纯加法 + `Validate` 收紧，无破坏性变更**）：**V3 M1 施工期修正 ——
`portfolio.RebalanceDecision` 补两列输入身份 + `Validate` 条件耦合**。

**为什么是 PATCH**：既有形状「缺字段」导致失败决策无法表示、身份只能伪造 ——
这是形状刚落地就暴露的实现缺陷（core T4 实测），不是语义扩张。改动为**纯加法
两字段 + 校验收紧**，既有字段名 / 类型 / 相对顺序零改动，导出符号数不变，
`research` 的 golden 与 fixtures 零改动。**新增两字段的 canonical 序是插入**
（`policy_hash` → `dataset_snapshot_hash` → `info_set_hash` → `as_of`）。

触发事实（两条，均为实测而非推测）：

1. **缺输入身份**：形状不带 `dataset_snapshot_hash` / `info_set_hash`，而 core 落决策账本
   （`quant.decision_ledger`）要求这两列必填。实现方只能拿 `from_portfolio_hash` /
   `target_portfolio_hash` 顶替 —— 把「哪份数据」写成「哪个组合」，属**伪造身份**。
2. **失败决策表示不出来**：`Validate` 原本要求 `definition_hash` / `policy_hash` 恒为 hex64，
   但 `failure_reason = missing_definition` / `missing_policy` 恰恰是「没有它」的情形
   ⇒ 该决策过不了自己的形状校验。

### 新增（纯加法）

- `RebalanceDecision.DatasetSnapshotHash`（JSON `dataset_snapshot_hash`）：**输入数据快照身份**
  （64 位小写 hex），**插入**在 `PolicyHash` 之后、`AsOf` 之前。
- `RebalanceDecision.InfoSetHash`（JSON `info_set_hash`）：**信息集身份**（64 位小写 hex），
  紧随 `dataset_snapshot_hash`。
- 注释写清：这两项是**输入身份**，与组合身份（`from_portfolio_hash` / `target_portfolio_hash`）
  是不同东西，禁止互相顶替。
- 新测试：`TestRebalanceFailureAllowsOnlyCorrespondingEmptyIdentity`（条件耦合正反例）、
  `TestRebalanceInputIdentityRequired`（成功决策缺任一输入身份即拒）、
  `TestRebalanceDecisionJSONFieldOrder`（`json.Marshal` 字段序 = 声明序，
  断言 `policy_hash` < `dataset_snapshot_hash` < `info_set_hash` < `as_of`）。

### 变更（`Validate` 收紧）

- **条件耦合**（设计 §2.3）：
  - `failure_reason == ""` ⇒ 六项身份（`definition_hash` / `policy_hash` /
    `dataset_snapshot_hash` / `info_set_hash` / `from_portfolio_hash` /
    `target_portfolio_hash`）**全部** 64 位小写 hex；
  - `failure_reason == "missing_definition"` ⇒ 只放行 `definition_hash` 为空，其余五项仍须合法；
  - `failure_reason == "missing_policy"` ⇒ 只放行 `policy_hash` 为空，其余五项仍须合法；
  - **其余任何非空 `failure_reason`** ⇒ 六项身份仍须合法（失败原因不是跳过身份校验的后门）。
  - 报错点名「哪个字段 + 哪条规则」。
- `failure_reason` 词表校验上移到身份校验之前（未知原因不再先去报身份错），语义不变。
- `decision_id` 的注释口径纠正为**内容派生**（`canonical.Hash("tellurion.portfolio.decision_id/v1",
  {run_id, definition_hash, policy_hash, as_of, from_portfolio_hash, target_portfolio_hash})`
  前 32 字符），**不用随机数** —— 随机 ID 会让同一次决策在重放时换身份，幂等随之失效。
  本次只改注释：`decision_id` 的生成点归 core。

### 明确不做

- 不给形状加任何 `Hash()` / `ContentHash()` 派生方法（ADR-053 D4，`TestShapeHasNoHashMethod` 仍绿）。
- 不改既有字段名 / 类型 / 相对顺序（两列是**插入**，不是重排）。
- 不改 `research` 的既有 golden 与 fixtures；不引入依赖；无 `replace` / `go.work` / 伪版本。
- 不在本仓写 `decision_id` 生成算法（归 core）。

### 验证

- `go build ./... && go vet ./... && gofmt -l .`（空）；`go test ./... -count=1 -p 1` 全绿
  （含既有 `TestRebalanceFailedDecisionHasNoOrders` 等**期望值未改** —— 本次规则未改变它们的合法/非法判定）。
- 四道护栏绿：`check_api_surface`（770/770）、`check_release_matrix`、`check_contract_shape`、
  `check_surface_freeze`（759 行指纹，仅 `RebalanceDecision` 1 行变更）。
- 2 条破坏验证真跑（改坏 → 红 → 逐字节还原 → SHA256 与 `git hash-object` 一致 → 复绿）：
  ①`failure_reason != ""` 时六项全部跳过校验 ⇒ `TestRebalanceFailureAllowsOnlyCorrespondingEmptyIdentity` 红；
  ②`DatasetSnapshotHash` 挪到 `AsOf` 之后 ⇒ `TestRebalanceDecisionJSONFieldOrder` 红。
- 仓外 `go get github.com/ruoxizhnya/tellurion-contracts@v0.26.1` 实测通过。
- 下游需同步：**core** 现 pin `v0.26.0` 且消费该形状 ⇒ 必须升 `v0.26.1` 并重算
  `TestRebalanceGolden` / `TestRebalanceLedgerCarriesInputIdentity` 的六项身份 golden；
  **strategy** 现 pin `v0.26.0` 但不消费 `portfolio` 形状 ⇒ 无需跟随，可留在 `v0.26.0`
  （模块级 `go get` 会在下次 bump 时自然带上）。

## [v0.26.0] - 2026-12-07

> **状态：已发版**。`main` 与 annotated tag `v0.26.0` 已推送；下游可
> `go get github.com/ruoxizhnya/tellurion-contracts/canonical@v0.26.0`（`strategy` / `portfolio` 同理）。

MINOR 变更（纯加法，**无破坏性变更**）：**V3 M1 T1 —— canonical 字节规则原语化 +
`strategy/` / `portfolio/` 纯形状**。

触发事实：`definition_hash`（strategy）、`policy_hash` / `rebalance_hash` /
`portfolio_snapshot_hash`（core）都要用同一套 canonical 字节规则，而编码器此前
住在 `research/canonical.go` 里、**全部未导出**：三个 owner 各手写一份 = 三份
「看着都合理」的 hash。ADR-053 D4「`definition_hash` 编码归 strategy」按字面执行：
契约层只出**字节原语 + 纯形状**，算法与字段集合归 owner。

### 新增

- 新包 `canonical`（12 个导出符号）：`Object` / `String` / `Number` / `Float` /
  `StringArray` / `ObjectArray` / `IntArray` / `Hash` / `SortStrings` / `SortInt64` /
  `Field` / `ErrInvalidNumber`。口径：`lower_hex(sha256(domain_tag + "\n" + canonical_bytes))`；
  浮点最多 6 位小数、**超出报错不四舍五入**、`-0` → `0`、禁科学计数法 / `+` 前缀；
  字符串标准 JSON 转义且 `SetEscapeHTML(false)`；**不定义任何域标签**。
- 新包 `strategy`（6 个导出符号）：`StrategyDefinition`（13 字段）+ `Validate` /
  `ValidateSealed`，`SignalRef`，`PolicyRef` + `Validate`。
- 新包 `portfolio`（46 个导出符号）：`PortfolioPolicy`（16 字段）+ `Validate`，
  `RebalanceDecision`（15 字段）+ `Validate`，`OrderLeg` / `LegReason` /
  `RiskRejection`，六族枚举（`WeightRule` / `ScoreTransform` / `FallbackMode` /
  `LegSide` / `LegReasonCode` / `FailureReason`），每个枚举都有
  `Valid()` 与逐字冻结的常量值。
- 导出面 **706 → 770**（+64）；`api-surface.txt` **+64 行**，既有行零改动。

### 变更

- `research/canonical.go` / `research/scalar.go`：`canonObject` / `canonString` /
  `canonFloat` / `canonInt` / `canonStrings` / `canonInts` / `canonObjectArray` /
  `hashCanonical` / `sortStringsCopy` / `sortInt64Copy` / `canonicalNumber` /
  `normalizeDecimalText` 全部改为**薄封装委托** `canonical`（不再有第二份字节规则）。
  错误语义不变：仍可 `errors.Is(err, research.ErrInvalidSpec)`（`canonical.ErrInvalidNumber`
  被包进 `ErrInvalidSpec`），报错文本保留字段名与「不四舍五入」等关键信息。
  `normalizeDecimalText` 只保留**输入文本形态**纪律（`+` / 科学计数法 / `-0` /
  非数字字符），数值归一委托 `canonical.Float`。

### 明确不做（ADR-053 D4）

- 三个新形状**没有**任何 `ContentHash()` / `DefinitionHash()` / `Hash()` 派生方法
  （`TestShapeHasNoHashMethod` 反射钉住）：`definition_hash` 归 strategy，
  `policy_hash` / `rebalance_hash` / `portfolio_snapshot_hash` 归 core。
- 本仓**不新增**任何域标签；`portfolio/` **不排序**（`Validate` 只断言已按
  symbol / leg_index 升序，排序责任在 core）。

### 验证

- `research` 的 5 条 golden（`research_spec` / `universe_spec` / `label_spec` /
  `research_protocol` / `protocol_ref`）**改前改后逐字节相同**：
  `4a420e86…` / `641b4995…` / `1ff3d5c9…` / `9b45df22…` / `01e0767e…`。
- 4 条破坏验证真跑（改坏 → 红 → 逐字节还原 → SHA256 一致 → 复绿）：
  `canonical.Object` 多一个空格、`SpecRef.canonical()` 交换字段序、
  `canonical.Number` 改四舍五入、给 `StrategyDefinition` 加 `*Hash()` 方法。

## [v0.25.1] - 2026-12-06

> **状态：已发版**。`main` 与 annotated tag `v0.25.1` 已推送到 origin。

PATCH 变更（**无行为、无导出面、无 wire 变化**）：删除 `research/validate.go` 里
一处未被调用的内部 helper（`staticcheck` U1000）。导出面仍为 **706**、
`docs/api-surface.txt` 基线零改动、`research` 黄金向量与 broker wire 向量零改动。

## [v0.25.0] - 2026-12-06

> **状态：已发版**。`main` 与 annotated tag `v0.25.0` 已推送到 origin；下游可
> `go get github.com/ruoxizhnya/tellurion-contracts/research@v0.25.0`。

MINOR 变更（纯加法，**无破坏性变更**）：**V3 M0-01 研究协议下沉到新 `research/` 包**。
触发事实：研究协议的四个对象至少被 orchestration（协议主账 / replay）、data
（UniverseSpec owner）、analytics（LabelSpec owner）、agent（ResearchContext 写进
experiment params）共享；任何一仓私有一份就是两套 canonical/hash，同一条协议在两个仓
会算出两个 hex —— 冻结与复判同时失去意义。

**本版只收形状 / 词表 / 严格校验 / canonical 与 hash**：不建存储、不做 refs 解析、
不切窗、不锁档、不算 purge/embargo、不复制 core 指标、不做 trial attempt 计数、不建
第二证据账。`purge_embargo` 复用 `run.PurgeEmbargoSpec` 的形状与语义，
`base_run_spec.fill_timing` 与 `LabelSpec.signal_time` / `execution_time` 复用
`engine.FillTiming`；WFA 计划是协议自有的四项正整数 `WFAPlan`（不是
`domain.WalkForwardParams` 的 `*int` 请求形态）。M0 只允许
`registration_mode=retrospective_replay` + `evidence_eligibility=research_only`，
Universe 只允许 `pit_assertion=not_asserted`。

### 新增

- 新包 `research`（76 个导出符号，导出面 **630 → 706**；`api-surface.txt` +76 行）：
  - `ResearchSpec`（20 字段）+ `Validate` / `CanonicalBytes` / `Hash`；
  - `UniverseSpec` + `UniverseMember`（逐票原因 / 来源 / 上市退市窗口）+ 同名三方法；
  - `LabelSpec`（评估标签口径；`rule_strategy_evaluation` + `train_test_fold`）
    + 同名三方法；
  - `ResearchProtocol`（24 字段；三个 SpecRef + snapshot_ref + base_run_spec +
    `WFAPlan` + purge_embargo + 参数空间 / 预算 / 主次指标 / seeds / stopping rules）
    + 同名三方法；
  - `BaseRunSpec` / `TrialBudget` / `SnapshotRef` / `SpecRef`；
  - `Scalar`（字符串 / 十进制数字 / 布尔标量）+ `Kind` / `Text` / `Valid` /
    `MarshalJSON` / `UnmarshalJSON` + `NewStringScalar` / `NewNumberScalar` /
    `NewBoolScalar` + `MaxDecimalPlaces`；
  - `ProtocolRef`（协议坐标；自身身份 `Hash` 用 `DomainProtocolRefHash`）与
    `ResearchContext`（agent experiment params 坐标）；
  - 冻结词表：`VersionV1` / `RegistrationMode` / `EvidenceEligibility` /
    `MembershipRule` / `PITAssertion` / `LabelType` / `LabelWindow` / `MetricName`
    / `CountingRuleAttempts` 及其取值；
  - 严格解码 `ParseResearchSpec` / `ParseUniverseSpec` / `ParseLabelSpec` /
    `ParseResearchProtocol` / `ParseProtocolRef` / `ParseResearchContext`
    （`DisallowUnknownFields` + 尾部内容检查 + `Validate`）；
  - 6 个哨兵：`ErrInvalidSpec` / `ErrInvalidVersion` / `ErrInvalidEnum` /
    `ErrHashMissing` / `ErrHashMismatch` / `ErrUnknownField`。

### canonical / hash（frozen）

```text
content_hash = lower_hex(sha256(domain_tag + "\n" + canonical_bytes))
```

五条域标签：`tellurion.research.research_spec/v1`、
`…universe_spec/v1`、`…label_spec/v1`、`…research_protocol/v1`、
`…protocol_ref/v1`。canonical 是固定字段序、无空白 JSON；**排除** `content_hash`
自身与 `frozen_at`；数字只允许十进制定点、**最多 6 位小数**（超出即拒、不四舍五入），
去尾 0 / 前导 0，禁 `+` / `-0` / 科学计数法（`0.00030` 与 `0.0003` 归一）；日期
`YYYY-MM-DD`、时间戳 RFC3339 UTC **秒级 `Z`**；可空字段统一写 `null`。数组排序逐字段：
`counter_hypotheses` / `forbidden_scope` / `symbols` / `members`（按 symbol）/
`primary_metrics` / `secondary_metrics` / `random_seeds` / `strategy_params` 与
`parameter_space` 键升序；`asset_scope` / `stopping_rules` 保持声明顺序。
黄金向量（canonical bytes + hash）钉在 `research/golden_test.go`：`4a420e86…` /
`641b4995…` / `1ff3d5c9…` / `9b45df22…` / `01e0767e…`。

### 引用分型

- 对象引用 `research_ref` / `universe_ref` / `label_ref` / `protocol_ref`：
  `{id, version, content_hash}` 三元组，缺一即拒；owner 仓读回与 hash 比对归各 owner。
- 版本化外部引用 `snapshot_ref` / `return_definition_ref` / `metric_caliber_ref` /
  `cost_model_ref`：非空、带命名空间/版本（`.../v1` 或 core 现有 ID
  `ashare-metric-v1`），不按对象读回。
- 可空外部引用 `baseline_ref` / `benchmark_ref`：`null` = 无基线 / 无基准，空串拒。
- 来源引用 `members.source_ref`：非空 URI/文本，不参与对象身份。
- `SnapshotRef` 是「数据集身份 + 可选 `data_version` + 来源」，**不是单一快照 hash**：
  逐窗实际快照 hash 由 run provenance / OOS 证据记录。

### 兼容性

- **纯加法**：既有 630 个导出符号、既有 canonical/hash 向量与 broker wire 零改动。
- `research/` 包零 I/O、零时钟、零存储；只 import stdlib + `engine` / `run`。
- `conformance` 的 wire 闭包新增 6 个根（四对象 + ProtocolRef + ResearchContext），
  `requiredScalarFields` 新增五组必填登记（研究 spec 期限/预算、标签期限、
  base_run_spec 本金/成本/seed、WFA 四项、trial 预算）；
  `check_contract_shape` 的契约根由 8 条扩到 9 条。
- 本仓不 import 数据库/驱动；`go.mod` 无新增依赖。

### 发布顺序（不得反向）

1. 本仓打 annotated tag `v0.25.0` 并 push（tag 不 push ⇒ 下游 `go get` 不到，等于没发版）；
2. data / analytics / orchestration / agent 各自按本设计接线并升 pin；本仓**不改消费者 pin**；
3. core 不改代码：M0 e2e 只读 core 既有 WFA / OOS 指标。

### 判据

- `go build ./... && go vet ./... && go test ./... -count=1` 全 0；
- `go run ./tools/check_api_surface` / `check_surface_freeze` / `check_release_matrix` /
  `check_contract_shape` 四条全绿；
- `research` 的黄金向量、数组排序稳定性、数字/时间归一、严格解码未知键、未知枚举、
  非 v1 版本、hash 缺失 / 漂移破坏验证全绿；仓外临时模块
  `go get github.com/ruoxizhnya/tellurion-contracts/research@v0.25.0` + `go run` 实测可解析。

## [v0.24.0] - 2026-12-01

> **状态：已发版**。`main` 与 annotated tag `v0.24.0` 已于 2026-12-01 推送到 origin
> （`refs/tags/v0.24.0` → `3f614fc`），下游可 `go get`。

MINOR 变更（纯加法，**无破坏性变更**）：**测试窗锁的签发 / 复判载荷下沉到 `run` 包**（V-27.P3）。
触发事实：`purge_embargo` 与测试窗锁此前只在 core 的 `pkg/backtest/walkforward` 里存在
（`LockTestWindows` / `(*OOSLock).Verify` / `PurgeEmbargoSpec`），而同一份口径在 wire 上要出现
**三次**：编排的 walkforward 父作业提交（`purge_embargo`）、core 算法面端点的签发请求、
以及回执里的锁档 + `oos_status` / `oos_valid`。没有任何契约形状，三处只能各写一份手抄副本 ——
「提交时带没带隔离带」与「回执说没说是锁定」于是各自演化，漂移了也没有调用方会发现。

**本版只收形状与必填判据，不收算法**：切窗、锁档、`digest` 计算与复判仍在 core 一份
（`LockTestWindows` 里的无条件 gap 校验、`Verify` 的逐折比对都在那里）。契约层复算 digest
会造出「契约说自洽、签发方说被改写」的第二把锁，因此 `OOSLock.Digest` 在本仓**只被当字符串搬运**。

### 新增

- `run.PurgeEmbargoSpec`（`purge_days` + `embargo_days`）+ `Gap()` + `Validate()`：
  与 core `walkforward.PurgeEmbargoSpec` 同名同义同字节。负数拒；**合计 `< 1` 拒** —— 零值在锁层
  不是「未配置」而是「没有隔离带」（能跑 ≠ 能锁，设计 V-27.P2 的失败条件）。
- `run.LockedFold`（`fold` / `train_start` / `train_end` / `test_start` / `test_end`，日期 `2006-01-02`）。
- `run.WindowParams`：**解析后**的切窗生效值（四个 `int`）。与请求侧 `ParentWindows` /
  `domain.WalkForwardParams` 的 `*int` 三态刻意不同 —— 锁档里不存在「未提供」，
  「锁定用默认」与「锁定用显式 250」本来就是同一份口径。
- `run.OOSLock`：`walk_forward_params` + `purge_embargo` + `folds` + `digest`。
- `run.WindowLockRequest` + `Validate()`：`trading_days`（非空）+ `walk_forward_params`（nil = 默认）+
  `purge_embargo`（**必填**，nil 即拒）+ `test_window_lock`（`omitempty`：省略 = 签发新锁，
  非空 = 复判既有锁；复判时隔离带同样必填，否则等于放弃判据）。
- `run.WindowLockResponse`：`test_window_lock` + `oos_status`（`locked` / `unlocked`）+ `oos_valid` +
  `issued_at`。两个判据由**签发方**写入，不由调用方自评。
- `run.ParentWalkForwardRequest.PurgeEmbargo`（`*PurgeEmbargoSpec`）+ `ParentWalkForwardRequest.Validate()`：
  父作业切窗必须带隔离带，缺失即拒。新方法此前不存在、无调用方，是纯加法。

### 兼容性

- **旧编码零改动**：`PurgeEmbargo` 的 tag 是 `json:"purge_embargo,omitempty"`，不带它的父作业报文与
  `v0.23.0` **逐字节一致**（`TestParentWalkForwardRequest_LegacyBytesUnchanged` 反向钉住，
  `run_test.go` 的既有对拍向量未改一字）。缺键与 `null` 在本字段同义（都是「未提供」⇒ 拒），
  由 `Validate` 判，不由编码判。
- 导出面 **620 → 630**（+10）；`docs/api-surface.txt` **11 增 1 改**，其余 608 行零改动。
- `conformance` 的 wire 闭包新增两个根（`WindowLockRequest` / `WindowLockResponse`，带出
  `OOSLock` / `LockedFold` / `WindowParams` / `PurgeEmbargoSpec`），`requiredScalarFields` 新增三组必填登记
  （隔离带两项、折号、锁档四个生效参数）。
- 本仓不 import 数据库/驱动；`run` 包仍零 I/O、零时钟、零 decode。

### 发布顺序（不得反向）

1. 本仓打 tag `v0.24.0` 并 push（tag 不 push ⇒ 下游 `go get` 不到，等于没发版）；
2. **再**升 core 的 pin：算法面端点改为从本包取形状（`PurgeEmbargoSpec` / `OOSLock` / `LockedFold` /
   `WindowParams`），签发与复判仍调 `LockTestWindows` / `Verify`，不复制算法；
3. 最后升 orchestration 的 pin：`SplitWindows` 在 `train_end` 与 `test_start` 之间**真留 gap**、
   父作业载荷强制 `purge_embargo`（合计 ≥1，缺失即拒）、收单时调 core 算法面端点签发锁。
   注意 `SplitWindows` 里「首尾相接不重叠」的注释必须与代码同批改掉 —— 留着一句假注释比没有注释更糟。

### 判据

- `go build ./... && go vet ./... && go test ./... -count=1` 全 0；
- `go run ./tools/check_api_surface` / `check_surface_freeze` / `check_release_matrix` / `check_contract_shape` 四条全绿；
- `TestPurgeEmbargoSpec_FourStates`（合法 / 皆 0 / 单项负数 / 单项 0）、`TestWindowLockRequest_Validate`、
  `TestParentWalkForwardRequest_Validate`（缺隔离带必红）、`TestWindowLockJSON_WireKeys`（键名 + 往返稳定）、
  `TestParentWalkForwardRequest_LegacyBytesUnchanged`（旧字节不变）。

## [v0.23.0] - 2026-12-01

> **状态：已发版**。`main` 与 annotated tag `v0.23.0` 已于 2026-12-01 推送到 origin
> （`refs/tags/v0.23.0` → `a539887`），下游可 `go get`；core / orchestration 的 pin 均已收在 `v0.23.0`。

MINOR 变更（纯加法，**无破坏性变更**）：**新增 `shadow/` 包 —— 影子对照五项口径锁的唯一实现**
（V-25.P2 / E-V25-1，自 core `pkg/backtest/walkforward` 下沉）。触发事实：`shadow_spec_hash`
在三个真实消费点（orchestration 收单搬运、core 晋级闸门 `checkShadow` 校验、analytics 装证据载荷）
**全都没有生产者**，闸门只能等调用方把指纹塞进来，缺了就拒 —— 而算法原本只存在于 core 一个私有包里，
另外两仓的 `go.mod` 只有 contracts/kit，没有任何合法调用路径。

### 新增

- 新包 `shadow`（叶包，只依赖 stdlib + `engine`）：
  - `Caliber`（口径输入：`engine.RunSpecInput` + 换手项）、`Spec`（锁定的五项 + `hash`）；
  - `Lock(Caliber) (Spec, error)`：缺时间窗 / 缺标的池 / 换手未表态 ⇒ 拒绝（口径未定义 ≠ 口径相同）；
  - `Spec.Verify(Caliber) error`：先重算并比对 `hash`（不符 ⇒ 「锁档后被改写」，先于逐项比对发现），
    再用新口径重锁并**逐项点名**（时间窗 / 标的池 / 成本 / 撮合 / 换手上限）。
- **换手项改成显式状态对象**（`Turnover` + `TurnoverState` + `AttachedTurnover` / `NotAttachedTurnover`）：
  - `attached` + 上限 `> 0` 有限值 = 生效上限；
  - `not_attached` = **本部署回测路径未接换手门**（显式事实，不是缺失值）；
  - 零值（未表态）/ `attached` 缺上限 / 显式 `0` / 负数 / NaN / Inf / `not_attached` 却带上限 ⇒ 一律拒绝。
  **未接入既不折成 `0`、也不折成无穷** —— 那会把「没有这道门」与「门开到某档」混成同一个指纹。

### 兼容性

- **编码逐字节冻结（v1）**：`Hash` 是五项渲染串的直接 sha256、**不带域标签**，与 core 旧实现
  `walkforward.LockShadowCaliber` 逐字节一致；黄金向量 `2779306d…` 取自**旧实现实跑**（不是本包自证），
  钉在 `TestLockGoldenBytes`。加域标签 = 全部既存锁档作废，须升 v2 并双跑过渡。
- 导出面 **610 → 620**（+10）；`docs/api-surface.txt` **+10 行**；既有包与符号零改动。
- 本仓不 import 数据库/驱动（`check_contract_shape` 的 `contractRoots` 已加 `shadow`，新根缺文件同样红）。

### 发布顺序（不得反向）

1. 本仓打 tag `v0.23.0` 并 push（tag 不 push ⇒ 下游 `go get` 不到，等于没发版）；
2. **再**升 core 的 pin，把 `walkforward.LockShadowCaliber` 改成委托本包（指纹不变），并在 run 执行点
   用**实际生效值**产出锁档；
3. orchestration 收单去掉 `shadow_spec_hash` 入参（未知字段严格解码即 400），改为搬运 core 产出的锁档。

### 判据

- `go build ./... && go vet ./shadow && go test ./shadow -count=1` 全 0；
- `go run ./tools/check_api_surface` / `check_surface_freeze` / `check_release_matrix` / `check_contract_shape` 四条全绿；
- `TestLockGoldenBytes`（逐字节对齐旧实现）、`TestTurnoverStates`（四态）、`TestVerifyNamesDrift`（逐项点名）、
  `TestSpecJSONRoundTrip`（状态与上限往返不丢）。

## [v0.22.0] - 2026-12-01

MINOR 发版（纯加法，**无破坏性变更**）：**`parameter_bounds` 新增可选 `participation_cap`**
（I-V34 流动性门的上限来源）。触发事实：core 的流动性门只消费一个 `Bounds.ParticipationCap`，
而契约里没有这个字段 —— 手工单没有合法来源，只能填 0（= 本链没有这道门）；
用 `daily_turnover_cap` 近似被明确否掉：一个占自己的净值、一个占市场成交量，**量纲不同**，
拿前者顶替就是凭空造上限。

### 新增

- `risk.ParameterBounds.ParticipationCap *float64`，json `participation_cap,omitempty`。
  三态（AD-10 同一纪律，**但 nil 语义不同**）：
  - `nil`（缺键 / `null`）= **未登记**：流动性门**不在适用集**，消费方不得启用它，
    也不得读成「参与率无限 / 不限制」。这是「本部署没声明这道门」，**不是**配置缺失，
    **不拒跑、不 503**；
  - `(0,1]` = 生效上限；
  - 显式 `0` / 负数 / NaN / Inf / `> 1` = **非法值**（0 不是「不限」），`Validate` 一律拒。
- 消费侧必须分清三种状态：`not_configured`（未登记，门不在适用集）／`not_evaluated`
  （声明适用但 ADT 不可判：缺数据 / 陈旧 / 样本不足）／`reject`（超限）。
  把 `nil` 做成 503 会把「治理面没登记一个值」变成「每张手工单都停机」。

### 兼容性

- **旧编码零改动**：可选字段 `omitempty` + nil 不进编码，旧四类快照 hash `873523e7…`、
  `Snapshot` 黄金向量 `14ecab86…`、不含该键的边界快照 `63d60b0f…` 全部不变；
  新增判据 `TestParticipationCap_ThreeState_AD10` 反向钉住这一点。
- 导出面 **610 不变**（只加结构体字段，不加符号）；`docs/api-surface.txt` **1 行指纹**（`-update`）。
- `TestParameterBoundsFrozenParamKeys` 键清单加 `participation_cap`（第 12 键）。

### 发布顺序（不得反向）

1. 本仓打 tag `v0.22.0` 并 push（tag 不 push ⇒ 下游 `go get` 不到，等于没发版）；
2. **再**升 core 的 pin（`DisallowUnknownFields`：读侧没升 pin 的仓会把带新键的报文**整条拒**，
   所以契约必须先发、读侧后升）；
3. risk 服务侧零代码改动（薄转发 contracts 的严格解码，字段随结构体透传）。

### 判据

- `go build ./... && go vet ./risk && go test ./... -count=1` 全 0；
  四条守卫 `check_api_surface` 610/610、`check_surface_freeze` 599 = 599（`-update` 后）、
  `check_contract_shape` 0、`check_release_matrix` 0。

## [v0.21.0] - 2026-12-01

MINOR 发版（纯加法，**无破坏性变更**）：**`RunSpecInput` 新增可选身份帧 `RiskCooldownIdentity`**
（V-35.P6）。触发事实：冷静期触发判据（冷却窗口 / 亏损统计窗口 / 阈值 bps / 权益口径）今天是
`pkg/bootstrap` 里的内置常数，而它决定「止损后该不该冷却」——冷却发生在**日循环之内**，
所以判据不一致的两次运行会共用一个 `run_spec_hash`。把参数记进结果面只是「跑完才知道按什么跑」，
不满足「执行前就是身份的一部分」。

- `engine.RunSpecInput.RiskCooldownIdentity`：
  判据版本 / 冷却窗口 / 亏损统计窗口 / 阈值 bps / 权益口径折成的规范串，由 core
  `risk.CooldownTriggerPolicy.Identity()` 产出；**空值不写帧**。
- 编码边界：帧追加在 `seed` 之后、**只在非空时写**。因此未接判据的 run（V-35.P1 之前的路径、
  单测夹具）`run_spec_hash` **逐字节不变**，黄金向量
  `d7ea72c64600660be1af01f203734fbd278e558f3a9b62294e707a4db78cef8f` 不动；
  接了判据的 run 才多一帧。两个方向都有用例（`TestRunSpecHash_CooldownIdentityIsOptionalFrame`）。
- 导出面 **610 不变**（只加结构体字段，不加符号）；`docs/api-surface.txt` 1 行指纹（`-update`）；
  四条守卫全绿（api_surface 610/610、surface_freeze 599=599、contract_shape 0、release_matrix 0）。
- 判据：`go build ./... && go test ./...` 全 0；向量测试与黄金向量逐字节一致。

## [v0.20.0] - 2026-12-01

MINOR 发版（0.x 允许 breaking，按规矩 bump MINOR + 留账）：**`OHLCV` 的成交额与交易日数改三态**
（`DATA-OHLCV-NULLABLE-FIELDS` 的契约腿）。触发事实：`market.ohlcv_daily_qfq` 的 `turnover` /
`trade_days` 两列**本来就没有 NOT NULL**，替代数据源只给价量、次新股或停牌期拿不到成交额都是
**合法的源端行为**；但类型是 `float64` / `int`，读面用 `COALESCE(turnover, 0)` 把库里的 NULL
折成 0 —— 下游（回测、因子、风控）拿到 0 无从判断「确为零成交额」还是「源端没披露」。
ADR-0016 第二栏第 2 条「该改」即此。

### 破坏性变更（逐条：旧 → 新）

- `domain/market`：**破坏性（类型）** `OHLCV.Turnover` `float64` → `*float64`、
  `OHLCV.TradeDays` `int` → `*int`，两者均带 `omitempty`（与 AD-6/AD-7 同口径）。
  `nil` = 源端未披露 / 未计算；**显式 `0` = 确为 0**，两者必须可分。
  `TradeDays` 用指针的额外理由：`0` 在涨跌停新股价判定里被读成「上市首日」，
  与「不知道第几个交易日」同形（`PriceLimitInput.TradeDays` 的已知不精确见 §engine）。
- 消费侧纪律（写进字段注释与 `docs/API.md`）：拿到 nil **不许默默当 0** ——
  要么判为不可判（跳过 / 降级并显式说明），要么显式拒绝，按各自语义选一个并写清。
  「缺」要在结果里可表达，**不许让整条链路因为缺成交额而失败**。

### 守卫与文档

- `conformance`：`market.OHLCV` 必填登记撤下 `Turnover` / `TradeDays` 两字段（已改可选表达），
  其余七项不变；登记表口径不变（可选表达 / 必填二选一）。
- `docs/API.md` §4：`OHLCV` 行与本节「单位口径」抬头补三态说明；`docs/api-surface.txt`
  **1 行形状变更**（`OHLCV` 指纹），已 `-update` 重生成基线。
- 新增判据 `domain/market.TestOHLCV_NilTurnoverIsNotZero`：nil 序列化**键省略**（不发 0 也不发
  `null`）；显式 `0` 往返后仍是**非 nil 的 0**。改回值类型 ⇒ 该用例红。

### wire 字节影响（如实登记）

| 字段 | 旧报文 | 新报文 |
|---|---|---|
| `ohlcv.turnover` | 恒发数字（缺失时被上游折成 `0`） | nil 时**键省略**；显式 0 发 `0` |
| `ohlcv.trade_days` | 恒发数字 | nil 时**键省略**；显式 0 发 `0` |

canonical hash 与黄金向量零改动（`OHLCV` 不进任何 hash 输入）。

### 判据

- `gofmt -l domain/` 干净；`go build ./... && go test ./... -count=1` 全 0；
  四条守卫 `check_api_surface` 610/610、`check_surface_freeze` 599 = 599（`-update` 后）、
  `check_contract_shape` 0、`check_release_matrix` 0。
- 顺带补齐上一路漏登的**兼容矩阵 `v0.19` 行**（`v0.19.0` 发版时只写了 CHANGELOG 与 tag，
  `check_release_matrix` 因此一直红）。

### 下游（必须同批：core + data）

- `tellurion-data`：读面两条 SQL 去掉 `COALESCE(turnover, 0)` / `COALESCE(trade_days, 0)`，
  NULL 扫进指针；写面 nil 落 NULL（`0` 与 nil 不得混同）。
- `tellurion`（core）：`pkg/marketdata/aggregate.go`（子 bar 缺成交额 ⇒ 聚合结果为 nil，不累加 0）、
  `router.go`（scan 与 `o.Turnover = *amount`）、`cmd/dualrun`（对拍把 nil 与 0 判为不同）、
  `pkg/risk/failure_features.go`、`pkg/strategy/expression/data_provider.go`（各自显式「不可判」）、
  `pkg/backtest/pricelimit.go`（`TradeDays` 的 nil 语义）逐处处理，任何一处把 nil 当 0 ⇒ 红。

## [v0.19.0] - 2026-12-01

MINOR 发版：**证据包携带结论本体**（`CONTRACTS-V2-V43-EVIDENCE-CONCLUSION`）。触发事实：
`v0.18.0` 的包里只有 `ref` + `hash`，core（B3）拿它喂不动闸门——`present` 也只能报
`unavailable`，因为闸门要的 `complete` / `basis` / `metrics_total` / `metrics_failed` /
`passed` 与版本绑定都不在包里。B3 的判据证明了这一点（生产读面到不了放行）。

新增/变更（导出面 **609 → 611**，+2 个导出符号：`PackItem.ValidateConclusion` 与两个
结构体的形状指纹；`docs/api-surface.txt` 3 行改 + 1 行增，已 `-update`）：

- `ShadowComparisonPayload` 增 `candidate_version_hash` / `baseline_version_hash`（必填，
  `Validate` 逐项点名）——run id / run_spec 指纹答不了「是哪一版策略」；
- `OOSPayload` 增 `candidate_version_hash` 与 `basis`（必填、词表内）——闸门要据此判
  「样本外口径 + 通过」，此前 OOS 载荷没有口径字段；
- `PackItem` 增结论本体 `shadow` / `oos`（指针，按类互斥）；`Validate` 拒「非 present 带
  结论」「shadow 与 oos 同时出现」；
- 新增 `PackItem.ValidateConclusion(runID)`：`present` 的 `shadow_comparison` /
  `oos_conclusion` **必须**带结论、过各自 `Validate`，且结论里的 `report_ref` /
  `report_hash` 与条目 `ref` / `hash` 一致；`Pack.Validate` 逐项调用它。
  缺字段即点名（`candidate_version_hash` 等），不留给消费方补默认值。

判据：`go test ./evidence`（缺结论 / 缺字段 / 坐标与结论不一致 / 非 present 夹带结论 四类
各自红）+ `go test ./conformance` + 两道形状护栏。

## [v0.18.0] - 2026-12-01

MINOR 发版：**V2 晋级证据收口到契约层**（`CONTRACTS-V2-V43-EVIDENCE-PACK`）。触发事实：
`shadow_comparison` 的载荷键与校验在 `tellurion-analytics` 与 `tellurion-orchestration`
**各有一份**（跨 module 无法共享 internal 类型），`oos` 的窗口参数判定同样只在 orch；
任何一边改口径另一边不会红 —— 这正是 ADR 0007 否决「core 自建读取面」时记下的
「两套真相」代价，必须在证据包端点上收口。

新增包 `evidence/`（21 个导出符号，导出面 **588 → 609**；`docs/api-surface.txt` **+21 行**，
无既有行变更；canonical hash 与黄金向量零改动）：

- `ShadowComparisonPayload` + `Validate(runID)`：影子对照结论的 10 个键，把
  「`report_ref` 必须 `scheme://`」「`report_hash` 必填」「`complete` 必须 true」
  「`metrics_total > 0` 且 `metrics_failed ∈ [0, total]」「`basis` 二值」从 orch 的
  map 校验**逐条搬入**（语义零改动，只换承载类型）；
- `OOSPayload` + `Validate(runID)`：样本外结论的 10 个键，**五个窗口参数
  （`windows` / `isolation_gap_days` / `train_days` / `test_days` / `step_days`）必须 > 0**，
  `completed=true / passed=false` 是合格的**失败**证据；
- `Status` / `StatusPresent` / `StatusAbsent` / `StatusUnavailable` + `PackItem` + `Pack`：
  证据包读面的**三态**逐类形状。`Pack.Validate` 拒空 items（**空数组不能表示「没有」**）、
  拒同类重复、拒状态与字段互斥被破坏（`absent` / `unavailable` 不得带 ref/hash，
  `present` 不得带 reason）。

守卫登记（不改判据，只扩覆盖面）：`wireRoots` 增 4 个根类型（传递闭包覆盖两个载荷与
包/项）；`libraryPackages` 增 `../evidence`；`requiredScalarFields` 增两组必填数值
（`ShadowComparisonPayload` 两个条数、`OOSPayload` 五个窗口参数），清单外新增数值字段仍然默认红。

判据：`go test ./evidence`（逐字段拒绝 + 三态互斥 + 空包/重复类/词表外）+ `go test
./conformance -run TestWire`（tag 与高频字段登记）+ 四道护栏全绿；`tellurion-orchestration`
的 `validate*` 与 `tellurion-analytics` 的构造器改为引用本包（同批，各自仓内 commit）。

## [v0.17.0] - 2026-12-01

MINOR 发版：**AD-1…AD-11 裁决落地**（`CONTRACTS-REQ-02` 的收尾腿）。裁决原则一句话：
**「没填」与「填了零」是两件事** —— 只要两者在业务上可能不同就必须能区分；
**「0 = 取默认」这种便利一律不准留**（它会把用户显式写的 0 悄悄吞掉，与 walk-forward 那次
窗口参数失效是同一类静默兜底）。

导出面 **583 → 588**（新增 5 个 `Validate` 方法）；`docs/api-surface.txt` **16 增 / 11 删**
（5 个方法行 + 11 处字段类型指纹，逐条解释见下）；canonical hash 与既有黄金向量零改动，
**唯一**的向量变更是 `engine` run_spec 存量请求少一段 `,"risk_free_rate":0`。

### 破坏性变更（逐条：旧 → 新）

- `broker`：**破坏性（类型）** `OrderRequest.LimitPrice` `float64` → `*float64`（AD-1）。
  `nil` = 本单没有限价（市价单必须 nil）；非 nil 必须 `> 0`。新增 `OrderRequest.Validate`：
  限价单缺价 ⇒ 400、市价单带价 ⇒ 400、限价 `<= 0` ⇒ 400、`arrival_price` 非 nil 时必须有限正数。
  **静默忽略带价市价单会让人以为有价格保护**，所以这里选择拒绝而不是丢弃。
- `broker`：**破坏性（类型）** `OrderState.AvgFillPrice` `float64` → `*float64`（AD-2）。
  `nil` = 尚未成交；`partially_filled` / `filled` 必须 `> 0`，其余状态必须 nil（新增
  `OrderState.Validate` 做状态与值的交叉校验）。旧形状下「未成交」与「均价 0」完全同形，
  0 会被当成成本价参与计算。
- `engine`：**破坏性（类型）** `BacktestRequest.RiskFreeRate` `float64` → `*float64`（AD-4）。
  `nil` = 未提供（引擎按默认口径）；**显式 `0` = 0%（合法配置）**，不再被读成「取默认 3%」；
  非 nil 必须在 `[0,1)`。
- `engine`：**必填化（不改变类型）** `BacktestRequest.InitialCapital`（AD-3）：新增
  `BacktestRequest.Validate` 判 `<= 0` 非法 —— 没填与填 0 都拒，**「不填就 1e6」这个默认消失**。
  资金为 0 的回测没有意义；用指针会让「没填」与「填 0」都合法，所以刻意保持值类型 + 必填校验。
- `domain`：**破坏性（类型）** `WalkForwardParams.TrainDays/TestDays/StepDays/MinTrainDays`
  `int` → `*int`（AD-5）。`nil` = 未提供 ⇒ 引擎按默认（250/60/60）；**显式 `0` / 负数 ⇒ 非法**
  （新增 `WalkForwardParams.Validate`）。**旧文档的「0 = 未提供、按默认」已废止** ——
  那句话正是「显式 0 被吞成默认」的源头。
- `run`：**破坏性（类型）** `ParentWindows.TrainDays/TestDays/StepDays/MinTrainDays` `int` → `*int`
  （AD-5，与 `domain.WalkForwardParams` 同口径）；新增 `ParentWindows.Validate`。
- `domain/market`：**破坏性（类型）** `Dividend.PayDate` `time.Time` → `*time.Time`（AD-6，
  nil = 方案未实施）；`Stock.MarketCap` `float64` → `*float64`（AD-7，nil = 拿不到；指标类字段的
  0 会污染加权计算）；`IndexConstituent.OutDate` `time.Time` → `*time.Time`（AD-11，nil = 仍在指数内）。
- `domain`：**破坏性（类型）** `BacktestResult.MaxDrawdownDate` `time.Time` → `*time.Time`（AD-8，
  nil = 无回撤，零时刻既不是合法交易日又会被导出侧当真实日期渲染）；
  `MarketRegime.Sentiment` `float64` → `*float64`（AD-9，显式 `0` = **中性**，nil = 未计算）。
- `risk`：**破坏性（类型 + 语义）** `ParameterBounds.DailyTurnoverCap` `float64` → `*float64`（AD-10）：
  **`nil` = 未配置 ⇒ fail-closed（`Validate` 返回 `ErrInvalidParams`，拒跑）**；`> 0` = 上限；
  `0` / 负数 / NaN / Inf = 非法。**明确禁止用 `0` 表示「不限」** —— 那等于把换手风控关掉。
  这一段同时写死在字段注释与 `docs/API.md` §5.11 / `docs/api-schema.md` §3.5，防下游实现成「未配置 = 不限」。

### 守卫与文档

- `conformance`：**删除 `pendingScalarFields` 第三档** —— 「待裁决」不是终态，留着等于给静默失真
  发长期居留证。`TestWireScalarFieldsDeclared` 从此是**二选一**：可选表达 / `requiredScalarFields`
  必填登记；清单外新增字段默认红。登记表变为 **38 组 / 124 个字段**（123 + AD-3 的
  `engine.BacktestRequest.InitialCapital`），17 个字段移入三态。
- `docs/API.md`：§4 逐行改写 11 处字段语义 + 新增 5 个 `Validate` 方法行；§5.11 重写为
  **裁决落地表**（AD-1…AD-11 → 裁决 + 落点）+ **逐字段 wire 影响表** + AD-10 fail-closed 的加粗警示。
- `docs/api-schema.md` §3.5：三选一改二选一，补「裁决原则」与 AD-10 fail-closed 段。

### wire 字节影响（如实登记）

| 字段 | 旧报文 | 新报文 |
|---|---|---|
| `order_state.avg_fill_price` | 未成交恒发 `0` | nil 时**键省略** |
| `backtest_request.risk_free_rate` | 恒发 `0` | nil 时**键省略**；显式 0% 发 `0` |
| `order_request.limit_price` | 值 0 时省略 | nil 省略；显式 `0` 发 `0`（随后被拒） |
| `walk_forward_params.*` / `parent_windows.*` | 恒发数字 | nil 发 `null`（无 `omitempty`，键始终在） |
| `dividend.pay_date` / `stock.market_cap` / `index_constituent.out_date` / `market_regime.sentiment` / `backtest_result.max_drawdown_date` / `parameter_bounds.daily_turnover_cap` | 恒发零值 | nil 时**键省略** |

- **唯一黄金向量变更**：`engine/runspec_test.go` 的存量请求序列化少一段 `,"risk_free_rate":0`
  （AD-4）。已在该用例注释里逐字说明，不是回归。
- 零改动：`risk` 的 `14ecab86…` / `873523e7…` / `63d60b0f…`（`Snapshot.Hash` 哈希原始 `Params` JSON，
  与结构体字段类型无关）、broker 13 条 wire 向量（值都非零）、conformance `cases.json` 语料。

### 判据与破坏验证（2026-12-01 本机实测）

- `gofmt -l` 无新增（`risk/blacklist_test.go` 的存量未格式化与本次无关，未顺手改）；
  `go build ./... && go vet ./... && go test ./... -count=1` 全 0；四条守卫
  `check_api_surface` **588/588**、`check_surface_freeze` **577 = 577**（`-update` 后）、
  `check_contract_shape` 0、`check_release_matrix` 0。
- 破坏验证（目录副本 `%TEMP%\tw-ad17`，改坏 / 复跑 / 还原；副本内 `TestReleaseTagShipsCorpus`
  因缺 `.git` 而红，属副本伪影）：
  1. **AD-10：把 `nil` 实现成「不限」**（去掉 `Validate` 的 nil 分支）⇒ 红：
     `TestDailyTurnoverCap_FailClosed_AD10`「未配置 daily_turnover_cap 必须 fail-closed（拒跑，不是「不限」）」；
  2. **AD-3：把 `InitialCapital` 改成 `*float64`** ⇒ 红：
     `requiredScalarFields 登记 "engine.BacktestRequest.InitialCapital" 已改成可选表达：条目过期，必须删除`；
  3. `broker.Cash` 加未登记 `ExtraZero int` ⇒ 红：「所在结构体已登记必填清单，但本字段不在清单里」；
  4. 登记表把 `Available` 写成 `Availble` ⇒ 红：「不是 wire 闭包里的数值/时间字段，条目过期」；
  5. 把已可选的 `broker.OrderRequest.LimitPrice` 登记进必填 ⇒ 红：「已改成可选表达：条目过期，必须删除」。
  五处还原后复绿。

### 下游（`AD-4` / `AD-5` 必须 core + agent 同批）

`tellurion`（core）：

- `cmd/analysis/handlers_walkforward.go`：`RiskFreeRate float64` → `*float64`；**删掉 L107-118 的
  `<= 0 ⇒ 填默认` 整段**（AD-5：nil = 默认，显式 0 ⇒ 400），并为 `WalkForwardParams.Validate` 接 400。
- `cmd/analysis/handlers_backtest.go`：`InitialCapital` 改为必填（缺失或 `<= 0` ⇒ 400，不再默认 1e6）。
- `cmd/analysis/orchestration_jobs.go`：`if req.InitialCapital > 0 { … }` 不能再「0 就省略」，改必填校验。
- `internal/orchestrationworker/spec.go`：`specEnvelope.RiskFreeRate` → `*float64`；
  L110-115 的 `if env.RiskFreeRate > 0` 改为 `!= nil`（否则显式 0% 被吞），`InitialCapital` 同理改成必填。
- `cmd/dualrun/main.go`：`RiskFreeRate: *rf` → `rf`。
- `pkg/backtest/walkforward/walkforward.go` + `oos_lock.go`：`domain.WalkForwardParams` 的四个字段
  全链路改指针（`<= 0` 兜底、`TrainDays+TestDays`、`StepDays == 0` 判 expanding 等 80+ 处）。
- `pkg/backtest/batch/batch.go`、`cmd/analysis/walkforward_leakage.go`：同上（窗口参数搬运）。
- `pkg/backtest/metrics/performance.go`：`MaxDrawdownDate: maxDDDate` → `&maxDDDate`（AD-8）；
  `pkg/backtest/engine.go` 的 `formatDrawdownDate(time.Time)` → 收 `*time.Time`（nil ⇒ `""`）。
- `pkg/risk/regime.go` / `pkg/risk/manager.go`：`Sentiment` 写入改 `&sentiment`，日志取值处理 nil（AD-9）；
  `pkg/backtest/engine.go` 的 `Sentiment: 0.0` 字面量改指针。
- `pkg/backtest/engine_daily.go` / `pkg/backtest/tracker/tracker.go`：`Time("pay_date", d.PayDate)` 要处理 nil（AD-6）。
- `pkg/brokerhttp/port.go` / `trader.go`：`LimitPrice` 构造改指针（市价单 nil），`AvgFillPrice` 读取解引用（AD-1/2）。
- `pkg/domain`（别名到 `domain/market`）与 `internal/analysisartifact/builder.go`、`pkg/strategy/examples/value_momentum.go`：
  `MarketCap` 改指针（AD-7）。

`tellurion-agent`：

- `pkg/ai/tools/builtin/walkforward_tool.go`：`domain.WalkForwardParams{TrainDays: …}` 改指针（AD-5）。
- `pkg/ai/agents/validate_l4.go`、`cmd/ai/http_runner.go`、`pkg/ai/client/backtest_client.go`：窗口参数与
  `risk_free_rate` 的三态透传。
- `pkg/ai/tools/builtin/market_regime_tool.go`：`Sentiment` 改指针（AD-9）。

`tellurion-data`：

- `internal/store/reference.go` / `reference_write.go`：`stock.MarketCap`、`c.OutDate` 赋值改指针；
  `nullIfZeroFloat/nullIfZeroTime` 与 `row.OutDate.IsZero()`、`Format` 全链路解引用（AD-7/11）。
- `internal/sync/index_history.go`：`current.OutDate = day` → `&day`，排序取 `.Before` 需 nil 处理（AD-11）。

`tellurion-orchestration`：

- `internal/httpapi/parents.go`：`ParentWindows` 四字段改指针透传（AD-5）。

`tellurion-risk`：

- `internal/rule/bounds.go`：`DailyTurnoverCap` 改指针；**未配置必须拒跑，禁止映射成「不限」**（AD-10）。

`tellurion-broker`：

- `internal/gateway/model.go`：`LimitPrice` 参与 `json.Marshal` 时已是指针（nil ⇒ `null`），
  需确认市价单不带该键；`internal/gateway/wire_shape_test.go` 的 golden 同步。

## [v0.16.0] - 2026-12-01

MINOR 发版：**「可缺失」的数值/时间字段必须能表达缺失**（`CONTRACTS-REQ-02`；同族缺陷是 `ArrivalPrice`
未捕获写 0）。导出面 **583 不变**；`api-surface.txt` **1 行形状变更**（`UnifiedDataPoint.VisibleAt`
`time.Time` → `*time.Time`），按 frozen 面流程登记。

- `dataprotocol`：**破坏性（类型）**：`UnifiedDataPoint.VisibleAt` `time.Time` → `*time.Time`。
  `nil` = 写侧闸门**尚未填写**（wire 上是 `null`），不再用 `0001-01-01T00:00:00Z` 冒充「可见于零时刻」。
  该类型注释早已写明「零值 = 尚未填写」，值类型让这句话在结构上不成立。**字段名未改**；
  写入路径走 `ToJSON`（只序列化 `Data`），投影不变。
- `conformance`（新守卫，零导出符号）：`TestWireScalarFieldsDeclared` —— wire 根类型闭包内**全部**
  数值/时间字段三选一：① 可选表达（`*T` / `market.Optional[T]`）；② `requiredScalarFields`
  （按结构体登记必填 + 写明「0 是合法值」的理由，共 **37 组 / 123 个字段**）；
  ③ `pendingScalarFields`（**待裁决**，带 AD 编号，共 **18** 个字段）。**三处都没有 = 红**；
  登记过期（已改指针 / 字段已删 / 类型已移出 wire 闭包）同样红。
- **不自动推断**：守卫不猜「像不像可缺失」，否则 `TotalTrades=0` 这类合法零值会被全部误报 ——
  可缺失与否是业务判断，由登记表承载。
- **分级（先扫后改）**：wire 闭包内 123 个字段确认为必填（撮合价量费、账户余额、指标计数、
  PIT 锚点时刻等，0/零值本身合法）；其余既有字段本来就用的指针（`Fundamental.PE`、
  `IndexDaily.Open`、`ParameterBounds.MaxDrawdownLimit`、`ClaimView.LeaseUntil` 等设计如此）；
  **18 个拿不准的列入待裁决清单 AD-1…AD-11，本单不替业务决定语义**（见 `docs/API.md` §5.11）：
  `LimitPrice` / `AvgFillPrice` / `InitialCapital` / `RiskFreeRate` / `WalkForwardParams.*` /
  `ParentWindows.*` / `Dividend.PayDate` / `Stock.MarketCap` / `MaxDrawdownDate` /
  `MarketRegime.Sentiment` / `ParameterBounds.DailyTurnoverCap` / `IndexConstituent.OutDate`。
- **wire 字节影响（如实登记）**：仅 `UnifiedDataPoint` 的「未填写」编码由 `"visible_at":"0001-01-01T00:00:00Z"`
  变为 `"visible_at":null`。2026-12-01 全仓 grep 实测**无非测试调用点直接 Marshal 该结构体**
  （data 仓只引用其 `DataType*` 常量，另有本地镜像），故无已发报文变化 —— 记为「潜在破坏」。
- **黄金向量零改动**：`ToJSON`、`DeduplicateKey`、`VisibleAt` 语义相关的 connector 语料
  （`cases.json` 的 `daily_visible_at` / `intraday_visible_at` 等）一个字未改且全绿；
  `risk` 的 `14ecab86…` / `873523e7…`、broker 13 条 wire、run_spec 向量未动。

### 判据与破坏验证（2026-12-01 本机实测）

- `go test ./conformance -run TestWireScalarFieldsDeclared -v` → PASS；
  `go test ./dataprotocol -run TestVisibleAt -v` → PASS（含新增 `TestVisibleAt_MissingIsNotZeroTime`：
  `null` 往返、不再出现 0001-01-01）；
  `go build ./... && go vet ./... && go test ./... -count=1` 全 0；四条守卫
  `check_api_surface` 583/583、`check_surface_freeze` 572 = 572（`-update` 后）、`check_contract_shape` 0、
  `check_release_matrix` 0。
- 破坏验证（目录副本，改坏 / 复跑 / 还原）：
  1. 给 `broker.Cash` 加 `Extra int` ⇒ 红：「新建/未登记的 wire 数值字段」；
  2. 把 `broker.Cash.Total` 改成 `*float64` 但保留登记 ⇒ 红：「登记已改成可选表达，条目过期」；
  3. 把 `requiredScalarFields` 里某个字段名改成不存在的名字 ⇒ 红：「不是 wire 闭包里的数值字段」；
  4. 删除 `pendingScalarFields` 的一条 ⇒ 红：「新建/未登记的 wire 数值字段」（待裁决字段不能悄悄消失）。
  四处还原后复绿。

### 下游

- **`tellurion-data`**：不引用本仓 `UnifiedDataPoint`（只用 `DataType*` 常量 + 本地镜像），**无需改动**。
- **`tellurion` / `tellurion-agent`**：若有用到 `dataprotocol.UnifiedDataPoint.VisibleAt` 的构造点，
  升 pin 后要改成 `&t` / 显式 `nil`（当前实测无此调用点）。
- **待裁决 AD-1…AD-11** 需主任逐条裁决后才能改动：AD-5（walk-forward 窗口）与 AD-4（风险利率）
  会同时影响 core 的「0 = 取默认」分支与 agent 的请求构造，改动必须三仓同批。

## [v0.15.0] - 2026-12-01

MINOR 发版：**wire json tag 纪律 + 守卫**（`CONTRACTS-REQ-01`；触发方 `tellurion-agent` 的缺陷
`AGENT-DEFECT-WIRE-JSON-TAG`）。导出面 **583 不变**（无新增/删除符号），`docs/api-surface.txt`
**零改动**（tag 不进形状指纹）。

- `conformance`（新守卫，零导出符号）：`TestWireStructsHaveJSONTags` —— 反射遍历登记的 wire 根类型
  （`wireRoots()`：engine 回测请求/响应 + domain 结果/意图/目录行 + market 值对象/事件 + broker 12 类型
  + run 10 类型 + risk 5 类型 + dataprotocol 数据点）+ **传递闭包**（指针 / 切片 / 数组 / 映射元素 /
  匿名嵌入）；实现 `json.Marshaler` 的类型跳过。每个导出字段必须有显式 json tag，且键名不得等于
  Go 字段名（`json:"TrainDays"` = 加了等于没加）；失败信息给完整字段路径。
- **不默认免检**：AST 审计全仓库包，任何「有导出字段缺 tag」的结构体必须进闭包或进
  `nonWireStructs` 白名单（逐条写理由）；白名单过期（已进闭包 / 已无缺 tag 字段 / 类型不存在）同样红。
- `dataprotocol`：`UnifiedDataPoint` 七个字段补显式 snake_case tag（`symbol` / `trade_time` / `source` /
  `data_type` / `data` / `ingest_time` / `visible_at`）。写入路径仍走 `ToJSON`（只序列化 `Data`）；
  tag 只影响「有人直接 Marshal 这个结构体」时的键名。
- `domain`：`ContractVersion` 补 `json:"major"` / `json:"minor"`（嵌在 `ContractDescriptor.Version` 里；
  此前直序列化键是 `Major`/`Minor`）。
- **分级（先扫后改）**：全仓 **20** 个结构体有导出字段缺 tag。真进 wire **2** 个（上面两个，已补）；
  内部类型 **18** 个进白名单并写明理由 —— canonical hash 输入 5（`RunSpecInput` / `DatasetSnapshotInput` /
  `DateRange` / `StrategyVersionInput` / `StrategyRef`）、配置绑定 2（`TradingConfig` / `PriceLimitConfig`）、
  wasm abi 进程内形状 5（`HostFnContract` / `HostRegionDeclaration` / `StaticDataImage` /
  `StaticDataSegment` / `BarEmission`）、进程内判定/比对 3（`InvalidReason` / `KernelCaliber` /
  `Compatibility`）、构造输入 2（`FeatureKeySpec` / `MarketBarFields`）、费率计算值对象 1（`AShareFees`）。
- **潜在破坏（如实登记，非实际破坏）**：若消费方此前直接 `json.Marshal` 这两个类型，键名会从 Go 名
  变成 snake_case。2026-12-01 全仓 grep 实测**无该调用点**（`UnifiedDataPoint` 用 `ToJSON`，
  `ContractVersion` 只出现在 `ContractDescriptor` 里），所以没有任何已发报文变化；
  **已发布字段名一个未改**。
- **历史不变**：canonical hash 编码不走 `encoding/json` ⇒ `14ecab86…` / `873523e7…`、broker 13 条 wire、
  run_spec 与 provenance 向量全部零改动、断言未动。

### 判据与破坏验证（2026-12-01 本机实测）

- `go test ./conformance -run TestWireStructsHaveJSONTags -v` → PASS（命中真实用例，不是零匹配绿）；
  `go build ./... && go vet ./... && go test ./... -count=1` 全 0；四条守卫 583/583、572 = 572、0、0。
- 破坏验证（目录副本 `%TEMP%\tw-req01` 上改坏 / 复跑 / 还原，共享树只留终态）：
  1. 给 `run.ParentWindows` 加无 tag 的 `Foo int` ⇒ 红：
     `run.ParentSubmitRequest.WalkForward[].Windows.Foo：缺 json tag`；
  2. 在 `ParentWindows` 里嵌入字段全无 tag 的 `legacyWindows` ⇒ 红：
     `…Windows.legacyWindows.Bar：缺 json tag`；
  3. 把 `WalkForwardParams.TrainDays` 的 tag 改成 `json:"TrainDays"` ⇒ 红：「json tag 键名与 Go 字段名相同」；
  4. 新增一个无人引用、字段全无 tag 的 `run.brandNewShape` ⇒ 红：「既不在 wire 闭包里、也不在白名单」
     （这条钉的是「新增结构体默认不受检」）。
  四处还原后复绿。

### 下游

- 纯守卫 + 两处补 tag，**无编译破坏、无报文变化**：core / agent 升不升 pin 都不影响行为。
- `tellurion-agent` 的 `AGENT-DEFECT-WIRE-JSON-TAG` 可在升 pin 后关闭：本仓从此挡住同类字段静默消失。

## [v0.14.0] - 2026-12-01

MINOR 发版（0.x 阶段：**语义变更按 breaking 记账**）：把「滑点同名两义」收成**全系统单一默认**。
导出面 **583 不变**（无新增/删除符号）；`docs/api-surface.txt` 只动 1 行 ——
`fees/DefaultSlippageRate` 的值指纹由 `0.0001` 改为它的派生源 `FixedSlippageRate`
（同 `engine/DefaultMinCommission = fees.DefaultMinCommission` 的既有写法：别名行记表达式，数值记在源常量那行）。

- `fees`：**破坏性：`DefaultSlippageRate` `0.0001`（0.01%）→ `0.001`（0.1%）**，并改为
  `DefaultSlippageRate = FixedSlippageRate`（派生，不是第二个数字）。此前它是 paper/模拟盘的默认
  （`DefaultAShareFees().SlippageRate` / `ApplyDefaults`），而 core 引擎默认
  （`tellurion:pkg/backtest.DefaultSlippageRate`，同样是 `fees.FixedSlippageRate` 的别名）是 0.1%
  —— 同一个名字两种含义，回测与模拟盘的成本假设天然差 10 倍，报告里看不出差在哪
  （core 侧登记为 `CORE-V2-V40-SLIPPAGE-DEFAULT-SPLIT` 缺陷，外发本单）。
  本单按**方案 A：单一默认**落地；**方案 B（分域改名 `PaperSlippageRate` / `BacktestSlippageRate`）被否**
  —— 它把「两边不一样」变成合法常态。要不同值的调用方**显式配置**，本仓不加第三个默认。
- `fees`：新判据 `TestSlippageDefault_SingleTruth` —— 一条测试同时断言
  `DefaultSlippageRate == 0.001`（引擎默认的**数值**；本仓不 import core，故写成字面量，任一侧改值即红）、
  `== FixedSlippageRate`、`DefaultAShareFees().SlippageRate` 与 `ApplyDefaults` 同值。
  破坏验证：把常量改回 `0.0001` ⇒ 该用例红；逐字节还原后复绿（在仓外临时 worktree 做，共享树只留终态）。
  既有 `TestDefaultAShareFees_RegulatoryValues` 的滑点断言同步 `0.0001 → 0.001`（同一条值钉子，不是黄金向量）。
- `conformance/cases.json`：`fee-defaults/*`（三例，contracts 侧）与 `fee-defaults-yaml/*`
  （两例，agent 侧）的 `slippage_rate` 期望值同步为 `0.001`。**期望值来源是本仓实现**
  （常量改成什么，语料就记什么），不是按某一侧反推。
- **历史不变（断言零改动仍绿）**：`risk` 的 `14ecab86…` / `873523e7…`、`broker` 的 13 条 wire 向量、
  `run` 的 run_spec 向量、`engine` 的 provenance / version_hash 向量 —— 一个字没改。
  滑点默认不进任何 hash 口径，这正是「改默认值 ≠ 改编码」的证据。
- **登记面**：`docs/API.md` §4 `fees/` 两行改写（删掉「回测真实性旋钮」这套第二说法）+ 新增 §5.9
  「费率与滑点口径」表（单一默认 / 上游对拍 / 要不同值怎么办 / 行为影响 / 版本留账 / 零改动面）；
  `docs/api-surface.txt` 由 `check_surface_freeze -update` 重生成（`git diff --numstat` = `1 / 1`）。

### 行为影响与下游（顺序是硬约束）

- **行为变更（可见）**：paper / 模拟盘**成本估算**的滑点 0.01% → 0.1%（10 倍，成本变高、收益更保守）；
  回测引擎默认**不变**（本来就是 0.1%）。用 `DefaultAShareFees()` / `ApplyDefaults` 做成本估算的
  消费方都会看到这个变化；显式配置过 `SlippageRate` 的调用方不受影响。
- **`tellurion`（core）**：升 pin 到 `v0.14.0`。`pkg/backtest/constants.go` 的
  `DefaultSlippageRate = fees.FixedSlippageRate` **不用改值**；要改的是
  `pkg/backtest/constants_drift_test.go:41` 那条 `assert.NotEqual(fees.DefaultSlippageRate, DefaultSlippageRate)`
  （V-40 用来钉「两套默认」的守卫）—— 升 pin 后它会红，语义要反转成
  `assert.Equal(fees.DefaultSlippageRate, fees.FixedSlippageRate)` 一类的「单一口径」断言；
  `docs/SPEC.md`「滑点口径」表补一句「全系统单一默认」。
- **`tellurion-agent`**：升 pin 后 `pkg/ai/yaml/generator.go:194` 的注释
  （「must use DefaultSlippageRate (0.0001)」）与 `pkg/ai/yaml/generator_test.go:76` 的
  `slippage_rate: 0.00010` 断言要跟着改成 0.001；`internal/conformance` 读同一份语料自动跟随。
  不升 pin 不会红（旧常量仍是 0.0001），但会继续生成与回测不同的默认值。

## [v0.13.0] - 2026-12-01

MINOR 发版：**本次是有意扩张，不是形状漂移**。三笔都是补契约缺口（两笔产能扩张、一笔修契约
自身的坏 tag），旧编码与旧向量一个字没动。导出面 576 → **583**（+7 个符号）。

**历史不变**：`DomainSnapshotHash` 仍是 `tellurion.risk_snapshot_hash.v1`，
`TestGoldenVector_SnapshotHash` 的 `14ecab86…`、`risk/parameter_bounds_test.go` 的
`873523e7…`（旧四类 + `parameter_bounds` 必填 8 键）与 `broker/wire_test.go` 的 13 条 wire 向量
**全部零改动、断言未动**；`conformance/cases.json` 未改（无新跨仓语料，理由见下）。

- `risk`：`parameter_bounds` 补三个**可选**熔断阈值（I-V36.P2 / ADR-046 D5，**不新增第四族**）
  —— `max_drawdown_limit` / `daily_loss_limit`（`*float64`，`(0,1]`）、
  `consecutive_loss_limit`（`*int`，`>= 1`）；新增纯函数 `ParameterBounds.MissingCircuitThresholds()`。
  **未登记 ≠ 0**：缺键 / `null` 是 nil（消费方按保守默认并告警），显式 `0` 是非法值
  （比例阈值的 0 = 一有亏损就熔断，与「停用」语义相反）。契约不拍默认常数值 —— 默认松紧属
  消费侧策略。E-V36-1 的 contracts 腿判据 `go test ./risk -run TestCircuitParams` 本次成立。
- `risk`：新增 `BlacklistList.Hash()` —— 名单内容 `list_version_hash` 的**唯一**规范化编码
  （`symbol` 升序 → 固定字段序 JSON、三个时间折 UTC → 长度前缀帧；域标签
  `tellurion.risk_blacklist_list.v1` 逐字节冻结），配套 `BlacklistEntry` / `BlacklistList` /
  `BlacklistStatusActive` / `BlacklistStatusRemoved`。此前这份编码只有 core 一侧实现，
  risk 侧只校验 64 位小写 hex 格式 ⇒ 两支产出/校验方只要时区表示、条目顺序或字段序差一点，
  哈希就静默对不上，而两边各自的用例都会绿。黄金向量 `c25143ab…` 由 core 现实现实测取得
  （仓外临时模块调 `tellurion/pkg/risk.BlacklistList.Hash()`，退出码 0），**不是按本仓反推**。
- `domain`：`WalkForwardParams` 四个字段补 json tag `train_days` / `test_days` / `step_days` /
  `min_train_days`（不带 `omitempty`）。此前无 tag ⇒ `encoding/json` 只做字段名大小写不敏感
  匹配、不认下划线，`walk_forward_params` 被**整段静默丢弃**并按 250/60/60 跑；
  `DisallowUnknownFields` 也挡不住（它只拒结构体里完全没有的键）。core 侧曾用显式 DTO 绕开，
  本次把契约本身修好。
- **登记面**：`docs/API.md` §4 `risk/` 与 `domain/` 表补齐（含 7 个新符号的判据与错误语义）、
  §5.6 增两行编码口径；`docs/api-schema.md` 新增 §3.3（熔断阈值三态 / 名单 hash 编码口径 /
  `walk_forward_params` 键名）；`docs/api-surface.txt` 由 `check_surface_freeze -update` 重生成，
  `git diff --numstat` = `8 / 1`（1 行 `ParameterBounds` 结构体指纹改写 + 7 个新增符号 + 1 行新指纹）。
- **四条约守卫实测**（2026-12-01，本机）：`check_api_surface` 583/583 ✅、
  `check_surface_freeze` 572 行 = 572 ✅、`check_contract_shape` 0 项 ✅、
  `check_release_matrix` 0 项 ✅；`go build ./... && go vet ./... && go test ./... -count=1` 全 0。

### 为什么没有新语料

`conformance/cases.json` 是**三侧同测**的跨仓语料（契约 / core / agent 各自解析同一份）。
本批两个编码的消费方都不是这三侧：名单 hash 的校验方是 core `pkg/risk` 与 risk 服务，
熔断阈值的消费方同样是 core `pkg/risk`；把它们塞进 `cases.json` 只会让 core/agent 的加载腿
多出一条它们并不消费的用例。**真正的对拍腿**是两处跨仓证据：名单 hash 的黄金向量直接取自
core 现实现，`parameter_bounds` 的旧编码向量（`873523e7…`）钉住「必填 8 键结果不变」。

### 下游影响与 pin 链

- 纯加法 + 一处 tag 修正，**无编译破坏**：消费仓升 pin 即可用。
- **顺序是硬约束，先升读侧再产报文**（严格解码会拒未知字段；ADR-046 D2）：
  1. **先升读侧**：`tellurion`（core 的 `pkg/risk` 解析 `parameter_bounds` / 名单 hash 校验；
     `cmd/analysis` 读 `walk_forward_params`）与 `tellurion-risk`（`internal/rule` 的规则解析侧、
     名单写入前的自校验）先升到 `v0.13.0`；
  2. **后产报文/快照**：risk 侧产含熔断阈值的 `parameter_bounds` 规则与带 `list_version_hash`
     的名单；core 侧产 snake_case 的 WFA 请求与 `test_window_lock`。
- 仓序沿用本仓约定：**data → agent → core**，`risk` / `broker` / `orchestration` / `strategy`
  各自独立提交；未升 pin 的仓按 `v0.12.0` 读同一份报文不受影响（旧读者遇新键 fail-closed，
  表现为「规则不可用」而不是「降级放行」）。
- ⚠️ **读侧一处形态变化（如实登记）**：`WalkForwardParams` 的 marshal 键名由 `TrainDays` 形态
  改为 `train_days`。此前落盘 / 回传的 `test_window_lock` 报文在新版本下四个参数会解成 0，
  `OOSLock.Verify` 的 `digest` 比对会**报错拒跑**（不会静默按默认值跑）。需要保留旧锁档的部署，
  应在升级前重新签发锁。
- 发版前四条护栏全绿；`conformance/release_tag_test.go` 要求新 tag 里带 `conformance/cases.json`（本 tag 已带）。

## [v0.12.0] - 2026-12-01

MINOR 发版（纯加法：`broker/` 的两个订单结构各加一个**可选**字段）。解锁
`tellurion-broker:docs/TASKS.md` 的 `BROKER-V17-ARRIVAL-PRICE-PASSTHROUGH`（原 ⛔：contracts 无该字段）。

- `broker`：`OrderRequest` / `OrderState` 各新增 `ArrivalPrice *float64`（tag `json:"arrival_price,omitempty"`）。
  **未覆盖 ≠ 0**：缺键 / `null` 表示这笔订单没有到达价观测，消费方只能标「不可判定」，不得拿 0 当成本；
  「未提供」与「提供了 0」在序列化与反序列化两侧都可区分（指针三态），但 `0` 不是合法到达价（非 nil 必须 > 0 且有限）。
  语义与 core `pkg/ledger.PriceObservation` 的 `captured` 同义（ADR-048 D5：形状由账本定义，通道只回传）。
- **这是有意扩张，不是形状漂移**：缺省该字段时 wire 字节与 `v0.11.0` **逐字节一致**
  （`broker/wire_test.go` 13 条向量零改动），导出符号数 576 → 576（只增字段、不增符号），
  `docs/api-surface.txt` 的 `git diff --numstat` = `2 / 2`，恰好是 `OrderRequest` / `OrderState` 两行结构体指纹。
- 守卫更新：`docs/API.md` §4 `broker/` 表登记两个字段与「有意扩张」判据、§5.8 补 `arrival_price` 语义行；
  `docs/api-schema.md` 新增 §3.2.1；`docs/api-surface.txt` 由 `check_surface_freeze -update` 重生成。
  四条护栏实测：`check_api_surface` 576/576 ✅、`check_surface_freeze` 565 行 = 565 ✅、
  `check_contract_shape` 0 项 ✅、`check_release_matrix` 0 项 ✅。
- 语料：`conformance/broker_cases.json` 新增 `broker-order/limit-with-arrival-price`、
  `broker-order-state/filled-with-arrival-price` 两例（合计 12 例）；既有 10 例的期望字节零改动
  （那 10 例同时也是「缺省不写键」的反证）。
- 未加 `Fill` / `OrderAck`：到达价是**订单级**决策时点价格（core `FillLedgerEntry` 无该字段），
  往成交面加会冻出一个没有消费方的承诺。`OrderRequest`（调用方传入）+ `OrderState`（通道回带）是唯一一对。

### 下游影响与 pin 链

- 纯加法：无编译破坏（全仓 `OrderRequest` / `OrderState` 字面量均为**具名字段**，无位置化字面量），
  消费仓升 pin 即可用；未升 pin 的仓按 `v0.11.0` 读同一份报文不受影响（多出的键在 `DisallowUnknownFields`
  下会被拒 —— 所以顺序是**先升读侧，再产带 `arrival_price` 的报文**）。
- 解锁面：`tellurion-broker`（回传实现 + 升 pin）、`tellurion:pkg/ledger`（订单账消费）。
- 发版前四条护栏全绿；`conformance/release_tag_test.go` 要求新 tag 里带 `conformance/cases.json`（本 tag 已带）。

## [v0.11.0] - 2026-12-01

MINOR 发版（V2.0 W0 契约增量 + W1-01 三族齐备，纯加法，导出面 391 → 574 → 576 个符号）。
**历史不变**：旧快照的字段集、编码帧与域标签 `v1` 一字未动，`risk/snapshot_test.go` 的
`14ecab86…` golden 向量零改动。

- `domain/market`：新增静态核心 `MarketBar`（不可变，构造即冻结）+ `MarketBarFields` / `TradingStatus` / 单位词表 `PriceUnit` / `VolumeUnit` 与显式空值 `Optional[T]`（V-28.P1 / V-28.P5）；新增事件词汇 `MarketEvent` / `SignalEvent` / `OrderEvent` / `FillEvent` 与 `EventType` / `Event`（V-18.P1，ADR-044 D2 只此一套名字）。
- `domain`：新增 `FeatureKey[T]` / `FeatureCatalogEntry` / `FeatureCatalog` / `RegisterKey` / `Resolve[T]` / `DType` / `FeatureLifecycle`（V-28.P2 / V-19.P1）；新增 `TimedValue[T]`（V-23.P2）；新增 `ContractVersion` / `ContractKind` / `CheckCompatibility` / `ContractRegistry`（V-28.P3）；新增 `IntentEnvelope` / `EvidenceRef` / `TargetHolding` / `ParamPackageRef`（V-02.P2）。
- `run`：新增 `StrategyManifest` / `FeatureRequirement` / `ParamSchema` / `DataDependency` / `ParamType`（V-29.P1）。本包首次引入跨包 import（`domain` / `domain/market`），仍为纯 DTO + 纯函数校验，无 I/O。
- `risk`：`RuleType` 新增三个**可选**族 `parameter_bounds` / `governance_blacklist` / `overnight_budget`（V-33.P2 / V-31.P2 / V-32.P2，ADR-046 D1），与严格解码 `ParameterBounds` / `ParseParameterBounds`（V-33.P2）。**旧四类语义与编码不变**：`Snapshot.Hash` 对旧四类快照的输出与 `v0.10.0` 逐字节一致（`risk/snapshot_test.go` 的 `14ecab86…` 向量未改）；域标签仍是 `tellurion.risk_snapshot_hash.v1`，不升 v2。三族是可选族（至多一条/类/scope），旧读者的 `ValidateScope` 口径一个字没动。
- `engine`：`RunSpecInput` 新增可选 `StrategyManifestHash`（V-29.P4）。**空值不写帧**，历史 `run_spec_hash` 逐字节不变（ADR-047 D2）。
- `conformance`：`cases.json` 新增 `marketbar_shape` / `feature_key_shape` 两类语料，断言在 `conformance/marketbar_test.go`（V-28.P6）。
- 登记面：`docs/API.md` 机器核对区补 183 行，`docs/api-surface.txt` 由 `check_surface_freeze -update` 重生成。
- 裁决留痕：`docs/TASKS.md` 2026-11-30 的「本仓不新立单」按 2026-12-01 `v2-0-implementation-design.md` §2.2 W0 施工单执行（≥2 消费仓共用的形状才进本仓），见该文件 VR-28 条。

### 下游影响与 pin 链

- 纯加法：无编译破坏，消费仓升 pin 即可用上三族（旧读者不认识 `governance_blacklist` /
  `overnight_budget` 时会在 `Verify` 的未知类型分支 fail-closed —— 部署顺序仍是**先升读者，再产新族快照**）。
- 升 pin 顺序沿用本仓约定 **data → agent → core**，`risk` / `broker` / `orchestration` / `strategy`
  各自独立提交；core 与 agent 由伪版本改回 `v0.11.0` 正式 tag。
- 发版前 `go run ./tools/check_api_surface` / `check_surface_freeze` / `check_release_matrix` 三条全绿；
  `conformance/release_tag_test.go` 要求新 tag 里带 `conformance/cases.json`（本 tag 已带）。


## [v0.10.0] - 2026-11-11

MINOR 发版：三笔未发版的破坏性导出面收缩（CT-06-A / CT-06-B / CT-06-ALIAS-EXIT）一并发出，
另含 `risk/` 同步 scope 契约的纯加法。发版时导出面按 `check_api_surface` 实测为 387 个符号。

### 破坏性（CT-06-ALIAS-EXIT，2026-11-11）

- **破坏性：`domain.OHLCV` / `domain.Stock` / `domain.IndexDaily` / `domain.Split` / `domain.Dividend` / `domain.Fundamental`（6 个 type alias）→ 删除；改用 `domain/market.OHLCV` / `.Stock` / `.IndexDaily` / `.Split` / `.Dividend` / `.Fundamental`（同一实体，只需改前缀）。**
  依据：11 仓重跑（2026-11-11）实测六名经**根包别名**的真实编译残留 = **0**（dot-import 0、本地再别名 0；`"OHLCV"` 之类字符串字面量不依赖类型别名，不构成阻塞）。
  先修后删：`tellurion-agent` 的 6 处非归档引用同日改指 `market.*` / core 的 `domain.Portfolio`（`tellurion-agent:a6e7d02`）；`tellurion-data` 早已改 `market.Fundamental`。
  - **代码面**：`domain/types.go` 删别名块与 `market` import（只剩 `Direction` 族 + `MarketRegime`）；`domain/market_alias_test.go` 整文件删除；`domain/types_test.go` 删随别名走的 OHLCV / Stock 用例（实体在 `domain/market/types_test.go` 仍有覆盖）；`domain/market/doc.go` 改说明。
  - **登记面**：`docs/API.md` §4 删 6 行、§6 两处改写、§6.1 加「CT-06-ALIAS-EXIT 已执行」块；`docs/api-surface.txt` 由 `check_surface_freeze -update` 重生成（`git diff --numstat` = 0 / −6，恰好是 6 行别名指纹）。
  - **实测**：`check_api_surface` → 387 符号 / 登记 387；`check_surface_freeze` → 380 行 = 380；`check_contract_shape` / `check_release_matrix` 均 0；`go build ./...` / `go vet ./...` / `go test ./... -count=1` 全 0。
  - **下游影响**：`tellurion` / `tellurion-agent` / `tellurion-data` 仍 pin `v0.9.0`，因已不使用六名仍可编译；升 pin 归随 `v0.10.0` 发版后的 pin 链单（data → agent → core 顺序）。0.x 规则允许 breaking（删符号 = MINOR），本条随 `v0.10.0` 发出。

### 破坏性（CT-06-B，2026-11-10）

- **破坏性：`domain/` 根包里 63 个「只有 core 一个编译使用方」的登记符号 → 删除本仓导出，实类型迁入 `tellurion:pkg/domain`；另 3 个 0 使用方形状（`Sector` / `StockSector` / `StockIndustry`）与 `StrategyConfig` 直接删除、不在 core 重建。**
  依据：补裁 #12（contracts C4：本仓只留 ≥2 使用方的形状）+ 11 仓 grep / Go AST 复核；逐名处置见 `docs/API.md` §6.1 的「CT-06-B 已执行」块。
  - **迁回 core**（实类型物理搬家；market 别名在 core 侧同形重建）：`Signal` / `Order` / `Position` / `Portfolio` / `RiskMetrics` /
    `TargetPosition` / `PositionSize` / `StopLossEvent` / `RiskManager` / `OrderType` 族；`BacktestParams`；
    `FactorKernel` / `FactorCaliber` / `FactorDefinition` / `FactorRegistration` / `FactorMiningRecord` / `FactorOutput` /
    `FactorCacheEntry` / `FactorReturn` / `ICEntry` / `BuiltinFactorDefinitions`；
    `ScreenFilters` / `ScreenRequest` / `ScreenResult` / `SWIndustryNode` / `RelationIndustryMember` / `SupplyChainEdge` /
    `IndustryVitality` / `ETFConstituent` / `FundamentalsDetailRow` / `ExecutionConfig` / `DefaultExecutionConfig`。
  - **删除且不重建**：`StrategyConfig`；`Sector` / `StockSector` / `StockIndustry`（`domain/sector.go` 整文件）；
    `IndexConstituent` / `FundamentalData` 两个**根别名**（实体仍在 `domain/market/`）。
  - **保留**：6 个 market 别名（`Fundamental` 仍被 `tellurion-data` 直接使用；已于 2026-11-11 由 CT-06-ALIAS-EXIT 全部删除，见上条）；`FactorMarketActivity`（`FactorType` 名册成员）；
    `MacroSeries` / `MarketActivity`（core + `tellurion-data`）；`BuiltinFactorHypotheses`（core + agent）。
  - **实测**：`go run ./tools/check_api_surface` → 391 符号 / 登记 391（改前 457）；冻结基线
    `git diff --numstat docs/api-surface.txt` → 0 / −63（447 → 384 行）；`docs/API.md` §4 删 66 条失效登记行。
    本仓 `domain/` 删 14 个文件（13 个迁出 + `sector.go`），`types.go` / `backtest.go` / `factor.go` 收缩。
  - **下游影响**：core 侧调用点已同批切至 `tellurion/pkg/domain`（core 仓同笔 commit）。core 当前仍 pin `v0.9.0`，
    在 bump 到含本条目的版本前，core `internal/repoguard/contract_identity_test.go` 的腿 C 以「版本滞后」白名单
    临时登记这批同名类型；**bump 后必须删除，反向棘轮会判红**。0.x 版本规则允许 breaking（删符号 = MINOR），
    本条随 `v0.10.0` 发出。

### 破坏性（CT-06-A，2026-11-09）

- **破坏性：`domain.BuiltinHypothesisFor`（func）— 删除 → 由唯一使用方 `tellurion-agent` 本地私有实现 `builtinHypothesisFor` 承接。**
  依据：11 仓重跑 + Go AST 复核，该符号只有 `tellurion-agent` 一个编译使用方，不满足准入规则 C4（≥2 使用方）。
  内置表 `domain.BuiltinFactorHypotheses` 仍有 core + agent 两个使用方，**保留不迁**。
  0.x 版本规则允许 breaking（删符号 = MINOR），本条随 `v0.10.0` 发出；`docs/API.md` §4/§6.1 与
  `docs/api-surface.txt` 已同步。

### 新增（risk 契约，2026-11-11）

- **`risk/` 同步 scope 契约（纯加法，既有符号与编码一字未动）**：新增
  `Scope.ProcessLevel()` 与 `Snapshot.ValidateScope(scope)`，把 2026-11-11 主任裁决的正式口径
  编码成纯函数 / 纯结构校验：
  - `global → strategy` 是**正常优先级回退**（global 组合级基线，strategy 单策略覆盖），
    `account` / `symbol` 不参与进程级策略源；
  - 选中 scope 内**四类规则各恰好一条**，缺一类或同类多条 ⇒ 拒（`ErrInvalidParams`），
    未知 scope / type ⇒ `ErrInvalidScope` / `ErrInvalidRuleType`。
- **边界不变**：`ForScope` 的 fallback 选择、`params` 的冻结词典严格解码仍属服务策略（CT-03 ④）；
  本包只做结构判定，不做 decode / 默认值 / 进程内索引。
- **下游影响**：纯加法、无编译破坏，**不需要即时升 pin**；`tellurion-risk` / core 可在 `v0.10.0` 发版后选用。`docs/API.md` §4 与 `docs/api-surface.txt` 已同步。

## [v0.9.0] - 2026-11-07

MINOR 发版：CT-05 新增 `broker/` 包（**只增不改**），导出面 427 → 458
（+31：12 个 `const` + 12 个 struct + 3 个枚举类型 + 4 个谓词方法），冻结基线 417 → 448 行
（`git diff --numstat docs/api-surface.txt` 实测 +31 / −0）。既有六个包一字未动。

### 新增（MINOR 级：新包）

- **CT-05（2026-11-07）：`broker/` —— 把 broker 的订单 / 成交 / 账户 wire 形状收成唯一实现。**
  - 13 个类型（`Side` / `OrderType` / `OrderStatus` + 12 个 struct）与 12 个常量、4 个谓词方法
    （`Side.Valid` / `OrderType.Valid` / `OrderStatus.Valid` / `OrderStatus.Terminal`）。
  - **字节来源**：期望值由 `tellurion-broker:internal/gateway` 的生产类型 `json.Marshal` 打出后
    逐字节抄入 `broker/wire_test.go` 与 `conformance/broker_cases.json`（10 例）；不是按契约侧反推。
  - **不迁**：XTP 适配器内部类型、`OrderRequest.Fingerprint`（仓储幂等规则）、12 个契约哨兵
    （进程内错误值）；`quantity` 整股 `int` / `Side` 两值 / `OrderType` 两值与 `domain/` 的差异
    写进 `docs/api-schema.md` §3.2，**禁止**类型别名抹平。
  - **未随本单落（如实）**：`tellurion-broker` 删本地形状改引本包**未执行**——tag 未 push，
    `go get` 解析不到；解除前置后由 broker 一笔做，判据是报文快照逐字节一致。

## [v0.8.0] - 2026-11-07

MINOR 发版：CT-04 新增 `run/` 包（**只增不改**）＋ CT-06 回收 `domain/` 根包 0 使用方导出面
（**破坏性**，见本节末）。导出面 418 → 427（+9：2 个 `const` + 6 个 struct + 1 个纯函数），
冻结基线 408 → 417 行（`git diff --numstat docs/api-surface.txt` 实测 +9 / −0）。
既有六个包除 CT-06 的删除外一字未动。

### 新增（MINOR 级：新包）

- **CT-04 契约腿（2026-11-07）**：`run/` —— 把编排仓已在三处**手写复刻**的 wire 形状收成唯一实现：
  - `ClaimView` 七字段（`claimView` 镜像；`ParentJobID` 带 `omitempty`，普通 run 不出现该键）。
  - `ProvenanceView` 十五字段（`provenanceView` 镜像；六个可空字段**出 `null` 而不是省略键**）。
    core `docs/openapi.yaml` 的 `BacktestProvenance` 原文 `must not drift`，本包把它变成机械判据。
  - `ParentSubmitRequest` / `ParentBatchRequest` / `ParentWalkForwardRequest` / `ParentWindows`
    （`parentSubmitRequest` 族镜像；`kind` 决定 batch / walkforward 二选一，契约不猜）。
  - `ChildKeyPrefix = "parent"` / `ChildKeySeparator = ":"` / `ChildIdempotencyKey(parentID, childIndex)`
    —— 纯函数 `parent:<parent_job_id>:<child_index>`，逐字节对齐编排仓。
    **⚠️ 改此派生规则 = MAJOR**（全部子 run 的幂等身份改变）。
  - **对拍**：三份形状的 wire 字节由生产侧形状独立重建（字面量），`run/run_test.go` 逐字节断言；
    `conformance/run_cases.json` 是单独一份语料（与 `cases.json` 同形，但 core / agent 的加载器
    只认 `contracts` / `core` / `agent` 三侧，混入新侧会卡住下游 pin 升级），期望值由本仓实现产出后写死。
  - **不迁**（按 CT-04 ④）：`RunRecord` / `ParentRecord` / `WorkerRecord`（队列与租约状态机）、
    `jobView` / `parentView` / `parentChildView` / `parentCountsView`（编排读面投影）、
    `ArtifactStore`（带写语义）、`run_artifacts` DDL。包内零 I/O、零时钟、零 decode。
  - **未随本单落（如实）**：orchestration 改别名、core `orchestrationworker` 改用契约类型、
    analytics 提交报文改用契约类型，都是各自仓的单（CT-04 ⑥）；本单落地时三处仍各自持有副本。
    下游 pin 升级未执行（`go get` 要求 tag 已在远端）。

### 破坏性（CT-06，已随本版发出）

- **CT-06（2026-11-07）：回收 `domain/` 根包 0 使用方导出面，导出符号 487 → 418（−69）。**
  - 取证：`domain/` 根包 176 符号折 119 个根名，逐一在 11 个同级仓（`tellurion*`，排除本仓，
    `*.go` 含测试，仅统计导入 `contracts/domain` 的文件）grep `\bdomain\.<Name>\b`。
    逐名出处见 `docs/API.md` §6.1。
  - **破坏性：删除公司行为族 68 符号** —— `CorporateAction`、`ActionType`、
    `CashDividend` / `BonusShare` / `CorporateActionSplit` / `RightsIssue` / `Placement`、
    `ActionEngine`、`ApplyResult` / `ApplyOutcome` 及其构造函数 / 方法（`domain/corporate_action.go`
    整文件与测试同删）。11 仓实测 **0 使用方**。
  - **破坏性：删除 `domain.MarketDataProvider` 别名 1 符号**（实体 `domain/market.Provider` 保留；
    11 仓实测 0 使用方）。
  - 版本规则口径：README 明确 0.x 阶段**没有**「deprecated 至少保留 1 个 MINOR 周期」的义务，
    故本单直接删净，不先标 Deprecated；发版时按 0.x breaking → MINOR 记入下一 MINOR。
  - **未随本单落（如实）**：61 个根名只有 1 个使用方（`tellurion` 60 + `tellurion-agent` 1），
    按 CT-06 ② 应迁回该使用方仓；迁回须改其它仓并删本仓公共符号，超出本单「只改本仓」边界，
    已在 §6.1 登记「迁回（待跨仓单）」，本轮不执行。`CaliberRank` / `CaliberRaw` 虽 0 外部引用，
    但属 `FactorCaliber` 封闭词表且被 `Valid()` 依赖，保留不改语义。

## [v0.7.0] - 2026-11-07

MINOR 发版：CT-03 新增 `risk/` 包（**只增不改**），导出面 465 → 487
（+22：1 个 `const` 域标签 + 1 个 `const` 体积上限 + 2 个枚举 `type` + 8 个枚举 `const`
+ 2 个 struct + 4 个 `var` 哨兵 + 4 个方法），冻结基线 448 → 470 行（`git diff --numstat` 实测 +22 / −0）。
无破坏性变更；既有五个包一字未动。

### 新增（MINOR 级：新包）

- **CT-03 契约腿（2026-11-07）**：`risk/` —— 把风控规则快照的**形状与 hash 算法**收成跨仓唯一实现，
  任何消费方 `import` 一次就能算出与 risk 逐字节相同的 `risk_rules_hash`。
  - `Snapshot` 三字段（`RiskRulesHash` / `Rules` / `CreatedAt`）+ `Clone()` / `Hash()` / `Verify()`；
    `SnapshotRule` 六字段（`RuleID` / `Revision` / `Scope` / `Type` / `Params` / `VersionHash`）。
  - 冻结词表：`RuleType`（`position_sizing` / `stop_loss` / `regime` / `take_profit`）、
    `Scope`（`global` / `account` / `strategy` / `symbol`）+ `Scope.Valid()`。
  - `DomainSnapshotHash = "tellurion.risk_snapshot_hash.v1"`（逐字节不动；改 = 全历史 hash 作废）；
    `MaxParamsBytes = 65536`（⚠️ 与 `engine/` 的 4096 **同名不同值不同义**，禁止「统一」）。
  - 4 个跨仓哨兵：`ErrInvalidRuleType` / `ErrInvalidScope` / `ErrInvalidParams` / `ErrSnapshotMismatch`，
    **文案与 risk 逐字一致**；服务私有 7 哨兵不迁。
  - **编码逐字节搬运**：域标签裸写一行 + `\n`、长度前缀帧 `len(key):key=len(value):value\n`、
    按 `rule_id` 升序且重复即拒、参数 `UseNumber` 解码后 `json.Marshal`。**禁止**改用
    `engine.NewCanonical`（帧结构 / 域标签 / 参数规范化三处都不同；换 = `quant.run_provenance`
    与 `run.run_artifacts` 两处锚点同时失效）。
  - **对拍**：固定向量 `14ecab865bebaef54052354b63caa5d351f533ab112e1a29a9dcad3707955c5b`
    （由 `tellurion-risk` 内真实调用 `rule.SnapshotHash` 取得，2026-11-07 退出码 0）+
    `TestSnapshotHash_MatchesRiskRepoEncoding` 逐行重建 risk 侧编码并断言同 hex。
  - **不迁**（按 CT-03 ④）：`Bundle` / `ParseBundle` / `ForScope` 带 decode、默认值填充与进程内索引；
    它们属服务策略，进契约就把实现冻进底座。
  - 随单护栏：`tools/check_contract_shape` 的 `contractRoots` 四根 → 五根（+`risk`），
    夹具新增「risk 命名红」用例、缺根红期望补 `risk/`。
  - **未随本单落（如实）**：risk 侧改别名与 `tellurion-risk:docs/ARCHITECTURE.md:85` 判据订正归 risk 仓；
    core 的 `bundle → RiskPolicy` 接线归 `tellurion:SVC-CORE-RISK-RETIRE`；core / risk / agent 的 pin 升级
    **未执行**（tag 未 push，`go get` 拉不到）。⇒ 本包今天**零 import**，有意取舍见 `docs/API.md` §5.6。

## [v0.6.0] - 2026-10-24

MINOR 发版：QT-40 X1a 新增 `dataprotocol/` 包（**只增不改**），导出面 447 → 465
（+18：1 个 `type` + 2 个方法 + 15 个 `const`），冻结基线 430 → 448 行（`git diff --numstat` 实测 +18 / −0）。
无破坏性变更；既有四个包一字未动。

### 新增（MINOR 级：新包）

- **QT-40 X1a 契约腿（2026-10-24）**：`dataprotocol/` —— 把三处**已在漂**的同名形状收成一份共享定义
  （`tellurion-data:internal/ingest/point.go` 带 `VisibleAt`、`tellurion:pkg/data/source/unified.go`
  有 `DeduplicateKey()`、`tellurion:pkg/storage/bulk_insert.go` 因 import 成环另抄一份）。
  - `UnifiedDataPoint` **七字段**：`Symbol` / `TradeTime` / `Source` / `DataType` / `Data` / `IngestTime` / `VisibleAt`
    （字段顺序与 data 镜像一致，`VisibleAt` 末位）。`Data` 是 `map[string]interface{}`（JSONB 逃生阀），
    `DataType` 仍是裸 `string`（具名化会碰 wire，等 X1b 的 schema 冻结）。
  - `ToJSON()` —— `json.Marshal(Data)`；`DeduplicateKey()` —— `Symbol|DataType|TradeTime`（UTC，RFC3339Nano），
    **Source 不入键**（fallback 链可能多源同一数据，留哪条由调用方裁决）。
  - 15 个 `DataType*` 常量：与 core / data 的现取值**逐字一致**；字面量就是表路由，改一个值 = 数据静默落错表。
  - **不提供构造器、不读时钟**：`IngestTime` 必须由调用方注入（ADR-0004；core 版构造器读 `time.Now()` 是这次
    不迁构造器的直接原因）。**不重复 `TimeSemantics`**（它住 `domain/market`）；**不落 `Aggregator`**
    （今天无实现、无消费方，随 X1b 定形）。
  - 裁决：`docs/API.md` §8 #4 定 **(a) 先迁**；判据是「第二份独立实现已经存在」，不是「第二个 import」。
    形状与本包语义见 §4 / §5.5。向量由 `dataprotocol_test.go` 钉死（含 core 的既有向量
    `AAPL|global_ohlcv|2026-05-14T09:30:00Z`）。
  - **未随本单落（如实）**：core 删两份副本、data 镜像改 import、storage 列布局的对表测试，
    都归各自仓的单；在那之前三份形状仍并存。本仓只交付类型、向量与登记。

## [v0.5.0] - 2026-10-24

MINOR 发版：QT-22 把 `version_hash` 的 canonical 集合收进契约（**只增不改**），导出面 443 → 447
（+4：1 个 frozen `const` + 1 个 `type` + 2 个方法），冻结基线 426 → 430 行（`git diff --numstat` 实测 +4 / −0）。
无破坏性变更；既有六条域标签与 `run_spec_hash` / `dataset_snapshot_hash` 的编码一字未动。

### 新增（MINOR 级：加导出符号）

- **QT-22 契约腿（2026-10-24）**：`engine/provenance.go` 增 `StrategyVersionInput`（六字段
  `StrategyID` / `Carrier` / `ABIVersion` / `Scope` / `Entry` / `Source`）+ `Hash()` / `MustHash()`；
  `engine/canonical.go` 增 `DomainStrategyVersionHash = "tellurion.strategy_version_hash.v1"`。
  - **集合已裁死，不许就地改**：`strategy_id + carrier + abi_version + scope + entry + source`。
    **不含** `capability`（只参与市场路由，不改变源码语义）；**不含** `params_defaults`
    （资产服务今天没有该字段，零生产者；要进必须升 `v2` 域标签并走双标签过渡）。
  - **不复用 `DomainParamsHash`**：`params_hash` 是生效参数指纹，`version_hash` 是源码版本身份；
    同域会让「只比参数」的查询误命中换了源码版本的资产。
  - **与 `tellurion-strategy` 对拍**：`StrategyVersionInput` 与
    `tellurion-strategy:internal/asset/hash.go` 的 `VersionInput` **逐字段、逐顺序一致**；
    `TestStrategyVersionInput_MatchesStrategyRepoEncoding` 逐行重建 strategy 侧编码并断言同 hex，
    `TestGoldenVector_StrategyVersionHash` 钉住固定向量
    `0e6ad53637ce43742804fe325d97b6799372fe03319f1020fc26f0d748d68412`（输入：`s1` / `wasm` /
    `on_bar/1` / `symbol` / `OnBar` / `x`）。
  - **未随本单落（如实）**：`tellurion-strategy` 侧把本地 `DomainStrategyVersionHash` / `VersionInput`
    改为本仓别名（资产服务收编腿归 G4 / G13 通知腿）；`params_defaults` 的 `v2` 立项条件见
    [`docs/design/qt22-version-hash-decision-material.md`](docs/design/qt22-version-hash-decision-material.md) §3。
    本仓只交付 canonical 定义、向量与登记，**不改 core/strategy 源码**。

## [v0.4.0] - 2026-10-24

MINOR 发版：两笔**只增不改**的契约腿（QT-20 参数投递入口 + QT-41b ④ 编译 / 资产错误族），导出面 439 → 443（+4 哨兵 `var`；两个结构体各 +1 可选字段，字段不计符号数），冻结基线 422 → 426 行（`git diff --numstat` 实测 +4 / −2：两条 struct 行因字段增加而改写）。无破坏性变更；`SignalWeight` / `ResultSpec` 冻结面一字未动。

### 新增（MINOR 级：加导出符号 / 加可选字段）

- **QT-20 契约腿（2026-10-24）**：`engine/contracts.go` 的 `BacktestRequest` 增两个可选字段——
  - `StrategyRef string`（`json:"strategy_ref,omitempty"`）：wire 形态与 `engine/provenance.go` 的 `ParseStrategyRef` / `StrategyRef.String()` **互逆**（`id` 或 `id@hash`），**不新增第二种引用形状**；`ValidateRunSpec` 只做形状校验（`errors.Is(err, ErrStrategyRefMalformed)` 可判），「该 id 是否存在、解析成哪个 hash」属资产服务查表。
  - `StrategyParams map[string]any`（`json:"strategy_params,omitempty"`）：**浅层对象**，值必须是标量（string / number / bool / null）；嵌套对象或数组在 `ValidateRunSpec` 拒绝并点名键。**未知键清单不复制进本仓**（J2：那属于 core 的策略 manifest，契约层只做形状 / 类型校验；合并 defaults ⊕ 覆写与取值域归执行侧）。
  - `domain/backtest.go` 的 `BacktestParams` 增 `Params map[string]any`（`json:"params,omitempty"`）：**实际生效参数**，字段名对齐 core `RunMeta.Params`；与 `FillTiming` / `Kernel` 同一条纪律——记录执行侧解析后的值，引擎不猜。
  - 存量行为不变：两个字段带 `omitempty`，`TestRunSpec_LegacyRequestSerializationUnchanged` 的逐字节 golden 仍绿。
  - **未随本单落（如实）**：请求字段的消费（生效参数合并、未知键 400、`RunMeta.Params` 投递、各入口接线）在 core **G1-QT-20**；本仓只交付形状与形状校验。
- **QT-41b ④ 错误族契约腿（2026-10-24）**：`engine/execution_errors.go` 增四个跨仓可识别哨兵——`ErrCompileFailed` / `ErrCompileUnavailable` / `ErrSourceTooLarge` / `ErrArtifactTooLarge`，名字与语义（含错误文案）逐字取自 `tellurion-strategy:internal/asset/errors.go`，`errors.Is` 可判、`%w` 保链、四条互不命中。迁入判据只有一条：**跨仓消费方必须能识别**（agent 生成闭环要把「编译失败」与「服务没配好」分开、core 取 artifact 要分「fetch 失败 / 超限 / 没有这个版本」、orchestration 要判可重试性），且不能为此 import 资产服务的实现包。**私有哨兵不迁**（`ErrStrategyNotFound` / `ErrStrategyExists` / `ErrVersionNotFound` / `ErrInvalidTransition` / `ErrJobNotFound` 等只看 HTTP status + wire code）。
  - **过渡态（如实）**：`tellurion-strategy:internal/asset` 今天仍自己定义这四个值；该仓升 pin 后改为本包别名（G13 的通知腿）。两边同名同义，不是两份真相。

## [v0.3.0] - 2026-10-23

MINOR 发版：QT-10 的契约腿（策略执行错误分级，**只增不改**），导出面 435 → 439（+4：3 个哨兵 `var` + 1 个 **frozen** `const`），冻结基线同步重生成（418 → 422 行，`git diff --numstat` 实测 **+4 / −0**）。无破坏性变更。

### 新增（MINOR 级：加导出符号）

- **QT-10 ③-① 契约腿（2026-10-23）**：新增 `engine/execution_errors.go` 的三类执行错误哨兵 **`ErrDataGap` / `ErrStrategyFault` / `ErrContractBreach`**（3 个 `var`，均 stable，`errors.Is` 可判 + `%w` 保链），与 `engine/validity.go` 的稳定 Code **`CodeDataGapSkipped`**（`const`，**frozen**，`data_gap_skipped`）。语义：数据缺口 → 跳过当天 + 写 `invalid_reasons`、run 继续、终态 `invalid`；策略故障（wasm trap / 非法信号 / 预算超限 / artifact 校验失败）与契约违规（前视 / 未知参数 / abi 不符）→ **终止 run**、`status=failed`。落点在本仓的理由是生产者（provider / wasm 宿主）与消费者（引擎 / job / AI 管线）分属不同模块，哨兵必须在两侧之间可 import 且不成环（`errors/` 不独立成包按 [`adr/0003`](docs/adr/0003-哨兵与-abi-不独立成包.md)）。
  - ⚠️ **`status` 仍是冻结三值**（`completed` / `invalid` / `failed`）：本单只落**映射规则**与一个新 Code，**没有也不引入第四值**（QT-10 ④、QT-63 ④ 两处明文）。钉子：`TestResultSpecStatusSetStaysThreeValued`；另有一条 `TestCheckValidityNeverEmitsDataGapSkipped` 证明新 Code 走既有通道、不由纯函数伪造产出。
  - **版本取 MINOR（`v0.3.0`）而非派工原文的 `v0.2.1`，理由登记在此**：本仓 README 版本规则表明写「新增导出符号 = MINOR」，同型先例是上面的 `v0.2.0`（+6 符号记 MINOR）；PATCH 那一行写的是「文档 / 注释 / 无行为修正」，套不上。派工另要求「兼容矩阵加 `v0.2.1` 行」——**实测不可执行**：矩阵按版本**序列** `vX.Y` 建行（QT-19 ③-③），注入那一行后 `go run ./tools/check_release_matrix` 当场红「矩阵里序列 v0.2 有多行」（EXIT=1，已逐字节还原）。两条合起来按规则表落到 `v0.3.0` + 新增 `v0.3` 序列行。护栏不核 bump 档位，所以这一条只能靠账来拦。
  - **未随本单落（如实）**：① **归类腿**（QT-10 ③-②：底层错误往哪一类包）与**状态映射腿**（③-③：`RunBacktest` 在哪条分支 `EndRun`）在 **core**，今天 core 的 provider 仍可能返回未分类 error——`docs/API.md` §3 与 `docs/api-schema.md` §1.3 的注已按此改成「对生产者是验收标准、对消费方才是现状」；② `session_terminated` 今天定义在 core `pkg/sandbox/wasm/replay.go:42`（QT-15 落沙箱层时自带），**未迁本仓**，收编与否归 core 侧裁决（登记见 `docs/API.md` §5.3）。

## [v0.2.0] - 2026-10-23

MINOR 发版：两个只增不改的契约腿随同一 tag 分发，导出面 429 → 435（+6：1 个 frozen 常量 + 2 类型 + 1 方法 + 2 哨兵错误），冻结基线同步重生成（412 → 418 行）。无破坏性变更。

### 新增（MINOR 级：加导出符号）

- **QT-16 契约腿（2026-10-23）**：新增 `engine/DomainRunIdentityHash`（const，**frozen**）——检查点身份复合域标签 `"tellurion.run_identity_hash.v1"`，覆盖 `{run_universe_hash, scope, shard_key, param_effective_hash}` 四分量（p0-round2-review N3 冻结设计 + w1-repo-ownership §2.5 裁决：常量住 contracts，计算函数留 core `pkg/strategy`，消费方只有 core）。
- **QT-62 契约腿（2026-10-23）**：新增宿主区 × 模块静态数据重叠判定族（5 个符号，全部 stable）——`StaticDataSegment` / `StaticDataImage` / `HostRegionDeclaration.CheckAgainstStaticData` / `ErrHostRegionOverlapsData` / `ErrHostRegionDataUnprovable`。权威定则：模块静态数据 = Data section（id=11）活动段并集、宿主区 = 三个导出 global 的声明，两者都出自 artifact 自身 ⇒ 相交即拒绝，不重排地址、不缩区间；`Unprovable` 非空必须 fail-closed（读不懂 ≠ 没风险）。零长段不算重叠，区间算术 uint64 不绕回。QT-01 的冻结面（符号名 / i32 类型 / 下界 / 对齐 / 上限）一字未动。

## [v0.1.1] - 2026-10-23

QT-09 的随仓交付物随 tag 分发（本节内容自 `[Unreleased]` 搬入）。**版本取 PATCH（`v0.1.0` → `v0.1.1`）**：本批全部是仓内自查工具 / 示例 / 语料，**导出面零变化**（仍 429/429，冻结基线 412 行），下游 import 的任何符号的形状与语义都没动。`conformance/` 虽是新包，但刻意零导出符号（见 `conformance/cases.go` 头注释），它不改变兼容面 —— 它改变的是**发布物**：`v0.1.0` 的 tag 树里 `conformance/` 命中 0 个文件，而 core（`tellurion:pkg/conformance`）与 agent（`tellurion-agent:internal/conformance`）两侧的腿按 pin 的版本读同一份 `cases.json` 且约定定位失败一律 `t.Fatalf`，所以下游升 tag 之前必须先把语料打进去（C1）。

### 变更（PATCH 级：仓内自查工具、示例与文档，不改导出面）

- **QT-09（2026-10-23，本仓侧）**：新增三条随仓护栏与一份冻结基线，导出面零变化（仍 429/429）：
  - ⑤ `tools/check_contract_shape`：`domain/` `engine/` `fees/` 出现导出的 `*Config`/`*Options`/`*Impl` 形状名、或任何非测试源文件 import 数据库/驱动包即红；扫不到 Go 包或三条契约根目录缺任一同样红。ADR-0002 的在册例外做成**显式白名单**（逐符号写理由）。
  - surface 冻结：`tools/check_surface_freeze` + `docs/api-surface.txt`（412 行形状指纹：函数签名 / 结构体字段 / 接口方法 / 底层类型 / const·var）。改签名、改字段、增删符号都红；`-update` 重生成。与 `check_api_surface` 组成「登记 + 基线」双门。
  - ④ `.github/PULL_REQUEST_TEMPLATE.md`（四个必填段落）+ `tools/check_pr_body`（只在 `pull_request` 事件跑，其他事件由 CI `if:` 显式跳过）。
  - ② `examples/marketprovider` / `examples/enginerunner`：两个跨仓 port 的最小可编译用法（`package main`，不计入导出面），清单见 `examples/README.md`。
  - 以上全部接进 `.github/workflows/ci.yml`；README 快速开始、AGENTS、docs/README 的变更触发表同步。
- **QT-09 ③（2026-10-23，本仓侧）**：新增 `conformance/` —— 跨仓契约一致性语料 `cases.json`（33 条 / 9 kind）+ 契约侧自检腿。同一组用例分别喂给契约仓、core（`tellurion:pkg/conformance`）与 agent（`tellurion-agent:internal/conformance`），任一侧默认值或语义漂移即红（历史漂移点：agent 曾把滑点写成 0.001、佣金写成 0.00025）。语料是唯一真相，三侧各自读同一份 JSON（不共享加载器，解析漂移也在比对范围内）。本包**零导出符号**，导出面仍 429/429、冻结基线仍 412 行。
- **工具单测（2026-10-23）**：`tools/check_contract_shape` / `check_surface_freeze` / `check_pr_body` 各补一组表驱动单测（33 个用例），逐条红腿独立断言 + 破坏自证；三个工具的 `options.out` 由 `*os.File` 改为 `io.Writer`（零行为变化）以便注入 `bytes.Buffer`。

## [v0.1.0] - 2026-10-23

S1 落码首版（QT-05 ③-①，本仓侧）：`fees/` + `domain/market/` + `domain/` + `engine/` 四个库包，
**429 个导出符号**全部登记进 `docs/API.md` §4。0.x 阶段按 README 版本规则允许 breaking，逐条见下。

### 新增（MINOR 级：加包 / 加导出符号）

- **QT-05 ③-①（2026-10-22，本仓侧已完成）**：新增 **`fees/`** 包（13 个导出符号，已登记进 `docs/API.md` §4）——自 `tellurion:pkg/fees` **迁入（代码逐字）**。搬运与改注释分两步、各自取证：① 拷贝落地时 `ashare.go` / `ashare_test.go` 与 core 侧 **sha256 逐字节相同**（证明搬运无损）；② 随后只改注释（跨仓路径改 `repo:path`；另订正 `Validate` 注释里与实现不符的区间 `(0, 0.05)` → `[0, 0.05)` 和「被 OrderManager 调用」的失实描述），**代码行零差异**（用「剥掉全部注释行再 diff」验证，两个文件退出码均为 0）。落地后 `ashare.go` 比 core 原文多 12 行，多出的全是注释（包注释 + `Validate` 区间/调用方描述的订正）。
  - 迁入面：7 个费率常量（`Default*` / `FixedSlippageRate`）、`StampTaxCutDate`、`StampTaxRateFor`（按成交日取档的**唯一**比较点）、`AShareFees` + `DefaultAShareFees` / `ApplyDefaults` / `Validate`。
  - **裁决 `docs/API.md` §8 #3**：整包迁入，包括三个「看起来像行为」的函数。依据是实测——`tellurion:pkg/fees` **零算术**，算钱在 `tellurion:pkg/backtest/tracker` 与 `tellurion:pkg/live/mock_trader.go`；把 `StampTaxRateFor` 留在 core 会拆散「削减日只在一处比较」这条不变量。
  - 第三方依赖：**零新增**（`fees` 的测试只用标准库）。本仓 `go.mod` 未变。
  - ⚠️ 登记在案的形状代价：`StampTaxCutDate` 是**导出 `var`**（`time.Time` 做不了 const），进程内可被导入方改写；本次按 QT-05 ④「不改任何业务逻辑」没动它，下游只读。

- **QT-05 ③-①（2026-10-22，本仓侧已完成）**：新增 **`domain/market/`** 包（46 个导出符号，已登记进 `docs/API.md` §4）——自 `tellurion:pkg/domain/market` **迁入（代码逐字）**。7 个文件落地时 sha256 逐字节相同；随后只改注释里的跨仓路径为 `repo:path` 形式，剥掉全部注释行再 diff，**七个文件退出码全 0**（代码行零差异）。
  - 迁入面：行情值对象（`OHLCV` / `Stock` / `Fundamental` / `FundamentalData` / `Split` / `Dividend` / `IndexDaily` / `IndexConstituent`）+ 频率词表（`Frequency` / `FrequencySpec`）+ 时间语义与 PIT 原语（`TimeSemantics` / `AsiaShanghai` / `DailyVisibleAt` / `IntradayVisibleAt` / `OHLCV.VisibleBy`）+ `Provider` 接口（5 个方法）。
  - 稳定性：字面量词表（`Frequency` / `FrequencySpec` / `TimeSemantics` 及各自常量）标 **frozen**——取值与 nt-sidecar `sidecar/mapping.py` 逐字对齐，改字面量 = 同时改 Python 侧；`OHLCV` / `Fundamental` 的字段集也标 **frozen**（**SPEC 互锁**：core 的 `pkg/domain/spec_drift_test.go` 与 `tellurion:docs/SPEC.md` 双向比对，那条测试**刻意留 core**，core 侧改依赖后改为 import 本包）。
  - 第三方依赖：**零新增**（本包只用标准库，测试也不用 testify）。本仓 `go.mod` 仍只有 module 行。

- **QT-05 ③-①（2026-10-22，本仓侧已完成）**：新增 **`domain/`** 包（176 个导出符号，已登记进 `docs/API.md` §4）——自 `tellurion:pkg/domain` 迁入（23 文件：16 非测试 + 7 测试）。**这不是逐字等价迁**，刻意改动只有三类，且逐项留痕：
  - ① import 换成本仓路径（`domain/market`、`fees`）；
  - ② **删掉 5 个零引用的部署配置类型**：`Config` / `DatabaseConfig` / `RedisConfig` / `ServiceConfig` / `TushareConfig`——core 与 agent 实测 **0 引用**（连 core 自己都不用），`Config` 还带 `Password` 字段。裁决记录：[`docs/adr/0002-config-族的边界处置.md`](docs/adr/0002-config-族的边界处置.md)；core 侧随切换依赖那次 commit 一并删除（0 调用点）。**破坏性：`domain.Config` / `domain.DatabaseConfig` / `domain.RedisConfig` / `domain.ServiceConfig` / `domain.TushareConfig` → 移除**（本仓不提供；core 侧删除后彻底消失——今天无使用方，故无实际迁移成本）。
  - ③ 随之删掉只为它们存在、且断言恒真的 `TestConfig_Types`。
  - **等价性证据**：剥注释 + 归一化 import 后，20/23 文件与 core 完全相同；`execution_test.go` 只差 gofmt 的 import 顺序；`types.go` / `types_test.go` 只差被删的那两段（−31 / −24 行）。
  - 稳定性：领域词汇（信号/订单/持仓/组合/公司行为/因子名册/回测结果）标 stable；core-only 数据族标 experimental + 进 QT-05 ③-⑨ 回收清单（2026-10-22 重测：119 个根名，agent import 38 个，0 命中 81）。
  - **第三方依赖**：`github.com/stretchr/testify v1.11.1`（**仅测试**）——`domain` 的 `_test.go` 随迁带入，版本与 core 对齐；`go.mod` 从此有 `require`（另有 3 个 testify 的间接依赖）。这不是新增决策：AGENTS §4 的第三方表在 C1/C2 时已预登记。
  - ⚠️ 记录在案：`FactorDefinition.Validate` / `FactorRegistration.Validate` / `FactorMiningRecord.Validate` **会返回错误**（fail-closed），但它们是包内 `fmt.Errorf`，**不是** `AppError`（本包不依赖 kit，也不依赖尚不存在的三类哨兵）。消费方按「`error != nil` ⇒ 拒绝登记 / 拒绝入库」处理，别按错误类型分支。

- **QT-05 ③-①（2026-10-22，本仓侧收官）**：新增 **`engine/`** 包（**包名仍是 `contracts`**，194 个导出符号，已登记进 `docs/API.md` §4）——自 `tellurion:pkg/backtest/contracts` **逐字迁入**（20 个文件：10 非测试 + 10 测试）。刻意的代码改动**只有 import 路径**（`domain` / `fees` / 测试包自引用）：剥注释 + 归一化 import 后 17/20 文件完全相同，3 个测试文件只差 gofmt 的 import 顺序，**0 处真实代码差异**。
  - 迁入面：四契约（`BacktestRequest` / `BacktestResponse` / `SignalWeight` / `EngineRunner` + `BacktestRunner`）、内核注册与市场路由、成交口径（`FillTiming` + 三个 `ErrFillTiming*`）、canonical 编码与 provenance 三 hash、`CheckValidity` 与无效 Code、**三类哨兵与 abi 常量**（同包）。
  - `TradingConfig` / `PriceLimitConfig` 按 [`adr/0002`](docs/adr/0002-config-族的边界处置.md) ③「冻结面伴生名」保留原名。
  - **裁决 `docs/API.md` §8 #1**：`errors/` 与 `abi/` **不独立成包**（[`adr/0003`](docs/adr/0003-哨兵与-abi-不独立成包.md)）——实测 `contracts.Err*` 只有 10 个消费文件、`contracts.Host*` 只有 4 个，且每个文件都在同时用同包的其它符号，拆包没有调用点能少 import 一个包。代价如实登记：`engine/` 194 个符号、占本仓 429 的 45%。
  - **留在 core**：`resultspec_test.go`（读 core 的 `docs/SPEC.md` 做文档互锁；core 侧切换依赖后改为 import 本包）。
  - 第三方依赖：零新增（本包测试沿用已登记的 testify）。

### 变更（PATCH 级：文档与仓内自查工具，不改导出面）

- **QT-05 ③-① 自审**（2026-10-22）：订正文档失真——ADR-0002 文件名死链、`FactorDefinition` / `FactorRegistration` / `FactorMiningRecord` 的方法类别与校验描述、`EngineRunner.RunBacktest` 返回值（指针）、`ParseStrategyRef` 的小写约束、`fees.AShareFees.Validate` 注释里的区间与调用方描述；新增 [`adr/0004`](docs/adr/0004-值对象上的纯函数行为随类型走.md)（「零实现」的四条判据）并补进 AGENTS / ARCHITECTURE / API 索引。代码改动**仅注释**（`doc.go` / `engine/contracts.go` / `domain/types.go` / `domain/execution.go` / `fees/ashare.go` / `fees/ashare_test.go`），导出面零变化（429/429）。
- **CT-02**（2026-10-22）：README 补「版本规则表 + 兼容矩阵 + 发版流程 + 拉取前提（`GOPRIVATE`）」；新建本 `CHANGELOG.md`；新建护栏 `tools/check_release_matrix`（矩阵 ↔ CHANGELOG ↔ tag 三件套不一致即红）并接进 CI。导出面零变化。
- **CT-01**（2026-10-21）：新建 `docs/API.md`（导出面清单：稳定性标注 + 错误语义 + 冻结面节号）与 `tools/check_api_surface`（AST 扫描，新增导出符号未登记即红），接进 CI 步骤「导出面核对」。导出面零变化 —— 登记区今天为空。
