package quant

import (
	"testing"
	"time"
)

var testLots = []SpotLotInfo{
	{ID: 1, LotType: "DEAD_STACK", Amount: 0.5, CostPrice: 30000, CreatedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), IsColdSealed: false},
	{ID: 2, LotType: "DEAD_STACK", Amount: 0.3, CostPrice: 40000, CreatedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), IsColdSealed: false},
	{ID: 3, LotType: "DEAD_STACK", Amount: 0.2, CostPrice: 35000, CreatedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), IsColdSealed: true},
	{ID: 4, LotType: "FLOATING", Amount: 0.5, CostPrice: 50000, CreatedAt: time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC), IsColdSealed: false},
}

func TestTotalDeadBTC(t *testing.T) {
	got := TotalDeadBTC(testLots)
	want := 0.8 // lots 1 (0.5) + 2 (0.3); lot 3 is cold-sealed, lot 4 is FLOATING
	if !floatEq(got, want) {
		t.Errorf("TotalDeadBTC = %v, want %v", got, want)
	}
}

func TestTotalFloatBTC(t *testing.T) {
	got := TotalFloatBTC(testLots)
	want := 0.5 // lot 4
	if !floatEq(got, want) {
		t.Errorf("TotalFloatBTC = %v, want %v", got, want)
	}
}

func TestSoftRelease(t *testing.T) {
	// Lot 1: old (>6 months), profitable at 60k (cost 30k * 1.5 = 45k < 60k) => eligible
	// Lot 2: old (>6 months), NOT profitable at 60k (cost 40k * 1.5 = 60k, need > 60k) => NOT eligible
	// Lot 3: cold-sealed => never eligible
	softLots := []SpotLotInfo{
		{ID: 10, LotType: "DEAD_STACK", Amount: 1.0, CostPrice: 30000, CreatedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), IsColdSealed: false},
		{ID: 11, LotType: "DEAD_STACK", Amount: 0.5, CostPrice: 40000, CreatedAt: time.Date(2025, 5, 1, 0, 0, 0, 0, time.UTC), IsColdSealed: false}, // young
		{ID: 12, LotType: "DEAD_STACK", Amount: 0.3, CostPrice: 35000, CreatedAt: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), IsColdSealed: true},
	}

	params := SoftReleaseParams{
		CurrentPrice:            60000,
		ReleaseAgeMonths:        6,
		ReleaseProfitMultiplier: 1.5,
		ReleaseMaxPct:           1.0,  // up to 100% of eligible
		MicroShortfall:          0.25, // but capped at 0.25 BTC
		Now:                     time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC),
	}

	ri := ComputeSoftRelease(softLots, params)

	if ri.IsHard {
		t.Fatal("expected IsHard=false for soft release")
	}
	if !floatEq(ri.Amount, 0.25) {
		t.Errorf("SoftRelease Amount = %v, want 0.25", ri.Amount)
	}
	if len(ri.LotIDs) != 1 || ri.LotIDs[0] != 10 {
		t.Errorf("SoftRelease LotIDs = %v, want [10]", ri.LotIDs)
	}
}

func TestColdSealedNeverReleased(t *testing.T) {
	coldOnly := []SpotLotInfo{
		{ID: 99, LotType: "DEAD_STACK", Amount: 1.0, CostPrice: 10000, CreatedAt: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC), IsColdSealed: true},
	}

	// Soft release
	params := SoftReleaseParams{
		CurrentPrice:            100000,
		ReleaseAgeMonths:        1,
		ReleaseProfitMultiplier: 1.0,
		ReleaseMaxPct:           1.0,
		MicroShortfall:          10.0,
		Now:                     time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC),
	}
	ri := ComputeSoftRelease(coldOnly, params)
	if ri.Amount != 0 {
		t.Errorf("ColdSealed soft release Amount = %v, want 0", ri.Amount)
	}

	// Hard release
	ri = ComputeHardRelease(coldOnly, 1.0)
	if ri.Amount != 0 {
		t.Errorf("ColdSealed hard release Amount = %v, want 0", ri.Amount)
	}
}

func TestHardRelease(t *testing.T) {
	hardLots := []SpotLotInfo{
		{ID: 20, LotType: "DEAD_STACK", Amount: 0.3, CostPrice: 50000, CreatedAt: time.Date(2025, 5, 1, 0, 0, 0, 0, time.UTC), IsColdSealed: false},
		{ID: 21, LotType: "DEAD_STACK", Amount: 0.5, CostPrice: 60000, CreatedAt: time.Date(2025, 5, 1, 0, 0, 0, 0, time.UTC), IsColdSealed: false},
		{ID: 22, LotType: "DEAD_STACK", Amount: 0.2, CostPrice: 70000, CreatedAt: time.Date(2025, 5, 1, 0, 0, 0, 0, time.UTC), IsColdSealed: true},
	}

	ri := ComputeHardRelease(hardLots, 0.4)

	if !ri.IsHard {
		t.Fatal("expected IsHard=true for hard release")
	}
	if !floatEq(ri.Amount, 0.4) {
		t.Errorf("HardRelease Amount = %v, want 0.4", ri.Amount)
	}
	// Should take all of lot 20 (0.3) + 0.1 from lot 21
	if len(ri.LotIDs) != 2 {
		t.Errorf("HardRelease LotIDs = %v, want 2 lots", ri.LotIDs)
	}
}

func floatEq(a, b float64) bool {
	const eps = 1e-9
	d := a - b
	if d < 0 {
		d = -d
	}
	return d < eps
}
