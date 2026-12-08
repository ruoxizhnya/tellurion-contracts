package lifecycle

// 八态词表与 §8.3 边表的判据（V3 M3 T11）。
//
// 这里钉三件事：
//   - 八态闭集与终态语义（`retired` / `superseded`）；
//   - 边表**逐条**冻结：18 条合法边全通过，其余 8×8−18 个组合（含同态自环、跳级、
//     跨级、终态出边、非法状态）全拒；
//   - `AllowedTransitions` 的契约：升序、返回拷贝、无出边返回空切片而不是 nil。

import (
	"testing"
)

// allStates 是八态的冻结顺序（与设计 §8.3 表头一致，便于人工对照）。
var allStates = []State{
	StateActive,
	StateWatch,
	StateReduced,
	StateSuspended,
	StateRevalidating,
	StateReactivated,
	StateRetired,
	StateSuperseded,
}

// frozenEdges 是设计 §8.3 的 18 条边（手抄一遍做独立对拍：边表改了这里必须同时改，
// 否则本用例红）。
var frozenEdges = map[legalEdge]bool{
	{StateActive, StateWatch}:             true,
	{StateWatch, StateActive}:             true,
	{StateWatch, StateReduced}:            true,
	{StateReduced, StateActive}:           true,
	{StateReduced, StateSuspended}:        true,
	{StateSuspended, StateRevalidating}:   true,
	{StateRevalidating, StateReactivated}: true,
	{StateRevalidating, StateRetired}:     true,
	{StateRevalidating, StateSuperseded}:  true,
	{StateReactivated, StateActive}:       true,
	{StateActive, StateRetired}:           true,
	{StateActive, StateSuperseded}:        true,
	{StateWatch, StateRetired}:            true,
	{StateWatch, StateSuperseded}:         true,
	{StateReduced, StateRetired}:          true,
	{StateReduced, StateSuperseded}:       true,
	{StateSuspended, StateRetired}:        true,
	{StateSuspended, StateSuperseded}:     true,
}

func TestStateIsValidAcceptsEightStates(t *testing.T) {
	for _, state := range allStates {
		if !state.IsValid() {
			t.Fatalf("%q 必须是合法状态", state)
		}
	}
}

func TestStateIsValidRejectsUnknown(t *testing.T) {
	for _, state := range []State{"", "Active", "running", "retire", "suspended ", "terminated"} {
		if state.IsValid() {
			t.Fatalf("%q 不在八态内，不得判合法", state)
		}
	}
}

func TestStateIsTerminal(t *testing.T) {
	for _, state := range allStates {
		want := state == StateRetired || state == StateSuperseded
		if got := state.IsTerminal(); got != want {
			t.Fatalf("%q 的终态判定：got %v want %v", state, got, want)
		}
	}
}

// TestEdgeTableIsFrozenToDesign 逐条对拍 §8.3：合法边全通过，其余组合全拒。
func TestEdgeTableIsFrozenToDesign(t *testing.T) {
	if len(transitionEdges) != len(frozenEdges) {
		t.Fatalf("边表条数漂移：代码 %d 条 / 设计 %d 条", len(transitionEdges), len(frozenEdges))
	}
	if len(frozenEdges) != 18 {
		t.Fatalf("设计 §8.3 是 18 条边，对拍表写了 %d 条", len(frozenEdges))
	}

	checked := 0
	for _, from := range allStates {
		for _, to := range allStates {
			want := frozenEdges[legalEdge{from: from, to: to}]
			if got := IsAllowedTransition(from, to); got != want {
				t.Fatalf("%s → %s：got %v want %v（边表是唯一真相）", from, to, got, want)
			}
			checked++
		}
	}
	if checked != 64 {
		t.Fatalf("必须穷举 8×8=64 个组合，实际 %d", checked)
	}
}

// TestSkipEdgesAreRejected 点名设计里最容易「顺手放行」的几条跳级 / 跨级边。
func TestSkipEdgesAreRejected(t *testing.T) {
	cases := []struct {
		name string
		from State
		to   State
	}{
		{"suspended 跳级到 active（回退也必须走 revalidating）", StateSuspended, StateActive},
		{"active 跳级到 reduced", StateActive, StateReduced},
		{"active 跳级到 suspended", StateActive, StateSuspended},
		{"watch 跳级到 suspended", StateWatch, StateSuspended},
		{"active 跳级到 revalidating", StateActive, StateRevalidating},
		{"revalidating 直达 active（必须先 reactivated）", StateRevalidating, StateActive},
		{"reactivated 不得直奔 retired", StateReactivated, StateRetired},
		{"同态自环 active → active", StateActive, StateActive},
		{"同态自环 revalidating → revalidating", StateRevalidating, StateRevalidating},
		{"终态出边 retired → active", StateRetired, StateActive},
		{"终态出边 retired → revalidating", StateRetired, StateRevalidating},
		{"终态出边 superseded → active", StateSuperseded, StateActive},
		{"终态互转 retired → superseded", StateRetired, StateSuperseded},
		{"非法起点空串", State(""), StateActive},
		{"非法终点拼写", StateActive, State("Retired")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if IsAllowedTransition(tc.from, tc.to) {
				t.Fatalf("%s：%q → %q 必须被拒", tc.name, tc.from, tc.to)
			}
		})
	}
}

func TestAllowedTransitionsAreAscendingAndComplete(t *testing.T) {
	total := 0
	for _, from := range allStates {
		targets := AllowedTransitions(from)
		total += len(targets)
		for i := 1; i < len(targets); i++ {
			if targets[i-1] >= targets[i] {
				t.Fatalf("%q 的去向必须升序且不重复：第 %d 项 %q 不小于第 %d 项 %q",
					from, i-1, targets[i-1], i, targets[i])
			}
		}
		for _, to := range targets {
			if !IsAllowedTransition(from, to) {
				t.Fatalf("%q 的去向里出现 %q，但它不在边表里", from, to)
			}
		}
	}
	if total != 18 {
		t.Fatalf("八态出边合计必须是 18 条，实际 %d 条", total)
	}
}

func TestAllowedTransitionsOfTerminalIsEmpty(t *testing.T) {
	for _, terminal := range []State{StateRetired, StateSuperseded} {
		targets := AllowedTransitions(terminal)
		if targets == nil {
			t.Fatalf("%q 必须返回空切片而不是 nil（「没有出边」与「没问」要可区分）", terminal)
		}
		if len(targets) != 0 {
			t.Fatalf("%q 是终态，不得有出边，得到 %v", terminal, targets)
		}
	}
	invalid := AllowedTransitions(State("running"))
	if invalid == nil || len(invalid) != 0 {
		t.Fatalf("非法状态的去向必须是空切片，得到 %#v", invalid)
	}
}

// TestAllowedTransitionsReturnsCopy 证明调用方改返回值不会污染边表。
func TestAllowedTransitionsReturnsCopy(t *testing.T) {
	first := AllowedTransitions(StateSuspended)
	if len(first) != 3 {
		t.Fatalf("suspended 应有 3 个去向（revalidating / retired / superseded），得到 %v", first)
	}
	first[0] = State("tampered")
	second := AllowedTransitions(StateSuspended)
	if second[0] == State("tampered") {
		t.Fatal("AllowedTransitions 必须返回拷贝：改返回值污染了边表")
	}
}
