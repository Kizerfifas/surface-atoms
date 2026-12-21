package configs

// EffectiveErlhS returns the L–H barrier on S-centres (falls back to erlh).
func (e Element) EffectiveErlhS() float64 {
	if e.ErlhS != nil {
		return *e.ErlhS
	}
	return e.Erlh
}

// EffectiveErlhF returns the L–H barrier on F-centres (falls back to erlh).
func (e Element) EffectiveErlhF() float64 {
	if e.ErlhF != nil {
		return *e.ErlhF
	}
	return e.Erlh
}

// EffectiveStickF returns the sticking coefficient on F-centres (default 1).
func (e Element) EffectiveStickF() float64 {
	if e.StickF != nil {
		return *e.StickF
	}
	return 1
}

// EffectiveStickS returns the sticking coefficient on S-centres (default 1).
func (e Element) EffectiveStickS() float64 {
	if e.StickS != nil {
		return *e.StickS
	}
	return 1
}