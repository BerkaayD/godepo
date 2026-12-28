package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOrderRows(t *testing.T) {
	path := filepath.Join(t.TempDir(), "orders.json")
	data := `[{"id":"A","items":[{"quantity":"abc"}]},null,{"id":"B","customer":"M","payment_method":"wallet","items":[{"product_id":"P","quantity":2}]},{"id":"B"}]`
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	orders, err := LoadOrders(path)
	if err != nil || len(orders) != 4 {
		t.Fatal(orders, err)
	}
	for _, i := range []int{0, 1, 3} {
		if orders[i].InputError == "" {
			t.Fatal("hata bekleniyordu", orders[i])
		}
	}
	if o := orders[2]; o.InputError != "" || o.ID != "B" || o.Customer != "M" || o.PaymentMethod != "wallet" ||
		len(o.Items) != 1 || o.Items[0].ProductID != "P" || o.Items[0].Quantity != 2 {
		t.Fatal(o)
	}
}
