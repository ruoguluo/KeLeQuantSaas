package quant

import (
	"math"
	"testing"
	"time"
)

// makeCrucibleBars creates n daily bars starting from the given date.
func makeCrucibleBars(n int, startYear, startMonth, startDay int) []Bar {
	start := time.Date(startYear, time.Month(startMonth), startDay, 0, 0, 0, 0, time.UTC)
	bars := make([]Bar, n)
	for i := range bars {
		t := start.Add(time.Duration(i) * 24 * time.Hour)
		bars[i] = Bar{
			OpenTime: t.UnixMilli(),
			Open:     100.0,
			High:     105.0,
			Low:      95.0,
			Close:    102.0,
			Volume:   1000.0,
		}
	}
	return bars
}

func TestBuildCrucibleWindows_FullData(t *testing.T) {
	// 12 years of daily bars -> enough for all 4 windows.
	bars := makeCrucibleBars(4380, 2014, 1, 1)
	warmupDays := 30

	windows := BuildCrucibleWindows(bars, warmupDays)

	if len(windows) != 4 {
		t.Fatalf("expected 4 windows, got %d", len(windows))
	}

	// Verify order: short-to-long.
	expectedLabels := []string{"6m", "2y", "5y", "full"}
	for i, w := range windows {
		if w.Label != expectedLabels[i] {
			t.Errorf("window[%d]: expected label %q, got %q", i, expectedLabels[i], w.Label)
		}
	}

	// Verify original weights (before redistribution they'd be 0.10, 0.20, 0.30, 0.40
	// which already sum to 1.0, so redistribution is a no-op).
	expectedWeights := []float64{0.10, 0.20, 0.30, 0.40}
	for i, w := range windows {
		if math.Abs(w.Weight-expectedWeights[i]) > 1e-9 {
			t.Errorf("window[%d] %q: expected weight %.2f, got %.6f", i, w.Label, expectedWeights[i], w.Weight)
		}
	}

	// Verify each window has bars.
	for i, w := range windows {
		if len(w.Bars) == 0 {
			t.Errorf("window[%d] %q: has 0 bars", i, w.Label)
		}
	}

	// Verify no future data leak: eval bars start after warmup period.
	for i, w := range windows {
		if w.Label == "full" {
			// Full window has EvalStartIdx == 0 by design.
			continue
		}
		if w.EvalStartIdx <= 0 {
			t.Errorf("window[%d] %q: EvalStartIdx should be > 0 (warmup), got %d", i, w.Label, w.EvalStartIdx)
		}
		if w.EvalStartIdx >= len(w.Bars) {
			t.Errorf("window[%d] %q: EvalStartIdx %d >= len(Bars) %d", i, w.Label, w.EvalStartIdx, len(w.Bars))
		}
		// Warmup bars should precede eval bars in time.
		if w.EvalStartIdx > 0 {
			warmupLast := w.Bars[w.EvalStartIdx-1].OpenTime
			evalFirst := w.Bars[w.EvalStartIdx].OpenTime
			if evalFirst <= warmupLast {
				t.Errorf("window[%d] %q: eval bar time %d <= warmup bar time %d (data leak)", i, w.Label, evalFirst, warmupLast)
			}
		}
	}
}

func TestBuildCrucibleWindows_InsufficientData(t *testing.T) {
	// Only 30 days of data -- should still return at least "full".
	bars := makeCrucibleBars(30, 2024, 1, 1)
	warmupDays := 30

	windows := BuildCrucibleWindows(bars, warmupDays)

	if len(windows) == 0 {
		t.Fatal("expected at least 1 window (full), got 0")
	}

	hasFullWindow := false
	for _, w := range windows {
		if w.Label == "full" {
			hasFullWindow = true
			break
		}
	}
	if !hasFullWindow {
		t.Error("expected a 'full' window to always be present")
	}
}

func TestBuildCrucibleWindows_WeightsSumToOne(t *testing.T) {
	bars := makeCrucibleBars(5000, 2010, 1, 1)
	warmupDays := 60

	windows := BuildCrucibleWindows(bars, warmupDays)

	if len(windows) == 0 {
		t.Fatal("expected at least 1 window")
	}

	var totalWeight float64
	for _, w := range windows {
		totalWeight += w.Weight
	}

	if math.Abs(totalWeight-1.0) > 1e-9 {
		t.Errorf("expected total weight ~1.0, got %f", totalWeight)
	}
}
