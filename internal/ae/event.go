package ae

import (
	"errors"
	"fmt"
)

type Event struct {
	AmplitudeDB float64

	SourceID string

	TimeMS float64
}

func NewEvent(amplitudeDB float64) (Event, error) {
	if !finite(amplitudeDB) {
		return Event{}, fmt.Errorf("ae: 幅度 %v 不是有限数", amplitudeDB)
	}
	return Event{AmplitudeDB: amplitudeDB}, nil
}

func MustEvent(amplitudeDB float64) Event {
	ev, err := NewEvent(amplitudeDB)
	if err != nil {
		panic(err)
	}
	return ev
}

type EventSet struct {
	Events []Event

	Label string
}

func NewEventSet(label string, events []Event) *EventSet {
	cp := make([]Event, len(events))
	copy(cp, events)
	return &EventSet{Events: cp, Label: label}
}

func NewEventSetFromAmplitudes(label string, amplitudesDB []float64) (*EventSet, error) {
	events := make([]Event, 0, len(amplitudesDB))
	for _, a := range amplitudesDB {
		ev, err := NewEvent(a)
		if err != nil {
			return nil, err
		}
		events = append(events, ev)
	}
	return NewEventSet(label, events), nil
}

func (s *EventSet) Len() int {
	if s == nil {
		return 0
	}
	return len(s.Events)
}

func (s *EventSet) Amplitudes() []float64 {
	out := make([]float64, s.Len())
	for i, e := range s.Events {
		out[i] = e.AmplitudeDB
	}
	return out
}

func (s *EventSet) Clone() *EventSet {
	return NewEventSet(s.Label, s.Events)
}

func (s *EventSet) SortByAmplitude() *EventSet {
	out := s.Clone()
	sortAscending(out.Events)
	return out
}

func (s *EventSet) SubsetLargerThan(thresholdDB float64) *EventSet {
	var picked []Event
	for _, e := range s.Events {
		if e.AmplitudeDB > thresholdDB {
			picked = append(picked, e)
		}
	}
	return NewEventSet(s.Label+">"+formatThreshold(thresholdDB), picked)
}

func (s *EventSet) Append(other *EventSet) *EventSet {
	all := make([]Event, 0, s.Len()+other.Len())
	all = append(all, s.Events...)
	all = append(all, other.Events...)
	return NewEventSet(s.Label+"+"+other.Label, all)
}

var ErrNoEvents = errors.New("ae: 事件表为空，没有可统计的幅度")

func finite(v float64) bool {
	return !isNaN(v) && !isInf(v)
}
