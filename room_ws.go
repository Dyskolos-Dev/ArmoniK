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
	Jeu          string
	Category     string
	MaxPlayers   int
	MaxRounds    int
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
	var jeu string
	var category string
	var maxPlayers int
	var maxRounds int

	err = DB.QueryRow(`SELECT hostname, jeu, category, max_players, max_rounds FROM rooms WHERE code = ?;`, code).Scan(&UsernameHost, &jeu, &category, &maxPlayers, &maxRounds)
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

	room, exists := activeRooms[code]
	if !exists {
		room = &Room{
			Code:         code,
			Participants: &[]Participant{},
			Host:         UsernameHost,
			Jeu:          jeu,
			Category:     category,
			MaxPlayers:   maxPlayers,
			MaxRounds:    maxRounds,
		}
		activeRooms[code] = room
	}
	*room.Participants = append(*room.Participants, p)

	usernames := []string{}
	for _, participant := range *room.Participants {
		usernames = append(usernames, participant.Username)
	}
	for _, participant := range *room.Participants {
		// Envoyer les infos de la room
		participant.Conn.WriteJSON(WSMessage{
			Type: "room_info",
			Payload: map[string]interface{}{
				"host":        UsernameHost,
				"jeu":         room.Jeu,
				"category":    room.Category,
				"max_players": room.MaxPlayers,
				"max_rounds":  room.MaxRounds,
			},
		})
		// Envoyer la liste des joueurs
		participant.Conn.WriteJSON(WSMessage{
			Type: "player_list",
			Payload: map[string]interface{}{
				"players":       usernames,
				"host_username": UsernameHost,
			},
		})
	}

	for {
		var msg WSMessage
		if conn.ReadJSON(&msg) != nil {
			break
		}

		if msg.Type == "start_game" {
			if !p.Host {
				continue
			}

			for _, participant := range *room.Participants {
				participant.Conn.WriteJSON(WSMessage{
					Type: "game_starting",
					Payload: map[string]interface{}{
						"jeu":      room.Jeu,
						"code":     code,
						"category": room.Category,
					},
				})
			}
		}
	}

	newParticipants := []Participant{}
	for _, participant := range *room.Participants {
		if participant.Username != username {
			newParticipants = append(newParticipants, participant)
		}
	}
	*room.Participants = newParticipants

	if len(*room.Participants) == 0 {
		delete(activeRooms, code)
	}
}
