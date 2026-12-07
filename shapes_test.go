package contracts

// shapes_test.go 是「纯形状不得自带 hash 派生方法」的反射钉子（ADR-053 D4）。
//
// 三个新形状的派生方法（`definition_hash` / `policy_hash` / `rebalance_hash`）
// 归各自 owner 仓；契约层多出一个 `*Hash()` 方法，就等于 contracts 替 owner
// 决定了「哪些字段入 hash」。字段名里带 `Hash` 是允许的（那是形状本身），
// 方法名里带 `Hash` 一律判红。

import (
	"reflect"
	"strings"
	"testing"

	"github.com/ruoxizhnya/tellurion-contracts/portfolio"
	"github.com/ruoxizhnya/tellurion-contracts/strategy"
)

func TestShapeHasNoHashMethod(t *testing.T) {
	shapes := []struct {
		name string
		typ  reflect.Type
	}{
		{"strategy.StrategyDefinition", reflect.TypeOf(strategy.StrategyDefinition{})},
		{"portfolio.PortfolioPolicy", reflect.TypeOf(portfolio.PortfolioPolicy{})},
		{"portfolio.RebalanceDecision", reflect.TypeOf(portfolio.RebalanceDecision{})},
	}
	for _, shape := range shapes {
		for _, typ := range []reflect.Type{shape.typ, reflect.PointerTo(shape.typ)} {
			for i := 0; i < typ.NumMethod(); i++ {
				if method := typ.Method(i).Name; strings.Contains(method, "Hash") {
					t.Errorf("%s 不得有 hash 派生方法（方法集里有 %s）：派生归 owner 仓", shape.name, method)
				}
			}
		}
	}
}
