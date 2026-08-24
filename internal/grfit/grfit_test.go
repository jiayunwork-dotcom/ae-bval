package grfit

import (
	"math"
	"math/rand"
	"testing"

	"ae-bval/internal/ae"
)

// expoSample generates n amplitudes following an exponential tail with
// Gutenberg-Richter slope b, starting at mminDB. A fixed seed keeps the
// fixture deterministic across runs.
func expoSample(t *testing.T, rng *rand.Rand, n int, b, mminDB float64) []float64 {
	t.Helper()
	amps := make([]float64, 0, n)
	mmin := ae.MagnitudeFromDB(mminDB)
	for i := 0; i < n; i++ {
		u := rng.Float64()
		m := mmin - math.Log10(1-u)/b
		amps = append(amps, math.Round(m*20*10)/10)
	}
	return amps
}

// defaultSet builds a validated event set from amplitudes.
func defaultSet(t *testing.T, amps []float64) *ae.EventSet {
	t.Helper()
	set, err := ae.NewEventSetFromAmplitudes("fixture", amps)
	if err != nil {
		t.Fatalf("unexpected error building set: %v", err)
	}
	return set
}

// TestFitShiftInvariance checks that adding 6 dB to every amplitude leaves b
// unchanged while moving a.
func TestFitShiftInvariance(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	amps := expoSample(t, rng, 120, 1.0, 40)
	set := defaultSet(t, amps)

	before, err := FitMLE(set)
	if err != nil {
		t.Fatalf("FitMLE(base) error: %v", err)
	}
	shifted := set.ShiftDB(6)
	after, err := FitMLE(shifted)
	if err != nil {
		t.Fatalf("FitMLE(shifted) error: %v", err)
	}

	if math.Abs(after.B-before.B) > 1e-9 {
		t.Errorf("b drifted after shift: before=%v after=%v, want identical", before.B, after.B)
	}
	if math.Abs(after.A-before.A) < 0.1 {
		t.Errorf("a unchanged after shift: before=%v after=%v, want a to move", before.A, after.A)
	}
}

// TestFitShiftInvarianceExact verifies shift invariance at machine precision
// over several offsets. A b-value defined as the arithmetic mean of
// amplitudes would fail here because the mean moves with the shift.
func TestFitShiftInvarianceExact(t *testing.T) {
	rng := rand.New(rand.NewSource(99))
	amps := expoSample(t, rng, 300, 1.1, 40)
	set := defaultSet(t, amps)

	base, err := FitMLE(set)
	if err != nil {
		t.Fatalf("FitMLE(base) error: %v", err)
	}
	offsets := []float64{6, 12, -6, 20, 5.5}
	for _, off := range offsets {
		fit, err := FitMLE(set.ShiftDB(off))
		if err != nil {
			t.Fatalf("FitMLE(shift %v) error: %v", off, err)
		}
		if math.Abs(fit.B-base.B) > 1e-12 {
			t.Errorf("b changed under shift %v: got %v want %v", off, fit.B, base.B)
		}
	}
}

// TestFitSmallEventDoubling checks that duplicating the smallest events makes b larger.
func TestFitSmallEventDoubling(t *testing.T) {
	rng := rand.New(rand.NewSource(11))
	amps := expoSample(t, rng, 100, 1.0, 40)
	set := defaultSet(t, amps)

	base, err := FitMLE(set)
	if err != nil {
		t.Fatalf("FitMLE(base) error: %v", err)
	}
	dup := DuplicateSmallest(set, set.Len()/2)
	after, err := FitMLE(dup)
	if err != nil {
		t.Fatalf("FitMLE(small-doubled) error: %v", err)
	}
	if after.B <= base.B {
		t.Errorf("small doubling gave b=%v, want > base b=%v", after.B, base.B)
	}
}

