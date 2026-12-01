---
status: active
last-verified: 2026-10-24
verified-by: QT-20 / QT-41b ④ 契约腿（§1.2 增 `StrategyRef`/`StrategyParams`/`BacktestParams.Params` 的只增不改说明；§1.3 增编译 / 资产四哨兵族与「私有哨兵不迁」判据）；QT-05 ③-① 落码后订正（§1.1 port 状态与承载路径、§1.2 「只搬不改名」已落地；符号本体住本仓 `engine/`）
---

# API Schema — tellurion-contracts

> **契约地位**：本仓的"API"是 **Go 接口契约**，不是 HTTP。消费方式是 `require` + 版本号，禁止源码路径依赖（`replace`）。
> 本文件是**本仓对外接口的唯一真相源**。代码与它不一致时，先判断谁错：契约错 → 改本文 + 立 ADR；实现错 → 改代码。
> 跨仓消费方（core / agent / ui / 其他服务）按本文件编码，**不读本仓实现**。

## 1. 接口面

### 1.1 port（能力边界）

> **"状态"这一列是必须的**：`EngineRunner` / `SignalProvider` 今天在 core 里是**真实 interface**；
> 而 `DataPort` / `BrokerGateway` / `ExecutionPort` 只是**设计中的名字**，源码里 0 命中——不能当成已存在的接口去 import。

| 接口 | 语义 | 实现方 | 状态 |
|---|---|---|---|
| `EngineRunner` | 跑一次回测 | core（实现）；接口本体已迁本仓 `engine/` | ✅ **已存在** |
| `SignalProvider` | 逐 bar 出信号（v1 per-symbol / v2 混合 scope） | core（`pkg/strategy/signal_provider.go:41`） | ✅ **已存在** |
| `BrokerGateway` | 券商通道：下单 / 撤单 / 查单 / 持仓 / 成交 | `tellurion-broker` | ⬜ 设计中（**S1 未落**：S1 只搬既有面；形态见 `broker-gateway-design.md` §3） |
| `DataPort` | 数据集解析与取数 | `tellurion-data` | ⬜ 设计中（**S1 未落**；归 X1） |
| `ExecutionPort` | 撮合与成交回传 | core | ⬜ 设计中（**S1 未落**；执行留 core） |

> **命名冲突已统一**：D29 §3.3 把券商通道写成 `BrokerPort`，而 `broker-gateway-design.md` 用 `BrokerGateway`。
> **以 `BrokerGateway` 为准**——设计文档里出现 `BrokerPort` 时按同一物的旧写法理解。

### 1.2 四契约（ADR-031）

`RunSpec` · `SignalSpec` · `ResultSpec` · `EngineRunner` —— 回测的**输入 / 信号 / 输出 / 执行者**。

> ⚠️ **这四个是设计术语，不是四个同名 Go 类型。** 承载物是：
>
> | 契约术语 | 承载 | 依据 |
> |---|---|---|
> | `RunSpec` | `contracts.BacktestRequest`（含 `ValidateRunSpec()`；未知名拒绝） | 本仓 `engine/contracts.go`（core 旧路径 `tellurion:pkg/backtest/contracts/contracts.go`） |
> | `ResultSpec` | `contracts.BacktestResponse`（`status` 三值冻结） | 本仓 `engine/contracts.go` + core 的 `resultspec_test.go`（SPEC 互锁，刻意留 core） |
> | `SignalSpec` | 信号形状（`SignalWeight` 等）+ 信号提供者契约 | 本仓 `engine/contracts.go` |
> | `EngineRunner` | `contracts.EngineRunner`（interface） | 本仓 `engine/contracts.go` |
>
> **S1 只搬不改名（已落地，2026-10-22）**：W0 已结束，承载类型未改名——`BacktestRequest` / `BacktestResponse` 就是 `RunSpec` / `ResultSpec` 的 Go 符号，符号本体今天住本仓 `engine/`（core 侧旧包保留到 sed 落地）。
> 看到本仓里没有 `type RunSpec struct` 不是缺漏——这是当前刻意的状态；今后改名属破坏性变更（MAJOR）。
>
> **QT-20 增量（2026-10-24，只增不改）**：`BacktestRequest` 增两个**可选**字段——
> `StrategyRef`（wire 形态 = `ParseStrategyRef` / `StrategyRef.String()` 的 `id` / `id@hash`，
> **不新增第二种引用形状**）与 `StrategyParams`（**浅层对象**，值为标量；嵌套键在
> `ValidateRunSpec` 拒绝）。`domain.BacktestParams` 增 `Params`（**生效参数**，字段名对齐
> core `RunMeta.Params`）。**未知键清单不在这里**：它属于 core 的策略 manifest（J2），
> 契约层只做形状 / 类型校验；合并（defaults ⊕ 覆写）与取值域归执行侧。

