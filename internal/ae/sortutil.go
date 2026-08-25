package ae

import "sort"

func sortAscending(events []Event) {
	sort.SliceStable(events, func(i, j int) bool {
		if events[i].AmplitudeDB != events[j].AmplitudeDB {
			return events[i].AmplitudeDB < events[j].AmplitudeDB
		}
		return events[i].TimeMS < events[j].TimeMS
	})
}

func sortFloatsAscending(xs []float64) []float64 {
	out := make([]float64, len(xs))
	copy(out, xs)
	sort.Float64s(out)
	return out
}

func uniqueFloats(xs []float64) (values []float64, counts []int) {
	sorted := sortFloatsAscending(xs)
	for _, x := range sorted {
		if n := len(values); n > 0 && values[n-1] == x {
			counts[n-1]++
			continue
		}
		values = append(values, x)
		counts = append(counts, 1)
	}
	return values, counts
}

func quantile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := clamp(float64(len(sorted)-1)*p, 0, float64(len(sorted)-1))
	return sorted[int(idx)]
}

func (s *EventSet) percentileDB(p float64) float64 {
	amps := s.Amplitudes()
	sorted := sortFloatsAscending(amps)
	return quantile(sorted, p)
}

func (s *EventSet) median() float64 {
	return s.percentileDB(0.5)
}
