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

// Variables globales
var (
	spotifyClientID     = "b3b2758405b84526a493f5d5e6163a41"
	spotifyClientSecret = "dfb9876bb5dd4525b0abaac708e6fd9b"
	spotifyToken        string    // Token pour utiliser l'API Spotify
	tokenExpiry         time.Time // Quand le token expire
	categories          []Category
)

// Category : une catégorie musicale (rap, pop, etc.)
type Category struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Artists     []string `json:"artists"`
}

// Track : une chanson
type Track struct {
	Title      string `json:"title"`
	Artist     string `json:"artist"`
	PreviewURL string `json:"preview_url"` // Lien vers preview 30s
	AlbumCover string `json:"album_cover"`
}

// Structures pour Spotify
type spotifyTokenResponse struct {
	AccessToken string  `json:"access_token"`
	ExpiresIn   float64 `json:"expires_in"`
}

type spotifySearchResponse struct {
	Tracks struct {
		Items []struct {
			Name    string
			Artists []struct {
				Name string
			}
			Album struct {
				Images []struct {
					URL string
				}
			}
		}
	}
}

// Structures pour Deezer
type deezerSearchResponse struct {
	Data []struct {
		Title   string
		Preview string
	}
}

// loadCategories : charge les catégories depuis le fichier JSON
func loadCategories() error {
	file, err := os.ReadFile("config/categories.json")
	if err != nil {
		return err
	}

	var data struct {
		Categories []Category `json:"categories"`
	}

	if err := json.Unmarshal(file, &data); err != nil {
		return err
	}

	categories = data.Categories
	return nil
}

// GetCategoriesHandler : retourne toutes les catégories disponibles
func GetCategoriesHandler(w http.ResponseWriter, r *http.Request) {
	if len(categories) == 0 {
		if err := loadCategories(); err != nil {
			http.Error(w, "Erreur de chargement des catégories", http.StatusInternalServerError)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(categories)
}

// getSpotifyToken : obtient un token d'accès Spotify
func getSpotifyToken() (string, error) {
	// Si le token est encore valide, on le réutilise
	if time.Now().Before(tokenExpiry) && spotifyToken != "" {
		return spotifyToken, nil
	}

	// Sinon, on demande un nouveau token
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

	var result spotifyTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	// Sauvegarder le token et sa date d'expiration
	spotifyToken = result.AccessToken
	tokenExpiry = time.Now().Add(time.Duration(result.ExpiresIn) * time.Second)
	return spotifyToken, nil
}

// searchSpotifyTracks : cherche des chansons d'un artiste sur Spotify
// Puis récupère les previews sur Deezer
func searchSpotifyTracks(artist string) ([]Track, error) {
	// 1. Obtenir un token Spotify
	token, err := getSpotifyToken()
	if err != nil {
		return nil, err
	}

	// 2. Chercher les chansons de l'artiste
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

	var spotifyResp spotifySearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&spotifyResp); err != nil {
		return nil, err
	}

	// 3. Pour chaque chanson trouvée, récupérer la preview sur Deezer
	var tracks []Track
	for _, item := range spotifyResp.Tracks.Items {
		if len(item.Artists) == 0 || len(tracks) >= 5 {
			continue
		}

		// Récupérer l'image de l'album
		cover := ""
		if len(item.Album.Images) > 0 {
			cover = item.Album.Images[0].URL
		}

		// Chercher la preview sur Deezer
		preview := findDeezerPreview(item.Name, item.Artists[0].Name)
		if preview != "" {
			tracks = append(tracks, Track{
				Title:      item.Name,
				Artist:     item.Artists[0].Name,
				PreviewURL: preview,
				AlbumCover: cover,
			})
		}
	}

	return tracks, nil
}

// findDeezerPreview : cherche une preview audio sur Deezer
func findDeezerPreview(title, artist string) string {
	searchURL := fmt.Sprintf("https://api.deezer.com/search?q=%s&limit=5", url.QueryEscape(artist+" "+title))

	resp, err := http.Get(searchURL)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()

	var result deezerSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return ""
	}

	// Retourner la première preview trouvée
	for _, item := range result.Data {
		if item.Preview != "" {
			return item.Preview
		}
	}

	return ""
}

// GetBlindTestTracksHandler : récupère 10 chansons aléatoires pour une catégorie
func GetBlindTestTracksHandler(w http.ResponseWriter, r *http.Request) {
	// Charger les catégories
	if len(categories) == 0 {
		if err := loadCategories(); err != nil {
			http.Error(w, "Erreur de chargement des catégories", http.StatusInternalServerError)
			return
		}
	}

	// Récupérer la catégorie demandée
	categoryID := r.URL.Query().Get("category")
	if categoryID == "" {
		categoryID = "rap-fr" // Par défaut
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

	// Mélanger les artistes
	artists := make([]string, len(selectedCategory.Artists))
	copy(artists, selectedCategory.Artists)
	rand.Shuffle(len(artists), func(i, j int) { artists[i], artists[j] = artists[j], artists[i] })

	// Récupérer des tracks pour chaque artiste
	var tracks []Track
	for _, artist := range artists {
		if len(tracks) >= 10 {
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

	if len(tracks) == 0 {
		http.Error(w, "Aucune chanson trouvée", http.StatusInternalServerError)
		return
	}

	// Mélanger les tracks
	rand.Shuffle(len(tracks), func(i, j int) { tracks[i], tracks[j] = tracks[j], tracks[i] })

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tracks)
}
