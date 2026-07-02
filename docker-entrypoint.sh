#!/bin/sh
# docker-entrypoint.sh — seeds /etc/tabibu/tabibu.toml from the image defaults
# on first run, then hands off to CMD (tabibu server start).
#
# Subsequent container restarts: the mounted volume already has the file, so
# this is a no-op — any changes made via `tabibu config set` or
# `tabibu api-key create` survive restarts unchanged.
set -e

CONFIG_FILE="/etc/tabibu/tabibu.toml"
CONFIG_DEFAULT="/etc/tabibu-defaults/tabibu.toml"

if [ ! -f "$CONFIG_FILE" ]; then
    echo "[entrypoint] First run detected — seeding ${CONFIG_FILE} from image defaults."
    cp "$CONFIG_DEFAULT" "$CONFIG_FILE"
    chmod 600 "$CONFIG_FILE"
    echo "[entrypoint] Config seeded. Edit ${CONFIG_FILE} or use 'tabibu config set' to customise."
else
    echo "[entrypoint] Found existing ${CONFIG_FILE} — using it as-is."
fi

exec "$@"
