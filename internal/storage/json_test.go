package storage

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"godepo/internal/model"
)

func TestLoadProducts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "products.json")
	data := `[{"id":"P1","name":"Silgi","category":"Kırtasiye","stock":0,"price_kurus":975}]`
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := LoadProducts(path)
	if err != nil {
		t.Fatal(err)
	}
	want := model.Product{ID: "P1", Name: "Silgi", Category: "Kırtasiye", Stock: 0, PriceKurus: 975}
	if len(got) != 1 || got[0] != want {
		t.Fatalf("okunan ürünler %+v, beklenen %+v", got, want)
	}
}

func TestProductFileErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "products.json")
	if _, err := LoadProducts(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("dosya bulunamadı hatası bekleniyordu, sonuç %v", err)
	}
	for _, data := range []string{
		`[{`, `null`, `{}`, `[{"price_kurus":50}]`,
		`[{"price_kurus":null,"stock":0}]`, `[{"price_kurus":10,"stock":"abc"}]`,
	} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadProducts(path); err == nil || !strings.Contains(err.Error(), "products.json") {
			t.Fatalf("%s için dosya adını içeren hata bekleniyordu, sonuç %v", data, err)
		}
	}
}
