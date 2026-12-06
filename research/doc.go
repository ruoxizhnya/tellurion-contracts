// Package research 是 Tellurion V3 M0「协议化研究」的跨仓纯形状：
// ResearchSpec / UniverseSpec / LabelSpec / ResearchProtocol + ProtocolRef /
// ResearchContext，以及版本化域标签下的 canonical bytes 与 content_hash。
//
// # 边界（为什么住契约仓）
//
// M0-01 的四个对象至少被两个仓共享：orchestration（协议主账与 replay 坐标）、
// data（UniverseSpec owner）、analytics（LabelSpec owner）、agent（ResearchContext
// 写进 experiment params）。任何一仓私有一份就意味着两套 canonical/hash，
// 「同一条协议在两个仓算出两个 hex」会让冻结与复判同时失去意义。
//
// 本包只放形状、冻结词表、严格 Validate 与 canonical/hash（ADR-0004 的纯函数
// 边界）。**不做**存储、不做 refs 解析、不做切窗 / 锁档 / 指标计算、不做 trial
// 计数、不建第二证据账；这些分别归 orchestration、data、analytics 与 core。
//
// # M0 的诚实口径
//
//   - registration_mode 只允许 retrospective_replay；证据资格只允许 research_only。
//   - 协议创建即冻结；修订只能新版本，旧版本与旧 trial 永久可读。
//   - 未知字段 / 未知枚举 / 非 v1 版本 / hash 缺失或不符一律 fail-closed；
//     不得用「最新版本」或空串补齐。
//   - Universe 的 pit_assertion 只允许 not_asserted：显式 symbols 不得自动
//     冒充历史 PIT 合格，bar 读取仍走 data 的 ReadBarsAsOf。
//
// # canonical 与 hash
//
// 每个对象一个版本化域标签：
//
//	tellurion.research.research_spec/v1
//	tellurion.research.universe_spec/v1
//	tellurion.research.label_spec/v1
//	tellurion.research.research_protocol/v1
//	tellurion.research.protocol_ref/v1
//
// 派生公式与 canonical 规则见 canonical.go 的包注释。数组排序按字段定义
// （symbols / counter_hypotheses / forbidden_scope / primary_metrics /
// secondary_metrics / random_seeds / parameter_space 键升序；其余保持声明顺序）。
// 同一字节在不同域标签下必得不同 hash；禁止跨对象复用。
package research
