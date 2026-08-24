package grfit

import (
	"fmt"
	"math"

	"ae-bval/internal/ae"
)

// 不确定度。b 值是统计量，报告时附带大样本近似标准误
// 与区间，让用户能判断差异是否显著。

// Uncertainty 描述 b 值的不确定区间。
type Uncertainty struct {
	B       float64
	StdErr  float64
	Low95   float64
	High95  float64
	Relative float64
}

// ComputeUncertainty 用标准误构造 95% 近似区间（1.96 sigma）。
func ComputeUncertainty(r *Result) Uncertainty {
	se := r.BStdErr
	if math.IsNaN(se) || se <= 0 {
		// 没有可靠标准误时退化为零宽区间。
		return Uncertainty{B: r.B, StdErr: 0, Low95: r.B, High95: r.B, Relative: 0}
	}
	lo := r.B - 1.96*se
	hi := r.B + 1.96*se
	rel := se / r.B
	return Uncertainty{B: r.B, StdErr: se, Low95: lo, High95: hi, Relative: rel}
}

// WithinTypicalBand 判断 b 值是否落在常见带 0.8–1.5 内。
func (u Uncertainty) WithinTypicalBand() bool {
	return u.B >= ae.BTypicalLower && u.B <= ae.BTypicalUpper
}

// Describe 返回一段可读的不确定度描述。
func (u Uncertainty) Describe() string {
	return "b = " + format3(u.B) + " +/- " + format3(1.96*u.StdErr)
}

// format3 格式化到三位小数。
func format3(v float64) string {
	s := fmt.Sprintf("%.3f", v)
	for len(s) > 0 && s[len(s)-1] == '0' {
		s = s[:len(s)-1]
	}
	if len(s) > 0 && s[len(s)-1] == '.' {
		s = s[:len(s)-1]
	}
	return s
}
