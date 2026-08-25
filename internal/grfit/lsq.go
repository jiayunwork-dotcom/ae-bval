package grfit

import (
	"math"

	"ae-bval/internal/ae"
)

func fitLSQ(set *ae.EventSet) (*Result, error) {
	table := set.CumulativeFrequencies()
	var xs, ys []float64
	for _, p := range table.NonZeroPoints() {
		xs = append(xs, p.Magnitude)
		ys = append(ys, p.Log10Freq)
	}
	if len(xs) < 2 {
		return nil, errNotEnoughPoints
	}

	xbar, ybar := avg(xs), avg(ys)
	var sxy, sxx float64
	for i := range xs {
		dx := xs[i] - xbar
		sxy += dx * (ys[i] - ybar)
		sxx += dx * dx
	}
	if sxx <= 0 {
		return nil, errDegenerateB
	}
	slope := sxy / sxx
	b := -slope
	a := ybar + b*xbar

	n := set.Len()
	minM := xs[0]
	amps := set.Amplitudes()
	meanM := 0.0
	for _, v := range amps {
		meanM += ae.MagnitudeFromDB(v)
	}
	meanM /= float64(n)

	r := &Result{
		B:             b,
		A:             a,
		N:             n,
		MinMagnitude:  minM,
		MeanMagnitude: meanM,
		SpanDB:        set.SpanDB(),
	}
	r.RMSResidual = computeRMSResidual(set, a, b)
	r.BStdErr = lsqSlopeStdErr(xs, ys, sxx)
	return r, nil
}

func lsqSlopeStdErr(xs, ys []float64, sxx float64) float64 {
	n := len(xs)
	if n < 3 || sxx <= 0 {
		return math.NaN()
	}
	_, b := lsqInterceptSlope(xs, ys)
	rss := 0.0
	for i := range xs {
		pred := b*xs[i] + (avg(ys) - b*avg(xs))
		d := ys[i] - pred
		rss += d * d
	}
	s2 := rss / float64(n-2)
	return math.Sqrt(s2 / sxx)
}

func lsqInterceptSlope(xs, ys []float64) (float64, float64) {
	xbar, ybar := avg(xs), avg(ys)
	var sxy, sxx float64
	for i := range xs {
		dx := xs[i] - xbar
		sxy += dx * (ys[i] - ybar)
		sxx += dx * dx
	}
	slope := sxy / sxx
	return ybar - slope*xbar, slope
}

func avg(xs []float64) float64 {
	total := 0.0
	for _, x := range xs {
		total += x
	}
	return total / float64(len(xs))
}
