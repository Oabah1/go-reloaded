package main

import (
	"strconv"
	"strings"
)

func HandleCases(s string) string {
	w := strings.Fields(s)
	for i := 0; i < len(w); i++ {
		if w[i] == "(up)" {
			w[i-1] = strings.ToUpper(w[i-1])
			w = append(w[:i], w[i+1:]...)
			i--
		}
		if w[i] == "(low)" {
			w[i-1] = strings.ToLower(w[i-1])
			w = append(w[:i], w[i+1:]...)
			i--
		}
		if w[i] == "(cap)" {
			w[i-1] = strings.ToUpper(w[i-1][:1]) + strings.ToLower(w[i-1][1:])
			w = append(w[:i], w[i+1:]...)
			i--
		}
		if strings.HasPrefix(w[i], "(") && i+1 < len(w) {
			index := strings.TrimRight(w[i+1], ")")
			num, err := strconv.Atoi(index)
			if err == nil {
				for j := 1; j <= num && i-j >= 0; j++ {
					if strings.Contains(w[i], "up") {
						w[i-j] = strings.ToUpper(w[i-j])
					}
					if strings.Contains(w[i], "low") {
						w[i-j] = strings.ToLower(w[i-j])
					}
					if strings.Contains(w[i], "cap") {
						w[i-j] = strings.ToUpper(w[i-j][:1]) + strings.ToLower(w[i-j][1:])
					}
				}
				w = append(w[:i], w[i+2:]...)
				i--
			}
		}
	}
	return strings.Join(w, " ")
}

// func main() {
// 	fmt.Println(HandleCases(" Ready, set, go (up) !"))
// }
