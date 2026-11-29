#!/bin/sh
set -eu

MONGO_INITDB_ROOT_USERNAME="$(cat /run/secrets/mongo_root_username)"
MONGO_INITDB_ROOT_PASSWORD="$(cat /run/secrets/mongo_root_password)"

MONGO_DB_USER="$(cat /run/secrets/mongo_db_username)"
MONGO_DB_PASSWORD="$(cat /run/secrets/mongo_db_password)"

export MONGO_INITDB_ROOT_USERNAME
export MONGO_INITDB_ROOT_PASSWORD
export MONGO_DB_USER
export MONGO_DB_PASSWORD

exec /usr/local/bin/docker-entrypoint.sh "$@"
