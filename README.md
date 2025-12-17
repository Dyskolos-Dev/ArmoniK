# 🎵 ArmoniK - Plateforme de Jeux Musicaux

ArmoniK est une plateforme web interactive proposant des jeux musicaux multijoueurs. Testez vos connaissances musicales à travers deux modes de jeu captivants : le Blind Test et le Petit Bac Musical.

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)
![License](https://img.shields.io/badge/license-MIT-blue.svg)

## 📋 Présentation du Projet

ArmoniK permet aux utilisateurs de créer ou rejoindre des salles de jeu pour s'affronter en temps réel. Le projet utilise des WebSockets pour garantir une synchronisation parfaite entre tous les joueurs.

### Fonctionnalités principales

- **Blind Test Multijoueur** : Devinez l'artiste ou le titre d'extraits musicaux issus de 7 catégories différentes (Rap FR, Rap US, Pop, Old School, Afro, Rock, Électro)
- **Petit Bac Musical** : Trouvez rapidement des artistes, albums, groupes et instruments commençant par une lettre imposée
- **Système de salles** : Créez des parties privées avec code de salle unique
- **Gestion des utilisateurs** : Inscription, connexion et profils personnalisés
- **Classements en temps réel** : Système de points avec podium pour chaque partie
- **Interface moderne** : Design responsive et animations fluides

## 👥 L'Équipe

Ce projet a été développé par quatre étudiants en Informatique à **Lyon Ynov Campus** :

| Développeur | GitHub |
|------------|--------|
| **Baptiste BEUILLÉ** | [@dyskolos-Dev](https://github.com/dyskolos-Dev) |
| **Arthur GUILLAUME** | [@guiarthur7](https://github.com/guiarthur7) |
| **Ethan BACQUIER** | [@TatouneYnov](https://github.com/TatouneYnov) |
| **Noé LEONE** | [@Xeax69](https://github.com/Xeax69) |

## 🛠️ Technologies Utilisées

### Backend
- **Go 1.21+** - Langage principal
- **SQLite** - Base de données
- **Gorilla WebSocket** - Communication temps réel
- **API Deezer** - Récupération des extraits musicaux
- **bcrypt** - Chiffrement des mots de passe

### Frontend
- **HTML5/CSS3** - Structure et style
- **JavaScript** - Logique client
- **WebSocket API** - Communication bidirectionnelle

## 📦 Installation

### Prérequis

- Go 1.21 ou supérieur
- Git

### Étapes d'installation

1. **Cloner le repository**
```bash
git clone https://github.com/Lyon-Ynov-Campus/groupie-tracker-gp-armonik.git
cd groupie-tracker-gp-armonik
```

2. **Installer les dépendances Go**
```bash
go mod download
```

Les dépendances principales sont :
- `github.com/gorilla/websocket` - WebSockets
- `golang.org/x/crypto/bcrypt` - Chiffrement
- `modernc.org/sqlite` - Driver SQLite

## 🚀 Lancement du Projet

### Démarrage du serveur

```bash
go run .
```

Le serveur démarre sur **http://localhost:8083**

### Accès à l'application

Une fois le serveur lancé, ouvrez votre navigateur et accédez à :
```
http://localhost:8083
```

## 📖 Guide d'Utilisation

### Création d'un compte

1. Cliquez sur "Connexion / Inscription"
2. Sélectionnez "Créer un compte"
3. Remplissez le formulaire avec un pseudo, email et mot de passe

### Lancer une partie

1. Connectez-vous à votre compte
2. Cliquez sur "Jouer maintenant"
3. Choisissez votre jeu (Blind Test ou Petit Bac)
4. Configurez la partie :
   - Sélectionnez une catégorie
   - Définissez le nombre de manches (10-30)
   - Choisissez le nombre de joueurs maximum
5. Partagez le code de salle avec vos amis
6. Démarrez la partie une fois tous les joueurs connectés !

### Blind Test

- Écoutez l'extrait musical
- Tapez le nom de l'artiste ou le titre de la chanson
- Le premier à répondre correctement gagne 30 points, les suivants 20 points
- Le joueur avec le plus de points à la fin remporte la partie

### Petit Bac Musical

- Une lettre aléatoire est affichée
- Trouvez rapidement des mots musicaux commençant par cette lettre
- Votez pour valider les réponses des autres joueurs
- Gagnez des points selon les réponses validées

## 📁 Structure du Projet

```
groupie-tracker-gp-armonik/
├── config/
│   └── categories.json          # Catégories musicales Deezer
├── static/
│   ├── *.css                    # Feuilles de style
│   ├── image.png                # Logo
│   └── favicon.ico              # Icône du site
├── templates/
│   ├── index.html               # Page d'accueil
│   ├── login.html               # Page de connexion
│   ├── register.html            # Page d'inscription
│   ├── createsalle.html         # Création de salle
│   ├── lobby.html               # Salle d'attente
│   ├── blindtest.html           # Interface Blind Test
│   └── petitbac.html            # Interface Petit Bac
├── server.go                    # Point d'entrée et routage
├── loginHandler.go              # Gestion authentification
├── roomHandler.go               # Gestion des salles
├── blindtest_ws.go              # WebSocket Blind Test
├── blindtest_game.go            # Logique de jeu Blind Test
├── petitbac_ws.go               # WebSocket Petit Bac
├── music_api.go                 # Interface API Deezer
├── utilitaire.go                # Fonctions utilitaires
├── go.mod                       # Dépendances Go
└── README.md                    # Documentation
```

## 🔧 Configuration

### Base de données

La base de données SQLite est automatiquement créée au démarrage dans le fichier `database.db`. Elle contient :
- Table `users` : Comptes utilisateurs
- Table `rooms` : Salles de jeu
- Table `rooms_User` : Association joueurs/salles

### Port du serveur

Par défaut, le serveur écoute sur le port `8083`. Pour le modifier, éditez le fichier `server.go` :

```go
log.Fatal(http.ListenAndServe(":VOTRE_PORT", nil))
```

## 🎮 Modes de Jeu

### Blind Test
- **Catégories** : 7 genres musicaux
- **Manches** : 10 à 30 au choix
- **Points** : 30 pour le premier, 20 pour les suivants
- **Temps** : 30 secondes par manche

### Petit Bac Musical
- **Catégories** : Artiste, Album, Groupe, Instrument, Featuring
- **Temps limité** : Course contre la montre
- **Vote collectif** : Validation communautaire des réponses

## 🤝 Contribution

Les contributions sont les bienvenues ! N'hésitez pas à :
1. Fork le projet
2. Créer une branche (`git checkout -b feature/amelioration`)
3. Commit vos changements (`git commit -m 'Ajout d'une fonctionnalité'`)
4. Push vers la branche (`git push origin feature/amelioration`)
5. Ouvrir une Pull Request

## 📄 Licence

Ce projet est sous licence MIT. Voir le fichier LICENSE pour plus de détails.

## 🐛 Problèmes Connus

- Le navigateur doit autoriser la lecture automatique de l'audio pour le Blind Test
- Une connexion internet stable est requise pour l'API Deezer

## 📞 Contact

Pour toute question ou suggestion, contactez l'équipe via GitHub :
- Issues : [GitHub Issues](https://github.com/Lyon-Ynov-Campus/groupie-tracker-gp-armonik/issues)

---

**Développé avec ❤️ par l'équipe ArmoniK - Lyon Ynov Campus 2025**
