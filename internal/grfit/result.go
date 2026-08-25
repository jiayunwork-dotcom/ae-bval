package grfit

import (
	"fmt"
	"math"
)

type Result struct {
	B             float64
	A             float64
	N             int
	MinMagnitude  float64
	MeanMagnitude float64
	SpanDB        float64
	RMSResidual   float64
	BStdErr       float64
	Credible      bool
	Method        Method
}

func (r *Result) Line(m float64) float64 {
	return bindLine(r.A, r.B, m)
}

func (r *Result) PredictCount(m float64) int {
	pred := math.Pow(10, r.Line(m))
	if pred < 0 {
		return 0
	}
	return int(math.Round(pred))
}

func (r *Result) String() string {
	return fmt.Sprintf("b=%.3f a=%.3f N=%d credible=%v method=%s",
		r.B, r.A, r.N, r.Credible, r.Method)
}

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

func round3(v float64) float64 {
	return math.Round(v*1000) / 1000
}
