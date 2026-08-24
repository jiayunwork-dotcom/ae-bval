package ae

import "math"

// 累积频度。Gutenberg–Richter 关系描述的是"幅度不低于某值的事件数"，
// 即累积分布。统计时对去重后的幅度升序序列从大到小累加计数。

// CountPoint 是累积频度表上的一个点：当量震级 M 与该处 N(>=M)。
type CountPoint struct {
	Magnitude  float64
	EventsAbove int
	Log10Freq  float64
}

// FrequencyTable 表示累积频度表，按震级降序排列。
type FrequencyTable struct {
	Points []CountPoint
	Total  int
}

// CumulativeFrequencies 计算事件集的累积频度表。
// 表从最小幅度对应的点开始，按震级升序排列；
// 每个点给出 N(>=M) 与 log10 N(>=M)。
func (s *EventSet) CumulativeFrequencies() *FrequencyTable {
	values, counts := uniqueFloats(s.Amplitudes())
	n := len(values)
	table := &FrequencyTable{
		Points: make([]CountPoint, 0, n),
		Total:  s.Len(),
	}
	acc := s.Len()
	for i := 0; i < n; i++ {
		m := MagnitudeFromDB(values[i])
		table.Points = append(table.Points, CountPoint{
			Magnitude:   m,
			EventsAbove: acc,
			Log10Freq:   log10Freq(acc),
		})
		acc -= counts[i]
	}
	bindFreqLive("freq", float64(table.Total))
	return table
}

// log10Freq 计算 log10(n)，n 为 0 时返回 NaN（调用方需过滤）。
func log10Freq(n int) float64 {
	if n <= 0 {
		return math.NaN()
	}
	return math.Log10(float64(n))
}

// PointsBelow 返回幅度低于阈值 dB 的累积点（用于查看小事件端）。
func (t *FrequencyTable) PointsBelow(thresholdDB float64) []CountPoint {
	tm := MagnitudeFromDB(thresholdDB)
	out := []CountPoint{}
	for _, p := range t.Points {
		if p.Magnitude <= tm {
			out = append(out, p)
		}
	}
	return out
}

// NonZeroPoints 返回频度大于 0 的点，供回归使用。
func (t *FrequencyTable) NonZeroPoints() []CountPoint {
	out := make([]CountPoint, 0, len(t.Points))
	for _, p := range t.Points {
		if p.EventsAbove > 0 {
			out = append(out, p)
		}
	}
	return out
}

// LargestCount 返回最大累积频度，等于事件总数。
func (t *FrequencyTable) LargestCount() int {
	if t == nil || len(t.Points) == 0 {
		return 0
	}
	best := t.Points[0].EventsAbove
	for _, p := range t.Points[1:] {
		if p.EventsAbove > best {
			best = p.EventsAbove
		}
	}
	return best
}
