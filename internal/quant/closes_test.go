package quant

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExtractCloses(t *testing.T) {
	bars := []Bar{
		{OpenTime: 1000, Open: 100, High: 110, Low: 90, Close: 105, Volume: 10},
		{OpenTime: 2000, Open: 105, High: 115, Low: 95, Close: 110, Volume: 20},
		{OpenTime: 3000, Open: 110, High: 120, Low: 100, Close: 115, Volume: 15},
	}
	closes := ExtractCloses(bars)
	assert.Equal(t, []float64{105, 110, 115}, closes)
}

func TestExtractTimestamps(t *testing.T) {
	bars := []Bar{{OpenTime: 1000, Close: 105}, {OpenTime: 2000, Close: 110}}
	ts := ExtractTimestamps(bars)
	assert.Equal(t, []int64{1000, 2000}, ts)
}

func TestExtractCloses_Empty(t *testing.T) {
	closes := ExtractCloses(nil)
	assert.Empty(t, closes)
}
