package main

import (
	"database/sql"
	"log"
	"net/http"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

var sessions = make(map[string]string)
var sessionUsers = make(map[string]string)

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
		jeu TEXT NOT NULL,
		max_rounds INTEGER DEFAULT 10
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

	// Migration: Ajouter la colonne category si elle n'existe pas
	_, err = DB.Exec(`ALTER TABLE rooms ADD COLUMN category TEXT;`)
	if err != nil {
		// Ignore l'erreur si la colonne existe déjà
	}

	// Migration: Ajouter la colonne max_players si elle n'existe pas
	_, err = DB.Exec(`ALTER TABLE rooms ADD COLUMN max_players INTEGER DEFAULT 2;`)
	if err != nil {
		// Ignore l'erreur si la colonne existe déjà
	}

	log.Println("✅ Base de données initialisée")
}

func main() {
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
