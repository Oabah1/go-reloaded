package main

import (
	"regexp"
	"strings"
)

func FixQuote(s string) string {
	s = strings.TrimSpace(s)
	pattern1 := regexp.MustCompile(`'\s*(.*?)\s*'`)
	s = pattern1.ReplaceAllString(s, "'$1'")

	pattern2 := regexp.MustCompile(`"\s*(.*?)\s*"`)
	s = pattern2.ReplaceAllString(s, `"$1"`)
	return strings.TrimSpace(s)

}
