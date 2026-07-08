package main

import (
	"regexp"
	"strings"
)

func FixPunctuation(s string) string {
	s = strings.TrimSpace(s)
	pattern := regexp.MustCompile(`\s*([,.;:'?!]+)`)
	s = pattern.ReplaceAllString(s, "$1 ")

	pattern3 := regexp.MustCompile(`([,.;:'?!]+)([a-aA-Z])`)
	s = pattern3.ReplaceAllString(s, "$1 $2")
	return strings.TrimSpace(s)
}
