#!/bin/bash
# usage: generate.sh UID GID
# Generates one turn of the game in /game (game.hst, game.xy, game.m*, game.x*).
# /engine must contain stars.exe and Stars.ini. Results belong to UID:GID.
set -eu

mkdir -p /s/g /e
cp /engine/stars.exe /e/
cp /engine/Stars.ini /wp/drive_c/windows/Stars.ini
cp /game/game.* /s/g/
ln -sfn /s /wp/dosdevices/s:
ln -sfn /e /wp/dosdevices/e:

Xvfb :9 -screen 0 1024x768x16 >/dev/null 2>&1 &
export DISPLAY=:9
sleep 1

status=0
timeout 30 wine 'e:\stars.exe' -g 's:\g\game.hst' || status=$?
cp /s/g/game.* /game/
chown "$1:$2" /game/game.*
wineserver -k || true
exit "$status"
