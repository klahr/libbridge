package main

import (
	"time"

	"golang.org/x/exp/rand"
)

func Shuffle[T any](s []T) {
	rand.Seed(uint64(time.Now().UnixNano()))
	for i := len(s) - 1; i > 0; i-- {
		j := rand.Intn(i + 1)
		s[i], s[j] = s[j], s[i]
	}
}
