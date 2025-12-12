package main

import (
	"math/rand"
	"strings"
)

func normalizeString(s string) string {
	s = strings.ToLower(s)
	s = strings.TrimSpace(s)

	result := ""
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			result += string(r)
		}
	}

	return result
}

func LettreRandom(session *Session) {
	char := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	result := string(char[rand.Intn(26)])

	for _, c := range session.LettreUse {
		if c == result {
			LettreRandom(session)
			return
		}
	}

	session.Lettre = result
	session.LettreUse = append(session.LettreUse, result)
}
