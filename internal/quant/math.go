package quant

import "math"

// EMA computes exponential moving average with SMA seed.
// Returns 0 if len(data) < period.
func EMA(data []float64, period int) float64 {
	if len(data) < period {
		return 0
	}
	k := 2.0 / float64(period+1)
	// SMA seed over first `period` elements
	sum := 0.0
	for i := 0; i < period; i++ {
		sum += data[i]
	}
	ema := sum / float64(period)
	// Exponential smoothing for remaining elements
	for i := period; i < len(data); i++ {
		ema = data[i]*k + ema*(1-k)
	}
	return ema
}

// StdDev computes sample standard deviation of the last `period` elements.
// Returns 0 if fewer than 2 points available.
func StdDev(data []float64, period int) float64 {
	n := period
	if n > len(data) {
		n = len(data)
	}
	if n < 2 {
		return 0
	}
	slice := data[len(data)-n:]
	mean := 0.0
	for _, v := range slice {
		mean += v
	}
	mean /= float64(n)
	variance := 0.0
	for _, v := range slice {
		diff := v - mean
		variance += diff * diff
	}
	variance /= float64(n - 1)
	return math.Sqrt(variance)
}

// MAVAbsChange computes mean absolute change over last L bars.
// Needs at least 2 data points and L >= 2.
func MAVAbsChange(closes []float64, L int) float64 {
	if len(closes) < 2 || L < 2 {
		return 0
	}
	n := L
	if n > len(closes) {
		n = len(closes)
	}
	slice := closes[len(closes)-n:]
	sum := 0.0
	for i := 1; i < len(slice); i++ {
		sum += math.Abs(slice[i] - slice[i-1])
	}
	return sum / float64(len(slice)-1)
}

// ClipFloat64 clamps val to [lo, hi].
func ClipFloat64(val, lo, hi float64) float64 {
	if val < lo {
		return lo
	}
	if val > hi {
		return hi
	}
	return val
}

// RoundToUSDT rounds to 2 decimal places.
func RoundToUSDT(val float64) float64 {
	return math.Round(val*100) / 100
}
