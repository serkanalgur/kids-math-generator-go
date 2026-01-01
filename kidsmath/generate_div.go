package kidsmath

import (
	"fmt"
	"math"
)

func generateDivQuestion(grade Grade, difficulty Difficulty, rng RNG) Question {
	_, max := GetNumberRangeForGrade(grade)
	mods := GetDifficultyModifiers(difficulty)

	if grade == Grade3 {
		b := rng.RandInt(1, 10)
		answer := rng.RandInt(1, 10)
		a := b * answer
		return Question{Text: fmt.Sprintf("%d ÷ %d = ?", a, b), Answer: answer, Operation: OpDiv, Operands: []int{a, b}, Grade: grade, Difficulty: difficulty}
	}

	maxDivisor := int(float64(max) * mods.Scale * 0.01)
	if maxDivisor < 1 {
		maxDivisor = 1
	}
	divisor := rng.RandInt(1, maxDivisor)

	quotient := rng.RandInt(0, int(float64(max)*mods.Scale*0.01))
	if quotient < 0 {
		quotient = 0
	}
	dividend := divisor * quotient

	if mods.AllowRemainder {
		dividend += rng.RandInt(0, int(math.Max(0, float64(divisor-1))))
	}

	return Question{Text: fmt.Sprintf("%d ÷ %d = ?", dividend, divisor), Answer: dividend / divisor, Operation: OpDiv, Operands: []int{dividend, divisor}, Grade: grade, Difficulty: difficulty}
}
