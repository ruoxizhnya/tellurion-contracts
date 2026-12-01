package domain

import (
	"encoding/json"
	"math"
	"reflect"
	"strings"
	"testing"
)

// 2026-12-01 裁决：非有限浮点导出为 null、字段保留，并在对象上附
// undefined_metrics；不得因一个窗口指标未定义就让整份报告 marshal 失败。
func TestWalkForwardResult_MarshalJSON_NullAndUndefined(t *testing.T) {
	r := WalkForwardResult{
		WindowIndex: 1,
		TrainStart:  "2026-10-01",
		TrainEnd:    "2026-10-31",
		TestStart:   "2026-11-01",
		TestEnd:     "2026-11-15",
		TrainSharpe: 0,
		TestSharpe:  0.8,
		OOSvsTrain:  math.NaN(),
	}

	raw, err := json.Marshal(r)
	if err != nil {
		t.Fatalf("marshal 不得因 NaN 失败: %v", err)
	}

	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("解不出自己产的 JSON: %v", err)
	}

	// 字段必须在、值为 null（不是被省略）。
	v, ok := got["oos_vs_train"]
	if !ok {
		t.Fatalf("oos_vs_train 必须保留字段（省略会与「字段不存在」混淆）: %s", raw)
	}
	if v != nil {
		t.Fatalf("非有限值必须写 null，实际 %v", v)
	}
	if got["test_sharpe"] != 0.8 {
		t.Fatalf("有限值不得被改写: %v", got["test_sharpe"])
	}

	list, ok := got["undefined_metrics"].([]any)
	if !ok || len(list) != 1 {
		t.Fatalf("应登记 1 条 undefined_metrics，实际 %v", got["undefined_metrics"])
	}
	item := list[0].(map[string]any)
	if item["metric"] != "oos_vs_train" {
		t.Fatalf("metric 应为 oos_vs_train，实际 %v", item["metric"])
	}
	reason, _ := item["reason"].(string)
	if !strings.Contains(reason, "train_sharpe") {
		t.Fatalf("reason 要点名成因（train_sharpe≈0），实际 %q", reason)
	}
}

func TestWalkForwardReport_MarshalJSON_AggregateAndNested(t *testing.T) {
	report := WalkForwardReport{
		StrategyID:     "momentum",
		Universe:       "csi300",
		AvgTestSharpe:  1.1,
		AvgDegradation: math.NaN(),
		StdTestSharpe:  math.NaN(),
		Windows: []*WalkForwardResult{
			{WindowIndex: 1, OOSvsTrain: math.NaN()},
			{WindowIndex: 2, OOSvsTrain: 0.5},
		},
	}

	raw, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("整份报告不得因 NaN 失败: %v", err)
	}

	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("解不出自己产的 JSON: %v", err)
	}

	// 报告级：两个聚合指标都未定义，字段在、值为 null。
	for _, key := range []string{"avg_degradation", "std_test_sharpe"} {
		v, ok := got[key]
		if !ok || v != nil {
			t.Fatalf("%s 应保留字段且为 null，实际 ok=%v v=%v", key, ok, v)
		}
	}
	reportUndefined := got["undefined_metrics"].([]any)
	if len(reportUndefined) != 2 {
		t.Fatalf("报告级应登记 2 条未定义，实际 %v", reportUndefined)
	}

	// 嵌套窗口各带自己的 undefined_metrics：窗口 1 有、窗口 2 没有。
	windows := got["windows"].([]any)
	if len(windows) != 2 {
		t.Fatalf("窗口数应为 2，实际 %d", len(windows))
	}
	w1 := windows[0].(map[string]any)
	if w1["oos_vs_train"] != nil {
		t.Fatalf("窗口 1 的 oos_vs_train 应为 null，实际 %v", w1["oos_vs_train"])
	}
	if list, ok := w1["undefined_metrics"].([]any); !ok || len(list) != 1 {
		t.Fatalf("窗口 1 应带自己的 undefined_metrics，实际 %v", w1["undefined_metrics"])
	}
	w2 := windows[1].(map[string]any)
	if _, ok := w2["undefined_metrics"]; ok {
		t.Fatalf("窗口 2 指标都有定义，不该出现 undefined_metrics")
	}
	if w2["oos_vs_train"] != 0.5 {
		t.Fatalf("窗口 2 的有限值不得被改写: %v", w2["oos_vs_train"])
	}
}

func TestWalkForwardReport_MarshalJSON_FiniteHasNoUndefinedList(t *testing.T) {
	report := WalkForwardReport{
		StrategyID:     "momentum",
		AvgTestSharpe:  1.1,
		AvgDegradation: 0.9,
		Windows:        []*WalkForwardResult{{WindowIndex: 1, OOSvsTrain: 0.9}},
	}
	raw, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(raw), "undefined_metrics") {
		t.Fatalf("无未定义指标时不该出现 undefined_metrics: %s", raw)
	}

	// windows 必须恒在（消费端不该靠「有没有这个键」判断空报告）。
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if _, ok := got["windows"]; !ok {
		t.Fatalf("windows 字段必须保留: %s", raw)
	}
}

