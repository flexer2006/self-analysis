#!/bin/sh
set -eu

mongosh --quiet \
    --username "$MONGO_INITDB_ROOT_USERNAME" \
    --password "$MONGO_INITDB_ROOT_PASSWORD" \
    --authenticationDatabase admin \
    "$MONGO_DB_NAME" \
    --eval '
        const dbName = process.env.MONGO_DB_NAME;
        const username = process.env.MONGO_DB_USER;
        const password = process.env.MONGO_DB_PASSWORD;
        const role = process.env.MONGO_DB_ROLE;

        db.getSiblingDB(dbName).createUser({
            user: username,
            pwd: password,
            roles: [{
                role: role,
                db: dbName
            }]
        });
    '
