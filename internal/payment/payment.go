package payment

import (
	"context"
	"errors"
	"sync"
	"time"
)

// Üç yöntem de komisyonu satıcıdan keser. Müşteri ürün bedelini öder.
type terms struct {
	percent int64
	delay   time.Duration
}

func (t terms) Pay(ctx context.Context, _ string, amount int64) (int64, error) {
	timer := time.NewTimer(t.delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return 0, ctx.Err()
	case <-timer.C:
		if err := checkDeadline(ctx); err != nil {
			return 0, err
		}
		// Önce bölerek büyük tutarlarda çarpımın taşmasını önle.
		return amount/100*t.percent + amount%100*t.percent/100, nil
	}
}

func checkDeadline(ctx context.Context) error {
	if deadline, ok := ctx.Deadline(); ok && !time.Now().Before(deadline) {
		return context.DeadlineExceeded
	}
	return ctx.Err()
}

type card struct{ terms }
type transfer struct{ terms }

func NewCard() *card {
	return &card{terms{percent: 2, delay: 250 * time.Millisecond}}
}

func NewTransfer() *transfer {
	return &transfer{terms{percent: 1, delay: 150 * time.Millisecond}}
}

type wallet struct {
	terms
	mu       sync.Mutex
	initial  int64
	balances map[string]int64
}

func NewWallet(initialKurus int64) *wallet {
	return &wallet{
		terms:    terms{delay: 100 * time.Millisecond},
		initial:  initialKurus,
		balances: make(map[string]int64),
	}
}

func (w *wallet) Pay(ctx context.Context, customer string, amount int64) (int64, error) {
	fee, err := w.terms.Pay(ctx, customer, amount)
	if err != nil {
		return 0, err
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if err := checkDeadline(ctx); err != nil {
		return 0, err
	}
	balance, exists := w.balances[customer]
	if !exists {
		balance = w.initial
	}
	if balance < amount {
		return 0, errors.New("cüzdan bakiyesi yetersiz")
	}
	w.balances[customer] = balance - amount
	return fee, nil
}
