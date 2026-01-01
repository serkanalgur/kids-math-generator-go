package kidsmath

// DifficultyModifiers controls scaling and which features are allowed
type DifficultyModifiers struct {
	Scale               float64
	AllowCarry          bool
	AllowRemainder      bool
	AllowMissingOperand bool
	AllowMixed          bool
}

func GetDifficultyModifiers(d Difficulty) DifficultyModifiers {
	switch d {
	case DifficultyEasy:
		return DifficultyModifiers{Scale: 0.2, AllowCarry: false, AllowRemainder: false, AllowMissingOperand: false, AllowMixed: false}
	case DifficultyMedium:
		return DifficultyModifiers{Scale: 0.5, AllowCarry: true, AllowRemainder: false, AllowMissingOperand: false, AllowMixed: false}
	case DifficultyHard:
		return DifficultyModifiers{Scale: 0.85, AllowCarry: true, AllowRemainder: true, AllowMissingOperand: true, AllowMixed: true}
	case DifficultyVeryHard:
		return DifficultyModifiers{Scale: 1.0, AllowCarry: true, AllowRemainder: true, AllowMissingOperand: true, AllowMixed: true}
	default:
		return DifficultyModifiers{Scale: 0.5, AllowCarry: true, AllowRemainder: false, AllowMissingOperand: false, AllowMixed: false}
	}
}

func GetNumberRangeForGrade(g Grade) (min int, max int) {
	switch g {
	case Grade1:
		return 0, 20
	case Grade2:
		return 0, 100
	case Grade3:
		return 0, 100
	case Grade4:
		return 0, 1000
	case Grade5:
		return 0, 10000
	case Grade6:
		return 0, 100000
	default:
		return 0, 100
	}
}
