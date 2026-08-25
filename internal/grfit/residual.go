package grfit

import (
	"math"

	"ae-bval/internal/ae"
)

type PointResidual struct {
	Magnitude    float64
	ObservedLog  float64
	PredictedLog float64
	Residual     float64
}

type ResidualSeries struct {
	Points []PointResidual
	RMS    float64
	Max    float64
}

func ComputeResidualSeries(set *ae.EventSet, a, b float64) *ResidualSeries {
	table := set.CumulativeFrequencies()
	ser := &ResidualSeries{}
	var sq, max float64
	n := 0
	for _, p := range table.NonZeroPoints() {
		pred := a - b*p.Magnitude
		d := p.Log10Freq - pred
		ser.Points = append(ser.Points, PointResidual{
			Magnitude:    p.Magnitude,
			ObservedLog:  p.Log10Freq,
			PredictedLog: pred,
			Residual:     d,
		})
		sq += d * d
		if abs(d) > max {
			max = abs(d)
		}
		n++
	}
	if n > 0 {
		ser.RMS = math.Sqrt(sq / float64(n))
	}
	ser.Max = max
	return ser
}

func computeRMSResidual(set *ae.EventSet, a, b float64) float64 {
	ser := ComputeResidualSeries(set, a, b)
	return ser.RMS
}

func (s *ResidualSeries) LargestDeviation() (PointResidual, bool) {
	if len(s.Points) == 0 {
		return PointResidual{}, false
	}
	best := s.Points[0]
	for _, p := range s.Points[1:] {
		if abs(p.Residual) > abs(best.Residual) {
			best = p
		}
	}
	return best, true
}

func abs(v float64) float64 {
	return math.Abs(v)
}
