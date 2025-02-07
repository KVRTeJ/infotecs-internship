package main

import (
	"strconv"
	"strings"
)

func transform(s string) (string, int) {
	var count [10]int
	for _, c := range s {
		count[c-'0']++
	}
	var b strings.Builder
	sum := 0
	for i := 9; i >= 0; i-- {
		for j := 0; j < count[i]; j++ {
			if i%2 == 0 {
				b.WriteString("KB")
			} else {
				b.WriteByte(byte(i) + '0')
				sum += i
			}
		}
	}
	return b.String(), sum
}
func analyse(s string) bool { n, e := strconv.Atoi(s); return e == nil && len(s) > 2 && n%32 == 0 }

var client, server func()

func main() {
	if client != nil {
		client()
	}
}
