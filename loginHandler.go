package main

import (
	"html/template"
	"log"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
	Email    string
	Username string
	Password string
}

type PageData struct {
	Username   string
	IsLoggedIn bool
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

	if err := PasswordCNIL(user.Password, user.Email, user.Username); err != nil {
		http.Error(w, "❌ "+err.Error(), http.StatusBadRequest)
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
