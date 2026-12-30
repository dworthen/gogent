package util

import (
	"fmt"
	"strings"
)

func TruncateMiddle(s string, limit int, middleText func(truncatedChars int) string) string {
	r := []rune(s)
	if limit <= 0 || len(r) <= limit {
		return s
	}
	half := limit / 2
	return string(r[:half]) +
		fmt.Sprintf("\n%s\n", middleText(len(r)-2*half)) +
		string(r[len(r)-half:])
}

func TruncateMiddleLines(s string, limit int, middleText func(truncatedLines int) string) string {
	lines := strings.Split(s, "\n")
	if limit <= 0 || len(lines) <= limit {
		return s
	}
	half := limit / 2
	return strings.Join(lines[:half], "\n") +
		fmt.Sprintf("\n%s\n", middleText(len(lines)-2*half)) +
		strings.Join(lines[len(lines)-half:], "\n")
}

func Clip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}
