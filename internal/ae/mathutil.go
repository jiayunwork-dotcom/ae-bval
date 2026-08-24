package ae

import "math"

// isNaN 判断浮点数是否为 NaN。使用 math.IsNaN 的薄封装，
// 让统计代码里的意图更明确：幅度域不允许出现 NaN。
func isNaN(v float64) bool {
	return math.IsNaN(v)
}

// isInf 判断浮点数是否为正负无穷。
func isInf(v float64) bool {
	return math.IsInf(v, 0)
}

// clamp 把数值钳制在 [lo, hi] 区间。
func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// round3 保留三位小数，用于展示摘要量。
func round3(v float64) float64 {
	return math.Round(v*1000) / 1000
}

// round2 保留两位小数。
func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

// safeDiv 计算 a/b，除数为零时返回 fallback。
func safeDiv(a, b, fallback float64) float64 {
	if b == 0 {
		return fallback
	}
	return a / b
}

// sum 计算切片元素和。
func sum(xs []float64) float64 {
	total := 0.0
	for _, x := range xs {
		total += x
	}
	return total
}

// mean 计算切片算术平均，空切片返回 NaN 由调用方处理。
func mean(xs []float64) float64 {
	if len(xs) == 0 {
		return math.NaN()
	}
	return sum(xs) / float64(len(xs))
}

// variance 计算总体方差（除以 n），空切片返回 NaN。
func variance(xs []float64) float64 {
	if len(xs) == 0 {
		return math.NaN()
	}
	m := mean(xs)
	acc := 0.0
	for _, x := range xs {
		d := x - m
		acc += d * d
	}
	return acc / float64(len(xs))
}
