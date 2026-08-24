package grfit

import (
	"fmt"
)

// 拟合对比。交叉规则测试与对照实验都需要比较两次拟合，
// 这里提供差值与方向的规范化比较。

// Difference 记录两个拟合结果之间的差异。
type Difference struct {
	FirstB, SecondB  float64
	FirstA, SecondA  float64
	DeltaB           float64
	DeltaA           float64
	BothCredible     bool
}

// Compare 比较两次拟合结果。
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

// BUnchanged 判断 b 值变化是否在容差内。
func (d Difference) BUnchanged(tol float64) bool {
	return abs(d.DeltaB) <= tol
}

// AChanged 判断 a 值变化是否超过容差。
func (d Difference) AChanged(tol float64) bool {
	return abs(d.DeltaA) > tol
}

// Direction 返回 b 值变化方向："up"、"down" 或 "flat"。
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

// String 生成差异描述。
func (d Difference) String() string {
	return fmt.Sprintf("b %.4f -> %.4f (delta %+.4f), a %.4f -> %.4f",
		d.FirstB, d.SecondB, d.DeltaB, d.FirstA, d.SecondA)
}

// AssertBIncreases 返回错误描述 b 是否严格增大。
// 供测试与对照脚本使用，避免每个调用方重写一遍判断。
func AssertBIncreases(d Difference, tol float64) error {
	if d.DeltaB <= tol {
		return fmt.Errorf("期望 b 增大，实际变化 %+.4f", d.DeltaB)
	}
	return nil
}

// AssertBDecreases 返回错误描述 b 是否严格减小。
func AssertBDecreases(d Difference, tol float64) error {
	if d.DeltaB >= -tol {
		return fmt.Errorf("期望 b 减小，实际变化 %+.4f", d.DeltaB)
	}
	return nil
}

// SummarizeSeries 计算一组结果的 b 值范围。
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
