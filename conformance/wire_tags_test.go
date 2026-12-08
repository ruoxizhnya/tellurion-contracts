package conformance

// wire json tag 守卫（CONTRACTS-REQ-01 / AGENT-DEFECT-WIRE-JSON-TAG）。
//
// 触发事实：`domain.WalkForwardParams` 早先没有 json tag，序列化出去是 Go 名
// `TrainDays`；对端按 snake_case 解码，未知键被**静默丢弃**，四个窗口参数
// 全部落零、回落 250/60/60，且没有任何报错或日志。
//
// 本守卫回答一个问题：**还有没有「看起来发了、其实发不出去」的字段。**
//   - 反射遍历登记的 wire 根类型 + 传递闭包（指针 / 切片 / 数组 / 映射元素 /
//     匿名嵌入），每个导出字段必须有显式 json tag，且键名不得等于 Go 字段名
//     （`json:"TrainDays"` 这种「加了 tag 但等于没加」必须红）；
//   - 审计全仓库包的结构体：任何「有导出字段缺 tag」的结构体，要么在闭包里
//     被检查到，要么必须写进 nonWireStructs 白名单并给出理由 —— 否则新增
//     结构体就默认不受检，守卫会慢慢失去意义；
//   - 白名单本身反向核对：过期条目（已进闭包 / 已无缺 tag 字段 / 类型不存在）
//     同样红，防止白名单变成「历史遗留」垃圾场。

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/ruoxizhnya/tellurion-contracts/broker"
	"github.com/ruoxizhnya/tellurion-contracts/dataprotocol"
	"github.com/ruoxizhnya/tellurion-contracts/domain"
	"github.com/ruoxizhnya/tellurion-contracts/domain/market"
	"github.com/ruoxizhnya/tellurion-contracts/dualrun"
	contracts "github.com/ruoxizhnya/tellurion-contracts/engine"
	"github.com/ruoxizhnya/tellurion-contracts/evidence"
	"github.com/ruoxizhnya/tellurion-contracts/forwardpaper"
	"github.com/ruoxizhnya/tellurion-contracts/frozen"
	"github.com/ruoxizhnya/tellurion-contracts/model"
	"github.com/ruoxizhnya/tellurion-contracts/monitor"
	"github.com/ruoxizhnya/tellurion-contracts/promotion"
	"github.com/ruoxizhnya/tellurion-contracts/research"
	"github.com/ruoxizhnya/tellurion-contracts/review"
	"github.com/ruoxizhnya/tellurion-contracts/risk"
	"github.com/ruoxizhnya/tellurion-contracts/run"
)

const modulePath = "github.com/ruoxizhnya/tellurion-contracts"

