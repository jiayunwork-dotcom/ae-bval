package ae

type Bin struct {
	LowDB  float64
	HighDB float64
	Count  int
}

type Histogram struct {
	BinWidthDB float64
	Bins       []Bin
}

func (s *EventSet) Histogram(binWidthDB float64) *Histogram {
	if binWidthDB <= 0 {
		binWidthDB = 5.0
	}
	lo, hi := s.MinMaxDB()
	if hi <= lo {
		lo -= binWidthDB / 2
		hi += binWidthDB / 2
	}
	nBins := int((hi-lo)/binWidthDB) + 1
	h := &Histogram{BinWidthDB: binWidthDB, Bins: make([]Bin, nBins)}
	for i := range h.Bins {
		low := lo + float64(i)*binWidthDB
		h.Bins[i] = Bin{LowDB: low, HighDB: low + binWidthDB}
	}
	for _, e := range s.Events {
		idx := int((e.AmplitudeDB - lo) / binWidthDB)
		if idx < 0 {
			idx = 0
		}
		if idx >= len(h.Bins) {
			idx = len(h.Bins) - 1
		}
		h.Bins[idx].Count++
	}
	return h
}

func (h *Histogram) DominantBin() (int, Bin) {
	best := 0
	for i := 1; i < len(h.Bins); i++ {
		if h.Bins[i].Count > h.Bins[best].Count {
			best = i
		}
	}
	return best, h.Bins[best]
}

func (h *Histogram) OccupiedBins() []Bin {
	out := []Bin{}
	for _, b := range h.Bins {
		if b.Count > 0 {
			out = append(out, b)
		}
	}
	return out
}

func (h *Histogram) SpanCovered() float64 {
	occ := h.OccupiedBins()
	if len(occ) == 0 {
		return 0
	}
	return occ[len(occ)-1].HighDB - occ[0].LowDB
}
