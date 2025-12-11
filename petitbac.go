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
	i := rand.Intn(26)
	result := string(char[i])
	for i := 0; i < len(session.LettreUse); i++ {
		if session.LettreUse[i] == result {
			LettreRandom(session)
		} else {
			session.Lettre = result
		}
	}
}
