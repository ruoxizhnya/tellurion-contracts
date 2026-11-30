package domain

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"strings"
)

// UndefinedMetric 说明某个指标为什么**没有取值**（而不是取到 0）。
//
// 背景（2026-12-01 裁决）：walk-forward 的派生指标里有天然的「未定义」情形——
// 例如 `oos_vs_train` 在两段 Sharpe 之比被 `train_sharpe ≈ 0` 除时为 NaN，
// 单窗口时样本标准差也是 NaN。`encoding/json` 不支持 NaN/Inf，早先的写法会让
// 整份报告 marshal 失败，gin 再把错误吞成 `200 + 空 body`（见 core 台账
// `CORE-WALKFORWARD-REPORT-NONFINITE`）。
//
// 裁决口径：
//  1. 非有限浮点在 JSON 里写 `null`，**字段保留不省略**——省略会被读成「没有
//     这个字段」，与「字段存在但值未定义」混为一谈；
//  2. 在该对象上附 `undefined_metrics`，逐项写明是哪个指标、为什么没定义，
//     避免消费端把 `null` 静默当成 0；
//  3. 500 只留给真正畸形的报告，不因为某个窗口的指标未定义就废掉整份报告。
type UndefinedMetric struct {
	// Metric 是被写回 null 的 JSON 字段路径（明细对象内为该字段的 json tag；
	// 报告级嵌套到窗口时为 `windows[0].oos_vs_train` 这类带下标的路径）。
	Metric string `json:"metric"`
	// Reason 是给人和 LLM 看的原因，例如 "train_sharpe ≈ 0 ⇒ 比值无定义"。
	Reason string `json:"reason"`
}

// bn 是空值判定用的 sentinel：用来区分「字段零值且带 omitempty 应省略」。
const (
	reasonDenominator  = "分母 ≈ 0 ⇒ 比值无定义"
	reasonSingleSample = "样本数 < 2 ⇒ 标准差无定义"
	reasonNonFinite    = "上游计算产生了非有限值(NaN/Inf)"
)

// writeFinite 把浮点写进 map：有限值原样（并遵守 omitempty），非有限值写 nil
// 并登记到 undefined。
func writeFinite(dst map[string]any, key string, v float64, omitEmpty bool, path string, undefined *[]UndefinedMetric) {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		// 显式写 null：字段必须在，否则消费端会读成「没有这个字段」。
		dst[key] = nil
		*undefined = append(*undefined, UndefinedMetric{Metric: path, Reason: nonFiniteReason(key, v)})
		return
	}
	if omitEmpty && v == 0 {
		return
	}
	dst[key] = v
}

// nonFiniteReason 给已知的派生指标补上具体原因，未知指标用通用说法。
func nonFiniteReason(key string, v float64) string {
	switch key {
	case "oos_vs_train", "avg_degradation", "std_degradation", "degradation":
		if math.IsNaN(v) {
			return "train_sharpe ≈ 0 ⇒ " + reasonDenominator
		}
	case "std_test_sharpe":
		if math.IsNaN(v) {
			return reasonSingleSample
		}
	}
	return reasonNonFinite
}

// MarshalJSON 让 WalkForwardResult 在指标未定义时输出 `null` + `undefined_metrics`，
// 而不是让整份报告 marshal 失败。
func (r WalkForwardResult) MarshalJSON() ([]byte, error) {
	out := map[string]any{
		"window_index": r.WindowIndex,
		"train_start":  r.TrainStart,
		"train_end":    r.TrainEnd,
		"test_start":   r.TestStart,
		"test_end":     r.TestEnd,
	}
	undefined := make([]UndefinedMetric, 0, 2)

	if r.TrainResult != nil {
		v, err := marshalValue(r.TrainResult)
		if err != nil {
			return nil, err
		}
		out["train_result"] = v
	}
	if r.TestResult != nil {
		v, err := marshalValue(r.TestResult)
		if err != nil {
			return nil, err
		}
		out["test_result"] = v
	}

	writeFinite(out, "train_sharpe", r.TrainSharpe, false, "train_sharpe", &undefined)
	writeFinite(out, "test_sharpe", r.TestSharpe, false, "test_sharpe", &undefined)
	writeFinite(out, "test_return", r.TestReturn, false, "test_return", &undefined)
	writeFinite(out, "test_max_drawdown", r.TestMaxDrawdown, false, "test_max_drawdown", &undefined)
	writeFinite(out, "oos_vs_train", r.OOSvsTrain, false, "oos_vs_train", &undefined)

	if len(undefined) > 0 {
		out["undefined_metrics"] = undefined
	}
	return json.Marshal(out)
}

