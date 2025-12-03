package main

import (
	"database/sql"
	"html/template"
	"log"
	"net/http"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

type User struct {
	Email    string
	Username string
	Password string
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
	tmpl, err := template.ParseFiles("register.html")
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

	tmpl, err := template.ParseFiles("index.html")
	if err != nil {
		http.Error(w, "Erreur template", http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, user)
}

func LoginPage(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("login.html")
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

	user := User{
		Username: username,
	}

	tmpl, err := template.ParseFiles("index.html")
	if err != nil {
		http.Error(w, "Erreur template", http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, user)
}

func Home(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("index.html")
	if err != nil {
		http.Error(w, "Erreur template", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)
}

func CreateSalle(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("createsalle.html")
	if err != nil {
		http.Error(w, "Erreur template", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, r)
}

func JoinSalle(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("joinsalle.html")
	if err != nil {
		http.Error(w, "Erreur template", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, r)
}

func main() {
	InitDB()
	defer DB.Close()

	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("/", RegisterPage)
	http.HandleFunc("/register", RegisterPage)
	http.HandleFunc("/register-submit", RegisterHandler)
	http.HandleFunc("/login", LoginPage)
	http.HandleFunc("/login-submit", LoginHandler)
	http.HandleFunc("/home", Home)
	http.HandleFunc("/createsalle", CreateSalle)
	http.HandleFunc("/joinsalle", JoinSalle)

	log.Println("🚀 Serveur démarré sur http://localhost:8083")
	http.ListenAndServe(":8083", nil)
}
