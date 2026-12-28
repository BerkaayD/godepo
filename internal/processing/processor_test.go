package processing

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"godepo/internal/inventory"
	"godepo/internal/model"
)

type payFunc func(context.Context, string, int64) (int64, error)

func (f payFunc) Pay(ctx context.Context, customer string, amount int64) (int64, error) {
	return f(ctx, customer, amount)
}

func fixture(t *testing.T, units int, pay payFunc) (*inventory.Inventory, Processor) {
	t.Helper()
	inv, err := inventory.New([]model.Product{
		{ID: "A", Name: "Kalem", Category: "Ofis", PriceKurus: 100, Stock: units},
		{ID: "B", Name: "Bal", Category: "Gıda", PriceKurus: 200, Stock: units},
	})
	if err != nil {
		t.Fatal(err)
	}
	return inv, Processor{Stock: inv, Payers: map[string]Payer{"test": pay}, Timeout: time.Second}
}

func order(i int) model.Order {
	return model.Order{ID: fmt.Sprint(i), Customer: "Test", PaymentMethod: "test", Items: []model.Item{{ProductID: "A", Quantity: 1}}}
}

func TestRollbackAndWorkerSurvival(t *testing.T) {
	for _, scenario := range []struct{ name, status, reason string }{
		{"decline", model.Failed, "ödeme başarısız"},
		{"panic", model.Failed, "panik"},
		{"deadline", model.TimedOut, "zaman aşımı"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			calls := 0
			var stockAtPayment map[string]int64
			var stock *inventory.Inventory
			inv, p := fixture(t, 1, func(ctx context.Context, _ string, amount int64) (int64, error) {
				calls++
				if calls == 1 {
					stockAtPayment = stock.CategoryValues()
					switch scenario.name {
					case "decline":
						return 0, errors.New("ret")
					case "panic":
						panic("ödeme hatası")
					case "deadline":
						<-ctx.Done()
						return 0, ctx.Err()
					}
				}
				if amount != 300 {
					return 0, fmt.Errorf("beklenmeyen tutar %d", amount)
				}
				return 3, nil
			})
			stock = inv
			p.Timeout = 50 * time.Millisecond
			first, second := order(1), order(2)
			first.Items = append(first.Items, model.Item{ProductID: "B", Quantity: 1})
			second.Items = first.Items
			var results []model.Result
			for r := range p.Run(context.Background(), []model.Order{first, second}, 1, 1) {
				results = append(results, r)
			}
			if len(stockAtPayment) != 2 || stockAtPayment["Ofis"] != 0 || stockAtPayment["Gıda"] != 0 {
				t.Fatalf("ödeme öncesinde stok ayrılmamış %v", stockAtPayment)
			}
			if len(results) != 2 || results[0].Status != scenario.status || !strings.Contains(results[0].Reason, scenario.reason) ||
				len(results[0].Revenue) != 0 || results[1].Status != model.Completed || results[1].Commission != 3 ||
				results[1].Revenue["Ofis"] != 100 || results[1].Revenue["Gıda"] != 200 || calls != 2 {
				t.Fatalf("beklenmeyen sonuçlar %+v", results)
			}
			for _, product := range inv.Products() {
				if product.Stock != 0 {
					t.Fatalf("son stok %v", product)
				}
			}
		})
	}
}

func TestRejectBeforePayment(t *testing.T) {
	calls := 0
	inv, p := fixture(t, 2, func(context.Context, string, int64) (int64, error) { calls++; return 0, nil })
	for _, items := range [][]model.Item{
		nil, {{ProductID: "A", Quantity: 0}},
		{{ProductID: "A", Quantity: 2}, {ProductID: "A", Quantity: -1}},
		{{ProductID: "A", Quantity: 1}, {ProductID: "X", Quantity: 1}},
		{{ProductID: "A", Quantity: 1}, {ProductID: "B", Quantity: 3}},
		{{ProductID: "A", Quantity: 2}, {ProductID: "A", Quantity: 1}},
		{{ProductID: "A", Quantity: math.MaxInt}, {ProductID: "A", Quantity: 1}},
	} {
		o := order(1)
		o.Items = items
		if r := p.process(o); r.Status != model.Failed || r.Reason == "" {
			t.Fatalf("geçersiz sipariş %+v, sonuç %+v", o, r)
		}
	}
	if totals := inv.CategoryValues(); calls != 0 || totals["Ofis"] != 200 || totals["Gıda"] != 400 {
		t.Fatalf("ret sonrası ödeme %d, stok %v", calls, totals)
	}
}

func TestLastUnit(t *testing.T) {
	inv, p := fixture(t, 1, func(context.Context, string, int64) (int64, error) { return 0, nil })
	orders := make([]model.Order, 100)
	for i := range orders {
		orders[i] = order(i)
	}
	seen := make(map[string]bool)
	sold := 0
	for r := range p.Run(context.Background(), orders, 16, 1) {
		if seen[r.OrderID] {
			t.Fatal("tekrarlı sonuç", r)
		}
		seen[r.OrderID] = true
		if r.Status == model.Completed {
			sold++
		} else if !strings.Contains(r.Reason, "yetersiz stok") {
			t.Fatal(r)
		}
	}
	if sold != 1 || len(seen) != len(orders) || inv.CategoryValues()["Ofis"] != 0 {
		t.Fatalf("satış %d, sonuç %d, stok %v", sold, len(seen), inv.CategoryValues())
	}
}

func TestInterruptDrainsActiveOnly(t *testing.T) {
	stopCtx, stop := context.WithCancel(context.Background())
	defer stop()
	started := make(chan struct{}, 10)
	release := make(chan struct{})
	inv, p := fixture(t, 10, func(ctx context.Context, _ string, _ int64) (int64, error) {
		started <- struct{}{}
		select {
		case <-release:
			return 0, ctx.Err()
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	})
	orders := make([]model.Order, 10)
	for i := range orders {
		orders[i] = order(i)
	}
	results := p.Run(stopCtx, orders, 2, 1)
	for range 2 {
		select {
		case <-started:
		case <-time.After(2 * time.Second):
			t.Fatal("iki worker birlikte başlamadı")
		}
	}
	stop()
	close(release)
	n := 0
	for r := range results {
		if r.Status != model.Completed {
			t.Fatalf("devam eden iş kesildi %+v", r)
		}
		n++
	}
	if n != 2 || inv.CategoryValues()["Ofis"] != 800 {
		t.Fatalf("kesintiden sonra %d sipariş işlendi", n)
	}
}
