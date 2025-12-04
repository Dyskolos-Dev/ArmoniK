package main

import (
	"log"
	"math/rand"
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
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	defer conn.Close()

	sessionID := uuid.New().String()

	for {
		var msg WSMessage
		err := conn.ReadJSON(&msg)
		if err != nil {
			log.Printf("Read error: %v", err)
			// Nettoyer la session si elle existe
			sessionMutex.Lock()
			if session, exists := gameSessions[sessionID]; exists {
				if session.Timer != nil {
					session.Timer.Stop()
				}
				delete(gameSessions, sessionID)
			}
			sessionMutex.Unlock()
			break
		}

		switch msg.Type {
		case "start_game":
			handleStartGame(conn, sessionID, msg.Payload)
		case "submit_answer":
			handleSubmitAnswer(sessionID, msg.Payload)
		case "skip":
			handleSkip(sessionID)
		case "restart":
			handleRestart(sessionID)
		}
	}
}

func handleStartGame(conn *websocket.Conn, sessionID string, payload interface{}) {
	data, ok := payload.(map[string]interface{})
	if !ok {
		log.Println("Invalid payload for start_game")
		return
	}

	// Récupérer les paramètres de configuration
	category, _ := data["category"].(string)
	if category == "" {
		category = "rap-fr"
	}

	// Temps par manche (défaut: 30 secondes)
	timePerRound := 30
	if t, ok := data["time_per_round"].(float64); ok && t > 0 {
		timePerRound = int(t)
	}

	// Nombre de manches (défaut: 10)
	maxRounds := 10
	if m, ok := data["max_rounds"].(float64); ok && m > 0 {
		maxRounds = int(m)
	}

	// Charger les morceaux pour cette catégorie
	tracks, err := loadTracksForCategory(category, maxRounds)
	if err != nil || len(tracks) == 0 {
		log.Printf("Error loading tracks: %v", err)
		conn.WriteJSON(WSMessage{
			Type: "error",
			Payload: map[string]string{
				"message": "Impossible de charger les morceaux",
			},
		})
		return
	}

	// Créer la session de jeu
	session := &GameSession{
		ID:           sessionID,
		Tracks:       tracks,
		Category:     category,
		Conn:         conn,
		TimePerRound: timePerRound,
		MaxRounds:    maxRounds,
	}

	sessionMutex.Lock()
	gameSessions[sessionID] = session
	sessionMutex.Unlock()

	// Démarrer le jeu
	session.StartGame()
}

func handleSubmitAnswer(sessionID string, payload interface{}) {
	sessionMutex.RLock()
	session, exists := gameSessions[sessionID]
	sessionMutex.RUnlock()

	if !exists {
		return
	}

	data, ok := payload.(map[string]interface{})
	if !ok {
		return
	}

	answer, _ := data["answer"].(string)
	session.HandleAnswer(answer)
}

func handleSkip(sessionID string) {
	sessionMutex.RLock()
	session, exists := gameSessions[sessionID]
	sessionMutex.RUnlock()

	if !exists {
		return
	}

	session.HandleSkip()
}

func handleRestart(sessionID string) {
	sessionMutex.Lock()
	if session, exists := gameSessions[sessionID]; exists {
		if session.Timer != nil {
			session.Timer.Stop()
		}
		delete(gameSessions, sessionID)
	}
	sessionMutex.Unlock()
}

func loadTracksForCategory(category string, maxTracks int) ([]Track, error) {
	// Charger les catégories si nécessaire
	if len(categories) == 0 {
		if err := loadCategories(); err != nil {
			return nil, err
		}
	}

	// Trouver la catégorie
	var selectedCategory *Category
	for i := range categories {
		if categories[i].ID == category {
			selectedCategory = &categories[i]
			break
		}
	}

	if selectedCategory == nil {
		return nil, nil
	}

	// Utiliser la logique existante pour récupérer les tracks
	artists := make([]string, len(selectedCategory.Artists))
	copy(artists, selectedCategory.Artists)

	// ... (même logique que GetBlindTestTracksHandler)
	// Pour simplifier, on peut appeler une fonction commune

	return getTracksForArtists(selectedCategory, artists, category, maxTracks)
}

func getTracksForArtists(selectedCategory *Category, artists []string, categoryID string, maxTracks int) ([]Track, error) {
	// Mélanger la liste des artistes
	shuffleArtists(artists)

	var tracks []Track

	for _, artist := range artists {
		if len(tracks) >= maxTracks {
			break
		}

		// Chercher les chansons de cet artiste
		found, err := searchSpotifyTracks(artist)
		if err != nil || len(found) == 0 {
			continue
		}

		// Prendre une chanson aléatoire
		randomTrack := found[rand.Intn(len(found))]
		tracks = append(tracks, randomTrack)
	}

	shuffleTracks(tracks)
	return tracks, nil
}

func shuffleArtists(artists []string) {
	rand.Shuffle(len(artists), func(i, j int) { artists[i], artists[j] = artists[j], artists[i] })
}

func shuffleTracks(tracks []Track) {
	rand.Shuffle(len(tracks), func(i, j int) { tracks[i], tracks[j] = tracks[j], tracks[i] })
}
