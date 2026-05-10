package backtest

import (
	"math"
	"testing"
	"time"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/quant"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// makeSyntheticBars generates n bars with a gentle uptrend + oscillation.
// Bars are spaced 1 hour apart starting from 2020-01-01 00:00 UTC.
func makeSyntheticBars(n int, startPrice float64) []quant.Bar {
	bars := make([]quant.Bar, n)
	start := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < n; i++ {
		t := start.Add(time.Duration(i) * time.Hour)
		// Gentle uptrend: +0.5 per bar with a sine oscillation of ±200
		price := startPrice + float64(i)*0.5 + 200.0*math.Sin(float64(i)*0.05)
		open := price - 10
		high := price + 50
		low := price - 50
		close := price
		bars[i] = quant.Bar{
			OpenTime: t.UnixMilli(),
			Open:     open,
			High:     high,
			Low:      low,
			Close:    close,
			Volume:   100.0 + float64(i%50),
		}
	}
	return bars
}

func defaultTestConfig() BacktestConfig {
	return BacktestConfig{
		Chromosome:     quant.DefaultSeedChromosome,
		Spawn:          quant.DefaultSpawnPoint,
		InitialUSDT:    10_000,
		MonthlyInject:  500,
		FeeRate:        0.001,
		EvalStartIndex: 0,
	}
}

func TestRunBacktest_ProducesResult(t *testing.T) {
	bars := makeSyntheticBars(2000, 30_000)
	cfg := defaultTestConfig()

	result, err := RunBacktest(bars, cfg)
	require.NoError(t, err)

	assert.Greater(t, result.FinalEquity, 0.0, "FinalEquity should be positive")
	assert.Greater(t, result.TotalTicks, 0, "TotalTicks should be > 0")
	assert.GreaterOrEqual(t, result.MaxDrawdown, 0.0, "MaxDrawdown should be >= 0")
	assert.LessOrEqual(t, result.MaxDrawdown, 1.0, "MaxDrawdown should be <= 1")
	assert.NotEmpty(t, result.NAVCurve, "NAVCurve should not be empty")

	t.Logf("FinalEquity=%.2f  TotalTicks=%d  MaxDrawdown=%.4f  ROI=%.4f",
		result.FinalEquity, result.TotalTicks, result.MaxDrawdown, result.ROI)
}

func TestRunBacktest_Deterministic(t *testing.T) {
	bars := makeSyntheticBars(1000, 30_000)
	cfg := defaultTestConfig()

	r1, err1 := RunBacktest(bars, cfg)
	require.NoError(t, err1)

	r2, err2 := RunBacktest(bars, cfg)
	require.NoError(t, err2)

	assert.Equal(t, r1.FinalEquity, r2.FinalEquity, "FinalEquity must be identical")
	assert.Equal(t, r1.TotalTicks, r2.TotalTicks, "TotalTicks must be identical")
	assert.Equal(t, r1.MaxDrawdown, r2.MaxDrawdown, "MaxDrawdown must be identical")
	assert.Equal(t, r1.ROI, r2.ROI, "ROI must be identical")
	require.Equal(t, len(r1.NAVCurve), len(r2.NAVCurve), "NAVCurve length must match")
	for i := range r1.NAVCurve {
		assert.Equal(t, r1.NAVCurve[i], r2.NAVCurve[i], "NAVCurve[%d] must match", i)
	}
}

func TestRunBacktest_InsufficientBars(t *testing.T) {
	bars := makeSyntheticBars(10, 30_000)
	cfg := defaultTestConfig()

	result, err := RunBacktest(bars, cfg)
	require.NoError(t, err)

	assert.Equal(t, 0, result.TotalTicks, "TotalTicks should be 0 for insufficient bars")
	assert.Equal(t, 0.0, result.FinalEquity, "FinalEquity should be 0")
	assert.Empty(t, result.NAVCurve, "NAVCurve should be empty")
}
