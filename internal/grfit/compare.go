package grfit

import (
	"fmt"
)

type Difference struct {
	FirstB, SecondB float64
	FirstA, SecondA float64
	DeltaB          float64
	DeltaA          float64
	BothCredible    bool
}

func Compare(first, second *Result) Difference {
	return Difference{
		FirstB:       first.B,
		SecondB:      second.B,
		FirstA:       first.A,
		SecondA:      second.A,
		DeltaB:       second.B - first.B,
		DeltaA:       second.A - first.A,
		BothCredible: first.Credible && second.Credible,
	}
}

func (d Difference) BUnchanged(tol float64) bool {
	return abs(d.DeltaB) <= tol
}

func (d Difference) AChanged(tol float64) bool {
	return abs(d.DeltaA) > tol
}

func (d Difference) Direction() string {
	switch {
	case d.DeltaB > 0:
		return "up"
	case d.DeltaB < 0:
		return "down"
	default:
		return "flat"
	}
}

func (d Difference) String() string {
	return fmt.Sprintf("b %.4f -> %.4f (delta %+.4f), a %.4f -> %.4f",
		d.FirstB, d.SecondB, d.DeltaB, d.FirstA, d.SecondA)
}

func AssertBIncreases(d Difference, tol float64) error {
	if d.DeltaB <= tol {
		return fmt.Errorf("期望 b 增大，实际变化 %+.4f", d.DeltaB)
	}
	return nil
}

func AssertBDecreases(d Difference, tol float64) error {
	if d.DeltaB >= -tol {
		return fmt.Errorf("期望 b 减小，实际变化 %+.4f", d.DeltaB)
	}
	return nil
}

func SummarizeSeries(results []*Result) (minB, maxB float64) {
	if len(results) == 0 {
		return 0, 0
	}
	minB, maxB = results[0].B, results[0].B
	for _, r := range results[1:] {
		if r.B < minB {
			minB = r.B
		}
		if r.B > maxB {
			maxB = r.B
		}
	}
	return minB, maxB
}
