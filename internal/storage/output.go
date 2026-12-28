package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"godepo/internal/model"
)

func OpenLog(path string) (*os.File, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, fmt.Errorf("log dizini oluşturulamadı: %w", err)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("log dosyası açılamadı: %w", err)
	}
	return f, nil
}

// JSON satırları, hata metninde satır sonu olsa bile her siparişi tek satırda tutar.
func AppendResult(w io.Writer, result model.Result) error {
	entry := struct {
		Time string `json:"timestamp"`
		model.Result
	}{time.Now().Format(time.RFC3339Nano), result}
	if err := json.NewEncoder(w).Encode(entry); err != nil {
		return fmt.Errorf("sipariş loga yazılamadı: %w", err)
	}
	return nil
}

// Tamamlanmamış JSON önceki çalışmanın dosyasını bozmasın.
func WriteJSON(path string, data any) (err error) {
	f, err := os.CreateTemp(filepath.Dir(path), ".godepo-*.tmp")
	if err != nil {
		return fmt.Errorf("%s için geçici dosya oluşturulamadı: %w", path, err)
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, os.Remove(f.Name()))
		}
	}()
	encoder := json.NewEncoder(f)
	encoder.SetIndent("", "  ")
	if err = errors.Join(encoder.Encode(data), f.Close()); err != nil {
		return fmt.Errorf("%s yazılamadı: %w", path, err)
	}
	if err = os.Rename(f.Name(), path); err != nil {
		return fmt.Errorf("%s güncellenemedi: %w", path, err)
	}
	return nil
}
