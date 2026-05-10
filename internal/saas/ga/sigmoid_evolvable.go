package ga

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"hash/fnv"
	"math"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/adapters/backtest"
	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/quant"
	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/strategies/sigmoid_btc"
)

// SigmoidBTCEvolvable implements EvolvableStrategy for the sigmoid-btc strategy.
type SigmoidBTCEvolvable struct{}

var _ EvolvableStrategy = (*SigmoidBTCEvolvable)(nil)

func (s *SigmoidBTCEvolvable) StrategyID() string {
	return sigmoid_btc.StrategyID
}

// ---------------------------------------------------------------------------
// Sample
// ---------------------------------------------------------------------------

func (s *SigmoidBTCEvolvable) Sample(rng RNG) Gene {
	c := quant.Chromosome{
		WRevert:                 randomInRange(rng, quant.HardBounds["WRevert"]),
		WMomentum:               randomInRange(rng, quant.HardBounds["WMomentum"]),
		WVol:                    randomInRange(rng, quant.HardBounds["WVol"]),
		SigmaFloor:              randomInRange(rng, quant.HardBounds["SigmaFloor"]),
		Beta:                    randomInRange(rng, quant.HardBounds["Beta"]),
		Gamma:                   randomInRange(rng, quant.HardBounds["Gamma"]),
		MonthlyDeployPct:        randomInRange(rng, quant.HardBounds["MonthlyDeployPct"]),
		DeviationMultiplier:     randomInRange(rng, quant.HardBounds["DeviationMultiplier"]),
		ReleaseProfitMultiplier: randomInRange(rng, quant.HardBounds["ReleaseProfitMultiplier"]),
		ReleaseMaxPct:           randomInRange(rng, quant.HardBounds["ReleaseMaxPct"]),
		MicroReservePct:         randomInRange(rng, quant.HardBounds["MicroReservePct"]),
		EMARevert:               randomIntInRange(rng, quant.IntBounds["EMARevert"]),
		StdPeriod:               randomIntInRange(rng, quant.IntBounds["StdPeriod"]),
		EMAShort:                randomIntInRange(rng, quant.IntBounds["EMAShort"]),
		EMALong:                 randomIntInRange(rng, quant.IntBounds["EMALong"]),
	}
	return quant.ClampChromosome(c)
}

// ---------------------------------------------------------------------------
// Mutate
// ---------------------------------------------------------------------------

// Per-field step sizes for gaussian mutation.
var floatSteps = map[string]float64{
	"WRevert":                 0.1,
	"WMomentum":               0.1,
	"WVol":                    0.1,
	"SigmaFloor":              0.002,
	"Beta":                    0.3,
	"Gamma":                   0.1,
	"MonthlyDeployPct":        0.02,
	"ReleaseMaxPct":           0.02,
	"MicroReservePct":         0.02,
	"DeviationMultiplier":     0.2,
	"ReleaseProfitMultiplier": 0.1,
}

var intSteps = map[string]float64{
	"EMARevert": 3,
	"StdPeriod": 3,
	"EMAShort":  2,
	"EMALong":   5,
}

