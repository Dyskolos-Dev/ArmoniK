package main

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func BlindTestWSHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	code := r.URL.Query().Get("code")
	if code == "" {
		conn.WriteJSON(WSMessage{Type: "error", Payload: "Code manquant"})
		return
	}

	cookie, err := r.Cookie("session_id")
	username := ""
	if err == nil {
		username = sessionUsers[cookie.Value]
	}

	var hostname string
	err = DB.QueryRow(`SELECT hostname FROM rooms WHERE code = ?;`, code).Scan(&hostname)
	if err != nil {
		conn.WriteJSON(WSMessage{Type: "error", Payload: "Room introuvable"})
		return
	}

	isHost := username == hostname

	conn.WriteJSON(WSMessage{Type: "connected", Payload: map[string]interface{}{
		"username": username,
		"is_host":  isHost,
	}})

	session := gameSessions[code]
	if session == nil {
		session = &GameSession{
			ID:       code,
			RoomCode: code,
			Host:     hostname,
			Players:  make(map[string]*PlayerScore),
			IsActive: false,
		}
		gameSessions[code] = session
	}

	player := &PlayerScore{
		Username: username,
		Conn:     conn,
		Score:    0,
		Answered: false,
		IsHost:   isHost,
	}
	session.Players[username] = player

	for {
		var msg WSMessage
		if conn.ReadJSON(&msg) != nil {
			break
		}

		if msg.Type == "start_game" {
			data := msg.Payload.(map[string]interface{})
			category := "rap-fr"
			if data["category"] != nil {
				category = data["category"].(string)
			}

			timePerRound := 30
			if data["time_per_round"] != nil {
				timePerRound = int(data["time_per_round"].(float64))
			}

			maxRounds := 10
			if data["max_rounds"] != nil {
				maxRounds = int(data["max_rounds"].(float64))
			}

			if !session.IsActive {
				tracks := loadTracksForGame(category, maxRounds)
				session.Tracks = tracks
				session.TimePerRound = timePerRound
				session.MaxRounds = maxRounds
				StartGame(session)
			}

		} else if msg.Type == "submit_answer" {
			data := msg.Payload.(map[string]interface{})
			answer := data["answer"].(string)
			HandleAnswer(session, username, answer)

		} else if msg.Type == "restart_game" {
			if username == session.Host {
				if session.Timer != nil {
					session.Timer.Stop()
				}
				session.IsActive = false

				for _, p := range session.Players {
					p.Conn.WriteJSON(WSMessage{
						Type:    "reload_page",
						Payload: map[string]string{"code": code},
					})
				}
			}
		}
	}

	delete(session.Players, username)

	if len(session.Players) == 0 {
		if session.Timer != nil {
			session.Timer.Stop()
		}
		delete(gameSessions, code)
	}
}
