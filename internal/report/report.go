package report

import (
	"time"

	"godepo/internal/model"
)

type Summary struct {
	Date       string           `json:"date"`
	Completed  int              `json:"completed"`
	Failed     int              `json:"failed"`
	TimedOut   int              `json:"timed_out"`
	NotStarted int              `json:"not_started"`
	Revenue    map[string]int64 `json:"revenue_by_category_kurus"`
	Commission int64            `json:"commission_kurus"`
	Errors     map[string]int   `json:"error_reasons"`
	Results    []model.Result   `json:"orders"`
}

func New(count int) *Summary {
	return &Summary{
		Date: time.Now().Format(time.DateOnly), NotStarted: count,
		Revenue: make(map[string]int64), Errors: make(map[string]int),
		Results: make([]model.Result, 0, count),
	}
}

// Add yalnızca sonuç kanalını okuyan goroutine tarafından çağrılır.
func (s *Summary) Add(r model.Result) {
	s.NotStarted--
	s.Results = append(s.Results, r)
	switch r.Status {
	case model.Completed:
		s.Completed++
		for category, value := range r.Revenue {
			s.Revenue[category] += value
		}
		s.Commission += r.Commission
	case model.TimedOut:
		s.TimedOut++
	case model.Failed:
		s.Failed++
	}
	if r.Reason != "" {
		s.Errors[r.Reason]++
	}
}