### 1.3 哨兵错误（QT-10 的三分法 + QT-41b 编译族）

| 错误 | 含义 | 消费方行为 |
|---|---|---|
| `ErrDataGap` | 数据缺口 | 跳过当天 + 写 `invalid_reasons`，run 继续 |
| `ErrStrategyFault` | 策略故障（trap / 非法信号 / 预算超限） | **终止 run**，`status=failed` |
| `ErrContractBreach` | 契约违规（前视 / 未知参数 / abi 不符） | **终止 run**，`status=failed` |

> ✅ **三条哨兵已落本仓**（2026-10-23，QT-10 ③-①）：`engine/execution_errors.go`，符号级现状见 `API.md` §5.4。
> ⚠️ **但归类（③-②）与状态映射（③-③）在 core**：provider 侧把底层错误包成哪一类、`RunBacktest` 在哪条分支终止 run，
> 都是 core 的改动，今天还没做——所以 §2 前两条对生产者是**验收标准**，对消费方（`errors.Is` + 兜底类）才是现状。
> 与本节含义配对的新稳定 Code：`CodeDataGapSkipped`（`data_gap_skipped`）走既有 `invalid_reasons` 通道，**不是第四种状态**。

**编译 / 资产族（QT-41b ④，✅ 2026-10-24 已落本仓）**：

| 错误 | 含义 | 消费方行为 |
|---|---|---|
| `ErrCompileFailed` | 源码编译失败（诊断可检索） | 反馈给生成方 / 模型；不可当「服务挂了」重试 |
| `ErrCompileUnavailable` | 资产服务未配置编译端口 | 配置错 / 可重试；与上一条分开，否则模型会对着坏配置反复改源码 |
| `ErrSourceTooLarge` | 上传源码超过 1 MiB | 不可重试，改输入 |
| `ErrArtifactTooLarge` | artifact 超过 8 MiB blob 上限 | 不可重试（fail-loud，不截断） |

> 迁入判据 = **跨仓消费方必须能识别**（agent 生成闭环 / core 取 artifact / orchestration 终态）。
> 资产服务的**私有哨兵不迁**：`ErrStrategyNotFound` / `ErrStrategyExists` / `ErrVersionNotFound` /
> `ErrInvalidTransition` / `ErrJobNotFound` 等描述的是服务自己的存储与状态机，跨仓调用方只看
> HTTP status + wire code。四条名字与语义逐字取自 `tellurion-strategy:internal/asset/errors.go`，
> 该仓升 pin 后改为本包别名（过渡态是同一语义的两处定义，不是两份真相）。

### 1.4 abi 常量

host API 的 abi 版本、内存区所有权、枚举上限。冻结集合是 **12 个 host 函数名**（v1 家族 8 个原样保留 + v2 新增 4 个：
`get_bar2` / `get_series_len2` / `get_date2` / `emit_target2`），逐条见 `API.md` §7。

