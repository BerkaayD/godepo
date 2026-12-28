package model

type Order struct {
	ID            string `json:"id"`
	Customer      string `json:"customer"`
	PaymentMethod string `json:"payment_method"`
	Items         []Item `json:"items"`
	InputError    string `json:"-"`
}

type Item struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

const (
	Completed = "completed"
	Failed    = "failed"
	TimedOut  = "timed_out"
)

type Result struct {
	OrderID    string           `json:"order_id"`
	Status     string           `json:"status"`
	Reason     string           `json:"reason,omitempty"`
	Revenue    map[string]int64 `json:"revenue_by_category_kurus,omitempty"`
	Commission int64            `json:"commission_kurus,omitempty"`
}
