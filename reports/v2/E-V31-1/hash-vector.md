# E-V31-1 契约 v0.11.0 发版与历史不变向量（W1-01 / V-31.P2 + V-32.P2 + V-33.P2）

日期：2026-12-01
仓：`tellurion-contracts`（发版 + 向量），七个消费仓（pin 升版）
任务：`CONTRACTS-V2-W1-01-CONTRACT-RELEASE`（`reports/v2-0-w1-dispatch-prep-2026-12-01.md` §4 W1-01）

## 1. 这次发了什么

一次 MINOR 发版，把 V2.0 W0 的契约增量与 `risk` 三族可选规则一起发出：

| 族 | 落地依据 | 契约表示 |
|---|---|---|
| `parameter_bounds` | V-33.P2 / ADR-046 D1 | `RuleTypeParameterBounds` + 严格解码 `ParameterBounds` / `ParseParameterBounds`（W0 `7c043af` 已落） |
| `governance_blacklist` | V-31.P2 / ADR-046 D1 | `RuleTypeGovernanceBlacklist`（`risk/snapshot.go`，本次） |
| `overnight_budget` | V-32.P2 / ADR-046 D1 | `RuleTypeOvernightBudget`（`risk/snapshot.go`，本次） |

族语义（写进代码注释与 `docs/API.md` §4）：三族均为**可选**族，至多一条/类/scope；
出现时必须严格解码（未知键 fail-closed）；缺它们不改变 `ValidateScope` 的旧四类口径。
`governance_blacklist` 的名单条目按 `list_version_hash` 内容寻址、不在快照内联；
`overnight_budget` 缺数据时按 `conservative_default` 降仓，不是放行。

## 2. 历史不变（硬判据）

| 探针 | 位置 | 期望 | 实测 |
|---|---|---|---|
| golden 向量 | `contracts:risk/snapshot_test.go:43 TestGoldenVector_SnapshotHash` | `want = 14ecab865bebaef54052354b63caa5d351f533ab112e1a29a9dcad3707955c5b` **零改动** | 绿；`git show 867a396 -- risk/snapshot_test.go` 对该行零 diff |
| 旧四类快照扩展前后同 hash | `contracts:risk/parameter_bounds_test.go TestParameterBounds` | `873523e76726e40d6b6b3bb7dc01fd5f43753c4ac21796ff3e829220cbbde2e5` | 绿（未改断言） |
| 编码帧 / 规范化 | `TestSnapshotHash_MatchesRiskRepoEncoding`、`TestSnapshotHash_Rejections`、`TestFrozenLiterals` | 与 risk 侧逐字节同 hex；域标签 `tellurion.risk_snapshot_hash.v1` | 全绿 |
| 跨仓对拍 | `risk:internal/rule TestSnapshotHash_DelegatesToContracts` | risk / contracts / 迁移前独立重建三处同 hex，且域标签与四哨兵同为一条值 | 绿（v0.11.0 pin 下） |
| core run_spec 口径 | `tellurion:pkg/backtest TestRunSpecHash` | 无声明时不写帧、历史身份稳定 | 绿（v0.11.0 pin 下） |
| data 数据集身份 | `tellurion-data:internal/httpapi TestDatasetHashParity_ResolveEchoIsIdentityInput` | `dataset_snapshot_hash` 逐字节相等 | 绿（v0.11.0 pin 下） |

> **两处待补的探针（如实登记，不充数）**：派单文档点名的 two 条探针今天**在树里还不存在**，
> 因为它们属于尚未施工的后续任务：
> - `risk TestParameterBounds` —— risk 侧 `paramsByType` 词条与 `internal/rule` 解析属 R-01 **step2**，
>   受发版顺序约束排在本次 bump **之后**（§4 W1-01「顺序约束」）。
> - `data TestDatasetIdentity` —— `DatasetIdentity` 结构属 D-03（`I-V04.P4` + `I-V21.P1`），尚未落地。
>
> 今天用上表的等价腿代替取证：risk 侧用 `TestSnapshotHash_DelegatesToContracts`（跨仓同 hex + 域标签同值），
> data 侧用 `TestDatasetHashParity_ResolveEchoIsIdentityInput`（`dataset_snapshot_hash` 对拍）。
> 两条真探针落地时必须回填本表，不得默认它们已经绿过。

