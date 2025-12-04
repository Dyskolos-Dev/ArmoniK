package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

var (
	spotifyClientID      = getEnv("SPOTIFY_CLIENT_ID", "b3b2758405b84526a493f5d5e6163a41")
	spotifyClientSecret  = getEnv("SPOTIFY_CLIENT_SECRET", "dfb9876bb5dd4525b0abaac708e6fd9b")
	spotifyToken         string
	tokenExpiry          time.Time
	usedTracksByCategory = make(map[string]map[string]bool) // Morceaux utilisés par catégorie
	categories           []Category
)

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// Category représente une catégorie musicale
type Category struct {
	ID            string            `json:"id"`
	Name          string            `json:"name"`
	Description   string            `json:"description"`
	Artists       []string          `json:"artists"`
	SpecialTracks map[string]string `json:"special_tracks"`
}

// CategoriesData contient toutes les catégories
type CategoriesData struct {
	Categories []Category `json:"categories"`
}

// Track représente une chanson pour le blind test
type Track struct {
	Title      string `json:"title"`
	Artist     string `json:"artist"`
	PreviewURL string `json:"preview_url"`
	AlbumCover string `json:"album_cover"`
	SpotifyID  string `json:"spotify_id"`
	DeezerID   string `json:"deezer_id"`
}

type spotifyResponse struct {
	Tracks struct {
		Items []struct {
			ID      string
			Name    string
			Artists []struct{ Name string }
			Album   struct {
				Images []struct{ URL string }
			}
		}
	}
}

type deezerResponse struct {
	Data []struct {
		ID      int
		Title   string
		Preview string
		Artist  struct{ Name string }
		Album   struct{ CoverBig string }
	}
}

// Charger les catégories depuis le fichier JSON
func loadCategories() error {
	file, err := os.ReadFile("config/categories.json")
	if err != nil {
		return err
	}

	var data CategoriesData
	if err := json.Unmarshal(file, &data); err != nil {
		return err
	}

	categories = data.Categories
	return nil
}

