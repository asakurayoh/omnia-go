#!/usr/bin/env bash
# Runs the Go server, the queue worker and Vite.
cd /var/www/html || exit 1
test -d node_modules || npm ci || exit 1
exec laravel dev
