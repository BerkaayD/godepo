package config

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	ProductsPath      string
	OrdersPath        string
	OutputDir         string
	LogPath           string
	Workers           int
	QueueSize         int
	Timeout           time.Duration
	LowStockThreshold int
}

func Load() (Config, error) {
	c, err := load(os.LookupEnv)
	if err != nil {
		return Config{}, err
	}
	// Paketlenmiş uygulama başka bir dizinden başlatıldığında da kendi verisini bulsun.
	exe, err := os.Executable()
	if err != nil {
		return Config{}, fmt.Errorf("uygulama yolu okunamadı: %w", err)
	}
	base := filepath.Dir(exe)
	if info, err := os.Stat(filepath.Join(base, "data")); err == nil && info.IsDir() {
		if _, ok := os.LookupEnv("GODEPO_PRODUCTS_PATH"); !ok {
			c.ProductsPath = filepath.Join(base, c.ProductsPath)
		}
		if _, ok := os.LookupEnv("GODEPO_ORDERS_PATH"); !ok {
			c.OrdersPath = filepath.Join(base, c.OrdersPath)
		}
		if _, ok := os.LookupEnv("GODEPO_OUTPUT_DIR"); !ok {
			c.OutputDir = filepath.Join(base, c.OutputDir)
			if _, ok := os.LookupEnv("GODEPO_LOG_PATH"); !ok {
				c.LogPath = filepath.Join(c.OutputDir, "orders.log")
			}
		}
	} else if err != nil && !os.IsNotExist(err) {
		return Config{}, fmt.Errorf("veri dizini okunamadı: %w", err)
	}
	return c, nil
}

func load(lookup func(string) (string, bool)) (Config, error) {
	var c Config
	var timeoutMS int
	settings := []struct {
		key     string
		target  *int
		initial int
		minimum int
	}{
		{"GODEPO_WORKERS", &c.Workers, 4, 1},
		{"GODEPO_QUEUE_SIZE", &c.QueueSize, 8, 1},
		{"GODEPO_TIMEOUT_MS", &timeoutMS, 2000, 1},
		{"GODEPO_LOW_STOCK_THRESHOLD", &c.LowStockThreshold, 5, 0},
	}
	for _, s := range settings {
		value, exists := lookup(s.key)
		if !exists {
			*s.target = s.initial
			continue
		}
		n, err := strconv.Atoi(value)
		if err != nil || n < s.minimum {
			return Config{}, fmt.Errorf("%s en az %d olan bir tam sayı olmalı, girilen değer %q", s.key, s.minimum, value)
		}
		*s.target = n
	}
	if c.Workers > 10000 {
		return Config{}, fmt.Errorf("GODEPO_WORKERS en fazla 10000 olabilir")
	}
	if int64(timeoutMS) > math.MaxInt64/int64(time.Millisecond) {
		return Config{}, fmt.Errorf("GODEPO_TIMEOUT_MS desteklenen süreyi aşıyor")
	}
	c.Timeout = time.Duration(timeoutMS) * time.Millisecond

	c.ProductsPath = filepath.Join("data", "products.json")
	c.OrdersPath = filepath.Join("data", "orders.json")
	c.OutputDir = "output"
	for key, target := range map[string]*string{
		"GODEPO_PRODUCTS_PATH": &c.ProductsPath,
		"GODEPO_ORDERS_PATH":   &c.OrdersPath,
		"GODEPO_OUTPUT_DIR":    &c.OutputDir,
		"GODEPO_LOG_PATH":      &c.LogPath,
	} {
		if value, exists := lookup(key); exists {
			if strings.TrimSpace(value) == "" {
				return Config{}, fmt.Errorf("%s boş olamaz", key)
			}
			*target = value
		}
	}
	if c.LogPath == "" {
		c.LogPath = filepath.Join(c.OutputDir, "orders.log")
	}
	return c, nil
}
