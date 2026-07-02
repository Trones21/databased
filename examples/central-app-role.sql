-- Create a dedicated, non-superuser APP role for the CENTRAL metrics database —
-- the identity the collector (writes snapshots) and the API (reads them, manages
-- saved comparison views) connect as.
--
-- Do NOT connect the app as your Postgres master / superuser. This role can read
-- and write the app's own tables, but cannot drop or alter them, create other
-- roles, or touch anything else.
--
-- Run this connected to the `databased` database AS the master user, AFTER the
-- migrations have created the tables (so the grants have something to apply to).

-- 1. Pick a strong password (store it in a secret) and CHANGE THIS.
create role databased_app login password 'CHANGE-ME-to-a-strong-password';

-- 2. Let it use the database and its schema.
grant connect on database databased to databased_app;
grant usage on schema public to databased_app;

-- 3. Read + write the app's own tables and their sequences.
grant select, insert, update, delete on all tables in schema public to databased_app;
grant usage, select on all sequences in schema public to databased_app;

-- 4. Cover tables/sequences added by future migrations too.
alter default privileges in schema public
    grant select, insert, update, delete on tables to databased_app;
alter default privileges in schema public
    grant usage, select on sequences to databased_app;
