package simulator

import (
	"main/configs"
	"main/internal/scheme"
	"math"
)

type SimulationMeta struct {
	atomFlux                        float64
	r1                              float64
	r2                              float64
	r3                              float64
	r4                              float64
	r5                              float64
	r6                              float64
	r7                              float64
	recombinationProbabilityOnSSite float64
	recombinationProbabilityOnFSite float64
}

// RateByID returns an evaluated rate from scheme YAML (r1–r7).
func (m SimulationMeta) RateByID(id string) float64 {
	switch id {
	case "r1":
		return m.r1
	case "r2":
		return m.r2
	case "r3":
		return m.r3
	case "r4":
		return m.r4
	case "r5":
		return m.r5
	case "r6":
		return m.r6
	case "r7":
		return m.r7
	default:
		return 0
	}
}

func Fill(element configs.Element, constants configs.Constants, temperature float64) SimulationMeta {
	atomFlux := calculateAtomFlux(element, temperature)
	stickF := element.EffectiveStickF()
	stickS := element.EffectiveStickS()
	r1 := calcR1(constants, atomFlux, stickF)
	r2 := calcR2(element, temperature)
	r3 := calcR3(constants, atomFlux, stickS)
	r4 := calcR4(element, temperature, r3)
	r5 := calcR5(element, temperature)
	r6 := calcR6(element, temperature, r5)
	r7 := calcR7(element, temperature, r5)

	recombinationProbabilityOnSSite := calcRecombinationProbabilityOnSSite(element, temperature)
	recombinationProbabilityOnFSite := calcRecombinationProbabilityOnFSite(element, temperature)

	return SimulationMeta{
		atomFlux: atomFlux,
		r1:       r1,
		r2:       r2,
		r3:       r3,
		r4:       r4,
		r5:       r5,
		r6:       r6,
		r7:       r7,

		recombinationProbabilityOnSSite: recombinationProbabilityOnSSite,
		recombinationProbabilityOnFSite: recombinationProbabilityOnFSite,
	}
}

func calculateAtomFlux(element configs.Element, temperature float64) float64 {
	const atomMass = 1.66035e-27

	v := math.Sqrt((8*1.38*1e-23*temperature)/(math.Pi*element.Mass*atomMass)) * 1e+2
	atomFlux := 0.25 * v * element.AgDensity
	return atomFlux
}

func calcR1(constants configs.Constants, atomFlux float64, stickF float64) float64 {
	return stickF * atomFlux / (constants.FDensity + constants.SDensity)
}

func calcR2(element configs.Element, temperature float64) float64 {
	r2 := math.Exp(-(element.Edes / (8.31 * temperature))) * element.Vdes
	return r2
}

func calcR3(constants configs.Constants, atomFlux float64, stickS float64) float64 {
	return stickS * atomFlux / (constants.FDensity + constants.SDensity)
}

func calcR4(element configs.Element, temperature float64, r3 float64) float64 {
	r4 := math.Exp(-element.Er/(8.31*temperature)) * r3
	return r4
}

func calcR5(element configs.Element, temperature float64) float64 {
	r5 := math.Exp(-(element.Edif / (8.31 * temperature))) * element.Vdif
	return r5
}

func calcR6(element configs.Element, temperature float64, r5 float64) float64 {
	return math.Exp(-element.EffectiveErlhS()/(8.31*temperature)) * r5
}

func calcR7(element configs.Element, temperature float64, r5 float64) float64 {
	return math.Exp(-element.EffectiveErlhF()/(8.31*temperature)) * r5
}

// TODO: для разных элементов добавить
func calcRecombinationProbabilityOnSSite(element configs.Element, temperature float64) float64 {
	return math.Exp(-element.EffectiveErlhS() / (8.31 * float64(temperature)))
}

func calcRecombinationProbabilityOnFSite(element configs.Element, temperature float64) float64 {
	return math.Exp(-element.EffectiveErlhF() / (8.31 * float64(temperature)))
}

// FillFromScheme builds SimulationMeta from an external scheme (variant A).
// Uses the same atomFlux formula as Fill; rates and probabilities come from scheme.Eval.
func FillFromScheme(sch *scheme.Scheme, element configs.Element, constants configs.Constants, temperature float64) (SimulationMeta, error) {
	atomFlux := calculateAtomFlux(element, temperature)
	ctx := &scheme.EvalContext{
		F_density: constants.FDensity,
		S_density: constants.SDensity,
		T:         temperature,
		AtomFlux:  atomFlux,
		Edes:      element.Edes,
		Edif:      element.Edif,
		Vdes:      element.Vdes,
		Vdif:      element.Vdif,
		Er:        element.Er,
		Erlh:      element.Erlh,
		ErlhS:     element.EffectiveErlhS(),
		ErlhF:     element.EffectiveErlhF(),
		StickF:    element.EffectiveStickF(),
		StickS:    element.EffectiveStickS(),
	}
	cr, err := sch.Eval(ctx)
	if err != nil {
		return SimulationMeta{}, err
	}
	stickF := element.EffectiveStickF()
	stickS := element.EffectiveStickS()
	if stickF != 1 || stickS != 1 {
		cr.R1 *= stickF
		cr.R3 *= stickS
	}
	// r6, r7 are used in reporting (calcProbabilitySLh/FLh); derive from r5 and probs.
	r6 := cr.ProbRecombS * cr.R5
	r7 := cr.ProbRecombF * cr.R5
	return SimulationMeta{
		atomFlux:                        cr.AtomFlux,
		r1:                              cr.R1,
		r2:                              cr.R2,
		r3:                              cr.R3,
		r4:                              cr.R4,
		r5:                              cr.R5,
		r6:                              r6,
		r7:                              r7,
		recombinationProbabilityOnSSite: cr.ProbRecombS,
		recombinationProbabilityOnFSite: cr.ProbRecombF,
	}, nil
}
