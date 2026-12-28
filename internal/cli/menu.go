package cli

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"slices"
	"strings"
	"text/tabwriter"

	"godepo/internal/model"
)

// Menü stok verisinin nasıl saklandığını bilmeden yalnızca sorgu yapar.
type catalog interface {
	Products() []model.Product
	CategoryValues() map[string]int64
	LowStock(threshold int) []model.Product
}

func Run(ctx context.Context, in io.Reader, out io.Writer, stock catalog, threshold int, process func() error) error {
	options := [...]string{
		"Ürünleri listele",
		"Kategori özeti",
		"Düşük stok",
		"Siparişleri işle",
		"Çıkış",
	}
	var menu strings.Builder
	menu.WriteString("\nGODEPO\n")
	for i, option := range options {
		menu.WriteString(fmt.Sprintf("%d. %s\n", i+1, option))
	}
	menu.WriteString("Seçiminiz: ")

	input := bufio.NewScanner(in)
	for ctx.Err() == nil {
		if _, err := io.WriteString(out, menu.String()); err != nil {
			return err
		}
		// Menüde girdi beklerken de Ctrl+C ile çıkılabilsin.
		scanned := make(chan bool, 1)
		go func() { scanned <- input.Scan() }()
		select {
		case <-ctx.Done():
			return nil
		case ok := <-scanned:
			if !ok {
				if err := input.Err(); err != nil {
					return fmt.Errorf("menü girdisi okunamadı: %w", err)
				}
				return nil
			}
		}
		var err error
		switch strings.TrimSpace(input.Text()) {
		case "1":
			err = printProducts(out, stock.Products())
		case "2":
			err = printCategories(out, stock.CategoryValues())
		case "3":
			products := stock.LowStock(threshold)
			if _, err = fmt.Fprintf(out, "\nStoğu %d adedin altında olan ürünler\n", threshold); err == nil {
				err = printProducts(out, products)
			}
		case "4":
			if problem := process(); problem != nil {
				_, err = fmt.Fprintf(out, "\nHata: %v\n", problem)
			}
		case "5":
			return nil
		default:
			_, err = fmt.Fprintln(out, "Geçersiz seçim. 1 ile 5 arasında bir sayı girin.")
		}
		if err != nil {
			return fmt.Errorf("ekrana yazılamadı: %w", err)
		}
	}
	return nil
}

func printProducts(out io.Writer, products []model.Product) error {
	if len(products) == 0 {
		_, err := fmt.Fprintln(out, "Listelenecek ürün yok.")
		return err
	}
	table := tabwriter.NewWriter(out, 0, 0, 3, ' ', 0)
	if _, err := fmt.Fprintln(table, "\nID\tKategori\tÜrün\tBirim fiyat\tStok"); err != nil {
		return err
	}
	for _, p := range products {
		if _, err := fmt.Fprintf(table, "%s\t%s\t%s\t%s\t%d\n", p.ID, p.Category, p.Name, money(p.PriceKurus), p.Stock); err != nil {
			return err
		}
	}
	return table.Flush()
}

func printCategories(out io.Writer, totals map[string]int64) error {
	names := make([]string, 0, len(totals))
	for name := range totals {
		names = append(names, name)
	}
	slices.Sort(names)
	table := tabwriter.NewWriter(out, 0, 0, 3, ' ', 0)
	if _, err := fmt.Fprintln(table, "\nKategori\tToplam stok değeri"); err != nil {
		return err
	}
	var total int64
	for _, name := range names {
		total += totals[name]
		if _, err := fmt.Fprintf(table, "%s\t%s\n", name, money(totals[name])); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(table, "Toplam\t%s\n", money(total)); err != nil {
		return err
	}
	return table.Flush()
}

func money(kurus int64) string {
	return fmt.Sprintf("%d,%02d TL", kurus/100, kurus%100)
}