> ⚠️ **本节原写「abi v2 = 13 个 host 函数」，是滞后于 core 的错数**：那个 13 来自设计文档的一处笔误，
> core 在 2026-10-21（QT-01 落代码时）已订正为 12，并写明代码侧判据是 `contracts.HostFnCount()`
> （返回枚举结果，不返回文档字面数），由 `abi_contract_table_test.go` 钉住。
> 依据：`tellurion:docs/design/qt-decoupling/adr-029-amendment-host-api-v2.md` §2.1 的 2026-10-21 订正条。
> 真要补第 13 个（如那条可选的 `is_tradable`）：先改那张表、走一次 abi 冻结，数字才跟着变。

## 2. 错误码与 fail-closed 语义

- **错误分类是契约的一部分**：provider 侧必须把底层错误包成上面三类之一，**禁止裸 `fmt.Errorf` 透出**（否则调用方无法区分"跳过"与"终止"）。
- fail-closed 默认：无法归类 → 按 `ErrContractBreach` 处理（宁可停，不要跑出漂亮但错的曲线）。

## 3. 幂等性与重试

内容寻址三兄弟（改了内容必改 hash，因此天然幂等）：

| 标识 | 覆盖什么 |
|---|---|
| `run_spec_hash` | 策略 + 参数 + 区间 + 票池 + 引擎配置 |
| `dataset_snapshot_hash` | 票池 + 窗口 + 频率 + 数据版本 |
| `artifact_hash` | 策略字节码本体 |
| `version_hash` | 策略**源码版本**（QT-22：`strategy_id` + `carrier` + `abi_version` + `scope` + `entry` + `source` 六项，域 `tellurion.strategy_version_hash.v1`）。**不是**字节码身份（那是 `artifact_hash`），也不含 `capability` / `params_defaults` |

### 3.1 子 run 幂等键（CT-04 定死）

- **二选一结论 = 整段迁入契约**（不是「只迁形状」）：`run.ChildIdempotencyKey(parentJobID, childIndex)`
  = `parent:<parent_job_id>:<child_index>`。理由：① 它是纯函数（ADR-0004 四条全满足：无 I/O、无时钟、
  输入输出都是值）；② CT-04 ⑤ 的破坏验证要求「期望键由契约侧实现产出」，只迁形状无法产出可被改坏的期望值。
- **冻结**：`run.ChildKeyPrefix = "parent"`、`run.ChildKeySeparator = ":"`。改任一个或改派生规则
  = **MAJOR**（全部子 run 的幂等身份改变）；`CHANGELOG` 必须按「破坏性：<旧 → 新>」留账。
- **父 id 的语义**：它是计划身份（plan hash）在库里的行 id —— 同一份计划即使换幂等键提交也拿到同一个父 id，
  因此重放派生出同一批键；不同计划必然不同父 id，不会串键。调用方自造幂等键**不得**使用 `parent:` 前缀。
- **契约只派生、不判定**：幂等冲突检测、重放返回、`409` 语义仍在编排服务（`internal/parents`），
  契约仓不做 decode / 默认值填充 / 幂等判定（CT-04 ④）。
- **对拍**：`run/run_test.go` 的重建腿 + `conformance/run_cases.json` 的 `child_idempotency_key` 用例各钉一次；
  生产侧出处 `tellurion-orchestration:internal/parents/service.go`。

### 3.2 broker wire 形状与 `domain` 的三处差异（CT-05 定死）

`broker/` 与 `domain/` **不是同一套词表**。三处差异是今天的真陷阱，**禁止**用类型别名抹平：

| 概念 | `domain/`（本地值对象） | `broker/`（通道 wire） | 处置 |
|---|---|---|---|
| 数量 | `Position.Quantity` / `Order.Quantity` = `float64` | `OrderRequest.Quantity` / `Position.Quantity` / `Fill.Quantity` = **`int`（整股）** | 类型与语义都不同；跨边界必须显式换算，契约里**不**做别名 |
| 方向 | `Direction` 四值：`long` / `short` / `close` / `hold` | `Side` **两值**：`buy` / `sell` | 映射是**业务判断**（`close` → `sell` 只是其中一种），留在消费方，不藏进 JSON 字段名 |
| 委托类型 | `OrderType` 四值：`market` / `limit` / `stop` / `trailing` | `OrderType` **两值**：`market` / `limit` | broker 刻意不收 `stop` / `trailing`；契约只收 broker 那两值 |

