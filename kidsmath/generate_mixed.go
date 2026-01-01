package kidsmath

import (
	"fmt"
	"math"
)

func generateMixedQuestion(grade Grade, difficulty Difficulty, rng RNG) Question {
	_, max := GetNumberRangeForGrade(grade)
	mods := GetDifficultyModifiers(difficulty)
	maxv := int(math.Max(1, math.Floor(float64(max)*mods.Scale)))

	pattern := rng.RandInt(0, 3)
	a := rng.RandInt(1, int(math.Max(1, math.Floor(math.Sqrt(float64(maxv))))))
	b := rng.RandInt(1, int(math.Max(1, math.Floor(math.Sqrt(float64(maxv))))))
	c := rng.RandInt(1, int(math.Max(1, math.Floor(math.Sqrt(float64(maxv))))))

	var text string
	var answer int
	switch pattern {
	case 0:
		answer = a*b - c
		text = fmt.Sprintf("(%d × %d) - %d = ?", a, b, c)
	case 1:
		answer = a*b + c
		text = fmt.Sprintf("(%d × %d) + %d = ?", a, b, c)
	case 2:
		answer = (a + b) * c
		text = fmt.Sprintf("(%d + %d) × %d = ?", a, b, c)
	case 3:
		// ensure non-negative
		aa := int(math.Max(float64(a), float64(b)))
		bb := int(math.Min(float64(a), float64(b)))
		answer = (aa - bb) * c
		text = fmt.Sprintf("(%d - %d) × %d = ?", aa, bb, c)
	}

	return Question{Text: text, Answer: answer, Operation: OpMixed, Operands: []int{a, b, c}, Grade: grade, Difficulty: difficulty}
}
