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
		gs.endGame()
		return
	}

	gs.TimeLeft = gs.TimePerRound
	gs.Answered = false
	gs.sendState(false, "", "")

	if gs.Timer != nil {
		gs.Timer.Stop()
	}

	gs.Timer = time.NewTicker(1 * time.Second)
	go gs.runTimer()
}

func (gs *GameSession) runTimer() {
	for range gs.Timer.C {
		gs.mu.Lock()
		if !gs.IsActive || gs.Answered {
			gs.mu.Unlock()
			gs.Timer.Stop()
			return
		}

		gs.TimeLeft--
		if gs.TimeLeft <= 0 {
			gs.mu.Unlock()
			gs.Timer.Stop()
			gs.nextRound("Temps écoulé !", "error")
			return
		}

		gs.sendMessage("timer_update", map[string]int{"time_left": gs.TimeLeft})
		gs.mu.Unlock()
	}
}

func (gs *GameSession) HandleAnswer(answer string) {
	gs.mu.Lock()
	defer gs.mu.Unlock()

	if !gs.IsActive || gs.Answered {
		return
	}

	gs.Answered = true
	if gs.Timer != nil {
		gs.Timer.Stop()
	}

	track := gs.Tracks[gs.CurrentTrack]
	answer = normalize(answer)
	title := normalize(track.Title)
	artist := normalize(track.Artist)

	titleOK := strings.Contains(title, answer) || strings.Contains(answer, title)
	artistOK := strings.Contains(artist, answer) || strings.Contains(answer, artist)

	var msg string
	var msgType string
	points := 0

	if titleOK && artistOK {
		points = gs.calcPoints("both")
		msg = fmt.Sprintf("🔥 PARFAIT ! +%d points", points)
		msgType = "success"
	} else if titleOK {
		points = gs.calcPoints("title")
		msg = fmt.Sprintf("✓ Bon titre ! C'était %s par %s (+%d pts)", track.Title, track.Artist, points)
		msgType = "success"
	} else if artistOK {
		points = gs.calcPoints("artist")
		msg = fmt.Sprintf("✓ Bon artiste ! C'était %s par %s (+%d pts)", track.Title, track.Artist, points)
		msgType = "success"
	} else {
		msg = fmt.Sprintf("✗ Raté ! C'était %s par %s", track.Title, track.Artist)
		msgType = "error"
	}

	gs.Score += points
	gs.sendState(true, msg, msgType)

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
	if !gs.IsActive || gs.Answered {
		gs.mu.Unlock()
		return
	}
	gs.Answered = true
	if gs.Timer != nil {
		gs.Timer.Stop()
	}
	gs.mu.Unlock()
	gs.nextRound("Passé !", "error")
}

func (gs *GameSession) nextRound(msg, msgType string) {
	gs.mu.Lock()
	track := gs.Tracks[gs.CurrentTrack]
	fullMsg := fmt.Sprintf("%s C'était %s par %s", msg, track.Title, track.Artist)
	gs.sendState(true, fullMsg, msgType)
	gs.mu.Unlock()

	time.Sleep(3 * time.Second)
	gs.mu.Lock()
	gs.CurrentTrack++
	gs.mu.Unlock()
	gs.StartRound()
}

func (gs *GameSession) endGame() {
	gs.IsActive = false
	if gs.Timer != nil {
		gs.Timer.Stop()
	}
	gs.sendMessage("game_over", GameState{
		GameOver:     true,
		Score:        gs.Score,
		CurrentTrack: gs.CurrentTrack,
		TotalTracks:  gs.MaxRounds,
	})
}

func (gs *GameSession) sendState(reveal bool, msg, msgType string) {
	track := gs.Tracks[gs.CurrentTrack]
	state := GameState{
		CurrentTrack: gs.CurrentTrack + 1,
		TotalTracks:  gs.MaxRounds,
		Score:        gs.Score,
		TimeLeft:     gs.TimeLeft,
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
	gs.sendMessage("game_state", state)
}

func (gs *GameSession) sendMessage(msgType string, payload interface{}) {
	if err := gs.Conn.WriteJSON(WSMessage{Type: msgType, Payload: payload}); err != nil {
		log.Printf("Error sending %s: %v", msgType, err)
	}
}

func (gs *GameSession) calcPoints(answerType string) int {
	timeBonus := int(float64(gs.TimeLeft) / float64(gs.TimePerRound) * 90)
	base := map[string]int{"both": 50, "title": 30, "artist": 20}
	return base[answerType] + timeBonus
}

func normalize(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	return strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			return r
		}
		return -1
	}, s)
}