// wireRoots 是「会跨进程序列化成 JSON」的根类型清单（可审计的登记表）。
//
// 新增一个跨仓请求/响应/事件形状时**必须**登记在这里；漏登记会被下面的
// 全仓审计抓住（只要它的导出字段还有缺 tag 的）。反过来，登记进来就自动
// 覆盖它的传递闭包，不需要逐个列嵌套类型。
func wireRoots() []reflect.Type {
	return []reflect.Type{
		// engine：HTTP 回测请求/响应（core ↔ agent / UI）。
		reflect.TypeOf(contracts.BacktestRequest{}),
		reflect.TypeOf(contracts.BacktestResponse{}),

		// domain：回测结果、走查结果、意图信封、行情/宏观/目录登记行。
		reflect.TypeOf(domain.BacktestResult{}),
		reflect.TypeOf(domain.PortfolioValue{}),
		reflect.TypeOf(domain.Trade{}),
		reflect.TypeOf(domain.WalkForwardParams{}),
		reflect.TypeOf(domain.WalkForwardResult{}),
		reflect.TypeOf(domain.WalkForwardReport{}),
		reflect.TypeOf(domain.IntentEnvelope{}),
		reflect.TypeOf(domain.EvidenceRef{}),
		reflect.TypeOf(domain.TargetHolding{}),
		reflect.TypeOf(domain.ParamPackageRef{}),
		reflect.TypeOf(domain.MacroSeries{}),
		reflect.TypeOf(domain.MarketActivity{}),
		reflect.TypeOf(domain.MarketRegime{}),
		reflect.TypeOf(domain.FeatureCatalogEntry{}),
		reflect.TypeOf(domain.FactorHypothesis{}),
		reflect.TypeOf(domain.UndefinedMetric{}),
		// 契约登记表：字段已带 json tag（登记面 JSON 形状），闭包带出 ContractVersion。
		reflect.TypeOf(domain.ContractDescriptor{}),

		// domain/market：行情值对象与标准事件（快照 provider / 事件内核）。
		reflect.TypeOf(market.OHLCV{}),
		reflect.TypeOf(market.Stock{}),
		reflect.TypeOf(market.IndexConstituent{}),
		reflect.TypeOf(market.IndexDaily{}),
		reflect.TypeOf(market.Split{}),
		reflect.TypeOf(market.Dividend{}),
		reflect.TypeOf(market.Fundamental{}),
		reflect.TypeOf(market.FundamentalData{}),
		reflect.TypeOf(market.MarketBar{}),
		reflect.TypeOf(market.MarketEvent{}),
		reflect.TypeOf(market.SignalEvent{}),
		reflect.TypeOf(market.OrderEvent{}),
		reflect.TypeOf(market.FillEvent{}),

		// broker：订单 / 成交 / 账户 wire 面（core ↔ broker 网关）。
		reflect.TypeOf(broker.OrderRequest{}),
		reflect.TypeOf(broker.OrderAck{}),
		reflect.TypeOf(broker.CancelRequest{}),
		reflect.TypeOf(broker.OrderState{}),
		reflect.TypeOf(broker.Fill{}),
		reflect.TypeOf(broker.Position{}),
		reflect.TypeOf(broker.Cash{}),
		reflect.TypeOf(broker.Fees{}),
		reflect.TypeOf(broker.AccountSnapshot{}),
		reflect.TypeOf(broker.FlattenedPosition{}),
		reflect.TypeOf(broker.SkippedPosition{}),
		reflect.TypeOf(broker.EmergencyFlattenResult{}),

		// run：编排 wire 面（claim / provenance / 父作业提交 / 策略声明）。
		reflect.TypeOf(run.ClaimView{}),
		reflect.TypeOf(run.ProvenanceView{}),
		reflect.TypeOf(run.ParentSubmitRequest{}),
		reflect.TypeOf(run.ParentBatchRequest{}),
		reflect.TypeOf(run.ParentWalkForwardRequest{}),
		reflect.TypeOf(run.ParentWindows{}),
		// 测试窗锁的签发 / 复判载荷（`v0.24.0`，V-27.P3）：请求 + 回执入根，
		// `OOSLock` / `LockedFold` / `WindowParams` / `PurgeEmbargoSpec` 由闭包带出。
		reflect.TypeOf(run.WindowLockRequest{}),
		reflect.TypeOf(run.WindowLockResponse{}),
		reflect.TypeOf(run.StrategyManifest{}),
		reflect.TypeOf(run.FeatureRequirement{}),
		reflect.TypeOf(run.ParamSchema{}),
		reflect.TypeOf(run.DataDependency{}),

		// risk：规则快照、名单、参数边界（core / risk 服务）。
		reflect.TypeOf(risk.Snapshot{}),
		reflect.TypeOf(risk.SnapshotRule{}),
		reflect.TypeOf(risk.BlacklistEntry{}),
		reflect.TypeOf(risk.BlacklistList{}),
		reflect.TypeOf(risk.ParameterBounds{}),

		// dataprotocol：数据面共享形状。今天写入路径用 ToJSON（只序列化 Data），
		// 但结构体直序列化键名是 Go 名 —— 登记为根，防止下一个人直接 Marshal。
		reflect.TypeOf(dataprotocol.UnifiedDataPoint{}),

		// evidence：V2 晋级证据（2026-12-01，`v0.18.0`）。
		// 两类结论证据的载荷入证据账本（analytics 构造 → orch 校验入账），
		// 证据包是 orch → core 的读面响应。
		reflect.TypeOf(evidence.ShadowComparisonPayload{}),
		reflect.TypeOf(evidence.OOSPayload{}),
		reflect.TypeOf(evidence.Pack{}),
		reflect.TypeOf(evidence.PackItem{}),
		// 策略级聚合读模型（`v0.27.0`，V3 M2 T1a）：orchestration → core / 读面的
		// bundle 响应；闭包带出 TrialCounts（计数字段已在 wire_presence 登记为必填）。
		reflect.TypeOf(evidence.Bundle{}),

		// promotion：8 级晋级阶梯 + 迁移行（`v0.27.0`，V3 M2 T1a）。
		// 迁移行会随账本读面进 wire（orchestration 写、strategy / core 读）。
		reflect.TypeOf(promotion.Transition{}),

		// review：双重复核声明（`v0.28.0`，V3 M2 T1b）。
		// 声明入 `run.promotion_reviews`，本仓形状是写面与读面共用的 wire。
		reflect.TypeOf(review.Attestation{}),

		// forwardpaper：预注册 spec + 日循环行（`v0.28.0`，V3 M2 T1b）。
		// 闭包带出 StopCondition（阈值量纲已判在 Validate；StopCondition 的数值
		// 字段在 wire_presence 登记为必填：manual 的 0 是合法取值）。
		reflect.TypeOf(forwardpaper.Spec{}),
		reflect.TypeOf(forwardpaper.RunRecord{}),

		// frozen：冠军冻结节（`v0.28.0`，V3 M2 T1b）。
		// strategy 写 `frozen_champions`、orchestration / core 按它读冻结面。
		reflect.TypeOf(frozen.Champion{}),

		// dualrun：双跑预注册 / 容差表 / 日账 / 权威切换（V3 M3 T1a，`v0.29.0`）。
		// 四份都是跨仓 wire 面（orchestration 写账本、core 执行上报、analytics 装报告）；
		// 闭包带出 ToleranceItem / ChainDay / DiffConclusion / ExceedItem。
		reflect.TypeOf(dualrun.Spec{}),
		reflect.TypeOf(dualrun.Tolerance{}),
		reflect.TypeOf(dualrun.DailyRecord{}),
		reflect.TypeOf(dualrun.AuthoritySwitch{}),

		// monitor：五维实际 vs 预期（V3 M3 T7）。
		// 快照入 `run.run_evidence` kind `actual_vs_expected`（core 上报 / orchestration 落账），
		// 三个类型都是跨仓 wire 面；数值字段全部是 `*float64`（缺输入不得折 0）。
		reflect.TypeOf(monitor.ActualVsExpected{}),
		reflect.TypeOf(monitor.Dimension{}),
		reflect.TypeOf(monitor.MetricPair{}),

		// model：可选模型 / challenger 的五个纯形状（V3 M4 T1）。
		// 制品 / 校准 / 服务配置归 strategy 存储，评估结论走 orchestration 的
		// `run.run_evidence`（新 kind `model_evaluation`）；五个都是跨仓 wire 面，
		// 闭包带出 OOSMetric（其 `value` 在 wire_presence 登记为必填数值）。
		reflect.TypeOf(model.ModelArtifactRef{}),
		reflect.TypeOf(model.CalibrationRecord{}),
		reflect.TypeOf(model.ServingConfig{}),
		reflect.TypeOf(model.ModelEvaluation{}),
		reflect.TypeOf(model.FallbackPolicy{}),

		// research：V3 M0 研究协议（2026-12-06，`v0.25.0`）。
		// 四对象 + refs/context 都是跨仓 wire 面（orchestration / data / analytics / agent），
		// 闭包带出 UniverseMember / BaseRunSpec / TrialBudget / SnapshotRef / SpecRef。
		reflect.TypeOf(research.ResearchSpec{}),
		reflect.TypeOf(research.UniverseSpec{}),
		reflect.TypeOf(research.LabelSpec{}),
		reflect.TypeOf(research.ResearchProtocol{}),
		reflect.TypeOf(research.ProtocolRef{}),
		reflect.TypeOf(research.ResearchContext{}),
	}
}

