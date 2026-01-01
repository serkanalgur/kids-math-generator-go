// Package kidsmath generates grade-appropriate math questions for children.
//
// The API is deterministic when a seed is provided via the Options.Seed pointer.
package kidsmath

// Grade represents school grade 1..6
type Grade int

const (
	Grade1 Grade = 1
	Grade2 Grade = 2
	Grade3 Grade = 3
	Grade4 Grade = 4
	Grade5 Grade = 5
	Grade6 Grade = 6
)

// Operation types
type Operation string

const (
	OpAdd   Operation = "add"
	OpSub   Operation = "sub"
	OpMul   Operation = "mul"
	OpDiv   Operation = "div"
	OpMixed Operation = "mixed"
)

// Difficulty types
type Difficulty string

const (
	DifficultyEasy     Difficulty = "easy"
	DifficultyMedium   Difficulty = "medium"
	DifficultyHard     Difficulty = "hard"
	DifficultyVeryHard Difficulty = "veryHard"
)

// Question holds a generated question
type Question struct {
	Text       string     `json:"text"`
	Answer     int        `json:"answer"`
	Operation  Operation  `json:"operation"`
	Operands   []int      `json:"operands"`
	Grade      Grade      `json:"grade"`
	Difficulty Difficulty `json:"difficulty"`
}

// Options for GenerateQuestion
type Options struct {
	Grade      Grade
	Operation  Operation  // optional: empty means pick one
	Difficulty Difficulty // optional: defaults to easy
	Seed       *int       // optional
}