> **为什么写在这里**：这三条只有真报文才能证伪（`SVC-BROKER-G1` 的键集合用例 + 报文表是窗口判据）。
> 第 4 条同名不同义已在本文件 §1.1 的 `BrokerGateway` 命名冲突里记过，不重复。
> **哨兵不迁**：12 个契约哨兵是 broker 进程内错误值，HTTP 消费方按键值码（wire code）判定；
> 迁进契约会把「仓储/状态机私有语义」冻成跨仓承诺。

### 3.2.1 `arrival_price` 是**可选**字段（`v0.12.0`，本次有意扩张）

`OrderRequest` / `OrderState` 自 `v0.12.0` 起各带一个 `arrival_price`（`*float64` + `omitempty`）：

| 情形 | wire | 语义 |
|---|---|---|
| 未覆盖 | 该键不出现（或显式 `null`） | 这批订单没有到达价观测；消费方（core `pkg/ledger`）只能标「不可判定」，**不得拿 0 当成本** |
| 已捕获 | `"arrival_price":1686.25` | 决策时点捕获价，必须 > 0 且有限 |
| 显式 `0` | `"arrival_price":0` | 编解码可区分，但**不是**合法到达价 —— `0` 不等于「到达价为零」 |

- **wire 兼容判据**：缺省该字段时报文与 `v0.11.0` 逐字节一致（`broker/wire_test.go` 的 13 条向量零改动），
  `docs/api-surface.txt` 只动这**两行**结构体指纹、导出符号数仍为 576 ⇒ 记 MINOR，不记 breaking。
- **口径**：与 core `pkg/ledger.PriceObservation`（ADR-048 D5）一致 —— 缺失必须有显式状态，不得伪装成零。
- **回带责任**：通道只透传调用方给的值，**不得**用成交价 / 收盘价 / 0 顶替（`BROKER-V17-ARRIVAL-PRICE-PASSTHROUGH`）。

### 3.3 风险规则面：两处跨仓编码（`v0.13.0` 定死）

#### 3.3.1 `parameter_bounds` 的熔断阈值（可选字段，不新增族）

| 键 | 类型 | 域 | 缺省（缺键 / `null`） |
|---|---|---|---|
| `max_drawdown_limit` | `*float64` | `(0,1]` | **未登记**：消费方按保守默认并告警 |
| `daily_loss_limit` | `*float64` | `(0,1]` | 同上 |
| `consecutive_loss_limit` | `*int` | `>= 1` | 同上 |

- **未登记 ≠ 0**：写显式 `0` 一律拒（比例阈值的 0 = 一有亏损就熔断，与「停用该维度」语义相反）。
  停用某维度的唯一写法是**不登记该键**，让默认路径与告警说话。
- 契约**不**在这里拍默认常数值（默认松紧属消费侧策略）；它只保证「未登记」可判定
  （`ParameterBounds.MissingCircuitThresholds`）。
- 口径不另立：回撤 = core `pkg/backtest/metrics`（ADR-048 D1/D2），日亏 = 组合状态机按相邻两日权益。
- 兼容判据：v0.11.0 已发出的 8 必填键参数**解析结果与 hash 不变**
  （`risk/parameter_bounds_test.go` 的 `873523e7…` 与 `TestGoldenVector_SnapshotHash` 的 `14ecab86…` 零改动）。

#### 3.3.2 名单内容 `list_version_hash`

`BlacklistList.Hash()` 是这份编码的**唯一定义**（`risk/blacklist.go`）：

```
tellurion.risk_blacklist_list.v1\n
11:entry_count=1:<条目数>\n        ← 帧 = len(key):key=len(value):value\n
5:entry=<raw 字节数>:<raw>\n        ← 每条按 symbol 升序、固定字段序、三个时间折 UTC
...
```

（帧格式与 `Snapshot.Hash` 同构，长度前缀保证条目内容里的分隔符不造成拼接歧义；权威实现与逐条口径见 `risk/blacklist.go` 的注释。）

