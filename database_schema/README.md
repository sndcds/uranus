# Uranus Database Schema Dump

This repository contains a schema-only dump of the `uranus` PostgreSQL schema a database. It includes the database structure but no table data.

The dump includes:
- Tables, columns and data types
- Primary keys, foreign keys and constraints
- Indexes and sequences
- Views and materialized views
- Functions, procedures and triggers
- Other schema-level database objects

Ownership and privilege statements are excluded.

## Creating the dump

```bash
pg_dump -U your_user -d your_database_name \
  --schema=uranus \
  --schema-only \
  --no-owner \
  --no-privileges \
  -f uranus_schema.sql
```