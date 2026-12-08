package conformance

// 「可缺失」的数值/时间字段守卫（CONTRACTS-REQ-02 / agent 缺陷 ARRIVAL-PRICE 同族）。
//
// 触发事实：`ArrivalPrice` 早期是值类型，未捕获时写 0，下游无法区分「到达价为零」
// 与「没捕获到」，于是拿 0 参与成本计算。同一类静默失真只需要换个字段名就会重犯。
//
// 判定方式刻意**不做自动推断**（「这个字段看起来像不像可缺失」会乱报），改为**登记式**：
//   - 每个 wire 结构体的数值 / 时间字段，要么是可选表达（`*T` / `market.Optional[T]`），
//     要么必须在 requiredScalarFields 里登记「必填」并写明为什么 0/零值是合法值；
//   - **清单外的新字段一律红** —— 新增可缺失语义必须在三态表达与登记之间二选一；
//   - 登记过期（字段已改指针、字段已删、类型已不在 wire 闭包）同样红。
//   - 原先的 pendingScalarFields（待裁决）已随 AD-1…AD-11 裁决清空并删除，
//     不再保留「已知但不判」的第三档。
//
// 与 wire_tags_test 的分工：那边管「字段发不出去」，这边管「缺失被写成 0 发出去」。

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/ruoxizhnya/tellurion-contracts/domain/market"
)

var (
	timeKind     = reflect.TypeOf(time.Time{})
	optionalKind = reflect.TypeOf(market.Optional[int]{})
)

// scalarRule 是登记表的一条：为什么这些数值/时间字段「必填、0 是合法值」。
type scalarRule struct {
	reason string
	fields []string
}

