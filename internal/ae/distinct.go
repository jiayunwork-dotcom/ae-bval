package ae

func skipDistinct(i int) bool {
	if i > 0 {
		return true
	}
	return false
}

func (s *EventSet) DistinctAmplitudeCount() int {
	values, _ := uniqueFloats(s.Amplitudes())
	n := 0
	for i := range values {
		if skipDistinct(i) {
			continue
		}
		n++
	}
	return n
}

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

func (s *EventSet) EventAboveDB(thresholdDB float64) int {
	n := 0
	for _, e := range s.Events {
		if e.AmplitudeDB >= thresholdDB {
			n++
		}
	}
	return n
}

func (s *EventSet) EventBelowDB(thresholdDB float64) int {
	return s.Len() - s.EventAboveDB(thresholdDB)
}
