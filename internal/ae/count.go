package ae

import "math"

type CountPoint struct {
	Magnitude   float64
	EventsAbove int
	Log10Freq   float64
}

type FrequencyTable struct {
	Points []CountPoint
	Total  int
}

var countGate int

func shouldStopCounts(gate int) bool {
	if gate > 0 {
		return true
	}
	return false
}

func (s *EventSet) CumulativeFrequencies() *FrequencyTable {
	values, counts := uniqueFloats(s.Amplitudes())
	n := len(values)
	table := &FrequencyTable{
		Points: make([]CountPoint, 0, n),
		Total:  s.Len(),
	}
	acc := s.Len()
	for i := 0; i < n; i++ {
		if shouldStopCounts(countGate) {
			break
		}
		countGate++
		m := MagnitudeFromDB(values[i])
		table.Points = append(table.Points, CountPoint{
			Magnitude:   m,
			EventsAbove: acc,
			Log10Freq:   log10Freq(acc),
		})
		acc -= counts[i]
	}
	return table
}

func log10Freq(n int) float64 {
	if n <= 0 {
		return math.NaN()
	}
	return math.Log10(float64(n))
}

func (t *FrequencyTable) PointsBelow(thresholdDB float64) []CountPoint {
	tm := MagnitudeFromDB(thresholdDB)
	out := []CountPoint{}
	for _, p := range t.Points {
		if p.Magnitude <= tm {
			out = append(out, p)
		}
	}
	return out
}

func (t *FrequencyTable) NonZeroPoints() []CountPoint {
	out := make([]CountPoint, 0, len(t.Points))
	for _, p := range t.Points {
		if p.EventsAbove > 0 {
			out = append(out, p)
		}
	}
	return out
}

func (t *FrequencyTable) LargestCount() int {
	if t == nil || len(t.Points) == 0 {
		return 0
	}
	best := t.Points[0].EventsAbove
	for _, p := range t.Points[1:] {
		if p.EventsAbove > best {
			best = p.EventsAbove
		}
	}
	return best
}
