package quant

import "time"

// GhostDCAConfig configures a ghost (paper) DCA simulation.
type GhostDCAConfig struct {
	InitialCapital float64
	MonthlyInject  float64
}

// GhostDCAResult holds the outcome of a ghost DCA simulation.
type GhostDCAResult struct {
	FinalEquity   float64
	TotalInjected float64
	MaxDrawdown   float64
	ROI           float64
}

// CashFlow records a single capital injection event.
type CashFlow struct {
	Amount   float64
	DayIndex int
}

// SimulateGhostDCA runs a paper DCA over the given bars.
//
// Logic:
//  1. Buy all InitialCapital at the first bar's close.
//  2. On each subsequent bar, if the calendar month changed, inject
//     MonthlyInject USDT and buy at close.
//  3. Track NAV (btcHeld*close + usdt) at every bar.
//  4. Return MaxDrawdown (from NAV curve) and ROI (Modified Dietz).
func SimulateGhostDCA(bars []Bar, cfg GhostDCAConfig) GhostDCAResult {
	if len(bars) == 0 {
		return GhostDCAResult{}
	}

	usdt := cfg.InitialCapital
	btcHeld := 0.0
	totalInjected := cfg.InitialCapital

	// Buy all initial capital at first bar close.
	price := bars[0].Close
	if price > 0 {
		btcHeld = usdt / price
		usdt = 0
	}

	nav := make([]float64, len(bars))
	nav[0] = btcHeld*price + usdt

	var cashFlows []CashFlow
	prevMonth := time.UnixMilli(bars[0].OpenTime).UTC().Month()
	prevYear := time.UnixMilli(bars[0].OpenTime).UTC().Year()

	for i := 1; i < len(bars); i++ {
		t := time.UnixMilli(bars[i].OpenTime).UTC()
		curMonth := t.Month()
		curYear := t.Year()

		if curMonth != prevMonth || curYear != prevYear {
			// New month boundary — inject and buy.
			usdt += cfg.MonthlyInject
			totalInjected += cfg.MonthlyInject
			cashFlows = append(cashFlows, CashFlow{
				Amount:   cfg.MonthlyInject,
				DayIndex: i,
			})

			p := bars[i].Close
			if p > 0 && usdt > 0 {
				btcHeld += usdt / p
				usdt = 0
			}
			prevMonth = curMonth
			prevYear = curYear
		}

		nav[i] = btcHeld*bars[i].Close + usdt
	}

	mdd := MaxDrawdownFromNAV(nav)
	roi := ModifiedDietzROI(nav[0], nav[len(nav)-1], cashFlows, len(bars)-1)

	return GhostDCAResult{
		FinalEquity:   nav[len(nav)-1],
		TotalInjected: totalInjected,
		MaxDrawdown:   mdd,
		ROI:           roi,
	}
}

// MaxDrawdownFromNAV computes peak-to-trough drawdown from a NAV time series.
// Returns a value in [0, 1]. An empty or monotonically increasing series yields 0.
func MaxDrawdownFromNAV(nav []float64) float64 {
	if len(nav) == 0 {
		return 0
	}
	peak := nav[0]
	mdd := 0.0
	for _, v := range nav {
		if v > peak {
			peak = v
		}
		if peak > 0 {
			dd := (peak - v) / peak
			if dd > mdd {
				mdd = dd
			}
		}
	}
	return mdd
}

// ModifiedDietzROI computes the Modified Dietz return.
//
//	ROI = (endValue - startValue - sumFlows) / (startValue + sumWeightedFlows)
//
// Weight for each flow: w = (totalDays - dayIndex) / totalDays, clamped to [0,1].
func ModifiedDietzROI(startValue, endValue float64, cashFlows []CashFlow, totalDays int) float64 {
	sumFlows := 0.0
	sumWeighted := 0.0
	for _, cf := range cashFlows {
		sumFlows += cf.Amount
		w := 0.0
		if totalDays > 0 {
			w = float64(totalDays-cf.DayIndex) / float64(totalDays)
		}
		// Clamp weight to [0, 1].
		if w < 0 {
			w = 0
		}
		if w > 1 {
			w = 1
		}
		sumWeighted += cf.Amount * w
	}

	denom := startValue + sumWeighted
	if denom == 0 {
		return 0
	}
	return (endValue - startValue - sumFlows) / denom
}
