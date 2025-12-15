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
	RoomID           string
	Joueurs          []*Joueur
	Lettre           string
	LettreUse        []string
	ReponseRecu      int
	VoteRecu         int
	ProchainRoundCpt int
	MaxRounds        int
	CurrentRound     int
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
			session = &Session{
				RoomID:       code,
				Joueurs:      []*Joueur{},
				Lettre:       "",
				LettreUse:    []string{},
				ReponseRecu:  0,
				VoteRecu:     0,
				MaxRounds:    5,
				CurrentRound: 1,
			}
			LettreRandom(session)
			petitBacRooms[code] = session
		}
		session.Joueurs = append(session.Joueurs, joueur)
	} else {
		sessionID = uuid.New().String()
		session = &Session{
			RoomID:       sessionID,
			Joueurs:      []*Joueur{joueur},
			Lettre:       "",
			LettreUse:    []string{},
			ReponseRecu:  0,
			VoteRecu:     0,
			MaxRounds:    5,
			CurrentRound: 1,
		}
		LettreRandom(session)
		petitBacRooms[sessionID] = session
	}

	conn.WriteJSON(WSMessage{Type: "connected", Payload: map[string]string{"username": username}})

	for _, j := range session.Joueurs {
		j.Conn.WriteJSON(WSMessage{
			Type:    "game_started",
			Payload: map[string]string{"lettre": session.Lettre},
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

		} else if msg.Type == "next_round" {
			session.ProchainRoundCpt++

			if session.ProchainRoundCpt == len(session.Joueurs) {
				session.CurrentRound++

				// Vérifier si c'est la dernière manche
				if session.CurrentRound > session.MaxRounds {
					// Scoreboard final
					type PlayerScore struct {
						Username string `json:"username"`
						Score    int    `json:"score"`
						Rank     int    `json:"rank"`
					}

					scores := []PlayerScore{}
					for _, p := range session.Joueurs {
						scores = append(scores, PlayerScore{
							Username: p.Username,
							Score:    p.Score,
						})
					}

					// Trier par score décroissant
					for i := 0; i < len(scores); i++ {
						for j := i + 1; j < len(scores); j++ {
							if scores[j].Score > scores[i].Score {
								scores[i], scores[j] = scores[j], scores[i]
							}
						}
					}

					// Assigner les rangs
					for i := range scores {
						scores[i].Rank = i + 1
					}

					// Envoyer le scoreboard final à tous
					for _, j := range session.Joueurs {
						j.Conn.WriteJSON(WSMessage{
							Type:    "final_scoreboard",
							Payload: map[string]interface{}{"scoreboard": scores},
						})
					}
				} else {
					// Continuer avec une nouvelle manche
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
							Payload: map[string]string{
								"lettre": session.Lettre,
								"round":  string(rune(session.CurrentRound + '0')),
								"total":  string(rune(session.MaxRounds + '0')),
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