// requiredScalarFields 是必填清单（按结构体分组，组内附整组理由）。
//
// 登记进来 = 这个字段**永远有值**，0 / 零时刻本身就是业务上合法的取值
// （不是「没算出来」）。未定义指标请走 `undefined_metrics`，缺失行情请用 `*T`。
var requiredScalarFields = map[string]scalarRule{
	"broker.Cash": {reason: "账户余额由网关快照给出；0 是合法余额", fields: []string{"Total", "Available"}},
	"broker.Fees": {reason: "费用明细随成交结算；0 表示本笔免收", fields: []string{"Commission", "StampTax", "TransferFee"}},
	"broker.Position": {
		reason: "持仓行只在有仓时存在；数量/成本/市值/快照时刻都必须有值",
		fields: []string{"Quantity", "AvailableQuantity", "AvgCost", "MarketValue", "AsOf"},
	},
	"broker.AccountSnapshot": {reason: "账户快照必带总资产与快照时刻", fields: []string{"TotalAssets", "AsOf"}},
	"broker.Fill": {
		reason: "成交记录的价、量、费、时刻都必然产出；0 表示免收（费）或零成交（量）",
		fields: []string{"Price", "Quantity", "Commission", "StampTax", "TransferFee", "FilledAt"},
	},
	"broker.FlattenedPosition": {reason: "清仓结果一定带成交量、均价与成交时刻", fields: []string{"Quantity", "AvgFillPrice", "FilledAt"}},
	"broker.SkippedPosition":   {reason: "跳过项也要报数量（0 表示无可卖）", fields: []string{"Quantity"}},
	"broker.EmergencyFlattenResult": {
		reason: "清仓作业的起止时刻与总卖出量必然产出（0 表示未卖出）",
		fields: []string{"SoldTotal", "StartedAt", "CompletedAt"},
	},
	"broker.OrderRequest": {reason: "下单数量必填；限价由 Validate 交叉校验（限价单缺价 / 市价单带价都拒）", fields: []string{"Quantity"}},
	"broker.OrderState":   {reason: "回报必带已成交/剩余数量与最后更新时刻（未成交时 avg_fill_price 为 nil）", fields: []string{"FilledQuantity", "RemainingQuantity", "LastUpdate"}},
	"broker.OrderAck":     {reason: "受理时刻必然存在", fields: []string{"AcceptedAt"}},

	"domain.PortfolioValue": {reason: "每日净值的现金/持仓/总值与日期必然产出；0 是合法净值分量", fields: []string{"Date", "Cash", "Positions", "TotalValue"}},
	"domain.Trade": {
		reason: "成交明细的价量费时刻必然产出；0 表示免收或零成交",
		fields: []string{"Timestamp", "Price", "Quantity", "Commission", "StampTax", "TransferFee", "FilledQty", "PendingQty"},
	},
	"domain.BacktestResult": {
		reason: "指标恒有值（没有取值请登记 undefined_metrics，不要靠 0 暗示）；计数 0 合法",
		fields: []string{
			"AnnualReturn", "SharpeRatio", "SortinoRatio", "MaxDrawdown", "WinRate",
			"TotalTrades", "WinTrades", "LoseTrades", "TotalReturn", "CalmarRatio",
			"AvgHoldingDays", "StartDate", "EndDate",
		},
	},
	"domain.MarketActivity":      {reason: "活跃度必带交易日期与快照时刻；比率类缺失已用 *float64", fields: []string{"AsOf", "TradeDate"}},
	"domain.MacroSeries":         {reason: "宏观序列点必带值、观测日与可得时刻", fields: []string{"Value", "AsOf", "ObsDate"}},
	"domain.TargetHolding":       {reason: "目标权重必填；0 表示明确清零（不是缺失）", fields: []string{"Weight"}},
	"domain.FeatureCatalogEntry": {reason: "目录行版本号必填", fields: []string{"Version"}},
	"domain.ContractVersion":     {reason: "契约版本是登记表的主键成分，不允许缺失", fields: []string{"Major", "Minor"}},

	// AD-3：初始资金必填 —— 未填（零值）与显式 0 都拒，不再有「0 ⇒ 取默认」。
	"engine.BacktestRequest": {reason: "initial_capital 必填（AD-3：未填与 0 都拒，不默认 1e6）；risk_free_rate 已改指针", fields: []string{"InitialCapital"}},
	"engine.SignalWeight":    {reason: "信号权重必填（0 表示明确不配）", fields: []string{"Weight"}},
	"engine.BacktestResponse": {
		reason: "回测响应是结果投影：指标恒有值（未定义走 undefined_metrics），生效本金必回显",
		fields: []string{
			"AnnualReturn", "SharpeRatio", "SortinoRatio", "MaxDrawdown", "WinRate",
			"TotalTrades", "WinTrades", "LoseTrades", "TotalReturn", "CalmarRatio",
			"AvgHoldingDays", "InitialCapital",
		},
	},

	"market.OHLCV": {
		reason: "日线四价与成交量是行情记录的本体；PIT 可见时刻必填（写入闸门产出）；turnover/trade_days 已用指针（缺成交额是合法源端行为，nil ≠ 0）",
		fields: []string{"Open", "High", "Low", "Close", "Volume", "Date", "VisibleAt"},
	},
	"market.Dividend":         {reason: "公告日/股权登记日与分红金额必填；0 表示纯送转或纯现金", fields: []string{"ID", "AnnDate", "RecDate", "DivAmt", "StkDiv", "StkRatio", "CashRatio"}},
	"market.Split":            {reason: "拆股公告与除权日必填；比例 0 表示该侧不发生", fields: []string{"ID", "TradeDate", "AnnDate", "StkDivRatio", "CashDivRatio"}},
	"market.Stock":            {reason: "上市日必填；market_cap 已改指针（AD-7：拿不到 ≠ 0 市值）", fields: []string{"ListDate"}},
	"market.IndexConstituent": {reason: "成分股权重、纳入日与源侧主键必填；out_date 已改指针（AD-11）", fields: []string{"ID", "Weight", "InDate"}},
	"market.IndexDaily":       {reason: "指数收盘与成交量必填；其余价格已用指针表达缺失", fields: []string{"Close", "Volume", "AsOf", "TradeDate"}},
	"market.Fundamental":      {reason: "可得日必填（PIT 锚点）；披露日已用指针表达未知", fields: []string{"Date"}},
	"market.FundamentalData":  {reason: "财报行的报告期/披露日/可得日/落库时刻与主键必填", fields: []string{"ID", "AnnDate", "EndDate", "TradeDate", "CreatedAt"}},
	"domain.MarketRegime":     {reason: "状态识别结果必带观测时刻；sentiment 已改指针（AD-9：0 = 中性，nil = 未计算）", fields: []string{"Timestamp"}},

	"risk.ParameterBounds": {reason: "风控上限恒有值（0 不作为「不限」的哨兵）；熔断阈值与 daily_turnover_cap 已用指针（后者 nil 拒跑，见 Validate）；participation_cap 亦用指针（nil = 未登记，流动性门不在适用集）", fields: []string{"MaxPositionWeight", "MaxLeverage", "StopLossMin", "StopLossMax", "IndustryExposureCap", "StyleExposureCap"}},
	"risk.Snapshot":        {reason: "快照生成时刻必填", fields: []string{"CreatedAt"}},
	"risk.SnapshotRule":    {reason: "规则修订号必填", fields: []string{"Revision"}},
	"risk.BlacklistEntry": {
		reason: "名单条目必须有公告时刻与生效窗口（Hash 已把零值判为非法）",
		fields: []string{"AnnounceTime", "EffectiveFrom", "ExpiresAt"},
	},

	"run.ClaimView":                 {reason: "认领必有尝试次数与上限；租约到期用指针表达未租", fields: []string{"Attempts", "MaxAttempts"}},
	"run.DataDependency":            {reason: "数据依赖必须有新鲜度阈值（0 表示不容忍陈旧）", fields: []string{"MaxStalenessSeconds"}},
	"dataprotocol.UnifiedDataPoint": {reason: "归属时刻与落库时刻由调用方注入，必填；可见时刻已改指针", fields: []string{"TradeTime", "IngestTime"}},

	"run.PurgeEmbargoSpec": {
		reason: "隔离带两项必填：单项 0 是合法取值（另一项 >0 即成立），合计 0 由 Validate 拒；缺键解成 0 与显式 0 同义",
		fields: []string{"PurgeDays", "EmbargoDays"},
	},
	"run.LockedFold": {reason: "折号必填（从 1 起，与顺序一一对应）；日期是字符串不在本守卫范围", fields: []string{"Fold"}},
	"run.WindowParams": {
		reason: "锁档里存的是**解析后**的生效值：四个参数恒有值且 > 0，不存在「未提供」（请求侧的 *int 三态在 ParentWindows / WalkForwardParams）",
		fields: []string{"TrainDays", "TestDays", "StepDays", "MinTrainDays"},
	},

	"evidence.ShadowComparisonPayload": {
		reason: "影子对照结论的条数必填：metrics_total > 0、metrics_failed ∈ [0, metrics_total]，0 条未达标是合法结论",
		fields: []string{"MetricsTotal", "MetricsFailed"},
	},
	"evidence.OOSPayload": {
		reason: "折数与四个窗口参数必填且必须 > 0（没有隔离带的样本外结论不是结论）；0 不是「未提供」，省略字段会被 Validate 拒",
		fields: []string{"Windows", "IsolationGapDays", "TrainDays", "TestDays", "StepDays"},
	},

	"research.ResearchSpec": {
		reason: "M0 研究课题必填：预测/持有期必须 > 0；容量与风险预算必填且 0 是合法值（显式零预算 ≠ 未提供）",
		fields: []string{"PredictionHorizonDays", "HoldingHorizonDays", "CapacityBudget", "RiskBudget"},
	},
	"research.LabelSpec": {
		reason: "标签口径必填：预测/持有期必须 > 0（与协议预注册口径一致）",
		fields: []string{"PredictionHorizonDays", "HoldingHorizonDays"},
	},
	"research.BaseRunSpec": {
		reason: "重放输入必填：本金有限且 > 0；佣金/滑点非负有限（0 表示该侧免费）；seed 必填且 0 是合法随机源",
		fields: []string{"InitialCapital", "CommissionRate", "SlippageRate", "Seed"},
	},
	"research.WFAPlan": {
		reason: "协议冻结的四个切窗参数全部必填正整数（不得让 core 用默认 250/60/60 补齐）；0 不是「未提供」",
		fields: []string{"TrainDays", "TestDays", "StepDays", "MinTrainDays"},
	},
	"research.TrialBudget": {
		reason: "trial 预算必填且必须 > 0；0 不是「不限制」而是「不允许任何 trial」",
		fields: []string{"MaxTrials"},
	},
	"evidence.TrialCounts": {
		reason: "bundle 的试验/修订计数快照必填（`v0.27.0`）：六项计数是「各状态各几次」，0 表示该状态没有发生（缺席的快照应整条 absent / unavailable，而不是靠 0 暗示）；分母与各项之和的关系由 `TrialCounts.Validate` 判",
		fields: []string{"Attempts", "Failed", "Inconclusive", "EnvironmentFailed", "Uncovered", "Amendments"},
	},
	"forwardpaper.StopCondition": {
		reason: "停止条件阈值必填（`v0.28.0`）：量纲由 kind 决定，`manual` 的 0 是合法取值（人工停止没有阈值），比率类 (0,1] / 天数类 ≥1 由 `Validate` 判——0 不是「未配置」",
		fields: []string{"Threshold"},
	},
	"forwardpaper.RunRecord": {
		reason: "日循环行的成交笔数必填（`v0.28.0`）：0 表示当日没有成交（合法的空行），不是「未统计」；负数由 `RunRecord.Validate` 拒",
		fields: []string{"Filled"},
	},

	"dualrun.ToleranceItem": {
		reason: "容差项的三项数值必填（V3 M3 T1a）：`abs_tolerance` / `rel_tolerance` 的 0 是合法取值（两者不能同时为 0，由 `Validate` 判），`min_samples` 必须 ≥ 1；三项都在条目存在时必然有值，不表达缺失",
		fields: []string{"AbsTolerance", "RelTolerance", "MinSamples"},
	},
	"dualrun.ChainDay": {
		reason: "链当日成交笔数必填（V3 M3 T1a）：0 表示当日没有成交（合法的空行）；净值已用 `*float64` 表达「读不到」（非 ok 链必须为 null，不折 0）",
		fields: []string{"FillCount"},
	},
	"dualrun.ExceedItem": {
		reason: "超差条目的三个数值必填（V3 M3 T1a）：条目只因「能量化」而存在，`actual` / `expected` / `delta` 在条目出现时必然有值（`delta` 为 0 由生产方负责解释，本包只判可编码）",
		fields: []string{"Actual", "Expected", "Delta"},
	},

	"model.ServingConfig": {
		reason: "推理确定性 seed 必填（V3 M4 T1）：`determinism_seed` 无 seed 不得上线，0 是合法的显式 seed（不是「未填」的同义词）",
		fields: []string{"DeterminismSeed"},
	},
	"model.OOSMetric": {
		reason: "OOS 指标点只在存在时出现（V3 M4 T1）：`value` 必然有值；缺输入应整条 absent（评估 `unavailable` 时 `oos_metrics` 必须为空），不用 0 顶替",
		fields: []string{"Value"},
	},
}

