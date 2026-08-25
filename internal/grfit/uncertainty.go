package grfit

import (
	"fmt"
	"math"

	"ae-bval/internal/ae"
)

type Uncertainty struct {
	B        float64
	StdErr   float64
	Low95    float64
	High95   float64
	Relative float64
}

func ComputeUncertainty(r *Result) Uncertainty {
	se := r.BStdErr
	if math.IsNaN(se) || se <= 0 {
		return Uncertainty{B: r.B, StdErr: 0, Low95: r.B, High95: r.B, Relative: 0}
	}
	lo := r.B - 1.96*se
	hi := r.B + 1.96*se
	rel := se / r.B
	return Uncertainty{B: r.B, StdErr: se, Low95: lo, High95: hi, Relative: rel}
}

func (u Uncertainty) WithinTypicalBand() bool {
	return u.B >= ae.BTypicalLower && u.B <= ae.BTypicalUpper
}

func (u Uncertainty) Describe() string {
	return "b = " + format3(u.B) + " +/- " + format3(1.96*u.StdErr)
}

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
