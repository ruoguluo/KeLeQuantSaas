package quant

func ExtractCloses(bars []Bar) []float64 {
	closes := make([]float64, len(bars))
	for i, b := range bars {
		closes[i] = b.Close
	}
	return closes
}

func ExtractTimestamps(bars []Bar) []int64 {
	ts := make([]int64, len(bars))
	for i, b := range bars {
		ts[i] = b.OpenTime
	}
	return ts
}
