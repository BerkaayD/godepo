package inventory

import (
	"fmt"
	"maps"
	"sync"
)

// Reserve tüm kalemleri tek kilit altında ayırır. İade işlevi en fazla bir kez etkilidir.
func (inv *Inventory) Reserve(quantities map[string]int) (map[string]int64, func(), error) {
	inv.mu.Lock()
	defer inv.mu.Unlock()

	revenue := make(map[string]int64)
	for id, qty := range quantities {
		p, ok := inv.products[id]
		if !ok {
			return nil, nil, fmt.Errorf("ürün bulunamadı (%s)", id)
		}
		if qty <= 0 || qty > p.Stock {
			return nil, nil, fmt.Errorf("yetersiz stok (%s)", id)
		}
		revenue[p.Category] += p.PriceKurus * int64(qty)
	}
	// Ödemeyi beklerken diğer siparişler depoya erişebilir.
	for id, qty := range quantities {
		p := inv.products[id]
		p.Stock -= qty
		inv.products[id] = p
	}
	reserved := maps.Clone(quantities)
	undo := sync.OnceFunc(func() {
		inv.mu.Lock()
		defer inv.mu.Unlock()
		for id, qty := range reserved {
			p := inv.products[id]
			p.Stock += qty
			inv.products[id] = p
		}
	})
	return revenue, undo, nil
}
