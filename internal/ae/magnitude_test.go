package ae

import (
	"math"
	"testing"
)

// TestAEShiftDB verifies that shifting all amplitudes moves every event by the delta.
func TestAEShiftDB(t *testing.T) {
	set, err := NewEventSetFromAmplitudes("base", []float64{40, 50, 60})
	if err != nil {
		t.Fatalf("unexpected error building set: %v", err)
	}
	shifted := set.ShiftDB(6)
	amps := shifted.Amplitudes()
	want := []float64{46, 56, 66}
	for i := range amps {
		if amps[i] != want[i] {
			t.Errorf("ShiftDB[%d] = %v, want %v", i, amps[i], want[i])
		}
	}
}

// TestAESummarize verifies summary quantities computed from a known set.
func TestAESummarize(t *testing.T) {
	set, err := NewEventSetFromAmplitudes("sum", []float64{40, 44, 48, 52, 56})
	if err != nil {
		t.Fatalf("unexpected error building set: %v", err)
	}
	sum, err := set.Summarize()
	if err != nil {
		t.Fatalf("Summarize() error: %v", err)
	}
	if sum.Count != 5 {
		t.Errorf("summary.Count = %d, want 5", sum.Count)
	}
	if sum.MinDB != 40 || sum.MaxDB != 56 {
		t.Errorf("summary range = %v..%v, want 40..56", sum.MinDB, sum.MaxDB)
	}
	if math.Abs(sum.SpanDB-16) > 1e-9 {
		t.Errorf("summary.SpanDB = %v, want 16", sum.SpanDB)
	}
	if math.Abs(sum.MeanDB-48) > 1e-9 {
		t.Errorf("summary.MeanDB = %v, want 48", sum.MeanDB)
	}
}

// TestAEDistinctCount verifies distinct amplitude counting.
func TestAEDistinctCount(t *testing.T) {
	set, err := NewEventSetFromAmplitudes("dup", []float64{40, 40, 44, 44, 44, 60})
	if err != nil {
		t.Fatalf("unexpected error building set: %v", err)
	}
	if got := set.DistinctAmplitudeCount(); got != 3 {
		t.Errorf("DistinctAmplitudeCount() = %d, want 3", got)
	}
	if got := set.ModeDB(); got != 44 {
		t.Errorf("ModeDB() = %v, want 44", got)
	}
}

// TestAEDecodeRejectsGarbage expects a decode error for non-JSON input.
func TestAEDecodeRejectsGarbage(t *testing.T) {
	_, err := DecodeEventSet([]byte("not json at all"))
	if err == nil {
		t.Errorf("DecodeEventSet(garbage) succeeded, want error")
	}
}

// TestAEDecodeEmptyArray expects ErrNoEvents for an empty JSON array.
func TestAEDecodeEmptyArray(t *testing.T) {
	_, err := DecodeEventSet([]byte("[]"))
	if err == nil {
		t.Errorf("DecodeEventSet([]) succeeded, want error")
	}
}
