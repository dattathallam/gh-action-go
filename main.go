package main

import (
	"fmt"
	"strings"

	"github.com/sethvargo/go-githubactions"
)

func main() {
	a := githubactions.New()

	text := a.GetInput("text")
	if text == "" {
		a.Fatalf("input 'text' is required")
	}

	words := strings.Fields(text)
	count := len(words)

	a.Infof("Input text1: %q", text)
	a.Infof("Word count1: %d", count)
	a.SetOutput("word-count", fmt.Sprintf("%d", count))
}
