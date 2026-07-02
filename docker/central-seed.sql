-- LOCAL DEMO ONLY — pre-baked snapshot history so the dashboard looks populated
-- the instant `docker compose up` finishes. Applied by the `central-seed`
-- compose service after the migrations have created the schema. Each insert
-- self-skips when its table already has rows, so re-running is harmless — it
-- effectively seeds once per fresh volume (cleared by `docker compose down -v`).
-- Intentionally NOT in migrations/ — real deployments start empty and fill in
-- from the live collector.
--
-- Model: each table grows from `initial` to a fixed `target` over the last ~45
-- days along an accelerating curve (slow start, steep finish), with mid-range
-- jitter. The endpoints are pinned, so the final day lands exactly on `target`.
-- Those targets match the row counts the sample source databases are seeded
-- with (see docker/source1, docker/source2), so the collector's first live
-- snapshot continues each line without a visible jump.
--
-- Differential growth is the point: clicks/guesses climb steeply while
-- users/companies/films crawl — the way real usage signals diverge.

insert into table_row_counts
    (captured_at, project_name, source_name, database_name, schema_name,
     table_name, row_count, row_count_source)
with spec(project_name, source_name, schema_name, table_name, initial, target, curve) as (
    values
        -- Apres Apply (job-application tracker)
        ('Apres Apply','apres_apply_prod','public','users',          40,    480, 1.15),
        ('Apres Apply','apres_apply_prod','public','companies',      12,     42, 1.05),
        ('Apres Apply','apres_apply_prod','public','applications',   90,   1850, 1.35),
        ('Apres Apply','apres_apply_prod','public','redirects',      15,    210, 1.20),
        ('Apres Apply','apres_apply_prod','public','clicks',        300,  41000, 1.55),
        -- Frame by Frame Social (film-still guessing game)
        ('Frame by Frame Social','fxf_prod','public','users',        45,    560, 1.25),
        ('Frame by Frame Social','fxf_prod','public','films',        15,     80, 1.05),
        ('Frame by Frame Social','fxf_prod','public','scenes',       90,   1080, 1.20),
        ('Frame by Frame Social','fxf_prod','public','captures',    300,   4300, 1.40),
        ('Frame by Frame Social','fxf_prod','public','guesses',    1100,  17500, 1.55),
        -- Talktopus (conference-talk review platform; public + marketing schemas)
        ('Talktopus','talktopus','public','users',                   30,    520, 1.20),
        ('Talktopus','talktopus','public','conferences',              4,     38, 1.10),
        ('Talktopus','talktopus','public','sessions',                40,    900, 1.25),
        ('Talktopus','talktopus','public','speakers',               25,    610, 1.20),
        ('Talktopus','talktopus','public','session_reviews',       120,   7200, 1.45),
        ('Talktopus','talktopus','marketing','scans',               90,  15000, 1.50),
        ('Talktopus','talktopus','marketing','signup_link_clicks', 200,  33000, 1.55),
        -- Insights Mesh (crowd idea / insight platform)
        ('Insights Mesh','insightsmesh','public','users',            35,    640, 1.20),
        ('Insights Mesh','insightsmesh','public','target_companies', 10,     75, 1.10),
        ('Insights Mesh','insightsmesh','public','tags',             20,    110, 1.05),
        ('Insights Mesh','insightsmesh','public','ideas',            60,   2400, 1.30),
        ('Insights Mesh','insightsmesh','public','comments',         90,   5600, 1.40),
        ('Insights Mesh','insightsmesh','public','votes',           300,  28000, 1.50),
        ('Insights Mesh','insightsmesh','public','feed_impressions',500,  96000, 1.60)
),
days(d) as (select generate_series(0, 44)),   -- 0 = ~45 days ago, 44 = today
points as (
    select
        s.project_name, s.source_name, s.schema_name, s.table_name, s.initial, s.target,
        d.d,
        power(d.d::numeric / 44, s.curve) as p   -- progress 0..1, accelerating
    from spec s cross join days d
)
select
    now() - ((44 - d) || ' days')::interval - (random() * interval '6 hours'),
    project_name, source_name, source_name, schema_name, table_name,
    greatest(
        initial,
        round(
            initial + (target - initial) * p
            -- wiggle that vanishes at both endpoints (4*p*(1-p) peaks at p=0.5),
            -- so day 44 still lands exactly on `target`
            + (target - initial) * 0.04 * (random() - 0.5) * (4 * p * (1 - p))
        )
    )::bigint,
    'estimated'
from points
where not exists (select 1 from table_row_counts)   -- self-skip if already seeded
order by source_name, table_name, d;

-- A saved cross-database comparison that lines up *differently named* event
-- tables across all four sample databases — the kind the builder is for.
-- ("users" needs no saved view; it's auto-detected as a shared table name.)
insert into comparison_views (name, members)
select
    'Engagement events',
    '[
        {"source_name":"apres_apply_prod","database_name":"apres_apply_prod","schema_name":"public","table_name":"clicks"},
        {"source_name":"fxf_prod","database_name":"fxf_prod","schema_name":"public","table_name":"guesses"},
        {"source_name":"talktopus","database_name":"talktopus","schema_name":"marketing","table_name":"signup_link_clicks"},
        {"source_name":"insightsmesh","database_name":"insightsmesh","schema_name":"public","table_name":"feed_impressions"}
    ]'::jsonb
where not exists (select 1 from comparison_views);   -- self-skip if already seeded
