# 🎵 Groupie Tracker - Plateforme Multijoueur de Jeux Musicaux

[![Review Assignment Due Date](https://classroom.github.com/assets/deadline-readme-button-22041afd0340ce965d47ae6ef1cefeee28c7c493a6346c4f15d667ab976d596c.svg)](https://classroom.github.com/a/ZND1-UNW)

## 📋 Description

**Groupie Tracker** est une plateforme web multijoueur proposant deux jeux musicaux interactifs en temps réel :

- 🎧 **Blind Test** : Devinez le titre d'une musique le plus rapidement possible
- 📝 **Petit Bac Musical** : Trouvez des mots musicaux commençant par une lettre donnée

## 🎯 Objectifs du Projet

Développer une application web complète avec :
- Système d'authentification sécurisé
- Gestion de salles multijoueurs
- Communication temps réel via WebSockets
- Intégration de l'API Spotify
- Interface responsive et intuitive

## 🛠️ Technologies Utilisées

| Catégorie | Technologie |
|-----------|-------------|
| **Backend** | Go (Golang) |
| **Frontend** | HTML5, CSS3 |
| **JavaScript** | Animations & WebSockets uniquement |
| **Base de données** | SQLite |
| **API Musicale** | Spotify Web API |
| **Communication** | WebSockets |

## 🎮 Les Jeux

### 1. Blind Test
- Écoute d'extraits musicaux
- Devinez le titre le plus rapidement possible
- Système de scoring basé sur la rapidité
- Mode multijoueur compétitif

### 2. Petit Bac Musical
- Catégories musicales (artistes, albums, genres, etc.)
- Trouver des mots commençant par une lettre imposée
- Validation collective des réponses
- Points bonus pour les réponses originales

## 📁 Structure du Projet

```
groupie-tracker-gp-armonik/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── auth/
│   ├── database/
│   ├── game/
│   ├── room/
│   └── websocket/
├── static/
│   ├── css/
│   ├── js/
│   └── images/
├── templates/
├── data/
│   └── database.db
├── go.mod
├── go.sum
└── README.md
```

## 🚀 Installation et Lancement

### Prérequis
- Go 1.21 ou supérieur
- Git

### Installation

```bash
# Cloner le repository
git clone [URL_DU_REPO]
cd groupie-tracker-gp-armonik

# Installer les dépendances
go mod download

# Configuration API Spotify
# Créer un fichier .env et ajouter vos credentials
SPOTIFY_CLIENT_ID=votre_client_id
SPOTIFY_CLIENT_SECRET=votre_client_secret
```

### Lancement

```bash
# Démarrer le serveur
go run cmd/server/main.go

# Accéder à l'application
# Ouvrir http://localhost:8080 dans votre navigateur
```

## 📅 Équipe

| Pseudo GitHub | Rôle |
|---------------|------|
| @armonik      | Développeur Backend |
| @autre-membre | Développeur Frontend |
| @membre3      | Designer UI/UX |
| @membre4      | Testeur QA |

## 📝 Notes

- Pensez à remplir le fichier `.env` avec vos propres identifiants Spotify pour tester l'intégration de l'API.
- Pour toute question, veuillez ouvrir une issue sur le dépôt GitHub du projet.

---

Merci d'avoir consulté notre projet Groupie Tracker. Nous sommes impatients de recevoir vos retours !