// nonWireStructs 是「明确不进 wire」的结构体白名单：**每一条都必须有理由**。
//
// 判据是「它的序列化格式不是编码成 JSON 结构体」：
//   - canonical hash 的输入（编码由 engine.NewCanonical 逐字段写死）；
//   - 配置绑定（YAML / mapstructure）或进程内计算输入；
//   - 自定义编码（实现 json.Marshaler）或 wire 形态是别的类型（字符串、列表）。
//
// 禁止用「历史遗留」当理由；也不允许整块豁免一个包。
var nonWireStructs = map[string]string{
	modulePath + "/engine.RunSpecInput":           "run_spec_hash 的 canonical 输入：编码由 engine.NewCanonical 逐字段写死，不走 encoding/json（改 tag 不会改 hash，也不该被当成 wire 承诺）",
	modulePath + "/engine.DatasetSnapshotInput":   "dataset_snapshot_hash 的 canonical 输入：同上，编码逐字段写死",
	modulePath + "/engine.DateRange":              "仅作为 DatasetSnapshotInput 的窗口分量出现，自身不过 JSON",
	modulePath + "/engine.StrategyVersionInput":   "version_hash 的 canonical 输入：core / strategy 两仓各算同一 hex，编码在 Hash() 里写死",
	modulePath + "/engine.StrategyRef":            "进程内解析结果；wire 形态是 BacktestRequest.StrategyRef 这个 `id` / `id@hash` 字符串",
	modulePath + "/engine.TradingConfig":          "引擎配置块：绑定格式是 YAML/mapstructure（core engine_trading_config_test 钉住键名），没有 JSON 面",
	modulePath + "/engine.PriceLimitConfig":       "TradingConfig 的嵌套配置块，同上（mapstructure）",
	modulePath + "/engine.InvalidReason":          "进程内有效性裁定结果；wire 面是 BacktestResponse.InvalidReasons 的 Code 字符串列表",
	modulePath + "/engine.KernelCaliber":          "进程内跨内核成交口径比对（CompareKernelCalibers），不进 wire",
	modulePath + "/engine.HostFnContract":         "wasm abi 冻结形状：进程内校验/生成签名用（core pkg/sandbox/wasm），无 JSON 面",
	modulePath + "/engine.HostRegionDeclaration":  "进程内 host 内存区声明（core pkg/sandbox/wasm 读取），无 JSON 面",
	modulePath + "/engine.StaticDataImage":        "进程内 wasm 静态数据段解析结果，无 JSON 面",
	modulePath + "/engine.StaticDataSegment":      "同上：StaticDataImage 的分量",
	modulePath + "/engine.BarEmission":            "进程内 abi 逐 bar 发射缓冲的索引，无 JSON 面",
	modulePath + "/domain.Compatibility":          "CheckCompatibility 的进程内返回值（启动期版本判定），不进 wire",
	modulePath + "/domain.FeatureKeySpec":         "特征键构造输入（FeatureKey 全字段未导出）；wire 面是 FeatureCatalogEntry",
	modulePath + "/domain/market.MarketBarFields": "NewMarketBar 的构造输入；wire 面是 MarketBar 的 marshal 投影（字段全带 tag）",
	modulePath + "/fees.AShareFees":               "费率计算输入（core pkg/portfolio.ComputeFees / tracker.feeSchedule），进程内值对象，无 JSON 面",
}

