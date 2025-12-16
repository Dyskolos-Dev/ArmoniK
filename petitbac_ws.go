package main

import (
	"log"
	"net/http"
	"sort"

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
	Votes    map[string]int
	Score    int
}

type Session struct {
	RoomID           string
	Joueurs          []*Joueur
	Lettre           string
	LettreUse        []string
	ReponseRecu      int
	VoteRecu         int
	ProchainRoundCpt int
	NbManche         int
	MancheActuelle   int
}

func PetitBacWSHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	code := r.URL.Query().Get("code")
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

	var session *Session
	var sessionID string

	if code != "" {
		sessionID = code
		var exists bool
		session, exists = petitBacRooms[code]
		if !exists {
			maxRounds := 3
			err := DB.QueryRow(`SELECT max_rounds FROM rooms WHERE code = ?`, code).Scan(&maxRounds)
			if err != nil {
				maxRounds = 3
			}
			session = &Session{
				RoomID:         code,
				Joueurs:        []*Joueur{},
				Lettre:         "",
				LettreUse:      []string{},
				ReponseRecu:    0,
				VoteRecu:       0,
				NbManche:       maxRounds,
				MancheActuelle: 1,
			}
			LettreRandom(session)
			petitBacRooms[code] = session
		}
		session.Joueurs = append(session.Joueurs, joueur)
	} else {
		sessionID = uuid.New().String()
		session = &Session{
			RoomID:         sessionID,
			Joueurs:        []*Joueur{joueur},
			Lettre:         "",
			LettreUse:      []string{},
			ReponseRecu:    0,
			VoteRecu:       0,
			NbManche:       3,
			MancheActuelle: 1,
		}
		LettreRandom(session)
		petitBacRooms[sessionID] = session
	}

	conn.WriteJSON(WSMessage{Type: "connected", Payload: map[string]string{"username": username}})

	for _, j := range session.Joueurs {
		j.Conn.WriteJSON(WSMessage{
			Type: "game_started",
			Payload: map[string]interface{}{
				"lettre":          session.Lettre,
				"manche_actuelle": session.MancheActuelle,
				"nb_manche":       session.NbManche,
			},
		})
	}

	for {
		var msg WSMessage
		if conn.ReadJSON(&msg) != nil {
			break
		}
		if msg.Type == "start_game" {
			for _, j := range session.Joueurs {
				j.Conn.WriteJSON(WSMessage{
					Type:    "game_started",
					Payload: map[string]string{"lettre": session.Lettre},
				})
			}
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

			if session.ReponseRecu >= 1 {
				for _, p := range session.Joueurs {
					p.Conn.WriteJSON(WSMessage{
						Type: "collect_answers",
						Payload: map[string]string{
							"message": "Collecte des réponses...",
						},
					})
				}
			}
		} else if msg.Type == "send_my_answers" {
			data := msg.Payload.(map[string]interface{})

			joueur.Reponses["artiste"] = data["artiste"].(string)
			joueur.Reponses["album"] = data["album"].(string)
			joueur.Reponses["groupe"] = data["groupe"].(string)
			joueur.Reponses["instrument"] = data["instrument"].(string)
			joueur.Reponses["featuring"] = data["featuring"].(string)
			session.VoteRecu++

			if session.VoteRecu >= len(session.Joueurs) {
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
				session.VoteRecu = 0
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
			if session.VoteRecu >= len(session.Joueurs) {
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
				}
				scoreboard := make([]map[string]interface{}, 0)
				for _, p := range session.Joueurs {
					scoreboard = append(scoreboard, map[string]interface{}{
						"username": p.Username,
						"score":    p.Score,
					})
				}

				sort.Slice(scoreboard, func(i, j int) bool {
					return scoreboard[i]["score"].(int) > scoreboard[j]["score"].(int)
				})

				for _, p := range session.Joueurs {
					p.Conn.WriteJSON(WSMessage{
						Type: "game_result",
						Payload: map[string]interface{}{
							"score":      p.Score,
							"scoreboard": scoreboard,
						},
					})
				}
			}

		} else if msg.Type == "next_round" {
			session.ProchainRoundCpt++
			if session.ProchainRoundCpt == len(session.Joueurs) {
				if session.MancheActuelle >= session.NbManche {
					scoreboard := make([]map[string]interface{}, 0)
					for _, p := range session.Joueurs {
						scoreboard = append(scoreboard, map[string]interface{}{
							"username": p.Username,
							"score":    p.Score,
						})
					}

					sort.Slice(scoreboard, func(i, j int) bool {
						return scoreboard[i]["score"].(int) > scoreboard[j]["score"].(int)
					})

					for _, j := range session.Joueurs {
						j.Conn.WriteJSON(WSMessage{
							Type: "game_ended",
							Payload: map[string]interface{}{
								"scoreboard": scoreboard,
							},
						})
					}
				} else {
					session.MancheActuelle++
					session.ReponseRecu = 0
					session.VoteRecu = 0
					session.ProchainRoundCpt = 0
					for _, p := range session.Joueurs {
						p.Reponses = make(map[string]string)
						p.Votes = make(map[string]int)
					}
					LettreRandom(session)

					for _, j := range session.Joueurs {
						j.Conn.WriteJSON(WSMessage{
							Type: "game_started",
							Payload: map[string]interface{}{
								"lettre":          session.Lettre,
								"manche_actuelle": session.MancheActuelle,
								"nb_manche":       session.NbManche,
							},
						})
					}
				}
			} else {
				conn.WriteJSON(WSMessage{
					Type: "waiting_next_round",
					Payload: map[string]interface{}{
						"ready": session.ProchainRoundCpt,
						"total": len(session.Joueurs),
					},
				})
			}
		}
	}

	newJoueurs := []*Joueur{}
	for _, j := range session.Joueurs {
		if j.Username != username {
			newJoueurs = append(newJoueurs, j)
		}
	}
	session.Joueurs = newJoueurs

	if len(session.Joueurs) == 0 {
		delete(petitBacRooms, sessionID)
	}
}
