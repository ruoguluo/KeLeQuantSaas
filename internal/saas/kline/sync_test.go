package kline

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseBinanceKlines(t *testing.T) {
	// Binance returns klines as arrays of arrays
	raw := `[
		[1609459200000,"29000.0","29500.0","28800.0","29300.0","100.5",1609462799999,"2935000.0",500,"50.0","1467500.0","0"],
		[1609462800000,"29300.0","29800.0","29100.0","29700.0","120.3",1609466399999,"3573000.0",600,"60.0","1782000.0","0"]
	]`

	var data [][]interface{}
	err := json.Unmarshal([]byte(raw), &data)
	require.NoError(t, err)

	klines := parseBinanceKlines(data, "BTCUSDT", "1h")
	require.Len(t, klines, 2)

	assert.Equal(t, int64(1609459200000), klines[0].OpenTime)
	assert.Equal(t, "BTCUSDT", klines[0].Symbol)
	assert.Equal(t, "1h", klines[0].Interval)
	assert.InDelta(t, 29000.0, klines[0].Open, 0.01)
	assert.InDelta(t, 29500.0, klines[0].High, 0.01)
	assert.InDelta(t, 28800.0, klines[0].Low, 0.01)
	assert.InDelta(t, 29300.0, klines[0].Close, 0.01)
	assert.InDelta(t, 100.5, klines[0].Volume, 0.01)
}

func TestFetchKlines_FromMockServer(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/v3/klines", r.URL.Path)
		assert.Equal(t, "BTCUSDT", r.URL.Query().Get("symbol"))
		assert.Equal(t, "1h", r.URL.Query().Get("interval"))

		resp := `[
			[1609459200000,"29000.0","29500.0","28800.0","29300.0","100.5",1609462799999,"2935000.0",500,"50.0","1467500.0","0"]
		]`
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(resp))
	})

	server := httptest.NewServer(handler)
	defer server.Close()

	fetcher := NewBinanceFetcher(server.URL)
	klines, err := fetcher.FetchKlines(context.Background(), "BTCUSDT", "1h", 0, 1000)
	require.NoError(t, err)
	require.Len(t, klines, 1)

	assert.Equal(t, int64(1609459200000), klines[0].OpenTime)
	assert.InDelta(t, 29300.0, klines[0].Close, 0.01)
}
