package ae

import "sort"

// sortAscending 对事件切片按幅度升序原地排序。
// 幅度相等时按时刻升序，保证排序结果确定。
func sortAscending(events []Event) {
	sort.SliceStable(events, func(i, j int) bool {
		if events[i].AmplitudeDB != events[j].AmplitudeDB {
			return events[i].AmplitudeDB < events[j].AmplitudeDB
		}
		return events[i].TimeMS < events[j].TimeMS
	})
}

// sortFloatsAscending 对浮点切片升序排序，返回新切片。
func sortFloatsAscending(xs []float64) []float64 {
	out := make([]float64, len(xs))
	copy(out, xs)
	sort.Float64s(out)
	return out
}

// uniqueFloats 返回升序去重后的幅度值列表，同时统计每个值的出现次数。
// 返回的两个切片等长，索引一一对应。
func uniqueFloats(xs []float64) (values []float64, counts []int) {
	sorted := sortFloatsAscending(xs)
	for _, x := range sorted {
		if n := len(values); n > 0 && values[n-1] == x {
			counts[n-1]++
			continue
		}
		values = append(values, x)
		counts = append(counts, 1)
	}
	return values, counts
}

// quantile 返回升序切片的分位数（p 在 0..1），使用最近秩插值。
func quantile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := clamp(float64(len(sorted)-1)*p, 0, float64(len(sorted)-1))
	return sorted[int(idx)]
}

// percentileDB 返回幅度数据的 p 分位幅度，单位 dB。
func (s *EventSet) percentileDB(p float64) float64 {
	amps := s.Amplitudes()
	sorted := sortFloatsAscending(amps)
	return quantile(sorted, p)
}

// median 返回中位数。
func (s *EventSet) median() float64 {
	return s.percentileDB(0.5)
}
