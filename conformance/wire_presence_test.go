package conformance

// 「可缺失」的数值/时间字段守卫（CONTRACTS-REQ-02 / agent 缺陷 ARRIVAL-PRICE 同族）。
//
// 触发事实：`ArrivalPrice` 早期是值类型，未捕获时写 0，下游无法区分「到达价为零」
// 与「没捕获到」，于是拿 0 参与成本计算。同一类静默失真只需要换个字段名就会重犯。
//
// 判定方式刻意**不做自动推断**（「这个字段看起来像不像可缺失」会乱报），改为**登记式**：
//   - 每个 wire 结构体的数值 / 时间字段，要么是可选表达（`*T` / `market.Optional[T]`），
//     要么必须在 requiredScalarFields 里登记「必填」并写明为什么 0/零值是合法值；
//   - 还没裁决的先放进 pendingScalarFields（必须写理由 + 待谁裁决），
//     它只表示「已知且待裁决」，不替业务定语义；
//   - **清单外的新字段一律红** —— 新增可缺失语义必须在三态表达与登记之间二选一；
//   - 登记/待裁决过期（字段已改指针、字段已删、类型已不在 wire 闭包）同样红。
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
	"broker.OrderRequest": {reason: "下单数量必填；限价单缺价由校验拒绝（见 pending 的 limit_price）", fields: []string{"Quantity"}},
	"broker.OrderState":   {reason: "回报必带已成交/剩余数量与最后更新时刻（0 表示尚未成交）", fields: []string{"FilledQuantity", "RemainingQuantity", "LastUpdate"}},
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

	"engine.SignalWeight": {reason: "信号权重必填（0 表示明确不配）", fields: []string{"Weight"}},
	"engine.BacktestResponse": {
		reason: "回测响应是结果投影：指标恒有值（未定义走 undefined_metrics），生效本金必回显",
		fields: []string{
			"AnnualReturn", "SharpeRatio", "SortinoRatio", "MaxDrawdown", "WinRate",
			"TotalTrades", "WinTrades", "LoseTrades", "TotalReturn", "CalmarRatio",
			"AvgHoldingDays", "InitialCapital",
		},
	},

	"market.OHLCV": {
		reason: "日线四价与成交量额是行情记录的本体；PIT 可见时刻必填（写入闸门产出）",
		fields: []string{"Open", "High", "Low", "Close", "Volume", "Turnover", "TradeDays", "Date", "VisibleAt"},
	},
	"market.Dividend":         {reason: "公告日/股权登记日与分红金额必填；0 表示纯送转或纯现金", fields: []string{"ID", "AnnDate", "RecDate", "DivAmt", "StkDiv", "StkRatio", "CashRatio"}},
	"market.Split":            {reason: "拆股公告与除权日必填；比例 0 表示该侧不发生", fields: []string{"ID", "TradeDate", "AnnDate", "StkDivRatio", "CashDivRatio"}},
	"market.Stock":            {reason: "上市日必填（缺市值见 pending 的 market_cap）", fields: []string{"ListDate"}},
	"market.IndexConstituent": {reason: "成分股权重、纳入日与源侧主键必填；调出日见 pending", fields: []string{"ID", "Weight", "InDate"}},
	"market.IndexDaily":       {reason: "指数收盘与成交量必填；其余价格已用指针表达缺失", fields: []string{"Close", "Volume", "AsOf", "TradeDate"}},
	"market.Fundamental":      {reason: "可得日必填（PIT 锚点）；披露日已用指针表达未知", fields: []string{"Date"}},
	"market.FundamentalData":  {reason: "财报行的报告期/披露日/可得日/落库时刻与主键必填", fields: []string{"ID", "AnnDate", "EndDate", "TradeDate", "CreatedAt"}},
	"domain.MarketRegime":     {reason: "状态识别结果必带观测时刻（情绪分见 pending）", fields: []string{"Timestamp"}},

	"risk.ParameterBounds": {reason: "风控上限恒有值（0 不作为「不限」的哨兵；可选熔断阈值已用指针）", fields: []string{"MaxPositionWeight", "MaxLeverage", "StopLossMin", "StopLossMax", "IndustryExposureCap", "StyleExposureCap"}},
	"risk.Snapshot":        {reason: "快照生成时刻必填", fields: []string{"CreatedAt"}},
	"risk.SnapshotRule":    {reason: "规则修订号必填", fields: []string{"Revision"}},
	"risk.BlacklistEntry": {
		reason: "名单条目必须有公告时刻与生效窗口（Hash 已把零值判为非法）",
		fields: []string{"AnnounceTime", "EffectiveFrom", "ExpiresAt"},
	},

	"run.ClaimView":                 {reason: "认领必有尝试次数与上限；租约到期用指针表达未租", fields: []string{"Attempts", "MaxAttempts"}},
	"run.DataDependency":            {reason: "数据依赖必须有新鲜度阈值（0 表示不容忍陈旧）", fields: []string{"MaxStalenessSeconds"}},
	"dataprotocol.UnifiedDataPoint": {reason: "归属时刻与落库时刻由调用方注入，必填；可见时刻已改指针", fields: []string{"TradeTime", "IngestTime"}},
}

