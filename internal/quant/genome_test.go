package quant

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestClampChromosome_WithinBounds(t *testing.T) {
	// Default seed should be unchanged after clamping
	clamped := ClampChromosome(DefaultSeedChromosome)
	assert.Equal(t, DefaultSeedChromosome, clamped)
}

func TestClampChromosome_FixesOutOfBounds(t *testing.T) {
	c := Chromosome{
		WRevert:                 10.0, // max 2
		WMomentum:               -1.0, // min 0
		WVol:                    1.0,  // max 0
		EMARevert:               200,  // max 100
		StdPeriod:               1,    // min 5
		EMAShort:                9,
		EMALong:                 26,
		SigmaFloor:              0.005,
		Beta:                    1.0,
		Gamma:                   0.5,
		MonthlyDeployPct:        0.10,
		DeviationMultiplier:     1.5,
		ReleaseProfitMultiplier: 2.0,
		ReleaseMaxPct:           0.10,
		MicroReservePct:         0.05,
	}
	clamped := ClampChromosome(c)
	assert.Equal(t, 2.0, clamped.WRevert)
	assert.Equal(t, 0.0, clamped.WMomentum)
	assert.Equal(t, 0.0, clamped.WVol)
	assert.Equal(t, 100, clamped.EMARevert)
	assert.Equal(t, 5, clamped.StdPeriod)
}

func TestClampChromosome_FixesEMAOrdering(t *testing.T) {
	c := DefaultSeedChromosome
	c.EMAShort = 30
	c.EMALong = 20
	clamped := ClampChromosome(c)
	assert.Less(t, clamped.EMAShort, clamped.EMALong)
}

func TestDefaultSeedChromosome_IsValid(t *testing.T) {
	// Clamping the default should be idempotent
	clamped := ClampChromosome(DefaultSeedChromosome)
	doubleClamped := ClampChromosome(clamped)
	assert.Equal(t, clamped, doubleClamped)
}

func TestDefaultSpawnPoint_HasReasonableValues(t *testing.T) {
	assert.Greater(t, DefaultSpawnPoint.InitialUSDT, 0.0)
	assert.GreaterOrEqual(t, DefaultSpawnPoint.InitialDeadBTC, 0.0)
	assert.GreaterOrEqual(t, DefaultSpawnPoint.InitialFloatBTC, 0.0)
	assert.GreaterOrEqual(t, DefaultSpawnPoint.ColdSealedBTC, 0.0)
}
