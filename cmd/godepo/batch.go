package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"godepo/internal/cli"
	"godepo/internal/config"
	"godepo/internal/inventory"
	"godepo/internal/processing"
	"godepo/internal/report"
	"godepo/internal/storage"
)

type batch struct {
	cfg       config.Config
	stock     *inventory.Inventory
	processor processing.Processor
	started   bool
}

func (b *batch) execute(ctx context.Context, out io.Writer) (err error) {
	if b.started {
		return errors.New("bu oturumun siparişleri zaten işlendi")
	}
	c := b.cfg
	orders, err := storage.LoadOrders(c.OrdersPath)
	if err != nil {
		return err
	}
	productsPath := filepath.Join(c.OutputDir, "products.json")
	reportPath := filepath.Join(c.OutputDir, "report.json")
	if err := distinctFiles(c.ProductsPath, c.OrdersPath, productsPath, reportPath, c.LogPath); err != nil {
		return err
	}
	if err := os.MkdirAll(c.OutputDir, 0755); err != nil {
		return fmt.Errorf("çıktı dizini oluşturulamadı: %w", err)
	}
	logFile, err := storage.OpenLog(c.LogPath)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := logFile.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("log kapatılamadı: %w", closeErr))
		}
	}()
	if _, err := fmt.Fprintf(out, "\n%d sipariş işleniyor. Ctrl+C ile yeni iş alımını durdurabilirsiniz.\n", len(orders)); err != nil {
		return err
	}
	b.started = true
	summary := report.New(len(orders))
	for result := range b.processor.Run(ctx, orders, c.Workers, c.QueueSize) {
		summary.Add(result)
		// Yazma hatasında da kanalı sonuna kadar oku. Worker'lar gönderimde kalmasın.
		if logErr := storage.AppendResult(logFile, result); logErr != nil && err == nil {
			err = logErr
		}
	}
	saveErr := errors.Join(
		storage.WriteJSON(productsPath, b.stock.Products()),
		storage.WriteJSON(reportPath, summary),
	)
	return errors.Join(err, saveErr, cli.PrintSummary(out, summary, c.OutputDir))
}

// Yanlış bir ortam ayarıyla giriş dosyasının üstüne çıktı yazılmasını engelle.
func distinctFiles(paths ...string) error {
	var files []os.FileInfo
	seen := make(map[string]bool)
	for _, path := range paths {
		abs, err := filepath.Abs(path)
		if err != nil {
			return err
		}
		key := strings.ToLower(abs)
		if seen[key] {
			return fmt.Errorf("çakışan dosya yolu %q", path)
		}
		seen[key] = true
		info, err := os.Stat(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return fmt.Errorf("dosya yolu denetlenemedi: %w", err)
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("normal bir dosya bekleniyor (%s)", path)
		}
		for _, prior := range files {
			if os.SameFile(prior, info) {
				return fmt.Errorf("çakışan dosya yolu %q", path)
			}
		}
		files = append(files, info)
	}
	return nil
}
