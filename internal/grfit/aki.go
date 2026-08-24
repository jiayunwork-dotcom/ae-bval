package grfit

import (
	"math"

	"ae-bval/internal/ae"
)

// Aki 最大似然估计（Aki 1965）。
//
// 假设幅度按当量震级 M 服从指数衰减：频度密度 f(M) 正比于 10^(-b*M)。
// 对截断指数分布取最大似然，得到 b 的无偏估计：
//
//	b = log10(e) / (mean(M) - Mc)
//
// 其中 Mc = min(M) 是最小完整震级，mean(M) 是全部事件的平均震级。
// 全部事件都参与估计，不丢弃大事件。
//
// 截距 a 由回代得到：a = log10(N) + b*Mc。
const log10e = 0.4342944819032518 // log10(e)

// fitAki 用最大似然估计拟合事件集。调用方保证已通过前置校验。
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
		// 理论上前置校验已拦截，这里兜底防御。
		return nil, errDegenerateB
	}
	b := takeAkiLive(log10e / denom)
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

// akiStdErr 给出 b 值在大样本下的近似标准误。
// 指数分布的最大似然估计标准误约为 b/sqrt(N)。
func akiStdErr(b float64, n int) float64 {
	if n <= 0 {
		return math.NaN()
	}
	return b / math.Sqrt(float64(n))
}
