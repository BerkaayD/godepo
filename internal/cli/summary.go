package cli

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"godepo/internal/report"
)

func PrintSummary(out io.Writer, s *report.Summary, dir string) error {
	var text strings.Builder
	text.WriteString(fmt.Sprintf("\nGÜNLÜK RAPOR   %s\nTamamlanan: %d   Başarısız: %d   Zaman aşımı: %d   Başlamayan: %d\n", s.Date, s.Completed, s.Failed, s.TimedOut, s.NotStarted))
	names := make([]string, 0, len(s.Revenue))
	for name := range s.Revenue {
		names = append(names, name)
	}
	slices.Sort(names)
	var total int64
	for _, name := range names {
		total += s.Revenue[name]
		text.WriteString(fmt.Sprintf("  %-16s %s\n", name, money(s.Revenue[name])))
	}
	text.WriteString(fmt.Sprintf("Toplam ciro: %s   Komisyon: %s\n", money(total), money(s.Commission)))
	if len(s.Errors) > 0 {
		text.WriteString("\nTamamlanamayan siparişler\n")
		for _, r := range s.Results {
			if r.Reason != "" {
				text.WriteString(fmt.Sprintf("  %s   %s\n", r.OrderID, r.Reason))
			}
		}
	}
	text.WriteString(fmt.Sprintf("\nÇıktı dizini: %s\n", dir))
	_, err := io.WriteString(out, text.String())
	return err
}