// TestWireStructsHaveJSONTags 是 R1/R2 的判据入口。
func TestWireStructsHaveJSONTags(t *testing.T) {
	roots := wireRoots()
	seen := map[reflect.Type]bool{}
	var violations []string
	report := func(path, msg string) { violations = append(violations, path+"："+msg) }

	for _, root := range roots {
		walkWireType(root, typePath(root), seen, report)
	}

	// 闭包覆盖到的类型名（审计按 import path + 类型名对齐）。
	reachable := make(map[string]bool, len(seen))
	for t := range seen {
		reachable[t.PkgPath()+"."+t.Name()] = true
	}

	// 闭包之外：全仓审计。任何「有导出字段缺 tag」的结构体要么已被闭包覆盖，
	// 要么必须在白名单里；否则新增结构体默认不受检（守卫会变成摆设）。
	audited := auditRepoStructs(t)
	for name, shape := range audited {
		if !shape.hasUntaggedExportedField {
			continue
		}
		if reachable[name] {
			continue // 闭包已检查，缺 tag 会以字段路径报在上面
		}
		reason, ok := nonWireStructs[name]
		if !ok {
			t.Errorf("%s：有导出字段缺 json tag，且既不在 wire 闭包里、也不在 nonWireStructs 白名单里（新增结构体必须登记，禁止默认不受检）", name)
			continue
		}
		if strings.TrimSpace(reason) == "" {
			t.Errorf("%s：白名单条目没有理由（nonWireStructs 每条都必须写明为什么不进 wire）", name)
		}
	}

	// 白名单反向核对：过期条目必须清掉，否则它会掩盖「已经进 wire 了」。
	for name, reason := range nonWireStructs {
		shape, ok := audited[name]
		if !ok {
			t.Errorf("nonWireStructs 条目 %q 找不到对应结构体（改名/删除后未同步白名单）", name)
			continue
		}
		if strings.TrimSpace(reason) == "" {
			t.Errorf("nonWireStructs 条目 %q 没有理由", name)
		}
		if reachable[name] {
			t.Errorf("nonWireStructs 条目 %q 已进入 wire 闭包：白名单过期，必须删掉并补齐它的 json tag", name)
		}
		if !shape.hasUntaggedExportedField {
			t.Errorf("nonWireStructs 条目 %q 现在没有任何缺 tag 的导出字段（条目多余，应删除）", name)
		}
	}

	for _, v := range violations {
		t.Error(v)
	}
}

