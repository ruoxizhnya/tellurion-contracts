package domain

import (
	"fmt"
	"math"
	"strings"
)

// 声明式意图（V-02.P2）。
//
// 控制面（研究 / 模型 / AI）**只能**输出 IntentEnvelope；把意图编译成订单、
// 过风控、过裁剪器都是执行面的事。这不是分层洁癖：只要意图里能夹带一条
// 订单指令（数量 + 价格 + 方向），「AI 不碰钱」就退化成了约定。
//
// 因此本文件的校验是**拒绝式**的：
//   - 自由文本字段（Hypothesis / Rationale）里出现 SQL / 代码 / 订单指令特征 ⇒ 拒绝；
//   - 目标权重必须是 [0,1] 内的有限值，NaN/Inf 直接拒绝（不夹紧）；
//   - 证据引用必须带内容坐标（source + key + content_hash），缺一个就无法回查；
//   - 参数包只允许标量键值（与 `strategy_params` 同一纪律），不许嵌套可执行结构。

// EvidenceRef 是一条证据坐标：`{source, dataset, key, as_of, content_hash}`。
//
// 与 SPEC 的 citation 口径一致：共享靠同一份数据 + content_hash 坐标，
// 不靠复制。缺 content_hash 的引用无法回查原始记录，等于没有证据。
type EvidenceRef struct {
	// Source 是来源系统（如 "data-service" / "orchestration"）。
	Source string `json:"source"`
	// Dataset 是数据集名（可空：某些证据是单条记录而非数据集）。
	Dataset string `json:"dataset,omitempty"`
	// Key 是记录键（如 run_id / symbol / 报告 ID）。
	Key string `json:"key"`
	// AsOf 是证据的时间点（RFC3339，UTC）。
	AsOf string `json:"as_of"`
	// ContentHash 是内容寻址 hash（64 位小写 hex）。
	ContentHash string `json:"content_hash"`
}

// Validate 校验证据坐标的必填项与 hash 形状。
func (e EvidenceRef) Validate() error {
	if strings.TrimSpace(e.Source) == "" {
		return fmt.Errorf("domain: EvidenceRef 缺少 source")
	}
	if strings.TrimSpace(e.Key) == "" {
		return fmt.Errorf("domain: EvidenceRef(%s) 缺少 key", e.Source)
	}
	if strings.TrimSpace(e.AsOf) == "" {
		return fmt.Errorf("domain: EvidenceRef(%s/%s) 缺少 as_of", e.Source, e.Key)
	}
	if len(e.ContentHash) != 64 {
		return fmt.Errorf("domain: EvidenceRef(%s/%s) 的 content_hash 不是 64 位 hex（得到 %d 位）", e.Source, e.Key, len(e.ContentHash))
	}
	for _, r := range e.ContentHash {
		if !strings.ContainsRune("0123456789abcdef", r) {
			return fmt.Errorf("domain: EvidenceRef(%s/%s) 的 content_hash 不是小写 hex", e.Source, e.Key)
		}
	}
	return nil
}

// TargetHolding 是目标组合里的一行：标的 + 目标权重。
type TargetHolding struct {
	Symbol string  `json:"symbol"`
	Weight float64 `json:"weight"`
}

// IntentEnvelope 是控制面允许输出的**全部**内容。
//
// 刻意没有「订单」「数量」「价格」字段：需要这些字段的意图不是意图，
// 是订单 —— 而订单只能由执行面生成。
type IntentEnvelope struct {
	// Hypothesis 是本次意图的假设（人读，不得夹带可执行载荷）。
	Hypothesis string `json:"hypothesis"`
	// Rationale 是可选的推理说明（同样不得夹带可执行载荷）。
	Rationale string `json:"rationale,omitempty"`
	// ParamPackage 是版本化的参数包引用（id + version_hash）。
	ParamPackage ParamPackageRef `json:"param_package"`
	// TargetPortfolio 是目标持仓（权重之和 <= 1）。
	TargetPortfolio []TargetHolding `json:"target_portfolio"`
	// Constraints 是本次意图声明的约束（键值对，标量值）。
	Constraints map[string]any `json:"constraints,omitempty"`
	// EvidenceRefs 是支撑本次意图的证据坐标。
	EvidenceRefs []EvidenceRef `json:"evidence_refs"`
}

// ParamPackageRef 是版本化参数包的引用：只有 id 与 version_hash 能锁住口径。
type ParamPackageRef struct {
	ID          string `json:"id"`
	VersionHash string `json:"version_hash"`
}

