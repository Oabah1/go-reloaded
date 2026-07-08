package main

import "strings"

func FixArticle(s string) string {
	w := strings.Fields(s)
	for i := 1; i < len(w); i++ {
		if w[i] == "a" && strings.ContainsAny(w[i+1][:1], "aeiouhAEIOUH") {
			w[i] = "an"
		}
		if w[i] == "A" && strings.ContainsAny(w[i+1][:1], "aeiouhAEIOUH") {
			w[i] = "An"
		}
	}
	return strings.Join(w, " ")
}