// walkWireType 递归检查一个类型在 JSON 序列化下的字段。
//
// 覆盖：指针 / 切片 / 数组 / 映射元素 / 匿名嵌入；实现 json.Marshaler 的类型
// 跳过（字段由自定义编码决定，不由 encoding/json 直接写出）。
func walkWireType(t reflect.Type, at string, seen map[reflect.Type]bool, report func(path, msg string)) {
	if t == nil {
		return
	}
	switch t.Kind() {
	case reflect.Pointer, reflect.Array, reflect.Slice:
		walkWireType(t.Elem(), at+"[]", seen, report)
		return
	case reflect.Map:
		walkWireType(t.Elem(), at+"{}", seen, report)
		return
	case reflect.Struct:
		// 已经走过就跳过：同一类型在多个路径出现时只报一次（路径取首次）。
	default:
		return
	}
	if seen[t] {
		return
	}
	seen[t] = true
	if implementsJSONMarshaler(t) {
		return
	}

	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if f.PkgPath != "" && !f.Anonymous {
			continue // 未导出字段：encoding/json 不会写出
		}
		fieldPath := at + "." + f.Name

		raw, hasTag := f.Tag.Lookup("json")
		key := jsonTagKey(raw)
		switch {
		case f.Anonymous:
			// 匿名嵌入：类型名本身不是 wire 字段（字段会被提升），不要求 tag；
			// 但显式 json:"-" 表示整块不序列化，跳过子树。
			if hasTag && key == "-" {
				continue
			}
		case !hasTag:
			report(fieldPath, "缺 json tag（encoding/json 会写出 Go 字段名，snake_case 对端静默丢弃）")
		case key == "-":
			continue // 显式不进 wire
		case key == "":
			report(fieldPath, "json tag 只有选项、没有键名（例如 `json:\",omitempty\"`）")
		case key == f.Name:
			report(fieldPath, "json tag 键名与 Go 字段名相同（`json:\""+f.Name+"\"` 等于没加，对端 snake_case 会静默丢弃）")
		}

		walkWireType(f.Type, fieldPath, seen, report)
	}
}

