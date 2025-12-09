package main

import "math/rand"

func LettreRandom() string {
	alpha := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	c := rand.Intn(len(alpha))
	return string(alpha[c])
}