func (s *SigmoidBTCEvolvable) Mutate(gene Gene, prob, scale float64, rng RNG) Gene {
	c := gene.(quant.Chromosome)

	c.WRevert = mutateFloat(c.WRevert, prob, scale, floatSteps["WRevert"], rng)
	c.WMomentum = mutateFloat(c.WMomentum, prob, scale, floatSteps["WMomentum"], rng)
	c.WVol = mutateFloat(c.WVol, prob, scale, floatSteps["WVol"], rng)
	c.SigmaFloor = mutateFloat(c.SigmaFloor, prob, scale, floatSteps["SigmaFloor"], rng)
	c.Beta = mutateFloat(c.Beta, prob, scale, floatSteps["Beta"], rng)
	c.Gamma = mutateFloat(c.Gamma, prob, scale, floatSteps["Gamma"], rng)
	c.MonthlyDeployPct = mutateFloat(c.MonthlyDeployPct, prob, scale, floatSteps["MonthlyDeployPct"], rng)
	c.DeviationMultiplier = mutateFloat(c.DeviationMultiplier, prob, scale, floatSteps["DeviationMultiplier"], rng)
	c.ReleaseProfitMultiplier = mutateFloat(c.ReleaseProfitMultiplier, prob, scale, floatSteps["ReleaseProfitMultiplier"], rng)
	c.ReleaseMaxPct = mutateFloat(c.ReleaseMaxPct, prob, scale, floatSteps["ReleaseMaxPct"], rng)
	c.MicroReservePct = mutateFloat(c.MicroReservePct, prob, scale, floatSteps["MicroReservePct"], rng)

	c.EMARevert = mutateInt(c.EMARevert, prob, scale, intSteps["EMARevert"], rng)
	c.StdPeriod = mutateInt(c.StdPeriod, prob, scale, intSteps["StdPeriod"], rng)
	c.EMAShort = mutateInt(c.EMAShort, prob, scale, intSteps["EMAShort"], rng)
	c.EMALong = mutateInt(c.EMALong, prob, scale, intSteps["EMALong"], rng)

	return quant.ClampChromosome(c)
}

// ---------------------------------------------------------------------------
// Crossover
// ---------------------------------------------------------------------------

func (s *SigmoidBTCEvolvable) Crossover(p1, p2 Gene, rng RNG) Gene {
	a := p1.(quant.Chromosome)
	b := p2.(quant.Chromosome)
	pick := func(x, y float64) float64 {
		if rng.Float64() < 0.5 {
			return x
		}
		return y
	}
	pickInt := func(x, y int) int {
		if rng.Float64() < 0.5 {
			return x
		}
		return y
	}

	c := quant.Chromosome{
		WRevert:                 pick(a.WRevert, b.WRevert),
		WMomentum:               pick(a.WMomentum, b.WMomentum),
		WVol:                    pick(a.WVol, b.WVol),
		SigmaFloor:              pick(a.SigmaFloor, b.SigmaFloor),
		Beta:                    pick(a.Beta, b.Beta),
		Gamma:                   pick(a.Gamma, b.Gamma),
		MonthlyDeployPct:        pick(a.MonthlyDeployPct, b.MonthlyDeployPct),
		DeviationMultiplier:     pick(a.DeviationMultiplier, b.DeviationMultiplier),
		ReleaseProfitMultiplier: pick(a.ReleaseProfitMultiplier, b.ReleaseProfitMultiplier),
		ReleaseMaxPct:           pick(a.ReleaseMaxPct, b.ReleaseMaxPct),
		MicroReservePct:         pick(a.MicroReservePct, b.MicroReservePct),
		EMARevert:               pickInt(a.EMARevert, b.EMARevert),
		StdPeriod:               pickInt(a.StdPeriod, b.StdPeriod),
		EMAShort:                pickInt(a.EMAShort, b.EMAShort),
		EMALong:                 pickInt(a.EMALong, b.EMALong),
	}
	return quant.ClampChromosome(c)
}

// ---------------------------------------------------------------------------
// Fingerprint  (FNV-1a, quantise floats to 1e-6)
// ---------------------------------------------------------------------------

func (s *SigmoidBTCEvolvable) Fingerprint(gene Gene) uint64 {
	c := gene.(quant.Chromosome)
	h := fnv.New64a()

	writeF := func(v float64) {
		var buf [8]byte
		q := math.Round(v*1e6) / 1e6
		binary.LittleEndian.PutUint64(buf[:], math.Float64bits(q))
		h.Write(buf[:])
	}
	writeI := func(v int) {
		var buf [8]byte
		binary.LittleEndian.PutUint64(buf[:], uint64(v))
		h.Write(buf[:])
	}

	writeF(c.WRevert)
	writeF(c.WMomentum)
	writeF(c.WVol)
	writeF(c.SigmaFloor)
	writeF(c.Beta)
	writeF(c.Gamma)
	writeF(c.MonthlyDeployPct)
	writeF(c.DeviationMultiplier)
	writeF(c.ReleaseProfitMultiplier)
	writeF(c.ReleaseMaxPct)
	writeF(c.MicroReservePct)
	writeI(c.EMARevert)
	writeI(c.StdPeriod)
	writeI(c.EMAShort)
	writeI(c.EMALong)

	return h.Sum64()
}

