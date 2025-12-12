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

func CodeRandom() string {
	char := "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	var result string
	for i := 0; i < 6; i++ {
		index := rand.Intn(36)
		result += string(char[index])
	}
	var CodeIsUsed string
	DB.QueryRow(`SELECT code FROM rooms WHERE code = ?;`, result).Scan(&CodeIsUsed)
	if len(CodeIsUsed) > 0 {
		return CodeRandom()
	}
	return result
}

func generateSessionID() string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, 32)
	for i := range result {
		result[i] = chars[rand.Intn(len(chars))]
	}
	return string(result)
}
