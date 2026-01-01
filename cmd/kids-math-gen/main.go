package main

import (
	"flag"
	"fmt"
	"github.com/serkanalgur/kids-math-generator-go/kidsmath"
)

func main() {
	grade := flag.Int("grade", 3, "grade 1..6")
	op := flag.String("op", "", "operation: add, sub, mul, div, mixed (optional)")
	diff := flag.String("difficulty", string(kidsmath.DifficultyEasy), "difficulty: easy, medium, hard, veryHard")
	seed := flag.Int("seed", 0, "seed (0 for nondeterministic)")
	flag.Parse()

	var seedPtr *int
	if *seed != 0 {
		seedPtr = seed
	}
	var opVal kidsmath.Operation
	if *op != "" {
		opVal = kidsmath.Operation(*op)
	}

	q := kidsmath.GenerateQuestion(kidsmath.Options{Grade: kidsmath.Grade(*grade), Operation: opVal, Difficulty: kidsmath.Difficulty(*diff), Seed: seedPtr})
	fmt.Println(q.Text, "→", q.Answer)
}
