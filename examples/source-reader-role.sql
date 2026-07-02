-- Create a dedicated, least-privilege READ-ONLY role for Databased to use when
-- connecting to one of your source databases in the default "direct_stats"
-- collection mode.
--
-- Run this ON EACH SOURCE DATABASE you want to track, as a user that is allowed
-- to create roles (e.g. a DBA / admin / the RDS master user). If you don't have
-- such access, send this to whoever administers the database.
--
-- IMPORTANT: do NOT point Databased at an existing application or admin user.
-- This role needs *only* the ability to connect — nothing else. With just
-- CONNECT it can read row-count ESTIMATES and table/schema names from the
-- planner statistics (pg_stat_user_tables), but it CANNOT read any row data:
--
--     select * from your_table;   -->  ERROR: permission denied for table ...
--
-- That is the point — the collector only ever needs counts, never your data.

-- 1. Pick a strong password (or use your secrets manager) and CHANGE THIS.
create role databased_reader login password 'CHANGE-ME-to-a-strong-password';

-- 2. Allow it to connect to this database. Replace your_database.
grant connect on database your_database to databased_reader;

-- That's all that "direct_stats" needs. No schema USAGE, no table SELECT grants.

-- ---------------------------------------------------------------------------
-- Optional: if your cluster restricts statistics visibility (rare, hardened
-- setups) and the collector sees zero tables, grant read access to stats:
--     grant pg_read_all_stats to databased_reader;
--
-- Prefer even less exposure than "can connect to the whole database"? Use
-- "installed_function" collection mode instead: it grants EXECUTE on a single
-- function and nothing else. See source-function-postgres.sql.
-- ---------------------------------------------------------------------------