- **必须同 hash**：换条目顺序、换时区表示（`+08:00` vs `Z`）、换源 JSON 键顺序。
- **必须变 hash**：任一条目的任一字段改一位（含可选 `severity` / `reviewer`）、增删条目。
- **不参与 hash**：`list_id`（容器标签，由快照 params 单独钉住并比对）。
- **畸形即拒**：缺 `symbol` / `reason` / `source`、缺公告时间或有效期、有效期倒序、未知状态、
  重复 `symbol` ⇒ `ErrInvalidParams`。畸形名单**不得**被当成「没有名单」放过去。
- 黄金向量 `c25143abfda269889475e1ee0bf361190c860305ed96fc18c8eb6753513476a2`：2026-12-01 在
  仓外临时模块里直接调 core `pkg/risk.BlacklistList.Hash()` 取得（退出码 0），不是按本仓反推。

#### 3.3.3 `walk_forward_params` 的键名（`v0.13.0` 修正）

`domain.WalkForwardParams` 的四个字段自 `v0.13.0` 起带 json tag：
`train_days` / `test_days` / `step_days` / `min_train_days`，**不带 `omitempty`**。

- 修的是什么：无 tag 时 `encoding/json` 只做字段名大小写不敏感匹配、不认下划线 ⇒
  `{"train_days":60}` 被**整段静默丢弃**，按 250/60/60 跑（`DisallowUnknownFields` 也挡不住）。
- **读侧注意**：此前 marshal 出来的键是 `TrainDays` 形态（PascalCase）。用旧格式落盘 / 回传的
  `test_window_lock` 报文在新版本下四个参数会解成 0 ⇒ `Verify` 的 `digest` 比对**报错拒跑**，
  不会静默按默认值跑。需要保留旧锁档的部署，应在升级前重新签发锁。

#### 3.3.4 `parameter_bounds` 的参与率上限（`v0.22.0`，可选字段，不新增族）

| 键 | 类型 | 域 | 缺省（缺键 / `null`） |
|---|---|---|---|
| `participation_cap` | `*float64` | `(0,1]` | **未登记**：流动性门不在适用集，消费方不得启用它 |

- **三种状态必须分清**：`not_configured`（未登记，门不在适用集）／`not_evaluated`
  （声明适用但 ADT 不可判：缺数据 / 陈旧 / 样本不足）／`reject`（超限）。混成一个都是错的。
- **nil 不走 AD-10 的「拒跑」**：换手门对任何策略都适用（nil = 配置缺失 ⇒ 拒跑）；
  流动性门只在 preset 声明适用时才入集，所以 nil = **不声明**，门保持不在适用集。
  但也**禁止**把 nil 读成「参与率无限 / 不限制」——「未声明」与「无上限」是两件事。
  把 nil 做成 503 会把「治理面没登记一个值」变成「每张手工单都停机」。
- **不得用 `daily_turnover_cap` 顶替**：一个占自己的净值、一个占市场成交量，量纲不同；
  拿前者当后者就是凭空造上限。
- 显式 `0` / 负数 / NaN / Inf / `> 1` = **非法值**（0 不是「不限」），`Validate` 一律拒。
- 兼容判据：缺键时解析结果与 hash 不变（`risk/parameter_bounds_test.go` 的 `873523e7…` 零改动，
  `TestParticipationCap_ThreeState_AD10` 钉住三态）。

### 3.4 wire 结构体的 json tag 纪律（`v0.15.0` 定死，CONTRACTS-REQ-01）

- **规则**：进 wire（请求 / 响应 / 事件 / 嵌套子结构 / 数组元素）的结构体，每个导出字段必须有**显式**
  json tag，且键名不得等于 Go 字段名；不参与 wire 的导出字段写 `json:"-"`。
- **为什么**：缺 tag 时 `encoding/json` 写出 Go 名；对端按 snake_case 解码会把未知键**静默丢弃**，
  字段落零后按默认值跑 —— 无报错、无日志（`domain.WalkForwardParams` 的实际事故）。
