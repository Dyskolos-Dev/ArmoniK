#!/bin/bash
# Script de lancement du serveur blind test

# Charger les variables d'environnement
if [ -f .env ]; then
    source .env
else
    echo "⚠️  Fichier .env non trouvé. Copier .env.example vers .env et configurer vos clés Spotify."
    exit 1
fi

# Lancer le serveur
echo "🎵 Démarrage du serveur blind test..."
go run server.go music_api.go
