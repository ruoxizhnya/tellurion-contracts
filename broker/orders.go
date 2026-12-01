package broker

import "time"

// OrderRequest 是下单请求。只保留通道需要的字段。
//
// **不含** `BusinessType` / `ExecAlgo` / `StopPrice` / `Trail*`：券商私有字段留在
// 适配器内部，执行层语义留在 core。
type OrderRequest struct {
	// ClientOrderID 由调用方生成、重试不变；网关不改写、不生成（幂等键）。
	ClientOrderID string    `json:"client_order_id"`
	AccountID     string    `json:"account_id"`
	Symbol        string    `json:"symbol"`
	Side          Side      `json:"side"`
	OrderType     OrderType `json:"order_type"`
	Quantity      int       `json:"quantity"`
	// LimitPrice 是限价单的委托价。**可缺失**：nil = 本单没有限价（市价单必须为 nil），
	// 非 nil 必须 > 0。
	//
	// AD-1（CONTRACTS-REQ-02）：此前是值类型，市价单缺键与「限价填 0」在结构上同形，
	// 消费方若把 0 当委托价就会以为有价格保护。三态 + 交叉校验（Validate）让
	// 「市价单没有限价」合法、「限价单缺价 / 市价单带价 / 限价 <= 0」都拒。
	LimitPrice *float64 `json:"limit_price,omitempty"`
	// ArrivalPrice 是调用方在**决策时点捕获**的到达价（ADR-048 D5；语义与 core
	// `pkg/ledger.PriceObservation` 的 `captured` 一致），用于事后滑点分解。
	//
	// **可选，缺省即「未覆盖」**：nil（JSON 缺键或 `null`）表示这笔订单没有到达价
	// 观测，消费方只能标「不可判定」，**不得拿 0 当成本**。指针三态让「未提供」
	// 与「提供了 0」在序列化与反序列化两侧都可区分；非 nil 时必须是有限正数
	// （0 / 负数是非法值，不是「到达价为零」）。
	ArrivalPrice *float64 `json:"arrival_price,omitempty"`
}

// OrderAck 是下单受理回执。**受理 ≠ 成交。**
type OrderAck struct {
	ClientOrderID    string      `json:"client_order_id"`
	BrokerOrderID    string      `json:"broker_order_id,omitempty"`
	Status           OrderStatus `json:"status"`
	IdempotentReplay bool        `json:"idempotent_replay"`
	AcceptedAt       time.Time   `json:"accepted_at"`
	Code             string      `json:"code,omitempty"`
	Reason           string      `json:"reason,omitempty"`
}

// CancelRequest 是撤单请求：至少 `ClientOrderID` / `BrokerOrderID` 之一非空，
// 优先按 `ClientOrderID` 幂等。
type CancelRequest struct {
	ClientOrderID string `json:"client_order_id,omitempty"`
	BrokerOrderID string `json:"broker_order_id,omitempty"`
}

// OrderState 是订单的当前状态快照。
type OrderState struct {
	ClientOrderID  string      `json:"client_order_id"`
	BrokerOrderID  string      `json:"broker_order_id,omitempty"`
	Status         OrderStatus `json:"status"`
	FilledQuantity int         `json:"filled_quantity"`
	// AvgFillPrice 是已成交部分的成交均价。**可缺失**：nil = 尚未成交（`New` / `Acked`）；
	// 非 nil 必须 > 0，且只在 `PartiallyFilled` / `Filled` 出现。
	//
	// AD-2（CONTRACTS-REQ-02）：值类型时「没成交」与「均价 0」同形，0 会被当成
	// 成本价参与计算。状态与值的交叉校验见 Validate。
	AvgFillPrice      *float64  `json:"avg_fill_price,omitempty"`
	RemainingQuantity int       `json:"remaining_quantity"`
	LastUpdate        time.Time `json:"last_update"`
	Code              string    `json:"code,omitempty"`
	Reason            string    `json:"reason,omitempty"`
	// ArrivalPrice 是通道**回带**的到达价，语义与 `OrderRequest.ArrivalPrice`
	// 完全一致（nil = 未覆盖，非 nil 必须是有限正数）。回带必须逐字透传调用方
	// 给的值：通道不得用成交价 / 收盘价 / 0 冒充到达价。
	ArrivalPrice *float64 `json:"arrival_price,omitempty"`
}
