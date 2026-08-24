package grfit

import (
	"math"

	"ae-bval/internal/ae"
)

// 拟合曲线。把拟合直线采样成离散点，方便报表绘制与残差对照。
// 曲线不参与拟合本身，只是结果的可视化投影。

// CurvePoint 是拟合曲线上的一点。
type CurvePoint struct {
	Magnitude float64
	Log10Freq float64
	Count     int
}

// Curve 是拟合直线在 [minM, maxM] 上的采样。
type Curve struct {
	Points []CurvePoint
}

// SampleCurve 以 step 为步长采样拟合直线，范围由事件集实际震级覆盖。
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

// PredictedAt 返回震级 m 处的预测累积频度。
func PredictedAt(r *Result, m float64) float64 {
	return r.Line(m)
}

// MagnitudeForFreq 返回预测频度达到 logF 所需的震级（直线反解）。
func MagnitudeForFreq(r *Result, logF float64) float64 {
	if r.B <= 0 {
		return math.NaN()
	}
	return (r.A - logF) / r.B
}