// implementsJSONMarshaler 报告该类型是否自带 JSON 编码（字段不由 encoding/json 直出）。
func implementsJSONMarshaler(t reflect.Type) bool {
	marshaler := reflect.TypeOf((*json.Marshaler)(nil)).Elem()
	return t.Implements(marshaler) || reflect.PointerTo(t).Implements(marshaler)
}

// jsonTagKey 取 json tag 的键名（`key,omitempty` → `key`）。
func jsonTagKey(raw string) string {
	if raw == "" {
		return ""
	}
	if key, _, _ := strings.Cut(raw, ","); key != "" {
		return key
	}
	return ""
}

// typePath 给失败信息一个可 grep 的根路径（`engine.contracts.BacktestRequest` 之类）。
func typePath(t reflect.Type) string {
	pkg := t.PkgPath()
	if i := strings.LastIndex(pkg, "/"); i >= 0 {
		pkg = pkg[i+1:]
	}
	return pkg + "." + t.Name()
}

// auditedStruct 是全仓审计的一条记录。
type auditedStruct struct {
	hasUntaggedExportedField bool
}

// libraryPackages 是参与审计的库包（不含 tools/ examples/ conformance/ 自身）。
var libraryPackages = []struct{ dir, importPath string }{
	{"../domain", modulePath + "/domain"},
	{"../domain/market", modulePath + "/domain/market"},
	{"../engine", modulePath + "/engine"},
	{"../broker", modulePath + "/broker"},
	{"../fees", modulePath + "/fees"},
	{"../risk", modulePath + "/risk"},
	{"../run", modulePath + "/run"},
	{"../dataprotocol", modulePath + "/dataprotocol"},
	{"../evidence", modulePath + "/evidence"},
	{"../dualrun", modulePath + "/dualrun"},
	{"../monitor", modulePath + "/monitor"},
	{"../model", modulePath + "/model"},
	{"../promotion", modulePath + "/promotion"},
	{"../review", modulePath + "/review"},
	{"../forwardpaper", modulePath + "/forwardpaper"},
	{"../frozen", modulePath + "/frozen"},
	{"../research", modulePath + "/research"},
}

// auditRepoStructs 用 AST 枚举库包里所有结构体，回答「它有没有导出字段缺 tag」。
//
// 用 AST 而不是反射：反射枚举不到「还没被任何代码引用」的新结构体，而
// 「新增结构体默认不受检」正是本守卫要挡的漏洞。
func auditRepoStructs(t *testing.T) map[string]auditedStruct {
	t.Helper()
	found := map[string]auditedStruct{}
	fset := token.NewFileSet()

	for _, pkg := range libraryPackages {
		entries, err := os.ReadDir(pkg.dir)
		if err != nil {
			t.Fatalf("审计读不到包目录 %s：%v", pkg.dir, err)
		}
		for _, e := range entries {
			name := e.Name()
			if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				continue
			}
			f, err := parser.ParseFile(fset, filepath.Join(pkg.dir, name), nil, 0)
			if err != nil {
				t.Fatalf("审计解析失败 %s：%v", filepath.Join(pkg.dir, name), err)
			}
			ast.Inspect(f, func(n ast.Node) bool {
				ts, ok := n.(*ast.TypeSpec)
				if !ok {
					return true
				}
				st, ok := ts.Type.(*ast.StructType)
				if !ok {
					return true
				}
				missing := false
				for _, fld := range st.Fields.List {
					if len(fld.Names) == 0 {
						continue // 匿名嵌入：字段提升，由闭包逐个检查
					}
					for _, nm := range fld.Names {
						if !nm.IsExported() {
							continue
						}
						raw := ""
						if fld.Tag != nil {
							if unq, err := strconv.Unquote(fld.Tag.Value); err == nil {
								raw = reflect.StructTag(unq).Get("json")
							}
						}
						key := jsonTagKey(raw)
						if key == "" || key == nm.Name {
							missing = true
						}
					}
				}
				found[pkg.importPath+"."+ts.Name.Name] = auditedStruct{hasUntaggedExportedField: missing}
				return true
			})
		}
	}
	return found
}
