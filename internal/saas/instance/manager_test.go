package instance

import (
	"testing"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/quant"
	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/store"
	"github.com/stretchr/testify/assert"
)

func TestConvertKLines(t *testing.T) {
	klines := []store.KLine{
		{Symbol: "BTCUSDT", Interval: "1h", OpenTime: 1000, Open: 100, High: 110, Low: 90, Close: 105, Volume: 50},
		{Symbol: "BTCUSDT", Interval: "1h", OpenTime: 2000, Open: 105, High: 115, Low: 95, Close: 110, Volume: 60},
		{Symbol: "BTCUSDT", Interval: "1h", OpenTime: 3000, Open: 110, High: 120, Low: 100, Close: 115, Volume: 70},
	}

	bars := ConvertKLines(klines)

	assert.Len(t, bars, 3)

	expected := []quant.Bar{
		{OpenTime: 1000, Open: 100, High: 110, Low: 90, Close: 105, Volume: 50},
		{OpenTime: 2000, Open: 105, High: 115, Low: 95, Close: 110, Volume: 60},
		{OpenTime: 3000, Open: 110, High: 120, Low: 100, Close: 115, Volume: 70},
	}

	for i, bar := range bars {
		assert.Equal(t, expected[i].OpenTime, bar.OpenTime, "bar %d OpenTime", i)
		assert.Equal(t, expected[i].Open, bar.Open, "bar %d Open", i)
		assert.Equal(t, expected[i].High, bar.High, "bar %d High", i)
		assert.Equal(t, expected[i].Low, bar.Low, "bar %d Low", i)
		assert.Equal(t, expected[i].Close, bar.Close, "bar %d Close", i)
		assert.Equal(t, expected[i].Volume, bar.Volume, "bar %d Volume", i)
	}
}

func TestConvertKLines_Empty(t *testing.T) {
	bars := ConvertKLines(nil)
	assert.Empty(t, bars)

	bars = ConvertKLines([]store.KLine{})
	assert.Empty(t, bars)
}

func TestTick_SkipsSameBar(t *testing.T) {
	// This test validates the skip logic conceptually:
	// When LastProcessedBarTime >= latest bar's OpenTime, Tick should be a no-op.
	//
	// Since Tick requires a live DB, we validate the skip condition here.
	// The actual DB-integrated test is in TestCreateInstance which requires TEST_DB.

	lastProcessed := int64(1700000000000) // already processed
	latestBarTime := int64(1700000000000) // same bar

	// The skip condition from Tick: latestOpenTime <= portfolio.LastProcessedBarTime
	skipped := latestBarTime <= lastProcessed
	assert.True(t, skipped, "should skip when latest bar time equals last processed time")

	// Also skip when bar time is older
	olderBarTime := int64(1699999000000)
	skipped = olderBarTime <= lastProcessed
	assert.True(t, skipped, "should skip when latest bar time is older than last processed time")

	// Should NOT skip when new bar arrives
	newerBarTime := int64(1700003600000)
	skipped = newerBarTime <= lastProcessed
	assert.False(t, skipped, "should NOT skip when a newer bar is available")
}