// 历史：AD-1…AD-11 于 2026-12-01 由主任逐条裁决，原 `pendingScalarFields`（「已知待裁决」第三档）
// 已整体删除——**「待裁决」不是一种终态**，留着它等于给静默失真发长期居留证。裁决结果：
//   - 改三态：LimitPrice / AvgFillPrice / RiskFreeRate / WalkForwardParams.* / ParentWindows.* /
//     Dividend.PayDate / Stock.MarketCap / MaxDrawdownDate / Sentiment / DailyTurnoverCap /
//     IndexConstituent.OutDate（见各字段注释与 docs/API.md §5.11）；
//   - 仍必填：BacktestRequest.InitialCapital（未填与 0 都拒，见 engine.BacktestRequest 登记）。

// TestWireScalarFieldsDeclared 是 R2 的判据：wire 闭包里每个数值/时间字段
// 必须显式二选一（可选表达 / 必填登记），清单外一律红。
func TestWireScalarFieldsDeclared(t *testing.T) {
	seenStructs := map[string]bool{}
	seenScalars := map[string]bool{} // "broker.Cash.Total"
	optional := map[string]bool{}

	var walk func(t reflect.Type, at string, depth int)
	walk = func(typ reflect.Type, at string, depth int) {
		if typ == nil || depth > 12 {
			return
		}
		switch typ.Kind() {
		case reflect.Pointer, reflect.Array, reflect.Slice:
			walk(typ.Elem(), at+"[]", depth+1)
			return
		case reflect.Map:
			walk(typ.Elem(), at+"{}", depth+1)
			return
		case reflect.Struct:
		default:
			return
		}
		name := typePath(typ)
		if seenStructs[name] {
			return
		}
		seenStructs[name] = true
		if implementsJSONMarshaler(typ) && !isOptionalRepr(typ) {
			return // 自定义编码：字段由各自的 MarshalJSON 决定
		}
		for i := 0; i < typ.NumField(); i++ {
			f := typ.Field(i)
			if f.PkgPath != "" && !f.Anonymous {
				continue
			}
			if raw, ok := f.Tag.Lookup("json"); ok && strings.Split(raw, ",")[0] == "-" {
				continue
			}
			fieldKey := name + "." + f.Name
			switch {
			case isOptionalRepr(f.Type):
				optional[fieldKey] = true
				walk(derefOptional(f.Type), fieldKey, depth+1)
			case isScalarOrTime(f.Type):
				seenScalars[fieldKey] = true
			default:
				walk(f.Type, fieldKey, depth+1)
			}
		}
	}
	for _, root := range wireRoots() {
		walk(root, typePath(root), 0)
	}

	// 每个数值/时间字段：可选 或 必填登记，二选一，否则红。
	for key := range seenScalars {
		structName := key[:strings.LastIndex(key, ".")]
		fieldName := key[strings.LastIndex(key, ".")+1:]
		rule, ok := requiredScalarFields[structName]
		if !ok {
			t.Errorf("%s：新建/未登记的 wire 数值字段。请二选一：改成 `*T` / `market.Optional[T]` 表达可缺失，或在 requiredScalarFields 登记「必填」并写理由", key)
			continue
		}
		if !containsString(rule.fields, fieldName) {
			t.Errorf("%s：所在结构体已登记必填清单，但本字段不在清单里（新增字段必须登记；可缺失请改三态）", key)
		}
	}

	// 登记表反向核对：过期条目会掩盖「已经改成可选 / 已经删掉」的事实。
	for structName, rule := range requiredScalarFields {
		if !seenStructs[structName] {
			t.Errorf("requiredScalarFields 条目 %q 不在 wire 闭包里（类型已删/已移出 wire，条目过期）", structName)
			continue
		}
		if strings.TrimSpace(rule.reason) == "" {
			t.Errorf("requiredScalarFields 条目 %q 没有理由", structName)
		}
		for _, fieldName := range rule.fields {
			key := structName + "." + fieldName
			switch {
			case optional[key]:
				t.Errorf("requiredScalarFields 登记 %q 已改成可选表达：条目过期，必须删除", key)
			case !seenScalars[key]:
				t.Errorf("requiredScalarFields 登记 %q 不是 wire 闭包里的数值/时间字段（字段已删或改名，条目过期）", key)
			}
		}
	}
}

// isOptionalRepr 报告字段类型是否已能表达「缺失」（指针，或 market.Optional[T]）。
func isOptionalRepr(t reflect.Type) bool {
	if t.Kind() == reflect.Pointer {
		return true
	}
	return t == optionalKind || (t.Kind() == reflect.Struct &&
		t.PkgPath() == optionalKind.PkgPath() &&
		strings.HasPrefix(t.Name(), "Optional["))
}

// derefOptional 取可选表达里的值类型（指针 → 元素；Optional[T] → T）。
func derefOptional(t reflect.Type) reflect.Type {
	if t.Kind() == reflect.Pointer {
		return t.Elem()
	}
	if t == optionalKind {
		return reflect.TypeOf(int(0))
	}
	// Optional[T] 的泛型实参通过字段类型名无法反射取出；这里保守地不深入，
	// 由「T 必须是 wire 已登记类型」在别处的闭包覆盖（当前无此用法）。
	return nil
}

// isScalarOrTime 报告该类型是不是「数值 / 时间戳」——本守卫只管这两类。
func isScalarOrTime(t reflect.Type) bool {
	if t == timeKind {
		return true
	}
	switch t.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	}
	return false
}

func containsString(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}
