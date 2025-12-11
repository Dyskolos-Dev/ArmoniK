package main

import "math/rand"

type Reponse struct {
	Artiste    string
	Album      string
	Groupe     string
	Instrument string
	Featuring  string
}

func LettreRandom(session *Session) {
	char := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	result := string(char[rand.Intn(26)])

	for _, used := range session.LettreUse {
		if used == result {
			LettreRandom(session)
			return
		}
	}

	session.Lettre = result
	session.LettreUse = append(session.LettreUse, result)
}
