package quant

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// ── Helpers ─────────────────────────────────────────────────────────────────

func generateRisingCloses(n int, start, step float64) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = start + float64(i)*step
	}
	return out
}

func generateFallingCloses(n int, start, step float64) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = start - float64(i)*step
	}
	return out
}

func generateFlatCloses(n int, price float64) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = price
	}
	return out
}

// defaultInput returns a reasonable base input for micro-engine tests.
func defaultInput() MicroDecisionInput {
	return MicroDecisionInput{
		Beta:           2.0,
		Gamma:          0.5,
		WRevert:        0.5,
		WMomentum:      0.3,
		WVol:           0.2,
		EMARevert:      20,
		StdPeriod:      20,
		EMAShort:       12,
		EMALong:        26,
		SigmaFloor:     1.0,
		BetaMultiplier: 1.0,
		CurrentWeight:  0.5,
		TotalEquity:    10000.0,
		MinOrderUSDT:   MicroMinOrderUSDT,
	}
}

// ── Tests ───────────────────────────────────────────────────────────────────

func TestMicroDecision_PositiveSignal_LowTarget(t *testing.T) {
	// Rising closes → price above EMA → positive signal → exponent > 0 → target < 0.5
	closes := generateRisingCloses(200, 100, 0.5)
	inp := defaultInput()
	inp.Closes = closes
	inp.Price = closes[len(closes)-1]

	out := ComputeMicroDecision(inp)

	assert.Greater(t, out.Signal, 0.0, "rising closes should produce positive signal")
	assert.Less(t, out.TargetWeight, 0.5, "positive signal pushes target below 0.5 via sigmoid")
}

func TestMicroDecision_NegativeSignal_HighTarget(t *testing.T) {
	// Falling closes → price below EMA → negative signal → exponent < 0 → target > 0.5
	closes := generateFallingCloses(200, 200, 0.5)
	inp := defaultInput()
	inp.Closes = closes
	inp.Price = closes[len(closes)-1]

	out := ComputeMicroDecision(inp)

	assert.Less(t, out.Signal, 0.0, "falling closes should produce negative signal")
	assert.Greater(t, out.TargetWeight, 0.5, "negative signal pushes target above 0.5 via sigmoid")
}

func TestMicroDecision_Deterministic(t *testing.T) {
	closes := generateRisingCloses(200, 100, 0.5)
	inp := defaultInput()
	inp.Closes = closes
	inp.Price = closes[len(closes)-1]

	out1 := ComputeMicroDecision(inp)
	out2 := ComputeMicroDecision(inp)

	assert.Equal(t, out1, out2, "same input must produce identical output")
}

func TestMicroDecision_QuietZeroesDust(t *testing.T) {
	// Flat closes with tiny equity → theoretical < MinOrderUSDT.
	// IsQuiet = true → dust is suppressed to 0.
	closes := generateFlatCloses(200, 100)
	inp := defaultInput()
	inp.Closes = closes
	inp.Price = 100.01 // tiny deviation from flat
	inp.TotalEquity = 50.0
	inp.IsQuiet = true

	out := ComputeMicroDecision(inp)

	assert.Equal(t, 0.0, out.OrderUSD, "quiet mode should zero out dust orders")
}

func TestMicroDecision_InsufficientData(t *testing.T) {
	closes := []float64{100, 101}
	inp := defaultInput()
	inp.Closes = closes
	inp.Price = 101

	out := ComputeMicroDecision(inp)

	assert.Equal(t, 0.0, out.OrderUSD, "insufficient data should return zero order")
	assert.Equal(t, 0.0, out.Signal, "insufficient data should return zero signal")
	assert.Equal(t, 0.0, out.TargetWeight, "insufficient data should return zero target")
}
