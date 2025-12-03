# 🎵 Blind Test ArmoniK

## Configuration

✅ **Aucune configuration nécessaire !**

Le jeu utilise l'API **Deezer** qui est :
- Gratuite
- Sans clé API
- Fournit des extraits de 30 secondes pour tous les morceaux

## Lancement

```bash
go run server.go music_api.go
```

Puis ouvrir **http://localhost:8083** et cliquer sur "🎮 Jouer au Blind Test"

## Comment ça marche ?

1. **Deezer** fournit les morceaux d'artistes rap/hip-hop populaires
2. Chaque morceau a un extrait de 30 secondes garanti
3. Le joueur écoute et devine le titre !

## Fonctionnalités

- 🎵 5 manches par partie
- ⏱️ 30 secondes par morceau avec timer
- 🏆 Score avec bonus de rapidité (100 pts de base + 3 pts/seconde restante)
- 📸 Pochette d'album révélée après la réponse
- ✨ Validation intelligente (ignore accents, ponctuation, casse)
- 🎤 16 artistes rap/hip-hop (Eminem, Drake, Booba, PNL, etc.)

## Artistes disponibles

**International:** Eminem, 50 Cent, Snoop Dogg, Dr Dre, Kendrick Lamar, Drake, Travis Scott, J Cole, Kanye West, Post Malone

**Français:** Booba, PNL, Ninho, Jul, Nekfeu, Orelsan
