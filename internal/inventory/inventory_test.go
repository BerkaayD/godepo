package inventory

import (
	"maps"
	"math"
	"slices"
	"testing"

	"godepo/internal/model"
)

func TestProductQueries(t *testing.T) {
	products := []model.Product{
		{ID: "1", Name: "Kalem", Category: "Kırtasiye", PriceKurus: 1250, Stock: 6},
		{ID: "2", Name: "Bal", Category: "Gıda", PriceKurus: 3200, Stock: 4},
		{ID: "3", Name: "Defter", Category: "Kırtasiye", PriceKurus: 1875, Stock: 5},
		{ID: "4", Name: "Defter", Category: "Kırtasiye", PriceKurus: 1234, Stock: 0},
	}
	inv, err := New(products)
	if err != nil {
		t.Fatal(err)
	}
	want := []model.Product{products[1], products[2], products[3], products[0]}
	got := inv.Products()
	if !slices.Equal(got, want) {
		t.Fatalf("kategori, ad ve kimliğe göre sıralama yanlış: %v", got)
	}
	got[0].Stock = 0
	products[0].Stock = 0
	if !slices.Equal(inv.Products(), want) {
		t.Fatal("dışarıdaki bir değişiklik depodaki ürünleri etkiledi")
	}
	totals := map[string]int64{"Kırtasiye": 16875, "Gıda": 12800}
	if got := inv.CategoryValues(); !maps.Equal(got, totals) {
		t.Fatalf("kategori değerleri %v, beklenen %v", got, totals)
	}
	if low := inv.LowStock(5); !slices.Equal(low, []model.Product{want[0], want[2]}) {
		t.Fatalf("yalnızca stoğu 0 ve 4 olan ürünler bekleniyordu: %v", low)
	}
	if low := inv.LowStock(0); len(low) != 0 {
		t.Fatalf("eşik 0 iken liste boş olmalı: %v", low)
	}
}

func TestInvalidProducts(t *testing.T) {
	p := model.Product{ID: "1", Name: "Kalem", Category: "Kırtasiye", Stock: 1, PriceKurus: 1}
	other := p
	other.ID = "2"
	for name, change := range map[string]func(*model.Product){
		"aynı kimlik":   func(q *model.Product) { q.ID = p.ID },
		"boş ad":        func(q *model.Product) { q.Name = "   " },
		"boş kategori":  func(q *model.Product) { q.Category = "" },
		"negatif stok":  func(q *model.Product) { q.Stock = -1 },
		"negatif fiyat": func(q *model.Product) { q.PriceKurus = -1 },
		"taşma":         func(q *model.Product) { q.PriceKurus = math.MaxInt64 },
	} {
		t.Run(name, func(t *testing.T) {
			q := other
			change(&q)
			if _, err := New([]model.Product{p, q}); err == nil {
				t.Fatalf("geçersiz ürün kabul edildi: %+v", q)
			}
		})
	}
}
