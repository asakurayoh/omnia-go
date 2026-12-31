#!/usr/bin/env bash
# Lance le serveur Go, la file d'attente et Vite.
cd /var/www/html || exit 1
test -d node_modules || npm ci || exit 1
exec laravel dev
