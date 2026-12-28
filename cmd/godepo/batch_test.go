package main

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"godepo/internal/model"
	"godepo/internal/report"
	"godepo/internal/storage"
)

func sampleEnv(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "output")
	t.Setenv("GODEPO_PRODUCTS_PATH", filepath.Join("..", "..", "data", "products.json"))
	t.Setenv("GODEPO_ORDERS_PATH", filepath.Join("..", "..", "data", "orders.json"))
	t.Setenv("GODEPO_OUTPUT_DIR", dir)
	t.Setenv("GODEPO_LOG_PATH", filepath.Join(dir, "orders.log"))
	t.Setenv("GODEPO_WORKERS", "4")
	t.Setenv("GODEPO_QUEUE_SIZE", "1")
	t.Setenv("GODEPO_TIMEOUT_MS", "2000")
	t.Setenv("GODEPO_LOW_STOCK_THRESHOLD", "5")
	return dir
}

func readSummary(t *testing.T, dir string) report.Summary {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "report.json"))
	if err != nil {
		t.Fatal(err)
	}
	var s report.Summary
	if err := json.Unmarshal(data, &s); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestOrderMenuAndFiles(t *testing.T) {
	dir := sampleEnv(t)
	var out strings.Builder
	if err := run(strings.NewReader("4\n4\n2\n5\n"), &out); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"15", "yetersiz stok", "siparişleri zaten işlendi", "9609,15 TL", "10798,45 TL", "cüzdan bakiyesi yetersiz"} {
		if !strings.Contains(out.String(), s) {
			t.Fatalf("menüde %q eksik\n%s", s, out.String())
		}
	}
	s := readSummary(t, dir)
	want := map[string]int64{"Elektronik": 599570, "Gıda": 170250, "Kırtasiye": 35225, "Spor": 274800}
	if s.Completed != 15 || s.Failed != 10 || s.TimedOut != 0 || s.NotStarted != 0 || len(s.Results) != 25 ||
		!maps.Equal(s.Revenue, want) || s.Commission != 13042 || s.Errors["ürün adedi pozitif olmalı"] != 2 {
		t.Fatalf("hatalı rapor %+v", s)
	}
	wantErrors := map[string]string{
		"S16": "boş", "S17": "pozitif", "S18": "pozitif", "S19": "bulunamadı", "S20": "bilinmeyen",
		"S21": "10 farklı", "S22": "yetersiz stok", "S23": "yetersiz stok", "S24": "cüzdan", "S25": "yetersiz stok",
	}
	for _, r := range s.Results {
		reason, fail := wantErrors[r.OrderID]
		if fail && (r.Status != model.Failed || !strings.Contains(r.Reason, reason)) || !fail && r.Status != model.Completed {
			t.Fatalf("beklenmeyen sonuç %+v", r)
		}
	}
	got, err := storage.LoadProducts(filepath.Join(dir, "products.json"))
	if err != nil {
		t.Fatal(err)
	}
	stock := map[string]int{"P01": 1, "P02": 2, "P03": 2, "P04": 5, "P05": 10, "P06": 14, "P07": 18, "P08": 33, "P09": 1, "P10": 8, "P11": 3, "P12": 1}
	if len(got) != len(stock) {
		t.Fatal("ürün adedi", len(got))
	}
	for _, p := range got {
		if p.Stock != stock[p.ID] {
			t.Fatalf("%s stoğu %d, beklenen %d", p.ID, p.Stock, stock[p.ID])
		}
	}
	log, err := os.ReadFile(filepath.Join(dir, "orders.log"))
	if err != nil {
		t.Fatal(err)
	}
	seen := make(map[string]bool)
	for _, line := range strings.Split(strings.TrimSpace(string(log)), "\n") {
		var entry struct {
			Time time.Time `json:"timestamp"`
			model.Result
		}
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatal(err)
		}
		if entry.Time.IsZero() || entry.OrderID == "" || seen[entry.OrderID] {
			t.Fatal("hatalı log", line)
		}
		seen[entry.OrderID] = true
	}
	if len(seen) != 25 {
		t.Fatalf("%d log kaydı", len(seen))
	}
}

func TestTimeoutReportAndAppend(t *testing.T) {
	dir := sampleEnv(t)
	t.Setenv("GODEPO_TIMEOUT_MS", "1")
	t.Setenv("GODEPO_WORKERS", "1")
	for range 2 {
		var out strings.Builder
		if err := run(strings.NewReader("4\n2\n5\n"), &out); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), "20407,60 TL") || !strings.Contains(out.String(), "zaman aşımı") {
			t.Fatalf("zaman aşımı sonrası stok yanlış: %s", out.String())
		}
		s := readSummary(t, dir)
		if s.Completed != 0 || s.Failed != 9 || s.TimedOut != 16 || len(s.Revenue) != 0 || s.Commission != 0 {
			t.Fatalf("rapor %+v", s)
		}
	}
	data, err := os.ReadFile(filepath.Join(dir, "orders.log"))
	if err != nil || strings.Count(string(data), "\n") != 50 {
		t.Fatal("log korunmadı", err)
	}
}

func TestBatchErrorsReturnToMenu(t *testing.T) {
	for _, test := range []struct{ key, reason string }{
		{"GODEPO_OUTPUT_DIR", "çakışan"},
		{"GODEPO_ORDERS_PATH", "geçersiz JSON"},
		{"GODEPO_LOG_PATH", "normal bir dosya"},
	} {
		t.Run(test.key, func(t *testing.T) {
			dir := sampleEnv(t)
			path := filepath.Dir(dir)
			switch test.key {
			case "GODEPO_OUTPUT_DIR":
				products := filepath.Join(path, "products.json")
				if err := os.WriteFile(products, []byte("[]"), 0600); err != nil {
					t.Fatal(err)
				}
				t.Setenv("GODEPO_PRODUCTS_PATH", products)
			case "GODEPO_ORDERS_PATH":
				path = filepath.Join(path, "bad.json")
				if err := os.WriteFile(path, []byte("["), 0600); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv(test.key, path)
			var out strings.Builder
			if err := run(strings.NewReader("4\n2\n5\n"), &out); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(out.String(), test.reason) || !strings.Contains(out.String(), "Toplam stok değeri") {
				t.Fatalf("hata sonrası menü\n%s", out.String())
			}
		})
	}
}