## 3. 破坏验证（详见 `reports/v2/E-V33-4/mutation.log`）

把 `DomainSnapshotHash` 改成 `tellurion.risk_snapshot_hash.v2`：

- `TestGoldenVector_SnapshotHash` → **红**（`9e3d9e59…` ≠ `14ecab86…`）；
- 用备份逐字节还原 → 复绿，`risk/snapshot.go` SHA256 `05D78FC0D2CCADA9FEBD78AE3FC14CE133F6B1AB15859A6A1C92A0D5B80470E8` 前后一致。

## 4. 发版与 pin 链

- 契约：`867a396`（三族齐备 + 两条新用例）→ `0824f47`（发版账：CHANGELOG / 兼容矩阵 / 登记面 / 向量基线）；
  annotated tag `v0.11.0` 打在 `0824f47`，`git ls-remote --tags origin v0.11.0` →
  `0a674183ab9bd2adc175e62e78ee319e0f1d6637`（tag 对象）/ `0824f47181b1e110939c3d78e193e7a280c2c99f`（commit）。
- 导出面护栏：`check_api_surface` 576/576 ✅；`check_surface_freeze` 565 行逐行一致 ✅
  （`docs/api-surface.txt` 563 → 565，+2 恰为两条新常量）；`check_release_matrix` ✅；`check_contract_shape` ✅。

七个消费仓按 **data → agent → core** 约定顺序升版，其余四仓各自独立提交：

| 仓 | 提交 | 升级前 pin | 升级后 | `go mod graph` 命中 | build / vet / test |
|---|---|---|---|---|---|
| `tellurion-data` | `8ffb707` | `v0.10.0` | `v0.11.0` | 6 | 0 / 0 / 0 |
| `tellurion-agent` | `22480f6` | `v0.10.1-0.20261130194245-2fb395f6acee` | `v0.11.0` | 6 | 0 / 0 / 0 |
| `tellurion`（core） | `a284ebc` | `v0.10.1-0.20261130205822-7c043af2db58` | `v0.11.0` | 6 | 0 / 0 / 0（test 仅 e2e 两条红，见下） |
| `tellurion-risk` | `ee83fc4` | `v0.10.0` | `v0.11.0` | 6 | 0 / 0 / 0 |
| `tellurion-broker` | `201928b` | `v0.10.0` | `v0.11.0` | 6 | 0 / 0 / 0 |
| `tellurion-orchestration` | `f67d5ab` | `v0.10.0` | `v0.11.0` | 6 | 0 / 0 / 0 |
| `tellurion-strategy` | `2a70445` | `v0.10.0` | `v0.11.0` | 6 | 0 / 0 / 0 |

边界核对：七仓改动**只有** `go.mod` + `go.sum`；无 `replace` 指令、无 `go.work` / `go.work.sum` 入库
（逐仓 `Select-String go.mod -Pattern "^replace"` 零命中，`Get-ChildItem go.work*` 零命中）。

### core 测试里的两条红（非本次回归）

`tellurion:e2e/tests` 的 `TestOHLCVAPI_DataRetrieval`（400：缺 `start_date`/`end_date`）与
`TestExecutionService_OrderPersistence`（422 / `risk_rejected`：`600000.SH` 无最新价）依赖**运行中的 e2e 栈**
与已同步日线。用 `git stash push -- go.mod go.sum` 回到升级前 pin 复跑，两条**同样红**
（`exit=1`，失败点逐字相同）⇒ 环境前提缺失，不是 pin 升级引入。

## 5. 下一步（不在本单）

- R-01 **step2**：risk 侧 `paramsByType` 增两族词条与解析（提交在本 bump 之后），届时补 `TestParameterBounds`。
- D-03：`DatasetIdentity` 落地后补 `TestDatasetIdentity`。
- 两族消费侧（core 黑名单/隔夜执行路径）归 V-31.P6 / V-32.P6 各自任务。
