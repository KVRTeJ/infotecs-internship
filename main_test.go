package main

import (
	"strings"
	"testing"
)

func TestProcess(t *testing.T) {
	s, n := transform("32140")
	if s != "KB3KB1KB" || n != 4 || !analyse("128") || analyse("32") || analyse("129") {
		t.Fatal(s, n)
	}
	if valid("") || valid("2a") || valid(strings.Repeat("9", 65)) || !valid("0") {
		t.Fatal("invalid input handling")
	}
}
