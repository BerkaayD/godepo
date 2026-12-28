package config

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fromEnv(values map[string]string) (Config, error) {
	return load(func(key string) (string, bool) {
		value, ok := values[key]
		return value, ok
	})
}

func TestDefaults(t *testing.T) {
	got, err := fromEnv(nil)
	if err != nil {
		t.Fatal(err)
	}
	want := Config{
		ProductsPath: filepath.Join("data", "products.json"),
		OrdersPath:   filepath.Join("data", "orders.json"),
		OutputDir:    "output", LogPath: filepath.Join("output", "orders.log"),
		Workers: 4, QueueSize: 8, Timeout: 2 * time.Second, LowStockThreshold: 5,
	}
	if got != want {
		t.Fatalf("ayarlar %+v, beklenen %+v", got, want)
	}
}

func TestCustomSettings(t *testing.T) {
	values := map[string]string{
		"GODEPO_WORKERS": "2", "GODEPO_QUEUE_SIZE": "1",
		"GODEPO_TIMEOUT_MS": "35", "GODEPO_LOW_STOCK_THRESHOLD": "0",
		"GODEPO_OUTPUT_DIR": "rapor", "GODEPO_PRODUCTS_PATH": "urun.json",
		"GODEPO_ORDERS_PATH": "siparis.json",
	}
	got, err := fromEnv(values)
	if err != nil {
		t.Fatal(err)
	}
	if got.Workers != 2 || got.QueueSize != 1 || got.Timeout != 35*time.Millisecond ||
		got.LowStockThreshold != 0 || got.OutputDir != "rapor" || got.ProductsPath != "urun.json" ||
		got.OrdersPath != "siparis.json" || got.LogPath != filepath.Join("rapor", "orders.log") {
		t.Fatalf("beklenmeyen yapılandırma %+v", got)
	}
	values["GODEPO_LOG_PATH"] = "ozel.log"
	got, err = fromEnv(values)
	if err != nil || got.LogPath != "ozel.log" {
		t.Fatalf("log dosyası %q, hata %v", got.LogPath, err)
	}
}

func TestInvalidSettings(t *testing.T) {
	for key, value := range map[string]string{
		"GODEPO_WORKERS": "0", "GODEPO_QUEUE_SIZE": "abc",
		"GODEPO_TIMEOUT_MS": "9223372036854775807", "GODEPO_LOW_STOCK_THRESHOLD": "-1",
		"GODEPO_PRODUCTS_PATH": "", "GODEPO_LOG_PATH": "  ",
	} {
		t.Run(key, func(t *testing.T) {
			_, err := fromEnv(map[string]string{key: value})
			if err == nil || !strings.Contains(err.Error(), key) {
				t.Fatalf("hata mesajında %s bekleniyordu, sonuç %v", key, err)
			}
		})
	}
}
