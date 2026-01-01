package kidsmath

import "fmt"

func generateSubQuestion(grade Grade, difficulty Difficulty, rng RNG) Question {
	min, max := GetNumberRangeForGrade(grade)
	mods := GetDifficultyModifiers(difficulty)
	maxVal := max
	if maxVal < min {
		maxVal = min
	}
	scaled := int(float64(maxVal) * mods.Scale)
	if scaled < min {
		scaled = min
	}

	a := rng.RandInt(min, scaled)
	b := rng.RandInt(min, scaled)
	if grade < 5 {
		if a < b {
			a, b = b, a
		}
	}

	text := fmt.Sprintf("%d - %d = ?", a, b)
	return Question{Text: text, Answer: a - b, Operation: OpSub, Operands: []int{a, b}, Grade: grade, Difficulty: difficulty}
}
