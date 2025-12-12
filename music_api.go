package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"strings"
)

var categories []Category

type Category struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Artists []string `json:"artists"`
}

type Track struct {
	Title      string `json:"title"`
	Artist     string `json:"artist"`
	PreviewURL string `json:"preview_url"`
	AlbumCover string `json:"album_cover"`
}

type deezerSearchResponse struct {
	Data []struct {
		Title   string `json:"title"`
		Preview string `json:"preview"`
		Artist  struct {
			Name string `json:"name"`
		} `json:"artist"`
		Album struct {
			Cover string `json:"cover_medium"`
		} `json:"album"`
	} `json:"data"`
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
	json.NewEncoder(w).Encode(map[string]interface{}{
		"categories": categories,
	})
}

func searchDeezerTracks(artist string) ([]Track, error) {
	searchURL := fmt.Sprintf("https://api.deezer.com/search?q=artist:\"%s\"&limit=30", url.QueryEscape(artist))

	resp, err := http.Get(searchURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result deezerSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	var tracks []Track
	artistLower := strings.ToLower(strings.TrimSpace(artist))

	for _, item := range result.Data {
		if item.Preview == "" {
			continue
		}
		itemArtistLower := strings.ToLower(strings.TrimSpace(item.Artist.Name))

		if itemArtistLower == artistLower ||
			strings.HasPrefix(itemArtistLower, artistLower+" ") ||
			strings.HasPrefix(itemArtistLower, artistLower+",") {
			tracks = append(tracks, Track{
				Title:      item.Title,
				Artist:     item.Artist.Name,
				PreviewURL: item.Preview,
				AlbumCover: item.Album.Cover,
			})
		}
	}

	return tracks, nil
}

func loadTracksForGame(category string, maxTracks int) []Track {
	if len(categories) == 0 {
		loadCategories()
	}

	var artists []string
	for _, cat := range categories {
		if cat.ID == category {
			artists = cat.Artists
			break
		}
	}

	if len(artists) == 0 {
		return []Track{}
	}

	rand.Shuffle(len(artists), func(i, j int) {
		artists[i], artists[j] = artists[j], artists[i]
	})

	tracks := []Track{}
	for _, artist := range artists {
		if len(tracks) >= maxTracks {
			break
		}

		found, err := searchDeezerTracks(artist)
		if err == nil && len(found) > 0 {
			tracks = append(tracks, found[0])
		} //ca prends le 1er morceau trv de l'artiste
	}

	return tracks
}
