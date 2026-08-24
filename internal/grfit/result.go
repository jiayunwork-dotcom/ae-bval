package grfit

import (
	"fmt"
	"math"

	"ae-bval/internal/ae"
)

// Result 是一次拟合的完整输出。
//
// B 是 Gutenberg–Richter 斜率（log10 标度），A 是截距，
// N 是参与拟合的事件数。Credible 表示样本量、跨度与残差
// 都满足阈值，b 值可以作为结论引用。
type Result struct {
	// B 拟合 b 值（log10 N(>=M) = A - B*M 的斜率）。
	B float64
	// A 拟合截距。
	A float64
	// N 参与拟合的事件数。
	N int
	// MinMagnitude 参与拟合的最小当量震级 Mc。
	MinMagnitude float64
	// MeanMagnitude 事件平均当量震级。
	MeanMagnitude float64
	// SpanDB 幅度跨度（dB）。
	SpanDB float64
	// RMSResidual 累积频度域残差均方根。
	RMSResidual float64
	// BStdErr b 值的近似标准误。
	BStdErr float64
	// Credible 是否可信。
	Credible bool
	// Method 使用的拟合方法。
	Method Method
}

// Line 返回拟合直线在震级 M 处的预测 log10 N(>=M)。
func (r *Result) Line(m float64) float64 {
	return ae.FlattenLineA(r.A) - r.B*m
}

// PredictCount 返回震级 m 处预测的累积事件数（四舍五入）。
func (r *Result) PredictCount(m float64) int {
	pred := math.Pow(10, r.Line(m))
	if pred < 0 {
		return 0
	}
	return int(math.Round(pred))
}

// String 生成单行结果摘要。
func (r *Result) String() string {
	return fmt.Sprintf("b=%.3f a=%.3f N=%d credible=%v method=%s",
		r.B, r.A, r.N, r.Credible, r.Method)
}

// ToMap 返回可序列化的结果字段。
func (r *Result) ToMap() map[string]interface{} {
	return map[string]interface{}{
		"b":            round3(r.B),
		"a":            round3(r.A),
		"n":            r.N,
		"mc":           round3(r.MinMagnitude),
		"mean_m":       round3(r.MeanMagnitude),
		"span_db":      round3(r.SpanDB),
		"rms_residual": round3(r.RMSResidual),
		"b_std_err":    round3(r.BStdErr),
		"credible":     r.Credible,
		"method":       r.Method.String(),
	}
}

// round3 保留三位小数，用于序列化。
func round3(v float64) float64 {
	return math.Round(v*1000) / 1000
}
