package sigmoid_btc

const (
	StrategyID  = "sigmoid-btc-v1"
	Name        = "Sigmoid BTC Spot"
	Version     = "1.0.0"
	IsSpot      = true
	Description = "Dynamic BTC spot accumulation with Sigmoid rebalancing"

	// MinBarsRequired is the minimum number of bars needed before Step()
	// can produce meaningful output (warmup for EMA-200).
	MinBarsRequired = minDataBars
)
