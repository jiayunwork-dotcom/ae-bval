package grfit

import (
	"math"

	"ae-bval/internal/ae"
)

// 拟合残差。累积频度域内逐点比较观测值与拟合直线，
// 残差小说明指数衰减假设成立，b 值可以放心引用。

// PointResidual 是单个表点的拟合残差。
type PointResidual struct {
	Magnitude    float64
	ObservedLog  float64
	PredictedLog float64
	Residual     float64
}

// ResidualSeries 是一次拟合的全部逐点残差。
type ResidualSeries struct {
	Points []PointResidual
	RMS    float64
	Max    float64
}

// ComputeResidualSeries 计算事件集在直线 (a,b) 下的逐点残差。
// 只对频度 >= 1 的点计算，避免 log10(0) 污染。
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

// computeRMSResidual 只计算 RMS，供拟合主路径使用。
func computeRMSResidual(set *ae.EventSet, a, b float64) float64 {
	ser := ComputeResidualSeries(set, a, b)
	return ser.RMS
}

// LargestDeviation 返回残差最大的点。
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

// abs 返回绝对值。
func abs(v float64) float64 {
	return math.Abs(v)
}