// executableMarkers 是「自由文本里出现就拒绝」的特征串。
//
// 目的不是做完备的注入检测（那不可能），而是把**明显的**载荷通道堵死：
// 意图是给人读的假设陈述，出现 SQL 语句或函数调用形状，说明有人在拿它当
// 执行通道用。宁可误拒一条长文本，也不放过一条可执行载荷。
var executableMarkers = []string{
	"select ", "insert ", "update ", "delete ", "drop ", "truncate ", "alter ",
	"exec(", "eval(", "system(", "os.", "subprocess", "curl ", "wget ",
	"<script", "```", "${", "rm -rf",
}

// findExecutableMarker 返回文本里命中的第一个载荷特征（大小写不敏感）；没有命中返回空串。
func findExecutableMarker(text string) string {
	lower := strings.ToLower(text)
	for _, m := range executableMarkers {
		if strings.Contains(lower, m) {
			return m
		}
	}
	return ""
}

// Validate 校验意图信封的全部不变量。
//
// 失败语义（V-02.P6「模型输出隔离」的落地）：检出代码/SQL/订单指令特征 ⇒ 拒绝；
// 非法 intent 不得生成订单，也不得被降级成「空意图」继续跑。
func (e IntentEnvelope) Validate() error {
	if strings.TrimSpace(e.Hypothesis) == "" {
		return fmt.Errorf("domain: IntentEnvelope 缺少 hypothesis")
	}
	for field, text := range map[string]string{"hypothesis": e.Hypothesis, "rationale": e.Rationale} {
		if marker := findExecutableMarker(text); marker != "" {
			return fmt.Errorf("domain: IntentEnvelope 的 %s 含可执行载荷特征 %q（意图只承载结构化字段，不承载代码/SQL/订单指令）", field, marker)
		}
	}
	if strings.TrimSpace(e.ParamPackage.ID) == "" {
		return fmt.Errorf("domain: IntentEnvelope 缺少 param_package.id")
	}
	if e.ParamPackage.VersionHash == "" {
		return fmt.Errorf("domain: IntentEnvelope 的 param_package 缺少 version_hash（无版本 = 不可复现）")
	}
	if len(e.TargetPortfolio) == 0 {
		return fmt.Errorf("domain: IntentEnvelope 的 target_portfolio 为空（空仓也是一次决策，必须显式声明）")
	}
	seen := make(map[string]bool, len(e.TargetPortfolio))
	total := 0.0
	for i, h := range e.TargetPortfolio {
		if strings.TrimSpace(h.Symbol) == "" {
			return fmt.Errorf("domain: IntentEnvelope 的 target_portfolio[%d] 缺少 symbol", i)
		}
		if seen[h.Symbol] {
			return fmt.Errorf("domain: IntentEnvelope 的 target_portfolio 重复出现 %q（重复行会让权重合并歧义）", h.Symbol)
		}
		seen[h.Symbol] = true
		if math.IsNaN(h.Weight) || math.IsInf(h.Weight, 0) || h.Weight < 0 || h.Weight > 1 {
			return fmt.Errorf("domain: IntentEnvelope 的 target_portfolio[%d](%s) 权重必须是 [0,1] 内的有限值，得到 %v", i, h.Symbol, h.Weight)
		}
		total += h.Weight
	}
	if total > 1+1e-9 {
		return fmt.Errorf("domain: IntentEnvelope 的目标权重之和 %v 超过 1", total)
	}
	for k, v := range e.Constraints {
		if strings.TrimSpace(k) == "" {
			return fmt.Errorf("domain: IntentEnvelope 的 constraints 含空键")
		}
		if v == nil {
			continue
		}
		switch v.(type) {
		case bool, string, int, int32, int64, float32, float64:
			// 标量：允许。
		default:
			return fmt.Errorf("domain: IntentEnvelope 的 constraints[%q] 是 %T（只允许标量，嵌套结构会成为载荷通道）", k, v)
		}
	}
	if len(e.EvidenceRefs) == 0 {
		return fmt.Errorf("domain: IntentEnvelope 缺少 evidence_refs（无证据的意图不可执行）")
	}
	for i, ref := range e.EvidenceRefs {
		if err := ref.Validate(); err != nil {
			return fmt.Errorf("domain: IntentEnvelope 的 evidence_refs[%d]: %w", i, err)
		}
	}
	return nil
}
