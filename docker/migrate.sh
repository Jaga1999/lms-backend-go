#!/bin/sh
# Migration script that runs only new migrations

set -e

MIGRATIONS_DIR="/root/migrations"
DB_HOST="${DB_HOST:-postgres}"
DB_PORT="${DB_PORT:-5432}"
DB_USER="${DB_USER:-lmsuser}"
DB_PASSWORD="${DB_PASSWORD:-lmspassword}"
DB_NAME="${DB_NAME:-lmsdb}"

echo "Checking database connection..."
export PGPASSWORD="$DB_PASSWORD"

# Wait for database to be ready
until psql -h "$DB_HOST" -U "$DB_USER" -d "$DB_NAME" -c '\q' 2>/dev/null; do
  echo "Waiting for database to be ready..."
  sleep 2
done

echo "Database is ready. Checking migrations..."

# Create migrations tracking table if it doesn't exist
psql -h "$DB_HOST" -U "$DB_USER" -d "$DB_NAME" <<EOF
CREATE TABLE IF NOT EXISTS schema_migrations (
    version VARCHAR(255) PRIMARY KEY,
    applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
EOF

# Run migrations
cd "$MIGRATIONS_DIR"
for migration_file in *up.sql; do
    if [ -f "$migration_file" ]; then
        # Extract version from filename (e.g., 000001 from 000001_create_users_table.up.sql)
        version=$(echo "$migration_file" | cut -d'_' -f1)
        
        # Check if migration already applied
        already_applied=$(psql -h "$DB_HOST" -U "$DB_USER" -d "$DB_NAME" -t -c "SELECT COUNT(*) FROM schema_migrations WHERE version='$version';" | tr -d ' ')
        
        if [ "$already_applied" = "0" ]; then
            echo "Applying migration: $migration_file"
            psql -h "$DB_HOST" -U "$DB_USER" -d "$DB_NAME" < "$migration_file"
            
            # Record migration
            psql -h "$DB_HOST" -U "$DB_USER" -d "$DB_NAME" -c "INSERT INTO schema_migrations (version) VALUES ('$version');"
            echo "✓ Applied: $migration_file"
        else
            echo "⊘ Skipped (already applied): $migration_file"
        fi
    fi
done

echo "All migrations completed successfully!"
