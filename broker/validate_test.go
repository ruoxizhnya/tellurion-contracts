package broker

// AD-1 / AD-2 的判据（CONTRACTS-REQ-02，v0.17.0）。

import (
	"strings"
	"testing"
)

func TestOrderRequestValidate_AD1(t *testing.T) {
	base := func() OrderRequest {
		return OrderRequest{Symbol: "600519.SH", Side: SideBuy, Quantity: 100}
	}

	market := base()
	market.OrderType = OrderMarket
	if err := market.Validate(); err != nil {
		t.Fatalf("市价单无限价应合法，得到 %v", err)
	}

	marketWithPrice := base()
	marketWithPrice.OrderType = OrderMarket
	marketWithPrice.LimitPrice = pricePtr(1685.5)
	if err := marketWithPrice.Validate(); err == nil || !strings.Contains(err.Error(), "市价单不得带 limit_price") {
		t.Fatalf("市价单带限价必须拒（静默忽略会让人以为有价格保护），得到 %v", err)
	}

	limitMissing := base()
	limitMissing.OrderType = OrderLimit
	if err := limitMissing.Validate(); err == nil || !strings.Contains(err.Error(), "限价单必须给出 limit_price") {
		t.Fatalf("限价单缺价必须拒，得到 %v", err)
	}

	limitZero := base()
	limitZero.OrderType = OrderLimit
	limitZero.LimitPrice = pricePtr(0)
	if err := limitZero.Validate(); err == nil {
		t.Fatal("限价 <= 0 必须拒（0 元委托没有意义）")
	}

	limitOK := base()
	limitOK.OrderType = OrderLimit
	limitOK.LimitPrice = pricePtr(1685.5)
	if err := limitOK.Validate(); err != nil {
		t.Fatalf("限价单带正价应合法，得到 %v", err)
	}
}

func TestOrderStateValidate_AD2(t *testing.T) {
	base := func(status OrderStatus) OrderState {
		return OrderState{ClientOrderID: "o-1", Status: status}
	}

	if err := base(OrderPending).Validate(); err != nil {
		t.Fatalf("未成交且无均价应合法，得到 %v", err)
	}

	newWithPrice := base(OrderPending)
	newWithPrice.AvgFillPrice = pricePtr(1685.5)
	if err := newWithPrice.Validate(); err == nil || !strings.Contains(err.Error(), "不得带 avg_fill_price") {
		t.Fatalf("未成交状态带均价必须拒（未成交不是均价 0），得到 %v", err)
	}

	filledMissing := base(OrderFilled)
	if err := filledMissing.Validate(); err == nil || !strings.Contains(err.Error(), "必须带 avg_fill_price") {
		t.Fatalf("已成交缺均价必须拒，得到 %v", err)
	}

	filledZero := base(OrderFilled)
	filledZero.AvgFillPrice = pricePtr(0)
	if err := filledZero.Validate(); err == nil {
		t.Fatal("已成交均价 <= 0 必须拒")
	}

	filledOK := base(OrderFilled)
	filledOK.AvgFillPrice = pricePtr(1685.5)
	if err := filledOK.Validate(); err != nil {
		t.Fatalf("已成交带正均价应合法，得到 %v", err)
	}

	partialOK := base(OrderPartiallyFilled)
	partialOK.AvgFillPrice = pricePtr(1685.5)
	if err := partialOK.Validate(); err != nil {
		t.Fatalf("部分成交带正均价应合法，得到 %v", err)
	}
}