// 消费端契约：解回来之后 undefined_metrics 必须能被读到，浮点字段落到零值，
// 于是「未定义」由列表显式表达，而不是让调用方从 0 猜。
func TestWalkForwardReport_Decode_ExposesUndefined(t *testing.T) {
	raw := []byte(`{
	  "strategy_id":"momentum","universe":"csi300","windows":[
	    {"window_index":1,"oos_vs_train":null,"undefined_metrics":[{"metric":"oos_vs_train","reason":"train_sharpe ≈ 0 ⇒ 分母 ≈ 0"}]}
	  ],
	  "avg_degradation":null,
	  "undefined_metrics":[{"metric":"avg_degradation","reason":"train_sharpe ≈ 0 ⇒ 分母 ≈ 0"}]
	}`)

	var report WalkForwardReport
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatalf("null 不得让解码失败: %v", err)
	}
	if report.AvgDegradation != 0 {
		t.Fatalf("null 落到零值，实际 %v", report.AvgDegradation)
	}
	names := UndefinedMetricNames(report.UndefinedMetrics)
	if len(names) != 1 || names[0] != "avg_degradation" {
		t.Fatalf("报告级未定义指标应可读，实际 %v", names)
	}
	if len(report.Windows) != 1 {
		t.Fatalf("窗口数应为 1，实际 %d", len(report.Windows))
	}
	if got := UndefinedMetricNames(report.Windows[0].UndefinedMetrics); len(got) != 1 || got[0] != "oos_vs_train" {
		t.Fatalf("窗口级未定义指标应可读，实际 %v", got)
	}
}

func intPtr(v int) *int { return &v }

// TestWalkForwardParams_JSONTags 钉住切窗参数的线上键名（2026-12-01 补 tag）。
//
// 修的是什么：没有 json tag 时 `{"train_days":60}` 会被 `encoding/json` 静默丢弃
// （它只做 Go 字段名的大小写不敏感匹配，不认下划线），于是请求里写的窗口参数从没生效、
// 一律按 250/60/60 跑。这条用例双向钉：解得到（snake_case 真生效）、出得来（编码也是 snake_case）。
func TestWalkForwardParams_JSONTags(t *testing.T) {
	const wire = `{"train_days":60,"test_days":20,"step_days":20,"min_train_days":30}`

	var params WalkForwardParams
	dec := json.NewDecoder(strings.NewReader(wire))
	dec.DisallowUnknownFields() // 线上绑定是严格模式，这条腿必须走同一条路
	if err := dec.Decode(&params); err != nil {
		t.Fatalf("snake_case 键必须能绑上（严格模式下也不得报未知字段）: %v", err)
	}
	want := WalkForwardParams{TrainDays: intPtr(60), TestDays: intPtr(20), StepDays: intPtr(20), MinTrainDays: intPtr(30)}
	if !reflect.DeepEqual(params, want) {
		t.Fatalf("解码结果 = %+v，期望 %+v —— tag 没生效时这里会是全 nil", params, want)
	}

	raw, err := json.Marshal(params)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(raw) != wire {
		t.Fatalf("编码 = %s，期望 %s（字段名与顺序即 wire 契约）", raw, wire)
	}
}

// WalkForwardParams 的字段必须全部带 json tag：漏一个就是「该键静默丢弃」的同一个坑。
func TestWalkForwardParams_EveryFieldTagged(t *testing.T) {
	typ := reflect.TypeOf(WalkForwardParams{})
	want := []string{"train_days", "test_days", "step_days", "min_train_days"}
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		if got := field.Tag.Get("json"); got != want[i] {
			t.Fatalf("%s 的 json tag = %q，期望 %q", field.Name, got, want[i])
		}
	}
	if typ.NumField() != len(want) {
		t.Fatalf("字段数 = %d，期望 %d —— 加字段请同时补 tag 与本清单", typ.NumField(), len(want))
	}
}

// TestWalkForwardParams_Validate 钉住 AD-5：nil = 未提供（按默认）合法；
// 显式 0 / 负数非法。旧语义「0 = 未提供」已废止，不得复活。
func TestWalkForwardParams_Validate(t *testing.T) {
	if err := (WalkForwardParams{}).Validate(); err != nil {
		t.Fatalf("全 nil 应合法（按默认窗口），得到 %v", err)
	}
	if err := (WalkForwardParams{TrainDays: intPtr(60)}).Validate(); err != nil {
		t.Fatalf("部分提供且为正数应合法，得到 %v", err)
	}
	for name, p := range map[string]WalkForwardParams{
		"train_days=0":   {TrainDays: intPtr(0)},
		"test_days=-1":   {TestDays: intPtr(-1)},
		"step_days=0":    {StepDays: intPtr(0)},
		"min_train=0":    {MinTrainDays: intPtr(0)},
		"mixed 60 and 0": {TrainDays: intPtr(60), TestDays: intPtr(0)},
	} {
		if err := p.Validate(); err == nil {
			t.Errorf("%s 必须拒（窗口 0/负数无意义）", name)
		}
	}
}
