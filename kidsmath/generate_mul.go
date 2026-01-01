package kidsmath

import "fmt"

func generateMulQuestion(grade Grade, difficulty Difficulty, rng RNG) Question {
	_, max := GetNumberRangeForGrade(grade)
	mods := GetDifficultyModifiers(difficulty)

	var a, b int
	if grade == Grade3 {
		a = rng.RandInt(1, 10)
		b = rng.RandInt(1, 10)
	} else if grade == Grade4 {
		a = rng.RandInt(10, 99)
		b = rng.RandInt(2, 9)
	} else {
		maxA := int(float64(max) * mods.Scale * 0.1)
		if maxA < 1 {
			maxA = 1
		}
		a = rng.RandInt(1, maxA)
		b = rng.RandInt(1, int(12*mods.Scale))
		if b < 1 {
			b = 1
		}
	}

	text := fmt.Sprintf("%d × %d = ?", a, b)
	return Question{Text: text, Answer: a * b, Operation: OpMul, Operands: []int{a, b}, Grade: grade, Difficulty: difficulty}
}
