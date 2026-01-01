package kidsmath

import (
	"fmt"
	"regexp"
)

func MakeMissingOperandQuestion(q Question, rng RNG) Question {
	op := q.Operation
	if op == OpAdd || op == OpSub || op == OpMul || op == OpDiv {
		a := q.Operands[0]
		b := q.Operands[1]
		hideFirst := rng.RandInt(0, 1) == 0
		var text string
		var answer int
		symbol := map[Operation]string{OpAdd: "+", OpSub: "-", OpMul: "×", OpDiv: "÷"}[op]
		if hideFirst {
			text = fmt.Sprintf("? %s %d = %d", symbol, b, q.Answer)
			answer = a
		} else {
			text = fmt.Sprintf("%d %s ? = %d", a, symbol, q.Answer)
			answer = b
		}
		newQ := q
		newQ.Text = text
		newQ.Answer = answer
		return newQ
	}

	// For mixed or other forms, try to replace one operand token in text
	operandStrs := make([]string, len(q.Operands))
	for i, n := range q.Operands {
		operandStrs[i] = fmt.Sprintf("%d", n)
	}
	idx := rng.RandInt(0, max(0, len(operandStrs)-1))
	target := operandStrs[idx]
	escaped := regexp.QuoteMeta(target)
	re := regexp.MustCompile("\\b" + escaped + "\\b")
	newText := re.ReplaceAllString(q.Text, "?")
	if newText == q.Text {
		// fallback simple replace
		newText = replaceFirst(q.Text, target, "?")
	}
	newQ := q
	newQ.Text = newText
	newQ.Answer = atoi(target)
	return newQ
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func replaceFirst(s, old, new string) string {
	i := regexp.MustCompile(old).FindStringIndex(s)
	if i == nil {
		return s
	}
	return s[:i[0]] + new + s[i[1]:]
}

func atoi(s string) int { v := 0; fmt.Sscanf(s, "%d", &v); return v }
