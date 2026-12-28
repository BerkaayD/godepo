package payment

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCommission(t *testing.T) {
	card, bank := NewCard(), NewTransfer()
	card.delay, bank.delay = 0, 0
	for _, tc := range []struct {
		pay func(context.Context, string, int64) (int64, error)
		fee int64
	}{
		{card.Pay, 201}, {bank.Pay, 100},
	} {
		if fee, err := tc.pay(context.Background(), "Test", 10099); err != nil || fee != tc.fee {
			t.Fatalf("komisyon %d, beklenen %d, hata %v", fee, tc.fee, err)
		}
	}
}

func TestConcurrentWallet(t *testing.T) {
	w := NewWallet(10000)
	w.delay = 0
	errs := make(chan error, 2)
	for range 2 {
		go func() {
			_, err := w.Pay(context.Background(), "Test", 7500)
			errs <- err
		}()
	}
	e1, e2 := <-errs, <-errs
	if (e1 == nil) == (e2 == nil) || w.balances["Test"] != 2500 {
		t.Fatalf("beklenen 1 başarılı ödeme, kalan 2500 kuruş. Sonuç %v, %v, %v", e1, e2, w.balances)
	}
	if _, err := w.Pay(context.Background(), "Test", 2501); err == nil {
		t.Fatal("eksik bakiye kabul edildi")
	}
	if _, err := w.Pay(context.Background(), "Test", 2500); err != nil || w.balances["Test"] != 0 {
		t.Fatal("tam bakiye reddedildi", err)
	}
}

func TestWalletTimeout(t *testing.T) {
	w := NewWallet(100)
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	if _, err := w.Pay(ctx, "Test", 100); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("zaman aşımı bekleniyordu", err)
	}
	if len(w.balances) != 0 {
		t.Fatal("süre dolduğu halde bakiye değişti")
	}
}
