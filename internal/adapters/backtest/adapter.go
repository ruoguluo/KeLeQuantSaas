package backtest

import (
	"math"
	"time"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/quant"
	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/strategies/sigmoid_btc"
)

// BacktestConfig configures a single backtest run.
type BacktestConfig struct {
	Chromosome     quant.Chromosome
	Spawn          quant.SpawnPoint
	InitialUSDT    float64
	MonthlyInject  float64
	FeeRate        float64
	EvalStartIndex int
}

// BacktestResult holds the outcome of a backtest run.
type BacktestResult struct {
	FinalEquity float64
	TotalTicks  int
	MaxDrawdown float64
	ROI         float64
	NAVCurve    []float64
}

// RunBacktest replays the sigmoid-btc strategy over a bar history and
// simulates order execution to produce equity-curve metrics.
func RunBacktest(bars []quant.Bar, cfg BacktestConfig) (BacktestResult, error) {
	if len(bars) < sigmoid_btc.MinBarsRequired {
		return BacktestResult{}, nil
	}

	// Initialise portfolio.
	portfolio := quant.PortfolioSnapshot{
		USDTBalance:   cfg.InitialUSDT,
		DeadBTC:       cfg.Spawn.InitialDeadBTC,
		FloatBTC:      cfg.Spawn.InitialFloatBTC,
		ColdSealedBTC: cfg.Spawn.ColdSealedBTC,
	}

	params := sigmoid_btc.Params{
		Chromosome: cfg.Chromosome,
		Spawn:      cfg.Spawn,
	}

	closes := quant.ExtractCloses(bars)
	timestamps := quant.ExtractTimestamps(bars)

	startIdx := sigmoid_btc.MinBarsRequired
	nav := make([]float64, 0, len(bars)-startIdx)
	var cashFlows []quant.CashFlow

	// Track month boundaries for monthly injections.
	prevTime := time.UnixMilli(bars[startIdx-1].OpenTime).UTC()
	prevMonth := prevTime.Month()
	prevYear := prevTime.Year()

	totalTicks := 0

	for i := startIdx; i < len(bars); i++ {
		price := bars[i].Close
		barTime := bars[i].OpenTime

		// ── Monthly injection ──────────────────────────────────────────
		t := time.UnixMilli(barTime).UTC()
		curMonth := t.Month()
		curYear := t.Year()
		if cfg.MonthlyInject > 0 && (curMonth != prevMonth || curYear != prevYear) {
			portfolio.USDTBalance += cfg.MonthlyInject
			cashFlows = append(cashFlows, quant.CashFlow{
				Amount:   cfg.MonthlyInject,
				DayIndex: i - startIdx,
			})
			prevMonth = curMonth
			prevYear = curYear
		}

		// ── Build strategy input ───────────────────────────────────────
		input := quant.StrategyInput{
			Closes:         closes[:i+1],
			Timestamps:     timestamps[:i+1],
			Price:          price,
			Portfolio:      portfolio,
			CurrentBarTime: barTime,
			TickIndex:      totalTicks,
		}

		// ── Execute strategy ───────────────────────────────────────────
		out := sigmoid_btc.Step(input, params)
		totalTicks++

		// ── Simulate macro order (BUY USDT → DeadBTC) ──────────────────
		if out.MacroOrder != nil && out.MacroOrder.BuyAmountUSDT > 0 && price > 0 {
			buyUSDT := math.Min(out.MacroOrder.BuyAmountUSDT, portfolio.USDTBalance)
			if buyUSDT > 0 {
				btcBought := buyUSDT / price
				fee := btcBought * cfg.FeeRate
				portfolio.USDTBalance -= buyUSDT
				portfolio.DeadBTC += btcBought - fee
			}
		}

		// ── Simulate release intent (DeadBTC → FloatBTC) ───────────────
		if out.ReleaseIntent != nil && out.ReleaseIntent.Amount > 0 {
			release := math.Min(out.ReleaseIntent.Amount, portfolio.DeadBTC)
			portfolio.DeadBTC -= release
			portfolio.FloatBTC += release
		}

		// ── Simulate micro order ───────────────────────────────────────
		if out.MicroOrder != nil && out.MicroOrder.OrderUSD != 0 && price > 0 {
			orderUSD := out.MicroOrder.OrderUSD
			if orderUSD > 0 {
				// BUY: spend USDT, receive FloatBTC.
				spendUSDT := math.Min(orderUSD, portfolio.USDTBalance)
				if spendUSDT > 0 {
					btcBought := spendUSDT / price
					fee := btcBought * cfg.FeeRate
					portfolio.USDTBalance -= spendUSDT
					portfolio.FloatBTC += btcBought - fee
				}
			} else {
				// SELL: reduce FloatBTC, receive USDT.
				sellUSD := math.Abs(orderUSD)
				sellBTC := sellUSD / price
				sellBTC = math.Min(sellBTC, portfolio.FloatBTC)
				if sellBTC > 0 {
					fee := sellBTC * cfg.FeeRate
					portfolio.FloatBTC -= sellBTC
					portfolio.USDTBalance += (sellBTC - fee) * price
				}
			}
		}

		// ── Record NAV ─────────────────────────────────────────────────
		nav = append(nav, portfolio.TotalEquity(price))
	}

	if len(nav) == 0 {
		return BacktestResult{TotalTicks: totalTicks}, nil
	}

	finalEquity := nav[len(nav)-1]
	startValue := cfg.InitialUSDT
	mdd := quant.MaxDrawdownFromNAV(nav)
	roi := quant.ModifiedDietzROI(startValue, finalEquity, cashFlows, len(nav)-1)

	return BacktestResult{
		FinalEquity: finalEquity,
		TotalTicks:  totalTicks,
		MaxDrawdown: mdd,
		ROI:         roi,
		NAVCurve:    nav,
	}, nil
}
