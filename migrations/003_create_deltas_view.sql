-- Optional convenience view: delta vs the previous snapshot per table.
-- Larger deltas (24h/7d/30d) are computed in the API since they depend on the
-- requested range; this view just exposes the cheap "since previous" delta.
create or replace view table_row_count_deltas as
select
    curr.project_name,
    curr.source_name,
    curr.database_name,
    curr.schema_name,
    curr.table_name,
    curr.captured_at,
    curr.row_count,
    curr.row_count - lag(curr.row_count) over (
        partition by curr.source_name, curr.database_name, curr.schema_name, curr.table_name
        order by curr.captured_at
    ) as delta_since_previous
from table_row_counts curr;
