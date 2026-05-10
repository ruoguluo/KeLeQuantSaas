package quant

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestComputeMarketState_Bull(t *testing.T) {
	// 250 steadily rising closes: strong uptrend.
	closes := make([]float64, 250)
	for i := range closes {
		closes[i] = 30000 + float64(i)*100
	}
	out := ComputeMarketState(closes)
	assert.Equal(t, "Bull", out.State)
	assert.False(t, out.IsQuiet)
}

func TestComputeMarketState_Bear(t *testing.T) {
	// 250 bars with accelerating decline and growing volatility (vol expansion).
	closes := make([]float64, 250)
	for i := range closes {
		closes[i] = 70000 * math.Exp(-0.005*float64(i))
		// Add asymmetric noise that grows with time to create vol expansion.
		if i > 0 {
			noise := float64(i%3-1) * float64(i) * 0.5
			closes[i] += noise
		}
	}
	out := ComputeMarketState(closes)
	assert.Contains(t, []string{"Bear", "Panic"}, out.State)
}

func TestComputeMarketState_Quiet(t *testing.T) {
	// 250 essentially flat closes: near-zero volatility and near-zero ROC.
	closes := make([]float64, 250)
	for i := range closes {
		closes[i] = 50000.0
	}
	out := ComputeMarketState(closes)
	assert.Equal(t, "Quiet", out.State)
	assert.True(t, out.IsQuiet)
}

func TestComputeMarketState_InsufficientData(t *testing.T) {
	closes := []float64{100, 200}
	out := ComputeMarketState(closes)
	assert.Equal(t, "Neutral", out.State)
	assert.Equal(t, 1.0, out.TimeDilationMultiplier)
	assert.Equal(t, 1.0, out.BetaMultiplier)
	assert.False(t, out.IsQuiet)
}

func TestComputeMarketState_Deterministic(t *testing.T) {
	closes := make([]float64, 250)
	for i := range closes {
		closes[i] = 40000 + float64(i)*50
	}
	r1 := ComputeMarketState(closes)
	r2 := ComputeMarketState(closes)
	assert.Equal(t, r1, r2)
}
