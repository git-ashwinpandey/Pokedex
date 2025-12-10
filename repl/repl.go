package repl

import (
	"strings"
)

func CleanInput(text string) []string {
	text = strings.ToLower(text)
	text = strings.TrimSpace(text)
	textSplit := strings.Fields(text)
	return textSplit
}