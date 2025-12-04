package main

import (
	"database/sql"
	"html/template"
	"log"
	"math/rand"
	"net/http"
	"strings"
	"sync"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

var sessions = make(map[string]string)
var sessionUsers = make(map[string]string)

// Structures pour le système de lobby
type GameLobby struct {
	ID         string
	Code       string
	Host       string
	Players    []LobbyPlayer
	MaxPlayers int
	Category   string
	Status     string // "waiting", "playing", "finished"
	CreatedAt  time.Time
}

type LobbyPlayer struct {
	Username string
	Score    int
	Ready    bool
}

// Lobbies en mémoire
var gameLobbies = make(map[string]*GameLobby)
var lobbyMutex sync.RWMutex

type User struct {
	Email    string
	Username string
	Password string
}

type PageData struct {
	Username   string
	IsLoggedIn bool
}

func InitDB() {
	var err error
	dbstring := "./database.db"

	DB, err = sql.Open("sqlite3", dbstring)
	if err != nil {
		log.Fatal(err)
	}

	createUserTable := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT NOT NULL,
		username TEXT NOT NULL, 
		password TEXT NOT NULL
	);`

	_, err = DB.Exec(createUserTable)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("✅ Base de données initialisée")
}

func RegisterPage(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/register.html")
	if err != nil {
		http.Error(w, "Erreur template", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Redirect(w, r, "/register", http.StatusSeeOther)
		return
	}

	user := User{
		Email:    r.FormValue("email"),
		Username: r.FormValue("username"),
		Password: r.FormValue("password"),
	}

	var existingUsername string
	err := DB.QueryRow("SELECT username FROM users WHERE username = ?", user.Username).Scan(&existingUsername)

	if err == nil {
		http.Error(w, "❌ Ce nom d'utilisateur est déjà pris", http.StatusBadRequest)
		return
	}

	var existingEmail string
	err = DB.QueryRow("SELECT email FROM users WHERE email = ?", user.Email).Scan(&existingEmail)

	if err == nil {
		http.Error(w, "❌ Cet email est déjà utilisé", http.StatusBadRequest)
		return
	}

	_, err = DB.Exec(`INSERT INTO users(email, username, password) VALUES (?, ?, ?)`,
		user.Email, user.Username, user.Password)

	if err != nil {
		http.Error(w, "❌ Erreur lors de l'inscription", http.StatusInternalServerError)
		return
	}

	sessionID := generateSessionID()
	sessions[user.Username] = sessionID
	sessionUsers[sessionID] = user.Username

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Path:     "/",
		MaxAge:   3600 * 24,
		HttpOnly: true,
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func LoginPage(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/login.html")
	if err != nil {
		log.Fatal(err)
	}
	tmpl.Execute(w, r)
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	username := r.FormValue("username")
	password := r.FormValue("password")

	var dbPassword string
	err := DB.QueryRow(`SELECT password FROM users WHERE username = ?`, username).Scan(&dbPassword)

	if err != nil || dbPassword != password {
		http.Error(w, "❌ Identifiants incorrects", http.StatusUnauthorized)
		return
	}

	sessionID := generateSessionID()
	sessions[username] = sessionID
	sessionUsers[sessionID] = username

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Path:     "/",
		MaxAge:   3600 * 24,
		HttpOnly: true,
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func generateSessionID() string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, 32)
	for i := range result {
		result[i] = chars[rand.Intn(len(chars))]
	}
	return string(result)
}

func Home(w http.ResponseWriter, r *http.Request) {
	data := PageData{
		IsLoggedIn: false,
	}

	cookie, err := r.Cookie("session_id")
	if err == nil {
		if username, exists := sessionUsers[cookie.Value]; exists {
			data.IsLoggedIn = true
			data.Username = username
		}
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "Erreur template", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, data)
}

func Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err == nil {
		if username, exists := sessionUsers[cookie.Value]; exists {
			delete(sessions, username)
			delete(sessionUsers, cookie.Value)
		}
	}

	http.SetCookie(w, &http.Cookie{
		Name:   "session_id",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func Multiplayer(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/multiplayer.html")
	if err != nil {
		http.Error(w, "Erreur template", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, r)
}

func CreateSalle(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		CreateLobbyHandler(w, r)
		return
	}

	tmpl, err := template.ParseFiles("templates/createsalle.html")
	if err != nil {
		http.Error(w, "Erreur template", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, r)
}

func JoinSalle(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		JoinLobbyHandler(w, r)
		return
	}

	tmpl, err := template.ParseFiles("templates/joinsalle.html")
	if err != nil {
		http.Error(w, "Erreur template", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, r)
}

func BlindTest(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/blindtest.html")
	if err != nil {
		http.Error(w, "Erreur chargement page", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, r)
}

// Générer un code de lobby à 6 chiffres unique
func generateLobbyCode() string {
	for {
		code := ""
		for i := 0; i < 6; i++ {
			code += string(rune('0' + rand.Intn(10)))
		}

		// Vérifier que le code n'existe pas déjà
		lobbyMutex.RLock()
		_, exists := gameLobbies[code]
		lobbyMutex.RUnlock()

		if !exists {
			return code
		}
	}
}

// Handler pour créer un lobby
func CreateLobbyHandler(w http.ResponseWriter, r *http.Request) {
	// Vérifier l'authentification
	cookie, err := r.Cookie("session_id")
	if err != nil {
		http.Error(w, "❌ Vous devez être connecté pour créer un lobby", http.StatusUnauthorized)
		return
	}

	username, exists := sessionUsers[cookie.Value]
	if !exists {
		http.Error(w, "❌ Session invalide", http.StatusUnauthorized)
		return
	}

	// Récupérer les paramètres du formulaire
	maxPlayers := 4 // Par défaut
	if r.FormValue("max_players") == "8" {
		maxPlayers = 8
	} else if r.FormValue("max_players") == "2" {
		maxPlayers = 2
	}
	category := r.FormValue("category")
	if category == "" {
		category = "rap-fr"
	}

	// Créer le lobby
	lobbyCode := generateLobbyCode()
	lobby := &GameLobby{
		ID:         lobbyCode,
		Code:       lobbyCode,
		Host:       username,
		Players:    []LobbyPlayer{{Username: username, Score: 0, Ready: false}},
		MaxPlayers: maxPlayers,
		Category:   category,
		Status:     "waiting",
		CreatedAt:  time.Now(),
	}

	// Sauvegarder le lobby
	lobbyMutex.Lock()
	gameLobbies[lobbyCode] = lobby
	lobbyMutex.Unlock()

	log.Printf("✅ Lobby créé : %s par %s (%d joueurs max)", lobbyCode, username, maxPlayers)

	// Rediriger vers la salle d'attente
	http.Redirect(w, r, "/lobby/"+lobbyCode, http.StatusSeeOther)
}

// Handler pour rejoindre un lobby
func JoinLobbyHandler(w http.ResponseWriter, r *http.Request) {
	// Vérifier l'authentification
	cookie, err := r.Cookie("session_id")
	if err != nil {
		http.Error(w, "❌ Vous devez être connecté pour rejoindre un lobby", http.StatusUnauthorized)
		return
	}

	username, exists := sessionUsers[cookie.Value]
	if !exists {
		http.Error(w, "❌ Session invalide", http.StatusUnauthorized)
		return
	}

	// Récupérer le code du lobby
	lobbyCode := strings.TrimSpace(r.FormValue("room_code"))
	if len(lobbyCode) != 6 {
		http.Error(w, "❌ Le code doit contenir exactement 6 chiffres", http.StatusBadRequest)
		return
	}

	// Vérifier que le code ne contient que des chiffres
	for _, char := range lobbyCode {
		if char < '0' || char > '9' {
			http.Error(w, "❌ Le code doit contenir uniquement des chiffres", http.StatusBadRequest)
			return
		}
	}

	// Vérifier que le lobby existe
	lobbyMutex.RLock()
	lobby, exists := gameLobbies[lobbyCode]
	lobbyMutex.RUnlock()

	if !exists {
		http.Error(w, "❌ Lobby introuvable avec ce code", http.StatusNotFound)
		return
	}

	// Vérifier que le lobby n'est pas plein
	if len(lobby.Players) >= lobby.MaxPlayers {
		http.Error(w, "❌ Ce lobby est complet", http.StatusBadRequest)
		return
	}

	// Vérifier que le joueur n'est pas déjà dans le lobby
	for _, player := range lobby.Players {
		if player.Username == username {
			// Déjà dans le lobby, rediriger directement
			http.Redirect(w, r, "/lobby/"+lobbyCode, http.StatusSeeOther)
			return
		}
	}

	// Ajouter le joueur au lobby
	lobbyMutex.Lock()
	lobby.Players = append(lobby.Players, LobbyPlayer{Username: username, Score: 0, Ready: false})
	lobbyMutex.Unlock()

	log.Printf("✅ %s a rejoint le lobby %s (%d/%d joueurs)", username, lobbyCode, len(lobby.Players), lobby.MaxPlayers)

	// Rediriger vers la salle d'attente
	http.Redirect(w, r, "/lobby/"+lobbyCode, http.StatusSeeOther)
}

// Page de lobby (salle d'attente)
func LobbyHandler(w http.ResponseWriter, r *http.Request) {
	// Extraire le code du lobby depuis l'URL
	path := r.URL.Path
	if !strings.HasPrefix(path, "/lobby/") {
		http.NotFound(w, r)
		return
	}
	lobbyCode := path[7:] // Enlever "/lobby/"

	// Vérifier l'authentification
	cookie, err := r.Cookie("session_id")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	username, exists := sessionUsers[cookie.Value]
	if !exists {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Vérifier que le lobby existe
	lobbyMutex.RLock()
	lobby, exists := gameLobbies[lobbyCode]
	lobbyMutex.RUnlock()

	if !exists {
		http.Error(w, "❌ Lobby introuvable", http.StatusNotFound)
		return
	}

	// Vérifier que l'utilisateur est dans le lobby
	userInLobby := false
	for _, player := range lobby.Players {
		if player.Username == username {
			userInLobby = true
			break
		}
	}

	if !userInLobby {
		http.Error(w, "❌ Vous n'êtes pas dans ce lobby", http.StatusForbidden)
		return
	}

	// Préparer les données pour le template
	data := struct {
		Lobby    *GameLobby
		Username string
		IsHost   bool
	}{
		Lobby:    lobby,
		Username: username,
		IsHost:   username == lobby.Host,
	}

	// Afficher la page de lobby avec fonctions helper
	tmpl := template.New("lobby.html").Funcs(template.FuncMap{
		"sub": func(a, b int) int {
			return a - b
		},
	})

	tmpl, err = tmpl.ParseFiles("templates/lobby.html")
	if err != nil {
		http.Error(w, "Erreur template lobby", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, data)
}

// API pour quitter un lobby
func LeaveLobbyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	// Vérifier l'authentification
	cookie, err := r.Cookie("session_id")
	if err != nil {
		http.Error(w, "❌ Non authentifié", http.StatusUnauthorized)
		return
	}

	username, exists := sessionUsers[cookie.Value]
	if !exists {
		http.Error(w, "❌ Session invalide", http.StatusUnauthorized)
		return
	}

	lobbyCode := r.FormValue("lobby_code")
	if lobbyCode == "" {
		http.Error(w, "❌ Code de lobby manquant", http.StatusBadRequest)
		return
	}

	lobbyMutex.Lock()
	lobby, exists := gameLobbies[lobbyCode]
	if !exists {
		lobbyMutex.Unlock()
		http.Error(w, "❌ Lobby introuvable", http.StatusNotFound)
		return
	}

	// Retirer le joueur du lobby
	for i, player := range lobby.Players {
		if player.Username == username {
			lobby.Players = append(lobby.Players[:i], lobby.Players[i+1:]...)
			break
		}
	}

	// Si le lobby est vide, le supprimer
	if len(lobby.Players) == 0 {
		delete(gameLobbies, lobbyCode)
		log.Printf("🗑️ Lobby %s supprimé (vide)", lobbyCode)
	} else if lobby.Host == username && len(lobby.Players) > 0 {
		// Si l'hôte quitte, transférer à un autre joueur
		lobby.Host = lobby.Players[0].Username
		log.Printf("👑 Nouveau hôte du lobby %s : %s", lobbyCode, lobby.Host)
	}

	lobbyMutex.Unlock()

	log.Printf("👋 %s a quitté le lobby %s", username, lobbyCode)
	http.Redirect(w, r, "/multiplayer", http.StatusSeeOther)
}

func main() {
	rand.Seed(time.Now().UnixNano())
	InitDB()
	defer DB.Close()

	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("/", Home)
	http.HandleFunc("/register", RegisterPage)
	http.HandleFunc("/register-submit", RegisterHandler)
	http.HandleFunc("/login", LoginPage)
	http.HandleFunc("/login-submit", LoginHandler)
	http.HandleFunc("/logout", Logout)
	http.HandleFunc("/home", Home)
	http.HandleFunc("/multiplayer", Multiplayer)
	http.HandleFunc("/createsalle", CreateSalle)
	http.HandleFunc("/joinsalle", JoinSalle)
	http.HandleFunc("/blindtest", BlindTest)

	// Routes pour les lobbies multijoueur
	http.HandleFunc("/lobby/", LobbyHandler)
	http.HandleFunc("/api/lobby/leave", LeaveLobbyHandler)

	http.HandleFunc("/api/blindtest/categories", GetCategoriesHandler)
	http.HandleFunc("/api/blindtest/tracks", GetBlindTestTracksHandler)
	http.HandleFunc("/ws/blindtest", BlindTestWSHandler)

	log.Println("🎵 Serveur démarré sur http://localhost:8083")
	log.Fatal(http.ListenAndServe(":8083", nil))
}
