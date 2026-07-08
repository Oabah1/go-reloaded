package main

import (
	"strconv"
	"strings"
)

func HandleHexBin(s string) string {
	w := strings.Fields(s)
	for i := 1; i < len(w); i++ {
		if w[i] == "(hex)" {
			dec, err := strconv.ParseInt(w[i-1], 16, 64)
			if err == nil {
				w[i-1] = strconv.FormatInt(dec, 10)
				w = append(w[:i], w[i+1:]...)
				i--
			}
		}
		if w[i] == "(bin)" {
			dec, err := strconv.ParseInt(w[i-1], 2, 64)
			if err == nil {
				w[i-1] = strconv.FormatInt(dec, 10)
				w = append(w[:i], w[i+1:]...)
				i--
			}
		}
	}
	return strings.Join(w, " ")
}
