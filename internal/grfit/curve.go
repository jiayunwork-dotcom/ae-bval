package grfit

import (
	"math"

	"ae-bval/internal/ae"
)

type CurvePoint struct {
	Magnitude float64
	Log10Freq float64
	Count     int
}

type Curve struct {
	Points []CurvePoint
}

func SampleCurve(set *ae.EventSet, r *Result, step float64) *Curve {
	if step <= 0 {
		step = 0.05
	}
	lo, hi := set.MinMaxDB()
	loM := ae.MagnitudeFromDB(lo)
	hiM := ae.MagnitudeFromDB(hi)
	curve := &Curve{}
	for m := loM; m <= hiM+1e-9; m += step {
		logF := r.Line(m)
		count := int(math.Round(math.Pow(10, logF)))
		curve.Points = append(curve.Points, CurvePoint{
			Magnitude: m,
			Log10Freq: logF,
			Count:     count,
		})
	}
	return curve
}

func PredictedAt(r *Result, m float64) float64 {
	return r.Line(m)
}

func MagnitudeForFreq(r *Result, logF float64) float64 {
	if r.B <= 0 {
		return math.NaN()
	}
	return (r.A - logF) / r.B
}
