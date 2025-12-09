package main

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type GameSession struct {
	ID           string
	Tracks       []Track
	CurrentTrack int
	Score        int
	TimeLeft     int
	IsActive     bool
	Conn         *websocket.Conn
	Timer        *time.Ticker
	mu           sync.Mutex
	Answered     bool
	TimePerRound int
	MaxRounds    int
}

type WSMessage struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
}

type GameState struct {
	CurrentTrack  int    `json:"current_track"`
	TotalTracks   int    `json:"total_tracks"`
	Score         int    `json:"score"`
	TimeLeft      int    `json:"time_left"`
	AlbumCover    string `json:"album_cover"`
	PreviewURL    string `json:"preview_url"`
	RevealCover   bool   `json:"reveal_cover"`
	GameOver      bool   `json:"game_over"`
	Message       string `json:"message,omitempty"`
	MessageType   string `json:"message_type,omitempty"`
	CorrectArtist string `json:"correct_artist,omitempty"`
	CorrectTitle  string `json:"correct_title,omitempty"`
}

var (
	gameSessions = make(map[string]*GameSession)
	sessionMutex sync.RWMutex
)

func StartGame(session *GameSession) {
	session.mu.Lock()
	session.IsActive = true
	session.CurrentTrack = 0
	session.Score = 0
	session.mu.Unlock()

	startRound(session)
}

func startRound(session *GameSession) {
	session.mu.Lock()

	if session.CurrentTrack >= session.MaxRounds || session.CurrentTrack >= len(session.Tracks) {
		session.mu.Unlock()
		endGame(session)
		return
	}

	session.TimeLeft = session.TimePerRound
	session.Answered = false

	if session.Timer != nil {
		session.Timer.Stop()
	}

	session.mu.Unlock()

	sendGameState(session, false, "", "")

	session.Timer = time.NewTicker(1 * time.Second)
	go runTimer(session)
}

func runTimer(session *GameSession) {
	for range session.Timer.C {
		session.mu.Lock()

		if !session.IsActive || session.Answered {
			session.mu.Unlock()
			session.Timer.Stop()
			return
		}

		session.TimeLeft--

		if session.TimeLeft <= 0 {
			session.mu.Unlock()
			session.Timer.Stop()
			nextRound(session, "Temps écoulé !", "error")
			return
		}

		msg := WSMessage{
			Type:    "timer_update",
			Payload: map[string]int{"time_left": session.TimeLeft},
		}
		session.Conn.WriteJSON(msg)

		session.mu.Unlock()
	}
}

func HandleAnswer(session *GameSession, answer string) {
	session.mu.Lock()

	if !session.IsActive || session.Answered {
		session.mu.Unlock()
		return
	}

	session.Answered = true
	if session.Timer != nil {
		session.Timer.Stop()
	}

	track := session.Tracks[session.CurrentTrack]

	answer = normalizeString(answer)
	title := normalizeString(track.Title)
	artist := normalizeString(track.Artist)

	if len(answer) < 3 {
		msg := fmt.Sprintf("✗ Réponse trop courte ! C'était %s par %s", track.Title, track.Artist)
		session.mu.Unlock()
		sendGameState(session, true, msg, "error")
		time.Sleep(3 * time.Second)
		session.mu.Lock()
		session.CurrentTrack++
		session.mu.Unlock()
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

	session.Score = session.Score + points
	session.mu.Unlock()

	sendGameState(session, true, msg, msgType)

	time.Sleep(3 * time.Second)

	session.mu.Lock()
	session.CurrentTrack++
	session.mu.Unlock()

	startRound(session)
}

func nextRound(session *GameSession, msg string, msgType string) {
	session.mu.Lock()
	track := session.Tracks[session.CurrentTrack]
	fullMsg := fmt.Sprintf("%s C'était %s par %s", msg, track.Title, track.Artist)
	session.mu.Unlock()

	sendGameState(session, true, fullMsg, msgType)

	time.Sleep(3 * time.Second)

	session.mu.Lock()
	session.CurrentTrack++
	session.mu.Unlock()

	startRound(session)
}

func endGame(session *GameSession) {
	session.mu.Lock()
	session.IsActive = false
	if session.Timer != nil {
		session.Timer.Stop()
	}

	state := GameState{
		GameOver:     true,
		Score:        session.Score,
		CurrentTrack: session.CurrentTrack,
		TotalTracks:  session.MaxRounds,
	}

	msg := WSMessage{
		Type:    "game_over",
		Payload: state,
	}

	session.Conn.WriteJSON(msg)
	session.mu.Unlock()
}

func sendGameState(session *GameSession, reveal bool, msg string, msgType string) {
	session.mu.Lock()
	track := session.Tracks[session.CurrentTrack]

	state := GameState{
		CurrentTrack: session.CurrentTrack + 1,
		TotalTracks:  session.MaxRounds,
		Score:        session.Score,
		TimeLeft:     session.TimeLeft,
		AlbumCover:   track.AlbumCover,
		PreviewURL:   track.PreviewURL,
		RevealCover:  reveal,
		Message:      msg,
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

	session.Conn.WriteJSON(wsMsg)
	session.mu.Unlock()
}
