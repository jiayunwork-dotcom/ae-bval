package ae

import (
	"fmt"
	"math"
)

func (s *EventSet) MinMaxDB() (minDB, maxDB float64) {
	if s.Len() == 0 {
		return math.NaN(), math.NaN()
	}
	minDB, maxDB = s.Events[0].AmplitudeDB, s.Events[0].AmplitudeDB
	for _, e := range s.Events[1:] {
		if e.AmplitudeDB < minDB {
			minDB = e.AmplitudeDB
		}
		if e.AmplitudeDB > maxDB {
			maxDB = e.AmplitudeDB
		}
	}
	return minDB, maxDB
}

func (s *EventSet) SpanDB() float64 {
	lo, hi := s.MinMaxDB()
	if math.IsNaN(lo) {
		return 0
	}
	return hi - lo
}

func (s *EventSet) MeanDB() float64 {
	return mean(s.Amplitudes())
}

func (s *EventSet) VarianceDB() float64 {
	return variance(s.Amplitudes())
}

func (s *EventSet) StdDevDB() float64 {
	return math.Sqrt(s.VarianceDB())
}

func (s *EventSet) Describe() string {
	if s.Len() == 0 {
		return "空事件集"
	}
	lo, hi := s.MinMaxDB()
	return fmt.Sprintf("N=%d span=%s..%s (%.1f dB), mean=%.1f dB",
		s.Len(), formatFloat(lo), formatFloat(hi), s.SpanDB(), s.MeanDB())
}

func formatFloat(v float64) string {
	return fmt.Sprintf("%.2f", v)
}
