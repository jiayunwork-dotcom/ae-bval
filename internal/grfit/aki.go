package grfit

import (
	"math"

	"ae-bval/internal/ae"
)

const log10e = 0.4342944819032518

func fitAki(set *ae.EventSet) (*Result, error) {
	amps := set.Amplitudes()
	mags := make([]float64, len(amps))
	minM := math.Inf(1)
	meanM := 0.0
	for i, a := range amps {
		m := ae.MagnitudeFromDB(a)
		mags[i] = m
		if m < minM {
			minM = m
		}
		meanM += m
	}
	n := len(mags)
	meanM /= float64(n)

	denom := meanM - minM
	if denom <= 0 {
		return nil, errDegenerateB
	}
	b := log10e / denom
	a := math.Log10(float64(n)) + b*minM

	r := &Result{
		B:             b,
		A:             a,
		N:             n,
		MinMagnitude:  minM,
		MeanMagnitude: meanM,
		SpanDB:        set.SpanDB(),
	}
	r.RMSResidual = computeRMSResidual(set, a, b)
	r.BStdErr = akiStdErr(b, n)
	return r, nil
}

func akiStdErr(b float64, n int) float64 {
	if n <= 0 {
		return math.NaN()
	}
	return b / math.Sqrt(float64(n))
}
