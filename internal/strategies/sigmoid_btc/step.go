package sigmoid_btc

import (
	"math"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/quant"
)

// minDataBars is the minimum number of close prices required to compute
// the market state (EMA-200 needs 201 bars).
const minDataBars = 201

// defaultDeadlineRatio is used when SpawnPoint doesn't explicitly set one.
const defaultDeadlineRatio = 0.40

// Step is the pure, deterministic strategy function.
// It receives a complete snapshot and returns instructions — no side-effects.
func Step(input quant.StrategyInput, params Params) quant.StrategyOutput {
	chr := params.Chromosome
	out := quant.StrategyOutput{
		RuntimeState: make(map[string]interface{}),
	}

	// ── 1. Data sufficiency check ──────────────────────────────────────
	if len(input.Closes) < minDataBars {
		out.RuntimeState["skip_reason"] = "insufficient_data"
		out.RuntimeState["bars"] = len(input.Closes)
		return out
	}

	// ── 2. Portfolio metrics ───────────────────────────────────────────
	price := input.Price
	portfolio := input.Portfolio

	totalEquity := portfolio.TotalEquity(price)

	spendableUSDT := 0.0
	if totalEquity > 0 {
		spendableUSDT = portfolio.USDTBalance - totalEquity*chr.MicroReservePct
		spendableUSDT = math.Max(spendableUSDT, 0)
	}

	currentMicroWeight := 0.0
	if totalEquity > 0 {
		currentMicroWeight = portfolio.FloatBTC * price / totalEquity
	}

	// ── 3. Market state ────────────────────────────────────────────────
	ms := quant.ComputeMarketState(input.Closes)
	out.MarketState = ms

	// ── 4. Macro decision ──────────────────────────────────────────────
	ema200 := quant.EMA(input.Closes, 200)

	deadlineRatio := defaultDeadlineRatio

	macroIn := quant.MacroDecisionInput{
		SpendableUSDT:       spendableUSDT,
		MonthlyInject:       0, // no external injection in spot strategy
		MonthlyDeployPct:    chr.MonthlyDeployPct,
		TimeDilationMult:    ms.TimeDilationMultiplier,
		Price:               price,
		EMA200:              ema200,
		DeviationMultiplier: chr.DeviationMultiplier,
		DeadlineRatio:       deadlineRatio,
		TotalEquity:         totalEquity,
		MinOrderUSDT:        quant.MicroMinOrderUSDT,
	}
	macroOut := quant.ComputeMacroDecision(macroIn)
	if macroOut.BuyAmountUSDT > 0 {
		out.MacroOrder = &macroOut
	}

	// ── 5. Micro decision ──────────────────────────────────────────────
	microIn := quant.MicroDecisionInput{
		Closes:         input.Closes,
		Price:          price,
		CurrentWeight:  currentMicroWeight,
		TotalEquity:    totalEquity,
		Beta:           chr.Beta,
		Gamma:          chr.Gamma,
		WRevert:        chr.WRevert,
		WMomentum:      chr.WMomentum,
		WVol:           chr.WVol,
		EMARevert:      chr.EMARevert,
		StdPeriod:      chr.StdPeriod,
		EMAShort:       chr.EMAShort,
		EMALong:        chr.EMALong,
		SigmaFloor:     chr.SigmaFloor,
		BetaMultiplier: ms.BetaMultiplier,
		IsQuiet:        ms.IsQuiet,
		MinOrderUSDT:   quant.MicroMinOrderUSDT,
	}
	microOut := quant.ComputeMicroDecision(microIn)
	if microOut.OrderUSD != 0 {
		out.MicroOrder = &microOut
	}

	// ── 6. Debug runtime state ─────────────────────────────────────────
	out.RuntimeState["total_equity"] = totalEquity
	out.RuntimeState["spendable_usdt"] = spendableUSDT
	out.RuntimeState["current_micro_weight"] = currentMicroWeight
	out.RuntimeState["market_state"] = ms.State
	out.RuntimeState["ema200"] = ema200
	out.RuntimeState["macro_buy_usdt"] = macroOut.BuyAmountUSDT
	out.RuntimeState["macro_reason"] = macroOut.Reason
	out.RuntimeState["micro_target_weight"] = microOut.TargetWeight
	out.RuntimeState["micro_order_usd"] = microOut.OrderUSD
	out.RuntimeState["micro_signal"] = microOut.Signal
	out.RuntimeState["tick_index"] = input.TickIndex
	out.RuntimeState["current_bar_time"] = input.CurrentBarTime

	return out
}
