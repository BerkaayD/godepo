package inventory

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
	"sync"

	"godepo/internal/model"
)

type Inventory struct {
	mu       sync.RWMutex
	products map[string]model.Product
}

func New(products []model.Product) (*Inventory, error) {
	items := make(map[string]model.Product, len(products))
	var total int64
	for i, p := range products {
		if strings.TrimSpace(p.ID) == "" || strings.TrimSpace(p.Name) == "" || strings.TrimSpace(p.Category) == "" {
			return nil, fmt.Errorf("%d. ürünün kimliği, adı ve kategorisi dolu olmalı", i+1)
		}
		if _, exists := items[p.ID]; exists {
			return nil, fmt.Errorf("tekrarlanan ürün kimliği %q", p.ID)
		}
		if p.Stock < 0 || p.PriceKurus < 0 {
			return nil, fmt.Errorf("%s ürününün fiyatı ve stoğu negatif olamaz", p.ID)
		}
		// Stok değerinin toplamı sığıyorsa her kategori toplamı da sığar.
		if p.Stock > 0 && p.PriceKurus > (math.MaxInt64-total)/int64(p.Stock) {
			return nil, fmt.Errorf("%s ürünü eklenince stok değeri hesaplama sınırını aşıyor", p.ID)
		}
		total += p.PriceKurus * int64(p.Stock)
		items[p.ID] = p
	}
	return &Inventory{products: items}, nil
}

// Products dışarıya yalnızca sıralanmış bir kopya verir.
func (inv *Inventory) Products() []model.Product {
	inv.mu.RLock()
	defer inv.mu.RUnlock()
	list := make([]model.Product, 0, len(inv.products))
	for _, p := range inv.products {
		list = append(list, p)
	}
	slices.SortFunc(list, func(a, b model.Product) int {
		return cmp.Or(
			cmp.Compare(a.Category, b.Category),
			cmp.Compare(a.Name, b.Name),
			cmp.Compare(a.ID, b.ID),
		)
	})
	return list
}

func (inv *Inventory) LowStock(threshold int) []model.Product {
	return slices.DeleteFunc(inv.Products(), func(p model.Product) bool {
		return p.Stock >= threshold
	})
}

func (inv *Inventory) CategoryValues() map[string]int64 {
	inv.mu.RLock()
	defer inv.mu.RUnlock()
	totals := make(map[string]int64)
	for _, p := range inv.products {
		totals[p.Category] += p.PriceKurus * int64(p.Stock)
	}
	return totals
}
