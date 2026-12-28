package processing

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"godepo/internal/model"
)

const maxProducts = 10

// Payer süre dolduğunda tahsilat yapmadan hata döndürür.
type Payer interface {
	Pay(ctx context.Context, customer string, amountKurus int64) (commission int64, err error)
}

type stock interface {
	Reserve(map[string]int) (revenue map[string]int64, undo func(), err error)
}

type Processor struct {
	Stock   stock
	Payers  map[string]Payer
	Timeout time.Duration
}

func quantities(order model.Order) (map[string]int, error) {
	if order.InputError != "" {
		return nil, errors.New(order.InputError)
	}
	if strings.TrimSpace(order.ID) == "" || strings.TrimSpace(order.Customer) == "" {
		return nil, errors.New("sipariş kimliği ve müşteri adı gerekli")
	}
	if len(order.Items) == 0 {
		return nil, errors.New("boş sipariş")
	}
	q := make(map[string]int)
	for _, item := range order.Items {
		if item.Quantity <= 0 {
			return nil, errors.New("ürün adedi pozitif olmalı")
		}
		if item.Quantity > math.MaxInt-q[item.ProductID] {
			return nil, errors.New("ürün adedi sınırı aşıldı")
		}
		q[item.ProductID] += item.Quantity
		if len(q) > maxProducts {
			return nil, fmt.Errorf("en fazla %d farklı ürün alınabilir", maxProducts)
		}
	}
	return q, nil
}

// Her çağrı tek siparişi kapsar. Panik sonrasında worker sıradaki işe geçebilir.
func (p Processor) process(order model.Order) (result model.Result) {
	result = model.Result{OrderID: order.ID, Status: model.Failed}
	defer func() {
		if v := recover(); v != nil {
			result = model.Result{OrderID: order.ID, Status: model.Failed, Reason: fmt.Sprintf("sipariş işlenirken panik (%v)", v)}
		}
	}()
	// Ctrl+C yalnızca yeni iş alımını durdurur. Başlayan iş kendi süresini kullanır.
	ctx, cancel := context.WithTimeout(context.Background(), p.Timeout)
	defer cancel()
	q, err := quantities(order)
	if err != nil {
		result.Reason = err.Error()
		return result
	}
	payer, ok := p.Payers[order.PaymentMethod]
	if !ok {
		result.Reason = fmt.Sprintf("bilinmeyen ödeme yöntemi (%s)", order.PaymentMethod)
		return result
	}
	revenue, undo, err := p.Stock.Reserve(q)
	if err != nil {
		result.Reason = err.Error()
		return result
	}
	defer func() {
		if result.Status != model.Completed {
			undo()
		}
	}()
	var amount int64
	for _, subtotal := range revenue {
		amount += subtotal
	}
	fee, err := payer.Pay(ctx, order.Customer, amount)
	if errors.Is(err, context.DeadlineExceeded) || (err != nil && ctx.Err() != nil) {
		result.Status = model.TimedOut
		result.Reason = "zaman aşımı"
		return result
	}
	if err != nil {
		result.Reason = "ödeme başarısız: " + err.Error()
		return result
	}
	result.Status = model.Completed
	result.Revenue = revenue
	result.Commission = fee
	return result
}
