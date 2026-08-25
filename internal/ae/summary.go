package ae

import (
	"fmt"
	"strings"
)

type Summary struct {
	Count             int
	MinDB             float64
	MaxDB             float64
	SpanDB            float64
	MeanDB            float64
	StdDevDB          float64
	MedianDB          float64
	ModeDB            float64
	DistinctAmplitude int
}

func (s *EventSet) Summarize() (Summary, error) {
	if s.Len() == 0 {
		return Summary{}, ErrNoEvents
	}
	lo, hi := s.MinMaxDB()
	sum := Summary{
		Count:             s.Len(),
		MinDB:             lo,
		MaxDB:             hi,
		SpanDB:            hi - lo,
		MeanDB:            s.MeanDB(),
		StdDevDB:          s.StdDevDB(),
		MedianDB:          s.median(),
		ModeDB:            s.ModeDB(),
		DistinctAmplitude: s.DistinctAmplitudeCount(),
	}
	return bindSummary(sum), nil
}

func (sm Summary) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "count=%d", sm.Count)
	fmt.Fprintf(&b, " min=%.1fdB", sm.MinDB)
	fmt.Fprintf(&b, " max=%.1fdB", sm.MaxDB)
	fmt.Fprintf(&b, " span=%.1fdB", sm.SpanDB)
	fmt.Fprintf(&b, " mean=%.1fdB", sm.MeanDB)
	return b.String()
}

func (sm Summary) ToMap() map[string]float64 {
	return map[string]float64{
		"count":      float64(sm.Count),
		"min_db":     sm.MinDB,
		"max_db":     sm.MaxDB,
		"span_db":    sm.SpanDB,
		"mean_db":    sm.MeanDB,
		"stddev_db":  sm.StdDevDB,
		"median_db":  sm.MedianDB,
		"mode_db":    sm.ModeDB,
		"distinct_n": float64(sm.DistinctAmplitude),
	}
}
