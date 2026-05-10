package sigmoid_btc

import (
	"testing"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/quant"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ── Helpers ────────────────────────────────────────────────────────────────

// makeTestCloses generates n close prices starting at start, incrementing by step.
func makeTestCloses(n int, start, step float64) []float64 {
	closes := make([]float64, n)
	for i := range closes {
		closes[i] = start + float64(i)*step
	}
	return closes
}

// makeTestTimestamps generates n timestamps starting at startMs, spaced by intervalMs.
func makeTestTimestamps(n int, startMs, intervalMs int64) []int64 {
	ts := make([]int64, n)
	for i := range ts {
		ts[i] = startMs + int64(i)*intervalMs
	}
	return ts
}

func makeDefaultInput(closes []float64) quant.StrategyInput {
	price := closes[len(closes)-1]
	return quant.StrategyInput{
		Closes:     closes,
		Timestamps: makeTestTimestamps(len(closes), 1_000_000, 3_600_000),
		Price:      price,
		Portfolio: quant.PortfolioSnapshot{
			USDTBalance:   10_000,
			DeadBTC:       0,
			FloatBTC:      0.1,
			ColdSealedBTC: 0,
		},
		CurrentBarTime: int64(len(closes)) * 3_600_000,
		TickIndex:      len(closes) - 1,
	}
}

// ── Tests ──────────────────────────────────────────────────────────────────

func TestStep_ProducesOutput(t *testing.T) {
	closes := makeTestCloses(250, 20_000, 50)
	input := makeDefaultInput(closes)
	params := DecodeParams(nil) // defaults

	out := Step(input, params)

	assert.NotEmpty(t, out.MarketState.State, "MarketState.State should be set")
	assert.NotNil(t, out.RuntimeState, "RuntimeState should not be nil")
	assert.Contains(t, out.RuntimeState, "total_equity")
	assert.Contains(t, out.RuntimeState, "market_state")
	assert.Contains(t, out.RuntimeState, "ema200")
}

func TestStep_Deterministic(t *testing.T) {
	closes := makeTestCloses(250, 20_000, 50)
	input := makeDefaultInput(closes)
	params := DecodeParams(nil)

	out1 := Step(input, params)
	out2 := Step(input, params)

	assert.Equal(t, out1.MarketState, out2.MarketState, "MarketState must be identical")
	assert.Equal(t, out1.RuntimeState["total_equity"], out2.RuntimeState["total_equity"])
	assert.Equal(t, out1.RuntimeState["micro_signal"], out2.RuntimeState["micro_signal"])

	// Compare macro orders
	if out1.MacroOrder != nil {
		require.NotNil(t, out2.MacroOrder)
		assert.Equal(t, out1.MacroOrder.BuyAmountUSDT, out2.MacroOrder.BuyAmountUSDT)
	} else {
		assert.Nil(t, out2.MacroOrder)
	}

	// Compare micro orders
	if out1.MicroOrder != nil {
		require.NotNil(t, out2.MicroOrder)
		assert.Equal(t, out1.MicroOrder.OrderUSD, out2.MicroOrder.OrderUSD)
	} else {
		assert.Nil(t, out2.MicroOrder)
	}
}

func TestStep_InsufficientData(t *testing.T) {
	closes := makeTestCloses(2, 30_000, 100)
	input := quant.StrategyInput{
		Closes:     closes,
		Timestamps: makeTestTimestamps(2, 1_000_000, 3_600_000),
		Price:      closes[len(closes)-1],
		Portfolio: quant.PortfolioSnapshot{
			USDTBalance: 5_000,
			FloatBTC:    0.05,
		},
		CurrentBarTime: 2 * 3_600_000,
		TickIndex:      1,
	}
	params := DecodeParams(nil)

	out := Step(input, params)

	assert.Nil(t, out.MacroOrder, "MacroOrder must be nil with insufficient data")
	assert.Nil(t, out.MicroOrder, "MicroOrder must be nil with insufficient data")
	assert.Equal(t, "insufficient_data", out.RuntimeState["skip_reason"])
}

func TestStep_MacroOnlyBuys(t *testing.T) {
	closes := makeTestCloses(250, 20_000, 50)
	input := makeDefaultInput(closes)
	params := DecodeParams(nil)

	out := Step(input, params)

	if out.MacroOrder != nil {
		assert.GreaterOrEqual(t, out.MacroOrder.BuyAmountUSDT, 0.0,
			"MacroOrder.BuyAmountUSDT must never be negative")
	}
}

func TestStep_NoPanicOnZeroEquity(t *testing.T) {
	closes := makeTestCloses(250, 20_000, 50)
	input := quant.StrategyInput{
		Closes:     closes,
		Timestamps: makeTestTimestamps(250, 1_000_000, 3_600_000),
		Price:      closes[len(closes)-1],
		Portfolio: quant.PortfolioSnapshot{
			USDTBalance:   0,
			DeadBTC:       0,
			FloatBTC:      0,
			ColdSealedBTC: 0,
		},
		CurrentBarTime: 250 * 3_600_000,
		TickIndex:      249,
	}
	params := DecodeParams(nil)

	// Must not panic.
	require.NotPanics(t, func() {
		out := Step(input, params)
		assert.NotNil(t, out.RuntimeState)
	})
}
