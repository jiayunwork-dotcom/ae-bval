package grfit

import (
	"math"

	"ae-bval/internal/ae"
)

// 最小二乘拟合（对照方法）。
//
// 对累积频度表 (M_k, log10 N(>=M_k)) 做普通最小二乘回归：
//
//	slope = sum((M_i-Mbar)(y_i-ybar)) / sum((M_i-Mbar)^2)
//	b = -slope
//	a = ybar + b*Mbar
//
// 只有 y 有限且 N>=1 的点参与回归。若数据呈"越大越多"
// 的异常形态，slope 为正、b 为负，会被校验层拒绝。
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

// lsqSlopeStdErr 计算回归斜率的标准误。
func lsqSlopeStdErr(xs, ys []float64, sxx float64) float64 {
	n := len(xs)
	if n < 3 || sxx <= 0 {
		return math.NaN()
	}
	// 残余方差 s^2 = RSS / (n-2)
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

// lsqInterceptSlope 重新计算回归直线的截距与斜率。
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

// avg 计算切片平均。
func avg(xs []float64) float64 {
	total := 0.0
	for _, x := range xs {
		total += x
	}
	return total / float64(len(xs))
}
