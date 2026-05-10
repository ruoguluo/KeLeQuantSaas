package quant

import "math"

// ── Constants (not GA-evolved) ──────────────────────────────────────────────

const (
	MicroVolRatioShortBars    = 16
	MicroVolRatioLongBars     = 112
	MicroMinOrderUSDT         = 10.1
	microDeltaWeightThreshold = 0.02
	microVolRatioThreshold    = 1.5
)

// MicroDecisionInput holds all parameters for a single micro-engine tick.
type MicroDecisionInput struct {
	Closes        []float64
	Price         float64
	CurrentWeight float64
	TotalEquity   float64

	// GA-evolved parameters
	Beta      float64
	Gamma     float64
	WRevert   float64
	WMomentum float64
	WVol      float64

	// Period parameters
	EMARevert int
	StdPeriod int
	EMAShort  int
	EMALong   int

	// Safety / environment
	SigmaFloor     float64
	BetaMultiplier float64
	IsQuiet        bool
	MinOrderUSDT   float64
}

// ComputeMicroDecision runs the sigmoid dynamic-balance micro engine.
func ComputeMicroDecision(input MicroDecisionInput) MicroDecisionOutput {
	// ── 1. Minimum data check ───────────────────────────────────────────
	minBars := maxInt(input.EMARevert, input.StdPeriod, input.EMALong, MicroVolRatioLongBars)
	if len(input.Closes) < minBars {
		return MicroDecisionOutput{}
	}

	// ── 2. Reversion anchor & volatility ────────────────────────────────
	emaRevert := EMA(input.Closes, input.EMARevert)
	stddev := StdDev(input.Closes, input.StdPeriod)
	sigma := math.Max(stddev, input.SigmaFloor)
	if sigma == 0 {
		return MicroDecisionOutput{}
	}

	// ── 3. Three-factor signal ──────────────────────────────────────────
	xRevert := (input.Price - emaRevert) / sigma
	emaShort := EMA(input.Closes, input.EMAShort)
	emaLong := EMA(input.Closes, input.EMALong)
	xMomentum := 0.0
	if emaLong != 0 {
		xMomentum = (emaShort - emaLong) / emaLong
	}

	mavShort := MAVAbsChange(input.Closes, MicroVolRatioShortBars)
	mavLong := MAVAbsChange(input.Closes, MicroVolRatioLongBars)
	xVol := 0.0
	if mavLong != 0 {
		xVol = mavShort/mavLong - 1.0
	}

	signal := input.WRevert*xRevert + input.WMomentum*xMomentum + input.WVol*xVol

	// ── 4. Sigmoid target weight ────────────────────────────────────────
	effectiveBeta := math.Max(0.01, input.Beta*input.BetaMultiplier)
	inventoryBias := ClipFloat64(input.CurrentWeight, 0, 1) - 0.5
	exponent := effectiveBeta*signal + input.Gamma*inventoryBias
	targetWeight := 1.0 / (1.0 + math.Exp(exponent))
	targetWeight = ClipFloat64(targetWeight, 0, 1)

	// ── 5. Theoretical order ────────────────────────────────────────────
	deltaWeight := targetWeight - input.CurrentWeight
	theoreticalUSD := deltaWeight * input.TotalEquity

	// ── 6. Volatility ratio ─────────────────────────────────────────────
	volRatio := 1.0
	if mavLong != 0 {
		volRatio = ClipFloat64(mavShort/mavLong, 0.1, 3.0)
	}

	// ── 7. Wedge filter ─────────────────────────────────────────────────
	minOrder := input.MinOrderUSDT
	if minOrder == 0 {
		minOrder = MicroMinOrderUSDT
	}

	orderUSD := 0.0
	absTheo := math.Abs(theoreticalUSD)
	absDelta := math.Abs(deltaWeight)

	if absTheo >= minOrder {
		orderUSD = RoundToUSDT(theoreticalUSD)
	} else if absTheo > 0 {
		if input.IsQuiet {
			orderUSD = 0
		} else if absDelta >= microDeltaWeightThreshold || volRatio >= microVolRatioThreshold {
			if theoreticalUSD > 0 {
				orderUSD = minOrder
			} else {
				orderUSD = -minOrder
			}
		}
	}

	return MicroDecisionOutput{
		TargetWeight:    targetWeight,
		Signal:          signal,
		TheoreticalUSD:  theoreticalUSD,
		OrderUSD:        orderUSD,
		VolatilityRatio: volRatio,
	}
}

// maxInt returns the maximum of one or more ints.
func maxInt(vals ...int) int {
	m := vals[0]
	for _, v := range vals[1:] {
		if v > m {
			m = v
		}
	}
	return m
}
