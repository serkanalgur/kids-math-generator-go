package kidsmath

import "fmt"

func generateAddQuestion(grade Grade, difficulty Difficulty, rng RNG) Question {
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
	if !mods.AllowCarry {
		for ((a % 10) + (b % 10)) >= 10 {
			b = rng.RandInt(min, scaled)
		}
	}
	text := formatAdd(a, b)
	return Question{Text: text, Answer: a + b, Operation: OpAdd, Operands: []int{a, b}, Grade: grade, Difficulty: difficulty}
}

func formatAdd(a, b int) string { return sprintf("%d + %d = ?", a, b) }

func sprintf(format string, a ...interface{}) string { return fmt.Sprintf(format, a...) }
