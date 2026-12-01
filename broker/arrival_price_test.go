package broker

// `arrival_price` 的可选性守卫（v0.12.0，BROKER-V17-ARRIVAL-PRICE-PASSTHROUGH 的契约腿）。
//
// 判据只有一条但必须两头都钉住：**「未提供」与「提供了 0」必须可分**。
// 用 0 冒充缺失会让下游（core `pkg/ledger` 的滑点分解）凭空得到一条漂亮曲线，
// 因此序列化侧（缺键 vs 出 0）与反序列化侧（nil vs 指向 0）各钉一次。
// 严格解码同时留在册：新增字段不得把未知字段从「拒」变成「忽略」。

import (
	"encoding/json"
	"strings"
	"testing"
)

func pricePtr(v float64) *float64 { return &v }

// TestArrivalPrice_AbsentIsNotZero 钉住序列化侧的三态：缺省不写键、0 写 0、正值写值。
func TestArrivalPrice_AbsentIsNotZero(t *testing.T) {
	base := OrderRequest{
		ClientOrderID: "c-1", AccountID: "acc-1", Symbol: "600519",
		Side: SideBuy, OrderType: OrderLimit, Quantity: 100, LimitPrice: pricePtr(1685.5),
	}
	baseWant := `{"client_order_id":"c-1","account_id":"acc-1","symbol":"600519","side":"buy","order_type":"limit","quantity":100,"limit_price":1685.5}`

	cases := []struct {
		name  string
		price *float64
		want  string
	}{
		{"未提供不写键", nil, baseWant},
		{"提供了 0 必须写出 0", pricePtr(0), baseWant[:len(baseWant)-1] + `,"arrival_price":0}`},
		{"提供了正值逐字写出", pricePtr(1685.5), baseWant[:len(baseWant)-1] + `,"arrival_price":1685.5}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := base
			req.ArrivalPrice = c.price
			got, err := json.Marshal(req)
			if err != nil {
				t.Fatalf("json.Marshal(OrderRequest): %v", err)
			}
			if string(got) != c.want {
				t.Fatalf("OrderRequest wire 不符:\n got: %s\nwant: %s", got, c.want)
			}

			// OrderState 同一语义：回带不得凭空造出该键，也不得吞掉 0。
			state := OrderState{
				ClientOrderID: "c-1", BrokerOrderID: "b-9", Status: OrderFilled,
				FilledQuantity: 100, AvgFillPrice: pricePtr(1685.5), RemainingQuantity: 0,
				LastUpdate: fixedTS(), ArrivalPrice: c.price,
			}
			stateGot, err := json.Marshal(state)
			if err != nil {
				t.Fatalf("json.Marshal(OrderState): %v", err)
			}
			stateWant := `{"client_order_id":"c-1","broker_order_id":"b-9","status":"filled","filled_quantity":100,"avg_fill_price":1685.5,"remaining_quantity":0,"last_update":"2026-11-07T09:30:00Z"}`
			if c.price != nil {
				stateWant = stateWant[:len(stateWant)-1] + `,"arrival_price":` + trimFloat(*c.price) + `}`
			}
			if string(stateGot) != stateWant {
				t.Fatalf("OrderState wire 不符:\n got: %s\nwant: %s", stateGot, stateWant)
			}
		})
	}
}

// TestArrivalPrice_DecodeKeepsThreeStates 钉住反序列化侧：缺键 / null ⇒ nil，
// 显式 0 ⇒ 指向 0（可区分但不是合法到达价），正值 ⇒ 值。
func TestArrivalPrice_DecodeKeepsThreeStates(t *testing.T) {
	base := `{"client_order_id":"c-1","account_id":"acc-1","symbol":"600519","side":"buy","order_type":"market","quantity":100`

	cases := []struct {
		name    string
		extra   string
		wantNil bool
		wantVal float64
	}{
		{"缺键即未覆盖", "", true, 0},
		{"显式 null 即未覆盖", `,"arrival_price":null`, true, 0},
		{"显式 0 可区分（wire 保真，语义非法由消费方判）", `,"arrival_price":0`, false, 0},
		{"正值原样落位", `,"arrival_price":1685.5`, false, 1685.5},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var req OrderRequest
			if err := json.Unmarshal([]byte(base+c.extra+"}"), &req); err != nil {
				t.Fatalf("json.Unmarshal(OrderRequest): %v", err)
			}
			if c.wantNil {
				if req.ArrivalPrice != nil {
					t.Fatalf("缺键/null 应解成 nil，实际 %v", *req.ArrivalPrice)
				}
				return
			}
			if req.ArrivalPrice == nil {
				t.Fatal("显式给出的 arrival_price 不得被吞成 nil（未提供与提供了 0 必须可分）")
			}
			if *req.ArrivalPrice != c.wantVal {
				t.Fatalf("arrival_price 解成 %v，期望 %v", *req.ArrivalPrice, c.wantVal)
			}
		})
	}
}

// TestArrivalPrice_StrictDecodeStillRejectsUnknown 钉住「新增字段不放宽严格解码」。
func TestArrivalPrice_StrictDecodeStillRejectsUnknown(t *testing.T) {
	decode := func(payload string, v any) error {
		dec := json.NewDecoder(strings.NewReader(payload))
		dec.DisallowUnknownFields()
		return dec.Decode(v)
	}

	okReq := `{"client_order_id":"c-1","account_id":"acc-1","symbol":"600519","side":"buy","order_type":"market","quantity":100,"arrival_price":1685.5}`
	var req OrderRequest
	if err := decode(okReq, &req); err != nil {
		t.Fatalf("已知字段（含 arrival_price）必须能严格解码：%v", err)
	}
	if req.ArrivalPrice == nil || *req.ArrivalPrice != 1685.5 {
		t.Fatalf("arrival_price 未落到字段上：%v", req.ArrivalPrice)
	}

	for _, payload := range []string{
		`{"client_order_id":"c-1","arrival_prices":1685.5}`,
		`{"client_order_id":"c-1","arrivalPrice":1685.5}`,
	} {
		var got OrderRequest
		if err := decode(payload, &got); err == nil {
			t.Fatalf("未知字段必须被拒（严格解码不得因新增字段放宽）：%s", payload)
		}
	}

	okState := `{"client_order_id":"c-1","status":"filled","filled_quantity":100,"avg_fill_price":1685.5,"remaining_quantity":0,"last_update":"2026-11-07T09:30:00Z","arrival_price":1685.5}`
	var state OrderState
	if err := decode(okState, &state); err != nil {
		t.Fatalf("OrderState 含 arrival_price 必须能严格解码：%v", err)
	}
	var badState OrderState
	if err := decode(`{"client_order_id":"c-1","arrival_price_reason":"bar 缺失"}`, &badState); err == nil {
		t.Fatal("OrderState 的未知字段必须被拒")
	}
}

// trimFloat 把测试里的价格写成 JSON 原样（避免 fmt 的 %v 引入科学计数法）。
func trimFloat(v float64) string {
	raw, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(raw)
}
