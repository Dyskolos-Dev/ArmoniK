package main

import (
	"database/sql"
	"encoding/json"
	"html/template"
	"log"
	"math/rand"
	"net/http"
	"time"

	"golang.org/x/crypto/bcrypt"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

var sessions = make(map[string]string)
var sessionUsers = make(map[string]string)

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

	createRoomTable := `
	CREATE TABLE IF NOT EXISTS rooms (
		code TEXT PRIMARY KEY,
		hostname TEXT NOT NULL,
		jeu TEXT NOT NULL
	);`

	_, err = DB.Exec(createRoomTable)
	if err != nil {
		log.Fatal(err)
	}

	createROOM_USERSTable := `
	CREATE TABLE IF NOT EXISTS rooms_User (
		code_rooms TEXT NOT NULL,
		username_rooms TEXT NOT NULL,
		FOREIGN KEY(code_rooms) REFERENCES rooms(code),
		FOREIGN KEY(username_rooms) REFERENCES users(username)
	);`

	_, err = DB.Exec(createROOM_USERSTable)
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

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "❌ Erreur lors du cryptage", http.StatusInternalServerError)
		return
	}

	_, err = DB.Exec(`INSERT INTO users(email, username, password) VALUES (?, ?, ?)`,
		user.Email, user.Username, string(hashedPassword))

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

	http.Redirect(w, r, "/home", http.StatusSeeOther)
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

	if err != nil {
		http.Error(w, "❌ Identifiants incorrects", http.StatusUnauthorized)
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(dbPassword), []byte(password))
	if err != nil {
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

	http.Redirect(w, r, "/home", http.StatusSeeOther)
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
	tmpl, err := template.ParseFiles("templates/createsalle.html")
	if err != nil {
		http.Error(w, "Erreur template", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, r)
}

func JoinSalle(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/joinsalle.html")
	if err != nil {
		http.Error(w, "Erreur template", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, r)
}

func CreateRoomHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	cookie, err := r.Cookie("session_id")
	if err != nil {
		http.Error(w, "Non authentifié", http.StatusUnauthorized)
		return
	}
	username, ok := sessionUsers[cookie.Value]
	if !ok {
		http.Error(w, "Session invalide", http.StatusUnauthorized)
		return
	}

	jeu := r.FormValue("jeu")
	maxPlayers := r.FormValue("max_players")
	category := r.FormValue("category")
	maxRounds := r.FormValue("max_rounds")

	if jeu == "" || maxPlayers == "" || maxRounds == "" {
		http.Error(w, "Champs manquants", http.StatusBadRequest)
		return
	}

	if jeu == "blindtest" && category == "" {
		http.Error(w, "Catégorie requise pour le blindtest", http.StatusBadRequest)
		return
	}

	code := CodeRandom()

	_, err = DB.Exec(`INSERT INTO rooms (code, hostname, jeu) VALUES (?, ?, ?)`, code, username, jeu)
	if err != nil {
		http.Error(w, "Erreur création room", http.StatusInternalServerError)
		return
	}

	_, err = DB.Exec(`INSERT INTO rooms_User (code_rooms, username_rooms) VALUES (?, ?)`, code, username)
	if err != nil {
		http.Error(w, "Erreur ajout joueur", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"code": code,
		"host": username,
	})
}

func Lobby(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/lobby.html")
	if err != nil {
		http.Error(w, "Erreur template", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)
}

func BlindTest(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/blindtest.html")
	if err != nil {
		http.Error(w, "Erreur chargement page", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, r)
}

func PetitbacHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/petitbac.html")
	if err != nil {
		log.Fatal(err)
	}
	tmpl.Execute(w, nil)
}

func JoinRoomHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	cookie, err := r.Cookie("session_id")
	if err != nil {
		http.Error(w, "Non authentifié", http.StatusUnauthorized)
		return
	}
	username, ok := sessionUsers[cookie.Value]
	if !ok {
		http.Error(w, "Session invalide", http.StatusUnauthorized)
		return
	}
	code := r.FormValue("code")
	if code == "" {
		http.Error(w, "Code manquant", http.StatusBadRequest)
		return
	}

	var RoomVerif string
	err = DB.QueryRow(`SELECT code FROM rooms WHERE code = ?;`, code).Scan(&RoomVerif)
	if err != nil {
		http.Error(w, "Room introuvable", http.StatusNotFound)
		return
	}

	_, err = DB.Exec(`INSERT INTO rooms_User (code_rooms, username_rooms) VALUES(?, ?);`, code, username)
	if err != nil {
		http.Error(w, "Erreur ajout joueur", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/lobby?code="+code, http.StatusFound)
}

func main() {
	rand.Seed(time.Now().UnixNano())
	InitDB()
	defer DB.Close()

	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("/", LoginPage)
	http.HandleFunc("/register", RegisterPage)
	http.HandleFunc("/register-submit", RegisterHandler)
	http.HandleFunc("/login", LoginPage)
	http.HandleFunc("/login-submit", LoginHandler)
	http.HandleFunc("/logout", Logout)
	http.HandleFunc("/home", Home)
	http.HandleFunc("/multiplayer", Multiplayer)
	http.HandleFunc("/createsalle", CreateSalle)
	http.HandleFunc("/create-room", CreateRoomHandler)
	http.HandleFunc("/joinsalle", JoinSalle)
	http.HandleFunc("/lobby", Lobby)
	http.HandleFunc("/blindtest", BlindTest)
	http.HandleFunc("/api/categories", GetCategoriesHandler)
	http.HandleFunc("/ws/blindtest", BlindTestWSHandler)
	http.HandleFunc("/petitbac", PetitbacHandler)
	http.HandleFunc("/ws/petitbac", PetitBacWSHandler)
	http.HandleFunc("/ws/lobby", RoomWSHandler)
	http.HandleFunc("/joinroom", JoinRoomHandler)

	log.Println("🎵 Serveur démarré sur http://localhost:8083")
	log.Fatal(http.ListenAndServe(":8083", nil))
}
