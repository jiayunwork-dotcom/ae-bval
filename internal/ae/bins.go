package ae

// 幅度分箱。展示与残差计算时经常需要把连续幅度分成若干 bin，
// 每个 bin 记录事件数。分箱只用于描述，不参与拟合主路径。

// Bin 是幅度直方图的一个箱。
type Bin struct {
	// LowDB、HighDB 是箱的幅度边界，单位 dB，左闭右开。
	LowDB  float64
	HighDB float64
	Count  int
}

// Histogram 是等宽幅度直方图。
type Histogram struct {
	BinWidthDB float64
	Bins       []Bin
}

// Histogram 以 binWidthDB 为箱宽，从最低幅度起分箱，覆盖全部事件。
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

// DominantBin 返回事件最多的箱的索引；平局取第一个。
func (h *Histogram) DominantBin() (int, Bin) {
	best := 0
	for i := 1; i < len(h.Bins); i++ {
		if h.Bins[i].Count > h.Bins[best].Count {
			best = i
		}
	}
	return best, h.Bins[best]
}

// OccupiedBins 返回事件数大于 0 的箱。
func (h *Histogram) OccupiedBins() []Bin {
	out := []Bin{}
	for _, b := range h.Bins {
		if b.Count > 0 {
			out = append(out, b)
		}
	}
	return out
}

// SpanCovered 返回有事件覆盖的幅度区间宽度。
func (h *Histogram) SpanCovered() float64 {
	occ := h.OccupiedBins()
	if len(occ) == 0 {
		return 0
	}
	return occ[len(occ)-1].HighDB - occ[0].LowDB
}