// pendingScalarFields 是**已知、但业务语义待裁决**的字段（不是豁免）。
//
// 放进来的含义只有一个：这个字段「缺失该不该可表达」需要主任裁决，本单不替业务决定。
// 裁决后要么改成 `*T` / `market.Optional[T]`，要么迁移到 requiredScalarFields 并写理由。
var pendingScalarFields = map[string]string{
	"broker.OrderRequest.LimitPrice":        "市价单没有限价：今天缺键与 0 都是 0，消费方按 order_type 判读；是否改 *float64 待裁决（AD-1）",
	"broker.OrderState.AvgFillPrice":        "未成交时无均价：0 与非零成交价可分，但「均价 0」与「未成交」在结构上同形；是否改 *float64 待裁决（AD-2）",
	"engine.BacktestRequest.InitialCapital": "0 本金非法，现由 core 视为「取默认 1e6」；改成 *float64 还是必填校验待裁决（AD-3）",
	"engine.BacktestRequest.RiskFreeRate":   "core 现在把 0 当「取默认 3%」，但 0% 风险利率是合法配置；是否改 *float64、显式 0 是否生效待裁决（AD-4）",
	"domain.WalkForwardParams.TrainDays":    "文档写「0 = 未提供、按默认口径」，但窗口 0 非法；是否改 *int 待裁决（AD-5，涉及 core/agent 报文字节）",
	"domain.WalkForwardParams.TestDays":     "同上（AD-5）",
	"domain.WalkForwardParams.StepDays":     "同上（AD-5）",
	"domain.WalkForwardParams.MinTrainDays": "同上（AD-5）",
	"run.ParentWindows.TrainDays":           "父作业窗口参数与 WalkForwardParams 同口径，需一并裁决（AD-5）",
	"run.ParentWindows.TestDays":            "同上（AD-5）",
	"run.ParentWindows.StepDays":            "同上（AD-5）",
	"run.ParentWindows.MinTrainDays":        "同上（AD-5）",
	"market.Dividend.PayDate":               "分红方案未实施时可能没有派息日；零日期与非零日期可分，但「未公布」无法与「同日」区分；是否改 *time.Time 待裁决（AD-6）",
	"market.Stock.MarketCap":                "次新股/停牌期可能拿不到市值；0 市值与「未采集」同形；是否改 *float64 待裁决（AD-7）",
	"domain.BacktestResult.MaxDrawdownDate": "无回撤时取零时刻；零日期不是合法交易日，但是否改指针取决于导出侧口径（AD-8）",
	"domain.MarketRegime.Sentiment":         "0 是「中性」的合法取值，也可能表示「未计算」；是否改 *float64 待裁决（AD-9）",
	"market.IndexConstituent.OutDate":       "成分股仍在指数内时没有调出日：零时刻被当作「未调出」哨兵；是否改 *time.Time 待裁决（AD-11）",
	"risk.ParameterBounds.DailyTurnoverCap": "0 可能表示「不限制」也可能表示「未配置」；语义待裁决（AD-10）",
}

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

	// 每个数值/时间字段：可选 / 必填登记 / 待裁决，三选一，否则红。
	for key := range seenScalars {
		structName := key[:strings.LastIndex(key, ".")]
		fieldName := key[strings.LastIndex(key, ".")+1:]
		if _, ok := pendingScalarFields[key]; ok {
			continue
		}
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
	for key, reason := range pendingScalarFields {
		if strings.TrimSpace(reason) == "" {
			t.Errorf("pendingScalarFields 条目 %q 没有理由/裁决编号", key)
		}
		if optional[key] {
			t.Errorf("pendingScalarFields 条目 %q 已改成可选表达：条目过期，必须删除", key)
		}
		if !seenScalars[key] {
			t.Errorf("pendingScalarFields 条目 %q 不是 wire 闭包里的数值/时间字段（字段已删或改名）", key)
		}
		if rule, ok := requiredScalarFields[key[:strings.LastIndex(key, ".")]]; ok && containsString(rule.fields, key[strings.LastIndex(key, ".")+1:]) {
			t.Errorf("pendingScalarFields 条目 %q 同时出现在必填清单里：同字段只能有一种裁决", key)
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
