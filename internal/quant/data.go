package quant

// Bar represents a single candlestick (K-line).
type Bar struct {
	OpenTime int64
	Open     float64
	High     float64
	Low      float64
	Close    float64
	Volume   float64
}

// PortfolioSnapshot holds the current account state.
type PortfolioSnapshot struct {
	USDTBalance   float64
	DeadBTC       float64
	FloatBTC      float64
	ColdSealedBTC float64
}

func (p PortfolioSnapshot) TotalBTC() float64 {
	return p.DeadBTC + p.FloatBTC + p.ColdSealedBTC
}

func (p PortfolioSnapshot) TotalEquity(price float64) float64 {
	return p.TotalBTC()*price + p.USDTBalance
}

// MarketStateOutput holds the output from market state detection.
type MarketStateOutput struct {
	State                  string
	TimeDilationMultiplier float64
	BetaMultiplier         float64
	IsQuiet                bool
}

// MacroDecisionOutput holds the output from the macro engine.
type MacroDecisionOutput struct {
	BuyAmountUSDT float64
	Reason        string
}

// MicroDecisionOutput holds the output from the micro engine.
type MicroDecisionOutput struct {
	TargetWeight    float64
	Signal          float64
	TheoreticalUSD  float64
	OrderUSD        float64
	VolatilityRatio float64
}

// ReleaseIntent represents a DeadBTC -> FloatBTC conversion.
type ReleaseIntent struct {
	Amount float64
	LotIDs []uint
	IsHard bool
}

// StrategyInput is the complete input snapshot for Step().
type StrategyInput struct {
	Closes         []float64
	Timestamps     []int64
	Price          float64
	Portfolio      PortfolioSnapshot
	CurrentBarTime int64
	TickIndex      int
}

// StrategyOutput is the complete output from Step().
type StrategyOutput struct {
	MacroOrder    *MacroDecisionOutput
	MicroOrder    *MicroDecisionOutput
	ReleaseIntent *ReleaseIntent
	MarketState   MarketStateOutput
	RuntimeState  map[string]interface{}
}
