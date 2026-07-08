package main

import "strings"

func ProcessText(text string) string {
	line := strings.Split(text, "\n")
	for i := range line {
		line[i] = HandleHexBin(line[i])
		line[i] = HandleCases(line[i])
		line[i] = FixPunctuation(line[i])

		line[i] = FixQuote(line[i])
		line[i] = FixArticle(line[i])

	}
	return strings.Join(line, "\n")
}
