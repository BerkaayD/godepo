package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProductMenu(t *testing.T) {
	t.Setenv("GODEPO_PRODUCTS_PATH", filepath.Join("..", "..", "data", "products.json"))
	t.Setenv("GODEPO_LOW_STOCK_THRESHOLD", "5")
	var out strings.Builder
	if err := run(strings.NewReader("x\n1\n2\n3\n5\n1\n"), &out); err != nil {
		t.Fatal(err)
	}
	text := out.String()
	for _, expected := range []string{
		"Geçersiz seçim", "349,90 TL", "9243,60 TL", "4327,50 TL", "1539,50 TL", "5297,00 TL", "20407,60 TL",
	} {
		if !strings.Contains(text, expected) {
			t.Fatalf("menüde %q bulunamadı\n%s", expected, text)
		}
	}
	all, low, ok := strings.Cut(text, "Stoğu 5 adedin altında")
	if !ok || strings.Count(all, "Birim fiyat") != 1 || strings.Count(low, "Birim fiyat") != 1 {
		t.Fatalf("liste sayısı veya çıkış davranışı yanlış\n%s", text)
	}
	for _, name := range []string{"Fare", "Silgi", "Yoga matı"} {
		if !strings.Contains(low, name) {
			t.Errorf("%s düşük stokta bulunamadı", name)
		}
	}
	if strings.Contains(low, "Klavye") || strings.Contains(low, "Kulaklık") {
		t.Fatalf("eşik veya üstündeki ürünler listelendi\n%s", low)
	}
}

func TestStartupErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "products.json")
	t.Setenv("GODEPO_PRODUCTS_PATH", path)
	t.Setenv("GODEPO_LOW_STOCK_THRESHOLD", "hatalı")
	check := func(message string) {
		t.Helper()
		err := run(strings.NewReader("5\n"), io.Discard)
		if err == nil || !strings.Contains(err.Error(), message) {
			t.Fatalf("%q içeren hata bekleniyordu, sonuç %v", message, err)
		}
	}
	check("GODEPO_LOW_STOCK_THRESHOLD")
	t.Setenv("GODEPO_LOW_STOCK_THRESHOLD", "5")
	check("products.json")
	data := `[{"id":"1","name":"Bal","category":"Gıda","stock":-1,"price_kurus":100}]`
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	check("negatif")
}
