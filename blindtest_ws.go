package main

import (
	"log"
	"net/http"

	"github.com/google/uuid"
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

	sessionID := uuid.New().String()
	cookie, err := r.Cookie("session_id")
	username := ""
	if err == nil {
		username = sessionUsers[cookie.Value]
	}

	conn.WriteJSON(WSMessage{Type: "connected", Payload: map[string]string{"username": username}})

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

			tracks := loadTracksForGame(category, maxRounds)

			session := &GameSession{
				ID:           sessionID,
				Tracks:       tracks,
				Conn:         conn,
				TimePerRound: timePerRound,
				MaxRounds:    maxRounds,
			}

			sessionMutex.Lock()
			gameSessions[sessionID] = session
			sessionMutex.Unlock()

			StartGame(session)

		} else if msg.Type == "submit_answer" {
			sessionMutex.RLock()
			session := gameSessions[sessionID]
			sessionMutex.RUnlock()

			if session != nil {
				data := msg.Payload.(map[string]interface{})
				answer := data["answer"].(string)
				HandleAnswer(session, answer)
			}
		}
	}

	sessionMutex.Lock()
	if session := gameSessions[sessionID]; session != nil && session.Timer != nil {
		session.Timer.Stop()
	}
	delete(gameSessions, sessionID)
	sessionMutex.Unlock()
}
