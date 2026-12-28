package model

type Product struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Category   string `json:"category"`
	PriceKurus int64  `json:"price_kurus"`
	Stock      int    `json:"stock"`
}
