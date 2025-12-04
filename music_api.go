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
	spotifyClientID     = "b3b2758405b84526a493f5d5e6163a41"
	spotifyClientSecret = "dfb9876bb5dd4525b0abaac708e6fd9b"
	spotifyToken        string
	tokenExpiry         time.Time
	categories          []Category
)

type Category struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Artists     []string `json:"artists"`
}

type Track struct {
	Title      string `json:"title"`
	Artist     string `json:"artist"`
	PreviewURL string `json:"preview_url"`
	AlbumCover string `json:"album_cover"`
}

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

type deezerSearchResponse struct {
	Data []struct {
		Title   string
		Preview string
	}
}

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

	var result spotifyTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	spotifyToken = result.AccessToken
	tokenExpiry = time.Now().Add(time.Duration(result.ExpiresIn) * time.Second)
	return spotifyToken, nil
}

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

	var spotifyResp spotifySearchResponse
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

	for _, item := range result.Data {
		if item.Preview != "" {
			return item.Preview
		}
	}

	return ""
}

func GetBlindTestTracksHandler(w http.ResponseWriter, r *http.Request) {
	if len(categories) == 0 {
		if err := loadCategories(); err != nil {
			http.Error(w, "Erreur de chargement des catégories", http.StatusInternalServerError)
			return
		}
	}

	categoryID := r.URL.Query().Get("category")
	if categoryID == "" {
		categoryID = "rap-fr"
	}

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
	rand.Shuffle(len(artists), func(i, j int) { artists[i], artists[j] = artists[j], artists[i] })

	var tracks []Track
	for _, artist := range artists {
		if len(tracks) >= 10 {
			break
		}

		found, err := searchSpotifyTracks(artist)
		if err != nil || len(found) == 0 {
			continue
		}

		randomTrack := found[rand.Intn(len(found))]
		tracks = append(tracks, randomTrack)
	}

	if len(tracks) == 0 {
		http.Error(w, "Aucune chanson trouvée", http.StatusInternalServerError)
		return
	}

	rand.Shuffle(len(tracks), func(i, j int) { tracks[i], tracks[j] = tracks[j], tracks[i] })

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tracks)
}
