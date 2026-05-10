package sigmoid_btc

// RuntimeState holds per-tick debug/tracking state between strategy invocations.
type RuntimeState struct {
	LastProcessedBarTime int64
	TickCount            int
	LastMarketState      string
	LastMacroOrderUSDT   float64
	LastMicroOrderUSD    float64
	LastTargetWeight     float64
}
