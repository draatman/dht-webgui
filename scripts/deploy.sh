#!/bin/sh
set -eu

BRANCH=${1:-feat/geolite2-updates}
git fetch origin
git switch "$BRANCH"
git pull --ff-only origin "$BRANCH"

sudo docker compose -f docker-compose.prod.yml up -d --build
sudo docker compose -f docker-compose.prod.yml ps
