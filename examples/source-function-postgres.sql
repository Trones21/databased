-- Run this on each SOURCE database to enable "installed_function" collection
-- mode. It gives the collector a least-privilege surface: it can execute one
-- function and nothing else. No table read grants required.

create schema if not exists internal_metrics;

create or replace function internal_metrics.get_table_row_counts()
returns table (
    schema_name text,
    table_name  text,
    row_count   bigint
)
language sql
security definer
as $$
    select
        schemaname::text,
        relname::text,
        n_live_tup::bigint
    from pg_stat_user_tables
    where schemaname not in ('pg_catalog', 'information_schema')
    order by schemaname, relname;
$$;

-- Low-privilege role the collector authenticates as.
-- create role metrics_reader login password 'change-me';

grant usage   on schema   internal_metrics                            to metrics_reader;
grant execute on function internal_metrics.get_table_row_counts()     to metrics_reader;
