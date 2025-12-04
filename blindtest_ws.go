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

	category, _ := data["category"].(string)
	if category == "" {
		category = "rap-fr"
	}

	// Charger les morceaux pour cette catégorie
	tracks, err := loadTracksForCategory(category)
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
		ID:       sessionID,
		Tracks:   tracks,
		Category: category,
		Conn:     conn,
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

func loadTracksForCategory(category string) ([]Track, error) {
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

	return getTracksForArtists(selectedCategory, artists, category)
}

func getTracksForArtists(selectedCategory *Category, artists []string, categoryID string) ([]Track, error) {
	// Initialiser le map des morceaux utilisés pour cette catégorie si nécessaire
	if usedTracksByCategory[categoryID] == nil {
		usedTracksByCategory[categoryID] = make(map[string]bool)
	}
	usedTracks := usedTracksByCategory[categoryID]

	// Mélanger la liste des artistes
	shuffleArtists(artists)

	var tracks []Track
	usedArtists := make(map[string]bool)

	for _, artist := range artists {
		if len(tracks) >= 10 {
			break
		}

		if usedArtists[artist] {
			continue
		}

		// Vérifier s'il y a un morceau spécial pour cet artiste
		if specialTrack, exists := selectedCategory.SpecialTracks[artist]; exists {
			if track := searchSpecificTrack(artist, specialTrack); track != nil {
				trackKey := track.Artist + "|" + track.Title
				if !usedTracks[trackKey] {
					tracks = append(tracks, *track)
					usedArtists[artist] = true
					usedTracks[trackKey] = true
				}
			}
			continue
		}

		if found, _ := searchSpotifyTracks(artist); len(found) > 0 {
			randomTrack := found[rand.Intn(len(found))]
			trackKey := randomTrack.Artist + "|" + randomTrack.Title
			if !usedTracks[trackKey] {
				tracks = append(tracks, randomTrack)
				usedArtists[artist] = true
				usedTracks[trackKey] = true
			}
		}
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