// ---------------------------------------------------------------------------
// Evaluate
// ---------------------------------------------------------------------------

const fatalScore = -99999.0
const fatalDDThreshold = 0.88

func (s *SigmoidBTCEvolvable) Evaluate(ctx context.Context, gene Gene, plan EvaluablePlan) float64 {
	c := gene.(quant.Chromosome)

	spawn := quant.DefaultSpawnPoint
	if sp, ok := plan.Spawn.(quant.SpawnPoint); ok {
		spawn = sp
	}

	totalScore := 0.0

	for i, w := range plan.Windows {
		select {
		case <-ctx.Done():
			return fatalScore
		default:
		}

		bars, ok := w.Bars.([]quant.Bar)
		if !ok || len(bars) == 0 {
			return fatalScore
		}

		cfg := backtest.BacktestConfig{
			Chromosome:     c,
			Spawn:          spawn,
			InitialUSDT:    spawn.InitialUSDT,
			MonthlyInject:  0,
			FeeRate:        0.001,
			EvalStartIndex: w.EvalStartIdx,
		}

		result, err := backtest.RunBacktest(bars, cfg)
		if err != nil {
			return fatalScore
		}

		// Fatal drawdown → cascading short-circuit.
		if result.MaxDrawdown >= fatalDDThreshold {
			return fatalScore
		}

		// Compute alpha vs DCA baseline.
		var dcaROI, dcaDD float64
		if i < len(plan.DCABaselines) {
			dcaROI = plan.DCABaselines[i].ROI
			dcaDD = plan.DCABaselines[i].MaxDrawdown
		}

		alpha := result.ROI - dcaROI
		ddPenalty := 1.5 * math.Max(0, result.MaxDrawdown-dcaDD)
		sliceScore := alpha - ddPenalty

		totalScore += w.Weight * sliceScore
	}

	return totalScore
}

// ---------------------------------------------------------------------------
// DecodeElite / EncodeResult
// ---------------------------------------------------------------------------

func (s *SigmoidBTCEvolvable) DecodeElite(raw []byte) Gene {
	if len(raw) == 0 {
		return quant.DefaultSeedChromosome
	}

	// Try ParamPack envelope first.
	var pp sigmoid_btc.ParamPack
	if err := json.Unmarshal(raw, &pp); err == nil && pp.SigmoidBTCConfig != (quant.Chromosome{}) {
		return quant.ClampChromosome(pp.SigmoidBTCConfig)
	}

	// Try direct Chromosome.
	var c quant.Chromosome
	if err := json.Unmarshal(raw, &c); err == nil && c != (quant.Chromosome{}) {
		return quant.ClampChromosome(c)
	}

	return quant.DefaultSeedChromosome
}

func (s *SigmoidBTCEvolvable) EncodeResult(gene Gene, spawn interface{}) ([]byte, error) {
	c := gene.(quant.Chromosome)
	sp := quant.DefaultSpawnPoint
	if s, ok := spawn.(quant.SpawnPoint); ok {
		sp = s
	}
	pp := sigmoid_btc.ParamPack{
		SigmoidBTCConfig: c,
		SpawnPoint:       sp,
	}
	return json.Marshal(pp)
}

// ===========================================================================
// Helpers
// ===========================================================================

func randomInRange(rng RNG, b quant.GeneBounds) float64 {
	return b.Min + rng.Float64()*(b.Max-b.Min)
}

func randomIntInRange(rng RNG, b [2]int) int {
	return b[0] + rng.Intn(b[1]-b[0]+1)
}

func mutateFloat(val, prob, scale, step float64, rng RNG) float64 {
	if rng.Float64() < prob {
		val += rng.NormFloat64() * step * scale
	}
	return val
}

func mutateInt(val int, prob, scale, step float64, rng RNG) int {
	if rng.Float64() < prob {
		delta := rng.NormFloat64() * step * scale
		val += int(math.Round(delta))
	}
	return val
}
