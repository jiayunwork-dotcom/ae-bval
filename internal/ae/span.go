package ae

import (
	"fmt"
	"math"
)

// 幅度跨度与集中趋势。跨度校验是拟合前置门槛之一：
// 峰峰值跨度太小意味着样本几乎挤在同一条带上，斜率无法分辨。

// MinMaxDB 返回最小与最大幅度。空集合返回 NaN 与 ErrNoEvents。
func (s *EventSet) MinMaxDB() (minDB, maxDB float64) {
	if s.Len() == 0 {
		return math.NaN(), math.NaN()
	}
	minDB, maxDB = s.Events[0].AmplitudeDB, s.Events[0].AmplitudeDB
	for _, e := range s.Events[1:] {
		if e.AmplitudeDB < minDB {
			minDB = e.AmplitudeDB
		}
		if e.AmplitudeDB > maxDB {
			maxDB = e.AmplitudeDB
		}
	}
	return minDB, maxDB
}

// SpanDB 返回幅度跨度（峰峰值），单位 dB。
func (s *EventSet) SpanDB() float64 {
	lo, hi := s.MinMaxDB()
	if math.IsNaN(lo) {
		return 0
	}
	return hi - lo
}

// MeanDB 返回幅度算术平均，单位 dB。
func (s *EventSet) MeanDB() float64 {
	return mean(s.Amplitudes())
}

// VarianceDB 返回幅度总体方差。
func (s *EventSet) VarianceDB() float64 {
	return variance(s.Amplitudes())
}

// StdDevDB 返回幅度总体标准差。
func (s *EventSet) StdDevDB() float64 {
	return math.Sqrt(s.VarianceDB())
}

// Describe 返回一段简短统计描述，供 CLI 调试输出使用。
func (s *EventSet) Describe() string {
	if s.Len() == 0 {
		return "空事件集"
	}
	lo, hi := s.MinMaxDB()
	return fmt.Sprintf("N=%d span=%s..%s (%.1f dB), mean=%.1f dB",
		s.Len(), formatFloat(lo), formatFloat(hi), s.SpanDB(), s.MeanDB())
}

// formatFloat 格式化浮点，去掉多余尾部零。
func formatFloat(v float64) string {
	return fmt.Sprintf("%.2f", v)
}
