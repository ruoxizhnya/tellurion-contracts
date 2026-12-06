package research

// enums.go 是 M0 研究协议的冻结词表。
//
// 所有枚举都只接受设计文档 §2 / §3.3 列出的取值：未知取值一律 fail-closed，
// 不做「按最新版本补默认」或「认不出就放行」。新增取值 = MINOR（并且通常还要
// 新域标签 / 新 hash 语义），改既有取值语义 = breaking。

// VersionV1 是 M0 唯一允许的契约版本号。
//
// 版本只接受这一条不是「暂时只实现了 v1」，而是 spec/ref/protocol 都必须显式声明
// 版本：缺省、空串、v2、伪版本（v1.1 / 1 / latest）全部拒绝。后续版本要在新的
// 域标签下重新定义 canonical 字节，而不是让旧读者猜。
const VersionV1 = "v1"

// RegistrationMode 说明这份研究结果是「事前预注册」还是「事后协议化重放」。
//
// M0 只允许事后重放：拿旧报告回填成预注册会把 legacy/unfrozen 洗成事前证据，
// 正是设计 §1.3 第一条硬不变量要防的事。
type RegistrationMode string

const (
	// RegistrationRetrospectiveReplay：协议在已知结果之后建立，用于验证链路。
	// 它**不是**事前预注册，也不产生 champion 晋级资格。
	RegistrationRetrospectiveReplay RegistrationMode = "retrospective_replay"
)

// valid 报告注册方式是否在 M0 冻结词表内。
func (m RegistrationMode) valid() bool { return m == RegistrationRetrospectiveReplay }

// EvidenceEligibility 说明结论能当什么用。
//
// M0 只有 research_only：结论可以作研究证据，但不具备 champion 资格，
// 也不得被写成「平台验收通过」。
type EvidenceEligibility string

const (
	// EvidenceResearchOnly：结论只作研究证据，不可晋级。
	EvidenceResearchOnly EvidenceEligibility = "research_only"
)

// valid 报告证据资格是否在 M0 冻结词表内。
func (e EvidenceEligibility) valid() bool { return e == EvidenceResearchOnly }

// MembershipRule 是票池成员的生成规则。
//
// M0 只允许显式清单：动态筛选需要 PIT 成分/流动性/ST 等外部真相，
// 契约层不建第二份筛选器，也不因「给了 symbols」就默认历史 Universe PIT 合格。
type MembershipRule string

const (
	// MembershipExplicitSymbols：成员由显式 symbols 逐票给出。
	MembershipExplicitSymbols MembershipRule = "explicit_symbols"
)

// valid 报告成员规则是否在 M0 冻结词表内。
func (r MembershipRule) valid() bool { return r == MembershipExplicitSymbols }

// PITAssertion 是 Universe 对「历史时点可用性」的自我声明。
//
// M0 唯一允许 not_asserted：显式 50 票是事后构造的研究夹具，
// 逐票上市/退市窗口能说明来源，但不能冒充当时全市场可知的 PIT Universe。
// bar 读取仍由 data 的 ReadBarsAsOf 执行 PIT 闸门。
type PITAssertion string

const (
	// PITNotAsserted：本 Universe 未声明历史 PIT 合格。
	PITNotAsserted PITAssertion = "not_asserted"
)

// valid 报告 PIT 声明是否在 M0 冻结词表内。
func (p PITAssertion) valid() bool { return p == PITNotAsserted }

// LabelType 是标签用途词表。
//
// M0 只有 rule_strategy_evaluation：这是**评估标签**，不是训练标签。
// 把评估标签写成训练/监督标签会让「没有模型训练」的 M0 切片看起来做过 M4。
type LabelType string

const (
	// LabelRuleStrategyEvaluation：规则策略评估标签。
	LabelRuleStrategyEvaluation LabelType = "rule_strategy_evaluation"
)

// valid 报告标签类型是否在 M0 冻结词表内。
func (t LabelType) valid() bool { return t == LabelRuleStrategyEvaluation }

// LabelWindow 是标签覆盖窗口。
//
// M0 只有 train_test_fold：逐折 test 窗。跨折聚合/整段全样本标签会把
// 折外口径混成一份不可复核的标签。
type LabelWindow string

const (
	// LabelWindowTrainTestFold：逐折 test 窗。
	LabelWindowTrainTestFold LabelWindow = "train_test_fold"
)

// valid 报告标签窗口是否在 M0 冻结词表内。
func (w LabelWindow) valid() bool { return w == LabelWindowTrainTestFold }

// CountingRuleAttempts 是 trial 预算计数规则的冻结取值。
//
// 设计 §5.2：`trial_budget.counting_rule` 固定为 `attempts` —— 每次 replay 提交
// 计 1 个 attempt，失败与重试同样占预算，幂等重投不重复计数。契约只认这个名字；
// 真正的计数执行（`count(attempt)+1` 检查、409 `trial_budget_exhausted`）归
// orchestration。
const CountingRuleAttempts = "attempts"

// MetricName 是评估主/次指标的研究层冻结词表。
//
// 与 core WalkForwardReport 的字段名逐字一致（avg_test_sharpe / avg_test_return /
// avg_degradation / overall_pass）。契约只认名字，不复制指标算法：指标由 core
// 唯一实现，research trial 只引用坐标。
type MetricName string

const (
	// MetricAvgTestSharpe：各折 test Sharpe 的均值。
	MetricAvgTestSharpe MetricName = "avg_test_sharpe"
	// MetricAvgTestReturn：各折 test 收益的均值。
	MetricAvgTestReturn MetricName = "avg_test_return"
	// MetricAvgDegradation：train→test 退化的均值。
	MetricAvgDegradation MetricName = "avg_degradation"
	// MetricOverallPass：core 的总体通过布尔。
	MetricOverallPass MetricName = "overall_pass"
)

// validMetric 报告指标名是否在冻结词表内。
func validMetric(name string) bool {
	switch MetricName(name) {
	case MetricAvgTestSharpe, MetricAvgTestReturn, MetricAvgDegradation, MetricOverallPass:
		return true
	default:
		return false
	}
}
