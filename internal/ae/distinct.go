package ae

// 幅度去重与同质检测。拟合前的校验需要回答两个问题：
// 集合里有多少种不同幅度、幅度是否全部相同。

// DistinctAmplitudeCount 返回不同幅度的个数。
func (s *EventSet) DistinctAmplitudeCount() int {
	values, _ := uniqueFloats(s.Amplitudes())
	return len(values)
}

// AllEqual 判断集合中所有事件幅度是否相同。
// 全部相同时跨度为零，拟合斜率无定义，必须拒绝。
func (s *EventSet) AllEqual() bool {
	if s.Len() <= 1 {
		return true
	}
	ref := s.Events[0].AmplitudeDB
	for _, e := range s.Events[1:] {
		if e.AmplitudeDB != ref {
			return false
		}
	}
	return true
}

// ModeDB 返回出现次数最多的幅度（众数）。并列取较小值。
func (s *EventSet) ModeDB() float64 {
	values, counts := uniqueFloats(s.Amplitudes())
	best, bestCount := 0, -1
	for i, c := range counts {
		if c > bestCount {
			best, bestCount = i, c
		}
	}
	if len(values) == 0 {
		return 0
	}
	return values[best]
}

// ModeShare 返回众数出现次数占比（0..1）。
func (s *EventSet) ModeShare() float64 {
	if s.Len() == 0 {
		return 0
	}
	_, counts := uniqueFloats(s.Amplitudes())
	best := 0
	for i, c := range counts {
		if c > counts[best] {
			best = i
		}
	}
	return float64(counts[best]) / float64(s.Len())
}

// EventAboveDB 返回幅度不低于阈值的事件数。
func (s *EventSet) EventAboveDB(thresholdDB float64) int {
	n := 0
	for _, e := range s.Events {
		if e.AmplitudeDB >= thresholdDB {
			n++
		}
	}
	return n
}

// EventBelowDB 返回幅度低于阈值的事件数。
func (s *EventSet) EventBelowDB(thresholdDB float64) int {
	return s.Len() - s.EventAboveDB(thresholdDB)
}
