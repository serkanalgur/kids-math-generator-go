package kidsmath

import (
	"math"
	"math/rand"
	"time"
)

// RNG provides random helpers
type RNG struct {
	base func() float64
}

// Rand returns a float64 in [0,1)
func (r RNG) Rand() float64 { return r.base() }

// RandInt returns an int between min and max inclusive
func (r RNG) RandInt(min, max int) int {
	if min > max {
		panic("min > max")
	}
	return int(math.Floor(r.base()*float64(max-min+1))) + min
}

// createSeededPRNG replicates the LCG used in the TS version when a seed is provided
func createSeededPRNG(seed *int) func() float64 {
	if seed == nil {
		// Use math/rand's global source seeded by time
		r := rand.New(rand.NewSource(time.Now().UnixNano()))
		return r.Float64
	}
	state := uint32(*seed)
	return func() float64 {
		// LCG (Numerical Recipes)
		state = (state*1664525 + 1013904223) & 0xFFFFFFFF
		return float64(state) / 4294967296.0
	}
}

// MakeRng creates an RNG. If seed==nil it will use a non-deterministic source.
func MakeRng(seed *int) RNG {
	return RNG{base: createSeededPRNG(seed)}
}
