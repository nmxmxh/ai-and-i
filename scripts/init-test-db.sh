#!/bin/bash
# Create test database for integration tests

set -e

# Create test database
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<-EOSQL
    CREATE DATABASE aiandi_test;
    GRANT ALL PRIVILEGES ON DATABASE aiandi_test TO $POSTGRES_USER;
EOSQL

# Enable pgvector extension on test database
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "aiandi_test" <<-EOSQL
    CREATE EXTENSION IF NOT EXISTS vector;
    CREATE EXTENSION IF NOT EXISTS pgcrypto;
EOSQL

echo "Test database 'aiandi_test' created successfully"
