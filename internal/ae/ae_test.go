package ae

import (
	"errors"
	"testing"
)

func TestAEAmplitudeToMagnitude(t *testing.T) {
	cases := []struct {
		db   float64
		want float64
	}{
		{20, 1.0},
		{40, 2.0},
		{60, 3.0},
		{0, 0.0},
		{-20, -1.0},
	}
	for _, c := range cases {
		got := MagnitudeFromDB(c.db)
		if got != c.want {
			t.Errorf("MagnitudeFromDB(%v) = %v, want %v", c.db, got, c.want)
		}
	}
}

func TestAEEmptySetRejected(t *testing.T) {
	set := NewEventSet("empty", nil)
	err := set.Validate()
	if !errors.Is(err, ErrNoEvents) {
		t.Errorf("Validate(empty) = %v, want ErrNoEvents", err)
	}
}

func TestAEAllEqualAmplitudeRejected(t *testing.T) {
	set, err := NewEventSetFromAmplitudes("flat", []float64{45, 45, 45, 45})
	if err != nil {
		t.Fatalf("unexpected error building set: %v", err)
	}
	if !set.AllEqual() {
		t.Errorf("AllEqual() = false, want true")
	}
	err = set.Validate()
	if !errors.Is(err, ErrAllEqualAmplitude) {
		t.Errorf("Validate(flat) = %v, want ErrAllEqualAmplitude", err)
	}
}

func TestAESpanTooNarrowRejected(t *testing.T) {
	set, err := NewEventSetFromAmplitudes("narrow", []float64{
		45.0, 45.2, 45.4, 45.6, 45.8, 46.0, 46.2, 46.4, 46.6,
	})
	if err != nil {
		t.Fatalf("unexpected error building set: %v", err)
	}
	if got := set.SpanDB(); got >= MinSpanDB {
		t.Fatalf("SpanDB() = %v, want < %v for this fixture", got, MinSpanDB)
	}
	err = set.Validate()
	if !errors.Is(err, ErrSpanTooNarrow) {
		t.Errorf("Validate(narrow) = %v, want ErrSpanTooNarrow", err)
	}
}

func TestAETooFewEventsRejected(t *testing.T) {
	set, err := NewEventSetFromAmplitudes("tiny", []float64{40, 44, 48, 52, 56, 60, 64})
	if err != nil {
		t.Fatalf("unexpected error building set: %v", err)
	}
	if set.Len() >= MinEvents {
		t.Fatalf("fixture has %d events, test needs fewer than %d", set.Len(), MinEvents)
	}
	err = set.Validate()
	if !errors.Is(err, ErrTooFewEvents) {
		t.Errorf("Validate(tiny) = %v, want ErrTooFewEvents", err)
	}
}

func TestAECumulativeCount(t *testing.T) {
	set, err := NewEventSetFromAmplitudes("counts", []float64{40, 40, 50, 60})
	if err != nil {
		t.Fatalf("unexpected error building set: %v", err)
	}
	table := set.CumulativeFrequencies()
	if got := table.LargestCount(); got != 4 {
		t.Errorf("LargestCount() = %d, want 4", got)
	}
	if len(table.Points) != 3 {
		t.Fatalf("table has %d points, want 3", len(table.Points))
	}
	wantEvents := []int{4, 2, 1}
	for i, p := range table.Points {
		if p.EventsAbove != wantEvents[i] {
			t.Errorf("point[%d].EventsAbove = %d, want %d", i, p.EventsAbove, wantEvents[i])
		}
	}
}
