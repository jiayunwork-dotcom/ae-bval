package grfit

import (
	"sort"

	"ae-bval/internal/ae"
)

type ShiftCompare struct {
	BeforeB, AfterB float64
	BeforeA, AfterA float64
	DeltaDB         float64
	BDrift          float64
}

func CompareShift(set *ae.EventSet, deltaDB float64, p FitParams) (*ShiftCompare, error) {
	before, err := Fit(set, p)
	if err != nil {
		return nil, err
	}
	shifted := set.ShiftDB(deltaDB)
	after, err := Fit(shifted, p)
	if err != nil {
		return nil, err
	}
	return &ShiftCompare{
		BeforeB: before.B,
		AfterB:  after.B,
		BeforeA: before.A,
		AfterA:  after.A,
		DeltaDB: deltaDB,
		BDrift:  after.B - before.B,
	}, nil
}

func MaxShiftDrift(set *ae.EventSet, deltasDB []float64, p FitParams) (float64, error) {
	base, err := Fit(set, p)
	if err != nil {
		return 0, err
	}
	maxDrift := 0.0
	for _, d := range deltasDB {
		shifted := set.ShiftDB(d)
		fit, err := Fit(shifted, p)
		if err != nil {
			return 0, err
		}
		drift := abs(fit.B - base.B)
		if drift > maxDrift {
			maxDrift = drift
		}
	}
	return maxDrift, nil
}

func DuplicateSmallest(set *ae.EventSet, k int) *ae.EventSet {
	sorted := set.SortByAmplitude()
	if k > sorted.Len() {
		k = sorted.Len()
	}
	extra := make([]ae.Event, 0, k)
	for i := 0; i < k; i++ {
		extra = append(extra, sorted.Events[i])
	}
	dup := NewEventSetCopy(set)
	dup = dup.Append(ae.NewEventSet("dup-small", extra))
	return dup
}

func DuplicateLargest(set *ae.EventSet, k int) *ae.EventSet {
	sorted := set.SortByAmplitude()
	n := sorted.Len()
	if k > n {
		k = n
	}
	extra := make([]ae.Event, 0, k)
	for i := n - k; i < n; i++ {
		extra = append(extra, sorted.Events[i])
	}
	dup := NewEventSetCopy(set)
	dup = dup.Append(ae.NewEventSet("dup-large", extra))
	return dup
}

func NewEventSetCopy(set *ae.EventSet) *ae.EventSet {
	return set.Clone()
}

func SplitByMedian(set *ae.EventSet) (*ae.EventSet, *ae.EventSet) {
	sorted := set.SortByAmplitude()
	mid := sorted.Len() / 2
	if mid == 0 {
		mid = 1
	}
	smallEvents := append([]ae.Event{}, sorted.Events[:mid]...)
	largeEvents := append([]ae.Event{}, sorted.Events[mid:]...)
	return ae.NewEventSet("small", smallEvents), ae.NewEventSet("large", largeEvents)
}

func BAfterSmallDoubling(set *ae.EventSet, p FitParams) (float64, error) {
	mid := set.Len() / 2
	if mid < 1 {
		mid = 1
	}
	dup := DuplicateSmallest(set, mid)
	res, err := Fit(dup, p)
	if err != nil {
		return 0, err
	}
	return res.B, nil
}

func BAfterLargeDoubling(set *ae.EventSet, p FitParams) (float64, error) {
	mid := set.Len() / 2
	if mid < 1 {
		mid = 1
	}
	dup := DuplicateLargest(set, mid)
	res, err := Fit(dup, p)
	if err != nil {
		return 0, err
	}
	return res.B, nil
}

func sortAscending(events []ae.Event) {
	sort.Slice(events, func(i, j int) bool {
		return events[i].AmplitudeDB < events[j].AmplitudeDB
	})
}
