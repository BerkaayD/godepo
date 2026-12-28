package cli

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"godepo/internal/model"
)

// Deneme kataloğu, menüyü dosya veya gerçek stok oluşturmadan sınar.
type testCatalog struct {
	threshold int
}

func (c *testCatalog) Products() []model.Product {
	return []model.Product{{ID: "A1", Name: "Çay", Category: "Gıda", PriceKurus: 205, Stock: 7}}
}

func (c *testCatalog) CategoryValues() map[string]int64 {
	return map[string]int64{"Spor": 110, "Gıda": 1435}
}

func (c *testCatalog) LowStock(threshold int) []model.Product {
	c.threshold = threshold
	return nil
}

func TestMenuQueriesAndEndOfInput(t *testing.T) {
	var stock testCatalog
	var out strings.Builder
	if err := Run(context.Background(), strings.NewReader(" 1 \n2\n3\n"), &out, &stock, 7, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	if stock.threshold != 7 {
		t.Fatalf("menüden gelen eşik %d, beklenen 7", stock.threshold)
	}
	text := out.String()
	for _, want := range []string{"Çay", "2,05 TL", "14,35 TL", "1,10 TL", "15,45 TL", "Listelenecek ürün yok"} {
		if !strings.Contains(text, want) {
			t.Errorf("çıktıda %q bulunamadı\n%s", want, text)
		}
	}
}

func TestInputError(t *testing.T) {
	err := Run(context.Background(), iotest.ErrReader(io.ErrUnexpectedEOF), io.Discard, &testCatalog{}, 5, func() error { return nil })
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("okuma hatası kayboldu, sonuç %v", err)
	}
}
