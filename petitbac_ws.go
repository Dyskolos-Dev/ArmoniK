package main

import (
	"log"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

var (
	petitBacRooms = make(map[string]*Session)
)

type Joueur struct {
	Username string
	Conn     *websocket.Conn
	Reponses map[string]string
	Votes    map[string]int // c le nb de vote recu par catégorie
	Score    int
}

type Session struct {
	RoomID      string
	Joueurs     []*Joueur
	Lettre      string
	LettreUse   []string
	IsStart     bool
	Phase       string
	ReponseRecu int
	VoteRecu    int
}

func PetitBacWSHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	sessionID := uuid.New().String()
	cookie, err := r.Cookie("session_id")
	username := ""
	if err == nil {
		username = sessionUsers[cookie.Value]
	}
	joueur := &Joueur{
		Username: username,
		Conn:     conn,
		Reponses: make(map[string]string),
		Votes:    make(map[string]int),
		Score:    0,
	}

	session := &Session{
		RoomID:      sessionID,
		Joueurs:     []*Joueur{joueur},
		Lettre:      "",
		LettreUse:   []string{},
		IsStart:     false,
		Phase:       "",
		ReponseRecu: 0,
		VoteRecu:    0,
	}
	LettreRandom(session)
	petitBacRooms[sessionID] = session

	conn.WriteJSON(WSMessage{Type: "connected", Payload: map[string]string{"username": username}})

	for {
		var msg WSMessage
		if conn.ReadJSON(&msg) != nil {
			break
		}

		if msg.Type == "start_game" {
			conn.WriteJSON(WSMessage{
				Type:    "game_started",
				Payload: map[string]string{"lettre": session.Lettre},
			})

		} else if msg.Type == "submit_answer" {
			data := msg.Payload.(map[string]interface{})

			artiste := data["artiste"].(string)
			album := data["album"].(string)
			groupe := data["groupe"].(string)
			instrument := data["instrument"].(string)
			featuring := data["featuring"].(string)

			joueur.Reponses["artiste"] = artiste
			joueur.Reponses["album"] = album
			joueur.Reponses["groupe"] = groupe
			joueur.Reponses["instrument"] = instrument
			joueur.Reponses["featuring"] = featuring
			session.ReponseRecu++

			if session.ReponseRecu == len(session.Joueurs) {
				reponses := make(map[string]map[string]string)
				for _, p := range session.Joueurs {
					reponses[p.Username] = p.Reponses
				}

				for _, p := range session.Joueurs {
					p.Conn.WriteJSON(WSMessage{
						Type: "votephase",
						Payload: map[string]interface{}{
							"all_answers": reponses,
							"lettre":      session.Lettre,
						},
					})
				}
			} else {
				conn.WriteJSON(WSMessage{
					Type: "attente",
					Payload: map[string]string{
						"message": "En attente des autres joueurs...",
					},
				})
			}

		} else if msg.Type == "vote_answer" {

			votes := msg.Payload.(map[string]interface{})

			for user, categories := range votes {
				cat := categories.(map[string]interface{})
				for c, vote := range cat {
					if vote.(bool) {
						for _, p := range session.Joueurs {
							if p.Username == user {
								p.Votes[c] += 1
								break
							}
						}
					}
				}
			}

			session.VoteRecu++

			if session.VoteRecu == len(session.Joueurs) {
				seuil := (len(session.Joueurs)*2 + 2) / 3
				for _, p := range session.Joueurs {
					if p.Votes["artiste"] >= seuil {
						p.Score += 10
					}
					if p.Votes["album"] >= seuil {
						p.Score += 10
					}
					if p.Votes["groupe"] >= seuil {
						p.Score += 10
					}
					if p.Votes["instrument"] >= seuil {
						p.Score += 10
					}
					if p.Votes["featuring"] >= seuil {
						p.Score += 10
					}
					p.Conn.WriteJSON(WSMessage{
						Type:    "game_result",
						Payload: map[string]interface{}{"score": p.Score},
					})
				}
			}
		}
	}
	delete(petitBacRooms, sessionID)
}
