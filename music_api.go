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
	spotifyClientID     = getEnv("SPOTIFY_CLIENT_ID", "b3b2758405b84526a493f5d5e6163a41")
	spotifyClientSecret = getEnv("SPOTIFY_CLIENT_SECRET", "dfb9876bb5dd4525b0abaac708e6fd9b")
	spotifyToken        string
	tokenExpiry         time.Time
)

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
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
	artists := []string{"Werenoi", "Josman", "PLK", "BU$HI", "Neross",
		"Yvnis", "55ASKY", "FEMTOGO", "J9ueve", "Bekar",
		"Lorenzo", "Lesram", "Ninho", "Alpha Wann", "Luther", "Orelsan", "VEN1", "NeS", "Folie's", "Houdi", "So La Lune", "Jeune Lion"}

	// Mélanger la liste des artistes
	rand.Shuffle(len(artists), func(i, j int) { artists[i], artists[j] = artists[j], artists[i] })

	var tracks []Track
	usedArtists := make(map[string]bool)

	for _, artist := range artists {
		if len(tracks) >= 5 {
			break
		}

		if usedArtists[artist] {
			continue
		}

		if found, _ := searchSpotifyTracks(artist); len(found) > 0 {
			tracks = append(tracks, found[0])
			usedArtists[artist] = true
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
		if len(item.Artists) == 0 || len(tracks) >= 3 {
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

func findDeezerPreview(title, artist string) (string, string) {
	url := fmt.Sprintf("https://api.deezer.com/search?q=%s&limit=5", url.QueryEscape(artist+" "+title))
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
