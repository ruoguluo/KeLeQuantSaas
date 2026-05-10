package quant

import (
	"math"
	"testing"
	"time"
)

// helper: generate n daily bars with linearly interpolated close prices.
func makeDailyBars(n int, startPrice, endPrice float64, startTime time.Time) []Bar {
	bars := make([]Bar, n)
	for i := 0; i < n; i++ {
		frac := float64(i) / float64(n-1)
		price := startPrice + (endPrice-startPrice)*frac
		t := startTime.AddDate(0, 0, i)
		bars[i] = Bar{
			OpenTime: t.UnixMilli(),
			Open:     price,
			High:     price * 1.01,
			Low:      price * 0.99,
			Close:    price,
			Volume:   100,
		}
	}
	return bars
}

func TestSimulateGhostDCA_BasicRun(t *testing.T) {
	start := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	bars := makeDailyBars(365, 30000, 60000, start)

	cfg := GhostDCAConfig{
		InitialCapital: 10000,
		MonthlyInject:  1000,
	}
	res := SimulateGhostDCA(bars, cfg)

	if res.FinalEquity <= 0 {
		t.Errorf("expected positive FinalEquity, got %f", res.FinalEquity)
	}
	if res.MaxDrawdown < 0 || res.MaxDrawdown > 1 {
		t.Errorf("expected MaxDrawdown in [0,1], got %f", res.MaxDrawdown)
	}
	if res.ROI <= 0 {
		t.Errorf("expected positive ROI, got %f", res.ROI)
	}
	if res.TotalInjected <= cfg.InitialCapital {
		t.Errorf("expected TotalInjected > InitialCapital, got %f", res.TotalInjected)
	}
	t.Logf("BasicRun: FinalEquity=%.2f TotalInjected=%.2f MaxDD=%.4f ROI=%.4f",
		res.FinalEquity, res.TotalInjected, res.MaxDrawdown, res.ROI)
}

func TestSimulateGhostDCA_EmptyBars(t *testing.T) {
	res := SimulateGhostDCA(nil, GhostDCAConfig{InitialCapital: 10000, MonthlyInject: 1000})

	if res.FinalEquity != 0 || res.TotalInjected != 0 || res.MaxDrawdown != 0 || res.ROI != 0 {
		t.Errorf("expected zero result for empty bars, got %+v", res)
	}
}

func TestMaxDrawdown_NoDrawdown(t *testing.T) {
	nav := []float64{100, 110, 120, 130, 140}
	dd := MaxDrawdownFromNAV(nav)
	if dd != 0 {
		t.Errorf("expected 0 drawdown for monotonically increasing NAV, got %f", dd)
	}
}

func TestMaxDrawdown_50PercentDrop(t *testing.T) {
	nav := []float64{100, 120, 60, 80}
	dd := MaxDrawdownFromNAV(nav)
	// Peak=120, trough=60 => 50% drawdown.
	if math.Abs(dd-0.5) > 1e-9 {
		t.Errorf("expected 0.5 drawdown, got %f", dd)
	}
}

func TestModifiedDietz_NoInjections(t *testing.T) {
	// Start 1000, end 1500 => 50% return with no cash flows.
	roi := ModifiedDietzROI(1000, 1500, nil, 365)
	if math.Abs(roi-0.5) > 1e-9 {
		t.Errorf("expected ROI=0.5, got %f", roi)
	}
}

func TestModifiedDietz_WithInjections(t *testing.T) {
	// Start 1000, inject 500 at mid-year (day 182 of 365).
	// End value = 2000.
	// Gain = 2000 - 1000 - 500 = 500
	// Weight = (365-182)/365 = 183/365 ≈ 0.50137
	// Denominator = 1000 + 500*0.50137 ≈ 1250.685
	// ROI ≈ 500 / 1250.685 ≈ 0.39978
	flows := []CashFlow{{Amount: 500, DayIndex: 182}}
	roi := ModifiedDietzROI(1000, 2000, flows, 365)
	if math.Abs(roi-0.40) > 0.01 {
		t.Errorf("expected ROI≈0.40, got %f", roi)
	}
	t.Logf("ModifiedDietz_WithInjections: ROI=%.6f", roi)
}

func TestSimulateGhostDCA_Deterministic(t *testing.T) {
	start := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	bars := makeDailyBars(365, 30000, 60000, start)
	cfg := GhostDCAConfig{InitialCapital: 10000, MonthlyInject: 1000}

	r1 := SimulateGhostDCA(bars, cfg)
	r2 := SimulateGhostDCA(bars, cfg)

	if r1 != r2 {
		t.Errorf("expected deterministic results:\n  run1=%+v\n  run2=%+v", r1, r2)
	}
}