// TestFitLargeEventDoubling checks that duplicating the largest events makes b smaller.
func TestFitLargeEventDoubling(t *testing.T) {
	rng := rand.New(rand.NewSource(23))
	amps := expoSample(t, rng, 100, 1.0, 40)
	set := defaultSet(t, amps)

	base, err := FitMLE(set)
	if err != nil {
		t.Fatalf("FitMLE(base) error: %v", err)
	}
	dup := DuplicateLargest(set, set.Len()/2)
	after, err := FitMLE(dup)
	if err != nil {
		t.Fatalf("FitMLE(large-doubled) error: %v", err)
	}
	if after.B >= base.B {
		t.Errorf("large doubling gave b=%v, want < base b=%v", after.B, base.B)
	}
}

// TestFitAnalyticAkiRecovery feeds a sample drawn from a known exponential
// tail and expects the MLE to recover the generating b value.
func TestFitAnalyticAkiRecovery(t *testing.T) {
	rng := rand.New(rand.NewSource(5))
	const wantB = 1.2
	amps := expoSample(t, rng, 800, wantB, 40)
	set := defaultSet(t, amps)

	res, err := FitMLE(set)
	if err != nil {
		t.Fatalf("FitMLE error: %v", err)
	}
	if math.Abs(res.B-wantB) > 0.2 {
		t.Errorf("recovered b=%v, want within 0.2 of %v", res.B, wantB)
	}
	if !res.Credible {
		t.Errorf("Credible = false, want true for a large clean sample")
	}
}

// TestFitRejectsNonPositiveB expects validation to reject b <= 0 results.
func TestFitRejectsNonPositiveB(t *testing.T) {
	bad := &Result{B: 0, A: 1, N: 10}
	if err := ValidateResult(bad); err == nil {
		t.Errorf("ValidateResult(b=0) succeeded, want error")
	}
	bad2 := &Result{B: -1.5, A: 1, N: 10}
	if err := ValidateResult(bad2); err == nil {
		t.Errorf("ValidateResult(b<0) succeeded, want error")
	}
}

// TestFitLSQConsistency checks that MLE and least squares agree closely on a
// smooth exponential sample.
func TestFitLSQConsistency(t *testing.T) {
	rng := rand.New(rand.NewSource(31))
	amps := expoSample(t, rng, 600, 1.0, 40)
	set := defaultSet(t, amps)

	mle, err := Fit(set, FitParams{Method: MethodMLE})
	if err != nil {
		t.Fatalf("FitMLE error: %v", err)
	}
	lsq, err := Fit(set, FitParams{Method: MethodLSQ})
	if err != nil {
		t.Fatalf("FitLSQ error: %v", err)
	}
	if math.Abs(lsq.B-mle.B) > 0.2 {
		t.Errorf("methods disagree: mle b=%v lsq b=%v, want within 0.2", mle.B, lsq.B)
	}
}

// TestFitCredibility checks that a small or narrow sample is not marked credible.
func TestFitCredibility(t *testing.T) {
	set := defaultSet(t, []float64{40, 42, 44, 46, 48, 50, 52, 54})
	res, err := FitMLE(set)
	if err != nil {
		t.Fatalf("FitMLE error: %v", err)
	}
	if res.Credible {
		t.Errorf("Credible = true for 8 events, want false (below ConfidenceEvents)")
	}

	wide := defaultSet(t, []float64{
		40, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53,
		54, 55, 56, 57, 58, 59, 60, 61, 62,
	})
	big, err := FitMLE(wide)
	if err != nil {
		t.Fatalf("FitMLE(wide) error: %v", err)
	}
	if !big.Credible {
		t.Errorf("Credible = false for a wide 24-event sample, want true")
	}
}

// TestFitResultLine verifies the fitted line predicts expected frequencies.
func TestFitResultLine(t *testing.T) {
	rng := rand.New(rand.NewSource(41))
	amps := expoSample(t, rng, 200, 1.0, 40)
	set := defaultSet(t, amps)

	res, err := FitMLE(set)
	if err != nil {
		t.Fatalf("FitMLE error: %v", err)
	}
	// At Mc the predicted log-frequency equals log10(N).
	got := res.Line(res.MinMagnitude)
	want := math.Log10(float64(res.N))
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("Line(Mc) = %v, want %v", got, want)
	}
	if res.PredictCount(res.MinMagnitude) != res.N {
		t.Errorf("PredictCount(Mc) = %d, want %d", res.PredictCount(res.MinMagnitude), res.N)
	}
}
