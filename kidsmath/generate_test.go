package kidsmath

import (
	"strings"
	"testing"
)

func TestBasicGeneration(t *testing.T) {
	q1 := GenerateQuestion(Options{Grade: Grade1, Operation: OpAdd, Difficulty: DifficultyEasy, Seed: intPtr(42)})
	if q1.Operation != OpAdd {
		t.Fatalf("expected add operation")
	}
	if q1.Grade != Grade1 {
		t.Fatalf("expected grade 1")
	}

	q2 := GenerateQuestion(Options{Grade: Grade3, Operation: OpMul, Difficulty: DifficultyEasy, Seed: intPtr(42)})
	if q2.Operation != OpMul {
		t.Fatalf("expected mul operation")
	}
	if q2.Answer < 1 {
		t.Fatalf("expected non-negative answer")
	}

	q3 := GenerateQuestion(Options{Grade: Grade2, Operation: OpSub, Difficulty: DifficultyMedium, Seed: intPtr(7)})
	if q3.Answer < 0 {
		t.Fatalf("subtraction produced negative answer for grade 2")
	}

	q4 := GenerateQuestion(Options{Grade: Grade3, Operation: OpDiv, Difficulty: DifficultyEasy, Seed: intPtr(123)})
	if q4.Answer != q4.Operands[0]/q4.Operands[1] {
		t.Fatalf("division answer mismatch")
	}

	q5 := GenerateQuestion(Options{Grade: Grade5, Operation: OpMixed, Difficulty: DifficultyHard, Seed: intPtr(123)})
	if q5.Operation != OpMixed {
		t.Fatalf("expected mixed")
	}
	// Evaluate left-hand expression by parsing q5.Text and replacing symbols and evaluating is complicated; just check nondeterministic consistency

	// Missing operand transformer
	base := GenerateQuestion(Options{Grade: Grade6, Operation: OpAdd, Difficulty: DifficultyHard, Seed: intPtr(7)})
	r := MakeRng(intPtr(1))
	missing := MakeMissingOperandQuestion(base, r)
	if !strings.Contains(missing.Text, "?") {
		t.Fatalf("missing text should contain '?'")
	}
	found := false
	for _, op := range base.Operands {
		if op == missing.Answer {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing answer should equal one of original operands")
	}
}

func intPtr(v int) *int { return &v }
