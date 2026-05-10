package quant

// MacroDecisionInput holds every parameter the macro DCA engine needs.
type MacroDecisionInput struct {
	SpendableUSDT       float64
	MonthlyInject       float64
	MonthlyDeployPct    float64 // From chromosome
	TimeDilationMult    float64 // From market state
	Price               float64
	EMA200              float64
	DeviationMultiplier float64 // From chromosome
	DeadlineRatio       float64 // From spawn point
	TotalEquity         float64
	MinOrderUSDT        float64
}

// tdmBreakpoints defines the piecewise-linear mapping from TimeDilationMult
// to a buy-rate multiplier.  Bull buys MORE, bear/panic buys LESS.
//
//	TDM <= 0.8  -> 1.50  (Bull)
//	TDM  = 1.0  -> 1.00  (Neutral)
//	TDM  = 1.5  -> 0.60  (Bear)
//	TDM >= 2.0  -> 0.40  (Panic)
var tdmBreakpoints = []struct {
	tdm  float64
	rate float64
}{
	{0.8, 1.50},
	{1.0, 1.00},
	{1.5, 0.60},
	{2.0, 0.40},
}

// interpolateRate linearly interpolates between tdmBreakpoints.
func interpolateRate(tdm float64) float64 {
	bp := tdmBreakpoints
	// Clamp to edges.
	if tdm <= bp[0].tdm {
		return bp[0].rate
	}
	if tdm >= bp[len(bp)-1].tdm {
		return bp[len(bp)-1].rate
	}
	// Find the surrounding breakpoints.
	for i := 0; i < len(bp)-1; i++ {
		if tdm >= bp[i].tdm && tdm <= bp[i+1].tdm {
			t := (tdm - bp[i].tdm) / (bp[i+1].tdm - bp[i].tdm)
			return bp[i].rate + t*(bp[i+1].rate-bp[i].rate)
		}
	}
	return 1.0 // fallback, should never reach
}

// ComputeMacroDecision implements the momentum-based macro DCA engine.
// It decides how much USDT to deploy in the current tick.
// Iron rule: NEVER returns negative BuyAmountUSDT.
func ComputeMacroDecision(in MacroDecisionInput) MacroDecisionOutput {
	// Step 1: Guard – nothing to spend or zero equity.
	if in.SpendableUSDT <= 0 || in.TotalEquity <= 0 {
		return MacroDecisionOutput{BuyAmountUSDT: 0, Reason: "no_budget"}
	}

	// Step 2: Per-tick budget.
	perTickBudget := (in.MonthlyInject + in.SpendableUSDT*in.MonthlyDeployPct) / 720.0

	// Step 3: Momentum-based rate multiplier from TimeDilationMult.
	rateMultiplier := interpolateRate(in.TimeDilationMult)

	// Step 4: Adjusted budget.
	adjustedBudget := perTickBudget * rateMultiplier

	// Step 5: Deviation bonus (only when price is above EMA200).
	deviationBonus := 0.0
	if in.EMA200 > 0 && in.Price > in.EMA200 {
		deviationBonus = perTickBudget * ((in.Price - in.EMA200) / in.EMA200) * in.DeviationMultiplier
	}

	// Step 6: Raw buy amount.
	buyAmount := adjustedBudget + deviationBonus

	// Step 7: Deadline floor – when spendable ratio exceeds deadline ratio,
	// ensure we deploy at least 1x per-tick budget.
	if in.DeadlineRatio > 0 && in.SpendableUSDT/in.TotalEquity > in.DeadlineRatio {
		if buyAmount < perTickBudget {
			buyAmount = perTickBudget
		}
	}

	// Step 8: Clamp to SpendableUSDT and round.
	buyAmount = ClipFloat64(buyAmount, 0, in.SpendableUSDT)
	buyAmount = RoundToUSDT(buyAmount)

	// Step 9: Below minimum order size -> skip.
	if buyAmount < in.MinOrderUSDT {
		return MacroDecisionOutput{BuyAmountUSDT: 0, Reason: "below_min_order"}
	}

	// Iron rule: never negative (should already be guaranteed by ClipFloat64).
	if buyAmount < 0 {
		buyAmount = 0
	}

	return MacroDecisionOutput{BuyAmountUSDT: buyAmount, Reason: "ok"}
}