// GetCategoriesHandler retourne la liste des catégories disponibles
func GetCategoriesHandler(w http.ResponseWriter, r *http.Request) {
	if len(categories) == 0 {
		if err := loadCategories(); err != nil {
			http.Error(w, "Impossible de charger les catégories", http.StatusInternalServerError)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(categories)
}

// Obtenir un token Spotify
func getSpotifyToken() (string, error) {
	if time.Now().Before(tokenExpiry) && spotifyToken != "" {
		return spotifyToken, nil
	}

	data := url.Values{}
	data.Set("grant_type", "client_credentials")

	req, err := http.NewRequest("POST", "https://accounts.spotify.com/api/token", strings.NewReader(data.Encode()))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(spotifyClientID, spotifyClientSecret)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result struct {
		AccessToken string  `json:"access_token"`
		ExpiresIn   float64 `json:"expires_in"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	spotifyToken = result.AccessToken
	tokenExpiry = time.Now().Add(time.Duration(result.ExpiresIn) * time.Second)
	return spotifyToken, nil
}

func GetBlindTestTracksHandler(w http.ResponseWriter, r *http.Request) {
	// Charger les catégories si nécessaire
	if len(categories) == 0 {
		if err := loadCategories(); err != nil {
			http.Error(w, "Impossible de charger les catégories", http.StatusInternalServerError)
			return
		}
	}

	// Récupérer la catégorie demandée
	categoryID := r.URL.Query().Get("category")
	if categoryID == "" {
		categoryID = "rap-fr" // Catégorie par défaut
	}

	// Trouver la catégorie
	var selectedCategory *Category
	for i := range categories {
		if categories[i].ID == categoryID {
			selectedCategory = &categories[i]
			break
		}
	}

	if selectedCategory == nil {
		http.Error(w, "Catégorie introuvable", http.StatusNotFound)
		return
	}

	artists := make([]string, len(selectedCategory.Artists))
	copy(artists, selectedCategory.Artists)

	// Initialiser le map des morceaux utilisés pour cette catégorie si nécessaire
	if usedTracksByCategory[categoryID] == nil {
		usedTracksByCategory[categoryID] = make(map[string]bool)
	}
	usedTracks := usedTracksByCategory[categoryID]

	// Mélanger la liste des artistes
	rand.Shuffle(len(artists), func(i, j int) { artists[i], artists[j] = artists[j], artists[i] })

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
			// Sélectionner aléatoirement parmi les morceaux trouvés
			randomTrack := found[rand.Intn(len(found))]
			trackKey := randomTrack.Artist + "|" + randomTrack.Title
			if !usedTracks[trackKey] {
				tracks = append(tracks, randomTrack)
				usedArtists[artist] = true
				usedTracks[trackKey] = true
			} else {
				// Si le morceau a déjà été utilisé, essayer un autre morceau de la liste
				for _, track := range found {
					trackKey := track.Artist + "|" + track.Title
					if !usedTracks[trackKey] {
						tracks = append(tracks, track)
						usedArtists[artist] = true
						usedTracks[trackKey] = true
						break
					}
				}
			}
		}
	}

	if len(tracks) == 0 {
		http.Error(w, "Aucun morceau disponible", http.StatusInternalServerError)
		return
	}

	rand.Shuffle(len(tracks), func(i, j int) { tracks[i], tracks[j] = tracks[j], tracks[i] })

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tracks)
}

// Chercher des morceaux sur Spotify et récupérer les previews sur Deezer
func searchSpotifyTracks(artist string) ([]Track, error) {
	token, err := getSpotifyToken()
	if err != nil {
		return nil, err
	}

	searchURL := fmt.Sprintf("https://api.spotify.com/v1/search?q=artist:%s&type=track&limit=10", url.QueryEscape(artist))

	req, err := http.NewRequest("GET", searchURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var spotifyResp spotifyResponse
	if err := json.NewDecoder(resp.Body).Decode(&spotifyResp); err != nil {
		return nil, err
	}

	var tracks []Track
	for _, item := range spotifyResp.Tracks.Items {
		if len(item.Artists) == 0 || len(tracks) >= 5 {
			continue
		}

		cover := ""
		if len(item.Album.Images) > 0 {
			cover = item.Album.Images[0].URL
		}

		if preview, deezerID := findDeezerPreview(item.Name, item.Artists[0].Name); preview != "" {
			tracks = append(tracks, Track{
				Title:      item.Name,
				Artist:     item.Artists[0].Name,
				PreviewURL: preview,
				AlbumCover: cover,
				SpotifyID:  item.ID,
				DeezerID:   deezerID,
			})
		}
	}
	return tracks, nil
}

// Chercher un morceau spécifique par artiste et titre
func searchSpecificTrack(artist, title string) *Track {
	token, err := getSpotifyToken()
	if err != nil {
		return nil
	}

	searchURL := fmt.Sprintf("https://api.spotify.com/v1/search?q=artist:%s track:%s&type=track&limit=5",
		url.QueryEscape(artist), url.QueryEscape(title))

	req, err := http.NewRequest("GET", searchURL, nil)
	if err != nil {
		return nil
	}
	req.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	var spotifyResp spotifyResponse
	if err := json.NewDecoder(resp.Body).Decode(&spotifyResp); err != nil {
		return nil
	}

	for _, item := range spotifyResp.Tracks.Items {
		if len(item.Artists) == 0 {
			continue
		}

		cover := ""
		if len(item.Album.Images) > 0 {
			cover = item.Album.Images[0].URL
		}

		if preview, deezerID := findDeezerPreview(item.Name, item.Artists[0].Name); preview != "" {
			return &Track{
				Title:      item.Name,
				Artist:     item.Artists[0].Name,
				PreviewURL: preview,
				AlbumCover: cover,
				SpotifyID:  item.ID,
				DeezerID:   deezerID,
			}
		}
	}
	return nil
}

func findDeezerPreview(title, artist string) (string, string) {
	url := fmt.Sprintf("https://api.deezer.com/search?q=%s&limit=10", url.QueryEscape(artist+" "+title))
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Get(url)
	if err != nil {
		return "", ""
	}
	defer resp.Body.Close()

	var result deezerResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", ""
	}

	for _, item := range result.Data {
		if item.Preview != "" {
			return item.Preview, fmt.Sprintf("%d", item.ID)
		}
	}
	return "", ""
}
