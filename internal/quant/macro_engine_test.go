package quant

import (
	"testing"
)

// baseInput returns a reasonable default MacroDecisionInput for tests.
func baseInput() MacroDecisionInput {
	return MacroDecisionInput{
		SpendableUSDT:       50000,
		MonthlyInject:       5000,
		MonthlyDeployPct:    0.20,
		TimeDilationMult:    1.0, // Neutral
		Price:               30000,
		EMA200:              28000,
		DeviationMultiplier: 0.5,
		DeadlineRatio:       0.4,
		TotalEquity:         100000,
		MinOrderUSDT:        5,
	}
}

func TestComputeMacroDecision_BasicBuy(t *testing.T) {
	in := baseInput()
	out := ComputeMacroDecision(in)

	if out.BuyAmountUSDT <= 0 {
		t.Fatalf("expected positive buy amount, got %f", out.BuyAmountUSDT)
	}
	if out.BuyAmountUSDT > in.SpendableUSDT {
		t.Fatalf("buy amount %f exceeds SpendableUSDT %f", out.BuyAmountUSDT, in.SpendableUSDT)
	}
	t.Logf("BasicBuy: BuyAmountUSDT=%f  Reason=%s", out.BuyAmountUSDT, out.Reason)
}

func TestComputeMacroDecision_NeverSells(t *testing.T) {
	// Sweep a variety of inputs; BuyAmountUSDT must always be >= 0.
	inputs := []MacroDecisionInput{
		baseInput(),
		{SpendableUSDT: 0, MonthlyInject: 100, MonthlyDeployPct: 0.1,
			TimeDilationMult: 2.0, Price: 50000, EMA200: 60000,
			DeviationMultiplier: 1.0, DeadlineRatio: 0.5,
			TotalEquity: 1000, MinOrderUSDT: 10},
		{SpendableUSDT: 10, MonthlyInject: 0, MonthlyDeployPct: 0,
			TimeDilationMult: 0.5, Price: 10000, EMA200: 20000,
			DeviationMultiplier: 0, DeadlineRatio: 0,
			TotalEquity: 100, MinOrderUSDT: 10},
		{SpendableUSDT: -50, MonthlyInject: 1000, MonthlyDeployPct: 1.0,
			TimeDilationMult: 1.0, Price: 30000, EMA200: 30000,
			DeviationMultiplier: 1.0, DeadlineRatio: 0.5,
			TotalEquity: 5000, MinOrderUSDT: 5},
	}
	for i, in := range inputs {
		out := ComputeMacroDecision(in)
		if out.BuyAmountUSDT < 0 {
			t.Errorf("case %d: got negative BuyAmountUSDT %f", i, out.BuyAmountUSDT)
		}
	}
}

func TestComputeMacroDecision_BelowMinOrder(t *testing.T) {
	in := baseInput()
	in.SpendableUSDT = 5
	in.MinOrderUSDT = 10

	out := ComputeMacroDecision(in)
	if out.BuyAmountUSDT != 0 {
		t.Fatalf("expected 0 when below min order, got %f", out.BuyAmountUSDT)
	}
	t.Logf("BelowMinOrder: Reason=%s", out.Reason)
}

func TestComputeMacroDecision_DeadlineForce(t *testing.T) {
	in := baseInput()
	in.SpendableUSDT = 30000
	in.TotalEquity = 50000 // ratio = 0.6
	in.DeadlineRatio = 0.4
	in.MonthlyDeployPct = 0.05 // low deploy rate
	in.MonthlyInject = 100
	in.TimeDilationMult = 2.0 // Panic -> low multiplier
	in.Price = 25000
	in.EMA200 = 30000 // below EMA -> no deviation bonus
	in.DeviationMultiplier = 0
	in.MinOrderUSDT = 0.01

	out := ComputeMacroDecision(in)
	if out.BuyAmountUSDT <= 0 {
		t.Fatalf("deadline force should produce positive buy, got %f", out.BuyAmountUSDT)
	}
	t.Logf("DeadlineForce: BuyAmountUSDT=%f  Reason=%s", out.BuyAmountUSDT, out.Reason)
}

func TestComputeMacroDecision_BullBuysMore(t *testing.T) {
	bull := baseInput()
	bull.TimeDilationMult = 0.8 // Bull

	bear := baseInput()
	bear.TimeDilationMult = 1.5 // Bear

	outBull := ComputeMacroDecision(bull)
	outBear := ComputeMacroDecision(bear)

	if outBull.BuyAmountUSDT <= outBear.BuyAmountUSDT {
		t.Fatalf("bull (%f) should buy more than bear (%f)",
			outBull.BuyAmountUSDT, outBear.BuyAmountUSDT)
	}
	t.Logf("BullBuysMore: bull=%f bear=%f", outBull.BuyAmountUSDT, outBear.BuyAmountUSDT)
}

func TestComputeMacroDecision_Deterministic(t *testing.T) {
	in := baseInput()
	out1 := ComputeMacroDecision(in)
	out2 := ComputeMacroDecision(in)

	if out1.BuyAmountUSDT != out2.BuyAmountUSDT {
		t.Fatalf("non-deterministic: %f != %f", out1.BuyAmountUSDT, out2.BuyAmountUSDT)
	}
	if out1.Reason != out2.Reason {
		t.Fatalf("non-deterministic reason: %s != %s", out1.Reason, out2.Reason)
	}
}
