package main

import (
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type GameSession struct {
	ID             string
	Tracks         []Track
	CurrentTrack   int
	Score          int
	TimeLeft       int
	IsActive       bool
	Category       string
	Conn           *websocket.Conn
	Timer          *time.Ticker
	mu             sync.Mutex
	AnswerRevealed bool
	TimePerRound   int
	MaxRounds      int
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

type AnswerPayload struct {
	Answer string `json:"answer"`
}

var (
	gameSessions = make(map[string]*GameSession)
	sessionMutex sync.RWMutex
)

func (gs *GameSession) StartGame() {
	gs.mu.Lock()
	gs.IsActive = true
	gs.CurrentTrack = 0
	gs.Score = 0
	gs.mu.Unlock()

	gs.StartRound()
}

func (gs *GameSession) StartRound() {
	gs.mu.Lock()
	defer gs.mu.Unlock()

	if gs.CurrentTrack >= gs.MaxRounds || gs.CurrentTrack >= len(gs.Tracks) {
		gs.EndGame()
		return
	}

	gs.TimeLeft = gs.TimePerRound
	gs.AnswerRevealed = false

	gs.sendGameState(false, "", "")

	if gs.Timer != nil {
		gs.Timer.Stop()
	}

	gs.Timer = time.NewTicker(1 * time.Second)
	go func() {
		for range gs.Timer.C {
			gs.mu.Lock()
			if !gs.IsActive || gs.AnswerRevealed {
				gs.mu.Unlock()
				gs.Timer.Stop()
				return
			}

			gs.TimeLeft--

			if gs.TimeLeft <= 0 {
				gs.mu.Unlock()
				gs.Timer.Stop()
				gs.HandleTimeout()
				return
			}

			gs.sendTimerUpdate()
			gs.mu.Unlock()
		}
	}()
}

func (gs *GameSession) HandleAnswer(answer string) {
	gs.mu.Lock()
	defer gs.mu.Unlock()

	if !gs.IsActive || gs.AnswerRevealed {
		return
	}

	track := gs.Tracks[gs.CurrentTrack]

	normalizedAnswer := normalizeString(answer)
	normalizedTitle := normalizeString(track.Title)
	normalizedArtist := normalizeString(track.Artist)

	titleCorrect := normalizedAnswer == normalizedTitle ||
		contains(normalizedTitle, normalizedAnswer) ||
		contains(normalizedAnswer, normalizedTitle)

	artistCorrect := normalizedAnswer == normalizedArtist ||
		contains(normalizedArtist, normalizedAnswer) ||
		contains(normalizedAnswer, normalizedArtist)

	gs.AnswerRevealed = true
	if gs.Timer != nil {
		gs.Timer.Stop()
	}

	var message string
	var messageType string
	points := 0

	if titleCorrect && artistCorrect {
		points = calculatePoints(gs.TimeLeft, gs.TimePerRound, "both")
		message = "🔥 PARFAIT ! Titre ET artiste corrects ! +" + fmt.Sprint(points) + " points"
		messageType = "success"
	} else if titleCorrect {
		points = calculatePoints(gs.TimeLeft, gs.TimePerRound, "title")
		message = "✓ Bon titre ! C'était " + track.Title + " par " + track.Artist + " (+" + fmt.Sprint(points) + " points)"
		messageType = "success"
	} else if artistCorrect {
		points = calculatePoints(gs.TimeLeft, gs.TimePerRound, "artist")
		message = "✓ Bon artiste ! C'était " + track.Title + " par " + track.Artist + " (+" + fmt.Sprint(points) + " points)"
		messageType = "success"
	} else {
		message = "✗ Raté ! C'était " + track.Title + " par " + track.Artist
		messageType = "error"
	}

	gs.Score += points

	gs.sendGameState(true, message, messageType)

	go func() {
		time.Sleep(3 * time.Second)
		gs.mu.Lock()
		gs.CurrentTrack++
		gs.mu.Unlock()
		gs.StartRound()
	}()
}

func (gs *GameSession) HandleTimeout() {
	gs.mu.Lock()
	defer gs.mu.Unlock()

	if !gs.IsActive || gs.AnswerRevealed {
		return
	}

	gs.AnswerRevealed = true
	track := gs.Tracks[gs.CurrentTrack]

	message := "Temps écoulé ! C'était " + track.Title + " par " + track.Artist
	gs.sendGameState(true, message, "error")

	go func() {
		time.Sleep(3 * time.Second)
		gs.mu.Lock()
		gs.CurrentTrack++
		gs.mu.Unlock()
		gs.StartRound()
	}()
}

func (gs *GameSession) HandleSkip() {
	gs.mu.Lock()
	defer gs.mu.Unlock()

	if !gs.IsActive || gs.AnswerRevealed {
		return
	}

	gs.AnswerRevealed = true
	if gs.Timer != nil {
		gs.Timer.Stop()
	}

	track := gs.Tracks[gs.CurrentTrack]
	message := "Passé ! C'était " + track.Title + " par " + track.Artist
	gs.sendGameState(true, message, "error")

	go func() {
		time.Sleep(3 * time.Second)
		gs.mu.Lock()
		gs.CurrentTrack++
		gs.mu.Unlock()
		gs.StartRound()
	}()
}

func (gs *GameSession) EndGame() {
	gs.IsActive = false
	if gs.Timer != nil {
		gs.Timer.Stop()
	}

	state := GameState{
		GameOver:     true,
		Score:        gs.Score,
		CurrentTrack: gs.CurrentTrack,
		TotalTracks:  gs.MaxRounds,
	}

	msg := WSMessage{
		Type:    "game_over",
		Payload: state,
	}

	gs.Conn.WriteJSON(msg)
}

func (gs *GameSession) sendGameState(revealCover bool, message, messageType string) {
	track := gs.Tracks[gs.CurrentTrack]

	state := GameState{
		CurrentTrack: gs.CurrentTrack + 1,
		TotalTracks:  gs.MaxRounds,
		Score:        gs.Score,
		TimeLeft:     gs.TimeLeft,
		AlbumCover:   track.AlbumCover,
		PreviewURL:   track.PreviewURL,
		RevealCover:  revealCover,
		GameOver:     false,
		Message:      message,
		MessageType:  messageType,
	}

	if revealCover {
		state.CorrectArtist = track.Artist
		state.CorrectTitle = track.Title
	}

	msg := WSMessage{
		Type:    "game_state",
		Payload: state,
	}

	if err := gs.Conn.WriteJSON(msg); err != nil {
		log.Printf("Error sending game state: %v", err)
	}
}

func (gs *GameSession) sendTimerUpdate() {
	msg := WSMessage{
		Type: "timer_update",
		Payload: map[string]int{
			"time_left": gs.TimeLeft,
		},
	}

	if err := gs.Conn.WriteJSON(msg); err != nil {
		log.Printf("Error sending timer update: %v", err)
	}
}

func calculatePoints(timeLeft int, totalTime int, answerType string) int {
	timeBonus := int(float64(timeLeft) / float64(totalTime) * 90)

	switch answerType {
	case "both":
		return 50 + timeBonus
	case "title":
		return 30 + timeBonus
	case "artist":
		return 20 + timeBonus
	default:
		return 0
	}
}

func normalizeString(s string) string {
	s = strings.ToLower(s)
	s = strings.TrimSpace(s)
	s = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			return r
		}
		return -1
	}, s)
	return s
}

func contains(haystack, needle string) bool {
	return strings.Contains(haystack, needle)
}
