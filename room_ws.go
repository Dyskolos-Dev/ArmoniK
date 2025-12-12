package main

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var (
	activeRooms = make(map[string]*Room)
)

type Participant struct {
	Username string
	Conn     *websocket.Conn
	Host     bool
}

type Room struct {
	Code         string
	Participants *[]Participant
	Host         string
}

func RoomWSHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	cookie, err := r.Cookie("session_id")
	code := r.URL.Query().Get("code")
	if code == "" {
		conn.WriteJSON(WSMessage{Type: "error", Payload: "Code manquant"})
		return
	}

	username := ""
	if err == nil {
		username = sessionUsers[cookie.Value]
	}

	var p Participant
	var UsernameHost string

	err = DB.QueryRow(`SELECT hostname FROM rooms WHERE code = ?;`, code).Scan(&UsernameHost)
	if err != nil {
		conn.WriteJSON(WSMessage{Type: "error", Payload: "Room introuvable"})
		return
	}

	if username == UsernameHost {
		p = Participant{
			Username: username,
			Conn:     conn,
			Host:     true,
		}
	} else {
		p = Participant{
			Username: username,
			Conn:     conn,
			Host:     false,
		}
	}
}
