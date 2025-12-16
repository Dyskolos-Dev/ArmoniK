package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

type PlayerScore struct {
	Username string          `json:"username"`
	Score    int             `json:"score"`
	Conn     *websocket.Conn `json:"-"`
	Answered bool            `json:"-"`
}

type GameSession struct {
	ID           string
	RoomCode     string
	Tracks       []Track
	CurrentTrack int
	TimeLeft     int
	IsActive     bool
	Players      map[string]*PlayerScore
	Timer        *time.Ticker
	TimePerRound int
	MaxRounds    int
}

type WSMessage struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
}

type GameState struct {
	CurrentTrack  int           `json:"current_track"`
	TotalTracks   int           `json:"total_tracks"`
	Score         int           `json:"score"`
	TimeLeft      int           `json:"time_left"`
	AlbumCover    string        `json:"album_cover"`
	PreviewURL    string        `json:"preview_url"`
	RevealCover   bool          `json:"reveal_cover"`
	GameOver      bool          `json:"game_over"`
	Message       string        `json:"message,omitempty"`
	MessageType   string        `json:"message_type,omitempty"`
	CorrectArtist string        `json:"correct_artist,omitempty"`
	CorrectTitle  string        `json:"correct_title,omitempty"`
	Scoreboard    []PlayerScore `json:"scoreboard,omitempty"`
}

var gameSessions = make(map[string]*GameSession)

func StartGame(session *GameSession) {
	session.IsActive = true
	session.CurrentTrack = 0
	for _, player := range session.Players {
		player.Score = 0
		player.Answered = false
	}

	startRound(session)
}

func startRound(session *GameSession) {
	if session.CurrentTrack >= session.MaxRounds || session.CurrentTrack >= len(session.Tracks) {
		endGame(session)
		return
	}

	session.TimeLeft = session.TimePerRound
	for _, player := range session.Players {
		player.Answered = false
	}

	if session.Timer != nil {
		session.Timer.Stop()
	}

	sendGameState(session, false, "", "")

	session.Timer = time.NewTicker(1 * time.Second)
	go runTimer(session)
}

func runTimer(session *GameSession) {
	for range session.Timer.C {
		allAnswered := true
		for _, player := range session.Players {
			if !player.Answered {
				allAnswered = false
				break
			}
		}
		if !session.IsActive || allAnswered {
			session.Timer.Stop()
			return
		}

		session.TimeLeft--

		if session.TimeLeft <= 0 {
			session.Timer.Stop()
			nextRound(session, "Temps écoulé !", "error")
			return
		}

		msg := WSMessage{
			Type:    "timer_update",
			Payload: map[string]int{"time_left": session.TimeLeft},
		}
		for _, player := range session.Players {
			player.Conn.WriteJSON(msg)
		}
	}
}

func HandleAnswer(session *GameSession, username string, answer string) {
	if !session.IsActive {
		return
	}

	player := session.Players[username]
	if player == nil || player.Answered {
		return
	}

	player.Answered = true

	track := session.Tracks[session.CurrentTrack]

	answer = normalizeString(answer)
	title := normalizeString(track.Title)
	artist := normalizeString(track.Artist)

	if len(answer) < 3 {
		msg := fmt.Sprintf("✗ Réponse trop courte ! C'était %s par %s", track.Title, track.Artist)
		sendGameState(session, true, msg, "error")
		time.Sleep(3 * time.Second)
		session.CurrentTrack++
		startRound(session)
		return
	}

	titleOK := false
	artistOK := false

	if strings.Contains(title, answer) && len(answer) >= len(title)/2 {
		titleOK = true
	}

	if strings.Contains(artist, answer) && len(answer) >= len(artist)/2 {
		artistOK = true
	}

	points := 0
	msg := ""
	msgType := ""

	if titleOK && artistOK {
		points = 100
		msg = "🔥 PARFAIT ! +100 points"
		msgType = "success"
	} else if titleOK {
		points = 60
		msg = fmt.Sprintf("✓ Bon titre ! C'était %s par %s (+60 pts)", track.Title, track.Artist)
		msgType = "success"
	} else if artistOK {
		points = 40
		msg = fmt.Sprintf("✓ Bon artiste ! C'était %s par %s (+40 pts)", track.Title, track.Artist)
		msgType = "success"
	} else {
		msg = fmt.Sprintf("✗ Raté ! C'était %s par %s", track.Title, track.Artist)
		msgType = "error"
	}

	player.Score += points

	personalMsg := WSMessage{
		Type: "answer_result",
		Payload: map[string]interface{}{
			"message":      msg,
			"message_type": msgType,
			"score":        player.Score,
		},
	}
	player.Conn.WriteJSON(personalMsg)

	allAnswered := true
	for _, p := range session.Players {
		if !p.Answered {
			allAnswered = false
			break
		}
	}

	if allAnswered {
		if session.Timer != nil {
			session.Timer.Stop()
		}
		time.Sleep(2 * time.Second)
		session.CurrentTrack++
		startRound(session)
	}
}

func nextRound(session *GameSession, msg string, msgType string) {
	track := session.Tracks[session.CurrentTrack]
	fullMsg := fmt.Sprintf("%s C'était %s par %s", msg, track.Title, track.Artist)

	sendGameState(session, true, fullMsg, msgType)

	time.Sleep(3 * time.Second)

	session.CurrentTrack++

	startRound(session)
}

func endGame(session *GameSession) {
	session.IsActive = false
	if session.Timer != nil {
		session.Timer.Stop()
	}

	scoreboard := make([]PlayerScore, 0, len(session.Players))
	for _, player := range session.Players {
		scoreboard = append(scoreboard, PlayerScore{
			Username: player.Username,
			Score:    player.Score,
		})
	}

	for i := 0; i < len(scoreboard); i++ {
		for j := i + 1; j < len(scoreboard); j++ {
			if scoreboard[j].Score > scoreboard[i].Score {
				scoreboard[i], scoreboard[j] = scoreboard[j], scoreboard[i]
			}
		}
	}

	for _, player := range session.Players {
		state := GameState{
			GameOver:     true,
			Score:        player.Score,
			CurrentTrack: session.CurrentTrack,
			TotalTracks:  session.MaxRounds,
			Scoreboard:   scoreboard,
		}

		msg := WSMessage{
			Type:    "game_over",
			Payload: state,
		}

		player.Conn.WriteJSON(msg)
	}
}

func sendGameState(session *GameSession, reveal bool, message string, msgType string) {
	track := session.Tracks[session.CurrentTrack]

	for _, player := range session.Players {
		state := GameState{
			CurrentTrack: session.CurrentTrack + 1,
			TotalTracks:  session.MaxRounds,
			Score:        player.Score,
			TimeLeft:     session.TimeLeft,
			AlbumCover:   track.AlbumCover,
			PreviewURL:   track.PreviewURL,
			RevealCover:  reveal,
			Message:      message,
			MessageType:  msgType,
		}

		if reveal {
			state.CorrectArtist = track.Artist
			state.CorrectTitle = track.Title
		}

		wsMsg := WSMessage{
			Type:    "game_state",
			Payload: state,
		}

		player.Conn.WriteJSON(wsMsg)
	}
}
