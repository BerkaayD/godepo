package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"

	"godepo/internal/cli"
	"godepo/internal/config"
	"godepo/internal/inventory"
	"godepo/internal/payment"
	"godepo/internal/processing"
	"godepo/internal/storage"
)

func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		log.New(os.Stderr, "Hata: ", 0).Print(err)
		os.Exit(1)
	}
}

func run(in io.Reader, out io.Writer) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	products, err := storage.LoadProducts(cfg.ProductsPath)
	if err != nil {
		return err
	}
	stock, err := inventory.New(products)
	if err != nil {
		return fmt.Errorf("%s: %w", cfg.ProductsPath, err)
	}
	b := batch{
		cfg: cfg, stock: stock,
		processor: processing.Processor{
			Stock: stock, Timeout: cfg.Timeout,
			Payers: map[string]processing.Payer{
				"credit_card":   payment.NewCard(),
				"bank_transfer": payment.NewTransfer(),
				"wallet":        payment.NewWallet(100_000),
			},
		},
	}
	return cli.Run(ctx, in, out, stock, cfg.LowStockThreshold, func() error {
		return b.execute(ctx, out)
	})
}
