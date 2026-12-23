-- Retail Order Hub: database and application role.
-- Run as a PostgreSQL superuser (for example the "postgres" user):
--   psql -U postgres -f 01_create_database.sql
-- The role and password below are demo values for a local sample. Change them
-- (and the RetailDB.* app properties) for any shared environment.

DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'retail_app') THEN
    CREATE ROLE retail_app LOGIN PASSWORD 'retail_app';
  END IF;
END
$$;

SELECT 'CREATE DATABASE retail_order_hub OWNER retail_app'
WHERE NOT EXISTS (SELECT 1 FROM pg_database WHERE datname = 'retail_order_hub')
\gexec