- **守卫**：`go test ./conformance -run TestWireStructsHaveJSONTags`（随 CI `go test ./...`）。
  覆盖登记根类型 + 传递闭包（指针 / 切片 / 数组 / 映射元素 / 匿名嵌入），失败信息给完整字段路径；
  全仓 AST 审计保证「新增结构体不默认免检」：有导出字段缺 tag 的类型必须进闭包或
  `nonWireStructs` 白名单（逐条写理由），白名单过期同样红。
- **反判据**：加无 tag 字段 / 嵌入全无 tag 结构体 / 把 tag 改成 `json:"TrainDays"`，任一必须红。
- **不改已发布键名**：需要改字段名或键名时另发版本并同步所有消费方（本规则只管「有没有 tag」）。

### 3.5 「可缺失」的数值 / 时间字段（`v0.16.0` 建守卫，`v0.17.0` 落 AD-1…AD-11 裁决；CONTRACTS-REQ-02）

- **规则**：语义上可缺失的数值 / 时间戳必须用 `*T` 或 `market.Optional[T]`；不得用值类型 `0` / 零时刻冒充。
  确实必填的，必须在 `conformance/wire_presence_test.go` 的 `requiredScalarFields` 里登记并写明
  「为什么 0 是合法值」。
- **裁决原则**（2026-12-01，主任）：**「没填」与「填了零」是两件事** —— 只要两者在业务上可能不同就必须能区分；
  **「0 = 取默认」这种便利一律不准留**（它会把显式写的 0 悄悄吞掉，与 walk-forward 窗口参数失效同族）。
- **为什么**：`ArrivalPrice` 事故 —— 未捕获写 0，下游拿 0 参与成本计算；`Split` 的供应商口径
  与 `TradeTime/VisibleAt` 混用也属于同族（见 `domain/market` 的 Optional 注释）。
- **守卫**：`go test ./conformance -run TestWireScalarFieldsDeclared`（随 CI `go test ./...`）。
  **二选一**：可选表达 / 必填登记；**清单外新字段默认红**，登记过期（字段已改指针/已删/已移出 wire）同样红。
  原第三档 `pendingScalarFields`（「待裁决」）已随 AD-1…AD-11 裁决整体删除 —— 「待裁决」不是终态。
- **不做自动推断**：守卫不猜「像不像可缺失」，只认登记表 —— 否则 `TotalTrades=0` 这类合法零值会全部误报。
- **裁决结果**：AD-1…AD-11 逐条落地表见 `docs/API.md` §5.11（17 个字段改三态，`InitialCapital` 保持必填）。
- **AD-10 是 fail-closed（写给实现方）**：`risk.ParameterBounds.DailyTurnoverCap` 缺键 / `null`
  **不是**「不限换手」，而是**未配置 ⇒ 必须拒跑**（`ParseParameterBounds` 返回 `ErrInvalidParams`）。
  把它映射成「不限制 / 无穷大 / 跳过该风控」的实现在契约上就是错的；显式 `0` 也是非法值。
- **`participation_cap` 的 nil 例外（`v0.22.0`）**：它缺键 / `null` = **未登记**（流动性门不在适用集），
  **不拒跑、不 503**；但仍禁止读成「参与率无限」。三态口径见 §3.3.4。

## 4. 版本与兼容

- **0.x 阶段**（现在 → 1.0）：允许 breaking，但必须 **bump MINOR + 写 CHANGELOG 条目**。
- **1.0 之后**：`deprecated` 至少保留 1 个 MINOR 周期（QT-19 定规则，QT-09 ⑤ 机械检查）。
- 下游只认 tag / 伪版本；**任何 `replace` 指向仓外路径都视为破坏单仓可构建**。

## 5. 不提供什么（边界）

- 不提供实现（没有"默认实现"这种东西，那会让下游偷懒）
- 不提供业务规则（风控阈值、策略逻辑都不在这）
- 不提供 DB 访问、不提供 HTTP handler
- 不提供测试替身（mock 由使用方自己写，避免契约仓被测试代码污染）
