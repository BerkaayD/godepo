package storage

import (
	"encoding/json"
	"fmt"
	"os"

	"godepo/internal/model"
)

func LoadProducts(path string) ([]model.Product, error) {
	// Sıfır stok geçerlidir. Eksik veya null bir alanı sıfırdan ayırmak için
	// sayıları yalnızca dosyayı okurken işaretçi olarak tutuyoruz.
	var rows []struct {
		ID         string `json:"id"`
		Name       string `json:"name"`
		Category   string `json:"category"`
		PriceKurus *int64 `json:"price_kurus"`
		Stock      *int   `json:"stock"`
	}
	if err := readJSON(path, &rows); err != nil {
		return nil, err
	}
	if rows == nil {
		return nil, fmt.Errorf("%s dosyasında bir ürün dizisi bekleniyor", path)
	}
	products := make([]model.Product, 0, len(rows))
	for i, row := range rows {
		if row.PriceKurus == nil || row.Stock == nil {
			return nil, fmt.Errorf("%s dosyasında %d. ürünün price_kurus veya stock alanı eksik", path, i+1)
		}
		products = append(products, model.Product{
			ID: row.ID, Name: row.Name, Category: row.Category,
			PriceKurus: *row.PriceKurus, Stock: *row.Stock,
		})
	}
	return products, nil
}

func readJSON(path string, target any) error {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return fmt.Errorf("dosya bulunamadı %q: %w", path, err)
	}
	if err != nil {
		return fmt.Errorf("dosya okunamadı %q: %w", path, err)
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("%q dosyasında geçersiz JSON: %w", path, err)
	}
	return nil
}
