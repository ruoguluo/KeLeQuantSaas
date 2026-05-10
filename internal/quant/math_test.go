package quant

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEMA_Basic(t *testing.T) {
	// SMA seed = (1+2+3)/3 = 2.0, k = 2/(3+1) = 0.5
	// step 4: 4*0.5 + 2.0*0.5 = 3.0
	// step 5: 5*0.5 + 3.0*0.5 = 4.0
	result := EMA([]float64{1, 2, 3, 4, 5}, 3)
	assert.Equal(t, 4.0, result)
}

func TestEMA_InsufficientData(t *testing.T) {
	result := EMA([]float64{1, 2}, 3)
	assert.Equal(t, 0.0, result)
}

func TestEMA_ExactPeriod(t *testing.T) {
	// Exactly period elements => just SMA
	result := EMA([]float64{2, 4, 6}, 3)
	assert.Equal(t, 4.0, result)
}

func TestEMA_Deterministic(t *testing.T) {
	data := []float64{1, 2, 3, 4, 5}
	r1 := EMA(data, 3)
	r2 := EMA(data, 3)
	assert.Equal(t, r1, r2)
}

func TestStdDev_Basic(t *testing.T) {
	data := []float64{2, 4, 4, 4, 5, 5, 7, 9}
	result := StdDev(data, 8)
	assert.InDelta(t, 2.138, result, 0.001)
}

func TestStdDev_UsesLastPeriodElements(t *testing.T) {
	// Prefix should be ignored
	data := []float64{100, 200, 300, 2, 4, 4, 4, 5, 5, 7, 9}
	result := StdDev(data, 8)
	assert.InDelta(t, 2.138, result, 0.001)
}

func TestStdDev_InsufficientData(t *testing.T) {
	result := StdDev([]float64{5}, 3)
	assert.Equal(t, 0.0, result)
}

func TestStdDev_Deterministic(t *testing.T) {
	data := []float64{2, 4, 4, 4, 5, 5, 7, 9}
	r1 := StdDev(data, 8)
	r2 := StdDev(data, 8)
	assert.Equal(t, r1, r2)
}

func TestMAVAbsChange_Basic(t *testing.T) {
	// |102-100| + |99-102| + |103-99| + |101-103| = 2+3+4+2 = 11
	// 11 / 4 = 2.75
	closes := []float64{100, 102, 99, 103, 101}
	result := MAVAbsChange(closes, 5)
	assert.Equal(t, 2.75, result)
}

func TestMAVAbsChange_InsufficientData(t *testing.T) {
	result := MAVAbsChange([]float64{100}, 5)
	assert.Equal(t, 0.0, result)
}

func TestMAVAbsChange_Deterministic(t *testing.T) {
	data := []float64{100, 102, 99, 103, 101}
	r1 := MAVAbsChange(data, 5)
	r2 := MAVAbsChange(data, 5)
	assert.Equal(t, r1, r2)
}

func TestClipFloat64(t *testing.T) {
	assert.Equal(t, 0.5, ClipFloat64(0.5, 0, 1))
	assert.Equal(t, 0.0, ClipFloat64(-1, 0, 1))
	assert.Equal(t, 1.0, ClipFloat64(2, 0, 1))
}

func TestRoundToUSDT(t *testing.T) {
	assert.Equal(t, 10.12, RoundToUSDT(10.1234))
	assert.Equal(t, 10.13, RoundToUSDT(10.125))
}

func TestRoundToUSDT_Deterministic(t *testing.T) {
	r1 := RoundToUSDT(10.1234)
	r2 := RoundToUSDT(10.1234)
	assert.Equal(t, r1, r2)
}

func TestAllFunctions_NaN_Safety(t *testing.T) {
	// Ensure functions don't panic on edge cases
	assert.NotPanics(t, func() { EMA(nil, 3) })
	assert.NotPanics(t, func() { StdDev(nil, 3) })
	assert.NotPanics(t, func() { MAVAbsChange(nil, 3) })
	assert.False(t, math.IsNaN(EMA(nil, 3)))
	assert.False(t, math.IsNaN(StdDev(nil, 3)))
	assert.False(t, math.IsNaN(MAVAbsChange(nil, 3)))
}
