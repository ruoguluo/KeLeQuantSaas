package sigmoid_btc

import (
	"encoding/json"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/quant"
)

// Params holds the fully-decoded parameters for the sigmoid-btc strategy.
type Params struct {
	Chromosome quant.Chromosome
	Spawn      quant.SpawnPoint
}

// ParamPack is the JSON-serialisable envelope for strategy configuration.
type ParamPack struct {
	SigmoidBTCConfig quant.Chromosome `json:"sigmoid_btc_config"`
	SpawnPoint       quant.SpawnPoint `json:"spawn_point"`
}

// DecodeParams unmarshals raw JSON into Params.
// Returns default values when raw is nil, empty, or invalid.
func DecodeParams(raw []byte) Params {
	if len(raw) == 0 {
		return defaultParams()
	}
	var pp ParamPack
	if err := json.Unmarshal(raw, &pp); err != nil {
		return defaultParams()
	}
	return Params{
		Chromosome: quant.ClampChromosome(pp.SigmoidBTCConfig),
		Spawn:      pp.SpawnPoint,
	}
}

// EncodeParams serialises Params to JSON.
func EncodeParams(p Params) ([]byte, error) {
	pp := ParamPack{
		SigmoidBTCConfig: p.Chromosome,
		SpawnPoint:       p.Spawn,
	}
	return json.Marshal(pp)
}

func defaultParams() Params {
	return Params{
		Chromosome: quant.DefaultSeedChromosome,
		Spawn:      quant.DefaultSpawnPoint,
	}
}
