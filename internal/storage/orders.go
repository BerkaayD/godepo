package storage

import (
	"encoding/json"
	"fmt"
	"strings"

	"godepo/internal/model"
)

func LoadOrders(path string) ([]model.Order, error) {
	// Tek bir kaydın tip hatası diğer geçerli siparişleri engellemesin.
	var rows []json.RawMessage
	if err := readJSON(path, &rows); err != nil {
		return nil, err
	}
	if rows == nil {
		return nil, fmt.Errorf("%s dosyasında bir sipariş dizisi bekleniyor", path)
	}
	orders := make([]model.Order, len(rows))
	seen := make(map[string]bool)
	for i, row := range rows {
		order := &orders[i]
		if err := json.Unmarshal(row, order); err != nil {
			order.InputError = "geçersiz sipariş alanı: " + err.Error()
		}
		if strings.TrimSpace(order.ID) == "" {
			order.ID = fmt.Sprintf("kayıt-%d", i+1)
			if order.InputError == "" {
				order.InputError = "sipariş kimliği eksik"
			}
		} else if seen[order.ID] {
			order.InputError = "tekrarlanan sipariş kimliği"
		} else {
			seen[order.ID] = true
		}
	}
	return orders, nil
}
