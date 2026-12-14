package main

import (
	"fmt"

	"github.com/bossmerej-ship-it/ap1-assignment1/task1/isbn"
)

func main() {
	isbns := []string{
		"0306406152",
		"0-306-40615-2",
		"0306406153",
		"123456789X",
		"123456789x",
		"1234567890",
		"030640615",
	}

	for _, s := range isbns {
		status := "invalid"
		if isbn.Valid10(s) {
			status = "valid"
		}
		fmt.Printf("%-14s %s\n", s, status)
	}

	prefixes := []string{
		"030640615",
		"123456789",
		"12345678",
	}

	for _, p := range prefixes {
		cd, ok := isbn.CheckDigit(p)
		if !ok {
			fmt.Printf("check digit for %s: invalid input\n", p)
		} else {
			fmt.Printf("check digit for %s is %c\n", p, cd)
		}
	}
}