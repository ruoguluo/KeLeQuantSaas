package quant

import "math"

// Market state detection constants.
const (
	msEMA120Period = 120
	msEMA200Period = 200
	msVol30Period  = 30
	msVol90Period  = 90
	msROC30Period  = 30
	msMinDataLen   = 201
)

// ComputeMarketState detects the current market regime using a multi-factor
// composite score from trend, volatility and momentum, each scored [-1, +1],
// averaged equally, then mapped to one of 5 states.
func ComputeMarketState(closes []float64) MarketStateOutput {
	neutral := MarketStateOutput{
		State:                  "Neutral",
		TimeDilationMultiplier: 1.0,
		BetaMultiplier:         1.0,
		IsQuiet:                false,
	}

	if len(closes) < msMinDataLen {
		return neutral
	}

	price := closes[len(closes)-1]

	// --- EMA values ---
	ema120 := EMA(closes, msEMA120Period)
	ema200 := EMA(closes, msEMA200Period)

	// --- Trend score [-1, +1] ---
	// Average of 3 binary signals.
	trendScore := 0.0
	if price > ema120 {
		trendScore += 1.0
	} else {
		trendScore -= 1.0
	}
	if price > ema200 {
		trendScore += 1.0
	} else {
		trendScore -= 1.0
	}
	if ema120 > ema200 {
		trendScore += 1.0
	} else {
		trendScore -= 1.0
	}
	trendScore /= 3.0

	// --- Volatility score [-1, +1] ---
	// Log-return standard deviation over 30d and 90d windows.
	vol30 := logReturnStdDev(closes, msVol30Period)
	vol90 := logReturnStdDev(closes, msVol90Period)

	// When both vol measures are near zero the market is essentially flat;
	// treat the ratio as 0 (maximally calm) rather than the default 1.0.
	const volEps = 1e-12
	volRatio := 0.0
	if vol90 > volEps {
		volRatio = vol30 / vol90
	} else if vol30 > volEps {
		// vol90 ≈ 0 but vol30 is non-zero — unusual, treat as volatile.
		volRatio = 2.0
	}
	// Map ratio: 0.5 -> +1 (calm), 2.0 -> -1 (volatile), linear interpolation.
	// f(0.5)=+1, f(2.0)=-1  =>  f(x) = 1 - 2*(x-0.5)/(2.0-0.5) = 1 - (2/1.5)*(x-0.5)
	volScore := 1.0 - (2.0/1.5)*(volRatio-0.5)
	volScore = ClipFloat64(volScore, -1, 1)

	// --- Momentum score [-1, +1] ---
	price30Ago := closes[len(closes)-1-msROC30Period]
	roc := (price - price30Ago) / price30Ago
	momScore := ClipFloat64(roc/0.20, -1, 1)

	// --- Quiet override ---
	// Triggered when short-term vol is much lower than long-term (or both near zero)
	// AND price has barely moved.
	if volRatio < 0.5 && math.Abs(roc) < 0.02 {
		return MarketStateOutput{
			State:                  "Quiet",
			TimeDilationMultiplier: 1.0,
			BetaMultiplier:         1.0,
			IsQuiet:                true,
		}
	}

	// --- Composite score ---
	composite := (trendScore + volScore + momScore) / 3.0

	// --- Map to state ---
	switch {
	case composite > 0.5:
		return MarketStateOutput{
			State:                  "Bull",
			TimeDilationMultiplier: 0.8,
			BetaMultiplier:         0.7,
			IsQuiet:                false,
		}
	case composite >= -0.3:
		return neutral
	case composite >= -0.7:
		return MarketStateOutput{
			State:                  "Bear",
			TimeDilationMultiplier: 1.5,
			BetaMultiplier:         1.5,
			IsQuiet:                false,
		}
	default:
		return MarketStateOutput{
			State:                  "Panic",
			TimeDilationMultiplier: 2.0,
			BetaMultiplier:         2.5,
			IsQuiet:                false,
		}
	}
}

// logReturnStdDev computes the standard deviation of log returns over the
// last N bars of closes. Needs at least N+1 data points in closes.
func logReturnStdDev(closes []float64, period int) float64 {
	if len(closes) < period+1 {
		return 0
	}
	// Build log-return series for the last `period` bars.
	// log-return[i] = log(close[i+1] / close[i])
	start := len(closes) - period - 1
	logReturns := make([]float64, period)
	for i := 0; i < period; i++ {
		if closes[start+i] > 0 {
			logReturns[i] = math.Log(closes[start+i+1] / closes[start+i])
		}
	}
	return StdDev(logReturns, period)
}