// MarshalJSON 让 WalkForwardReport 的报告级聚合指标同样遵守 null + undefined_metrics。
// 嵌套的窗口对象走各自的 MarshalJSON（因此每个窗口带自己的 undefined_metrics）。
func (r WalkForwardReport) MarshalJSON() ([]byte, error) {
	out := map[string]any{
		"strategy_id":  r.StrategyID,
		"universe":     r.Universe,
		"overall_pass": r.OverallPass,
	}
	undefined := make([]UndefinedMetric, 0, 4)

	if r.Windows != nil {
		windows, err := marshalValue(r.Windows)
		if err != nil {
			return nil, err
		}
		out["windows"] = windows
	} else {
		out["windows"] = []any{}
	}

	writeFinite(out, "avg_test_sharpe", r.AvgTestSharpe, false, "avg_test_sharpe", &undefined)
	writeFinite(out, "avg_test_return", r.AvgTestReturn, false, "avg_test_return", &undefined)
	writeFinite(out, "avg_test_max_drawdown", r.AvgTestMaxDD, false, "avg_test_max_drawdown", &undefined)
	writeFinite(out, "avg_degradation", r.AvgDegradation, false, "avg_degradation", &undefined)
	writeFinite(out, "pass_rate", r.PassRate, false, "pass_rate", &undefined)
	writeFinite(out, "std_test_sharpe", r.StdTestSharpe, false, "std_test_sharpe", &undefined)
	writeFinite(out, "std_degradation", r.StdDegradation, false, "std_degradation", &undefined)
	writeFinite(out, "overfit_score", r.OverfitScore, false, "overfit_score", &undefined)
	writeFinite(out, "prob_no_overfit", r.ProbNoOverfit, false, "prob_no_overfit", &undefined)
	writeFinite(out, "stability_score", r.StabilityScore, false, "stability_score", &undefined)

	if len(undefined) > 0 {
		out["undefined_metrics"] = undefined
	}
	return json.Marshal(out)
}

// marshalValue 处理嵌套值：带自定义 MarshalJSON 的类型直接用其序列化结果
// （RawMessage），其余交给标准库（BacktestResult 等不含 NaN 的来源）。
func marshalValue(v any) (json.RawMessage, error) {
	if v == nil {
		return json.RawMessage("null"), nil
	}
	if m, ok := v.(json.Marshaler); ok {
		raw, err := m.MarshalJSON()
		if err != nil {
			return nil, err
		}
		return json.RawMessage(raw), nil
	}
	// 切片里的元素也可能带自定义 MarshalJSON（[]*WalkForwardResult）。
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Slice {
		items := make([]any, 0, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			elem := rv.Index(i).Interface()
			var payload any = elem
			if m, ok := elem.(json.Marshaler); ok {
				raw, err := m.MarshalJSON()
				if err != nil {
					return nil, err
				}
				payload = json.RawMessage(raw)
			} else if elem != nil {
				raw, err := json.Marshal(elem)
				if err != nil {
					return nil, err
				}
				payload = json.RawMessage(raw)
			} else {
				payload = nil
			}
			items = append(items, payload)
		}
		return json.Marshal(items)
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("marshal nested value: %w", err)
	}
	return json.RawMessage(raw), nil
}

// UndefinedMetricNames 返回被登记为未定义的指标名列表（不含原因），供消费端
// 做「显式未定义态」判断；两者皆空时返回 nil。
func UndefinedMetricNames(list []UndefinedMetric) []string {
	if len(list) == 0 {
		return nil
	}
	names := make([]string, 0, len(list))
	for _, m := range list {
		names = append(names, strings.TrimSpace(m.Metric))
	}
	return names
}
