#!/bin/sh
set -eu

MONGO_HOST="${MONGO_HOST:-127.0.0.1}"
MONGO_PORT="${MONGO_PORT:-27017}"

MONGO_ROOT_USERNAME="$(cat /run/secrets/mongo_root_username)"
MONGO_ROOT_PASSWORD="$(cat /run/secrets/mongo_root_password)"

mongosh \
    --quiet \
    --host "$MONGO_HOST" \
    --port "$MONGO_PORT" \
    --username "$MONGO_ROOT_USERNAME" \
    --password "$MONGO_ROOT_PASSWORD" \
    --authenticationDatabase admin \
    --eval 'quit(db.adminCommand({ ping: 1 }).ok === 1 ? 0 : 1)'
