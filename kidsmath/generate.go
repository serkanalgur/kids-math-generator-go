package kidsmath

func GenerateQuestion(opts Options) Question {
	grade := opts.Grade
	difficulty := opts.Difficulty
	if difficulty == "" {
		difficulty = DifficultyEasy
	}
	rng := MakeRng(opts.Seed)
	mods := GetDifficultyModifiers(difficulty)

	var op Operation
	if opts.Operation != "" {
		op = opts.Operation
	} else {
		if grade >= Grade5 && mods.AllowMixed && rng.Rand() < 0.25 {
			op = OpMixed
		} else {
			choices := []Operation{OpAdd, OpSub, OpMul, OpDiv}
			idx := int(rng.Rand() * float64(len(choices)))
			op = choices[idx]
		}
	}

	var q Question
	switch op {
	case OpAdd:
		q = generateAddQuestion(grade, difficulty, rng)
	case OpSub:
		q = generateSubQuestion(grade, difficulty, rng)
	case OpMul:
		q = generateMulQuestion(grade, difficulty, rng)
	case OpDiv:
		q = generateDivQuestion(grade, difficulty, rng)
	case OpMixed:
		q = generateMixedQuestion(grade, difficulty, rng)
	default:
		panic("unsupported operation")
	}

	if grade >= Grade6 && mods.AllowMissingOperand && rng.RandInt(1, 100) <= 20 {
		q = MakeMissingOperandQuestion(q, rng)
	}

	return q
}
