-- Sample source database: "Talktopus" (a conference-talk review platform).
-- Modeled on the real TalkTop.us schema, including its split across the
-- `public` and `marketing` schemas — which is what makes the dashboard's
-- "Browse by database" schema picker meaningful. Row counts are fixed to match
-- the pre-baked history in docker/central-seed.sql. Sample rows aren't fully
-- referentially linked (no FKs) — the dashboard only counts rows.

create schema if not exists marketing;

create table users (
    user_id          uuid primary key default gen_random_uuid(),
    primary_email    text not null,
    default_username text,
    first_name       text,
    last_name        text,
    created_at       timestamptz not null default now()
);
create table conferences (
    id             uuid primary key default gen_random_uuid(),
    name           text not null,
    start_date     date not null,
    location       text,
    is_online_only boolean default false,
    created_at     timestamptz not null default now()
);
create table sessions (
    id            uuid primary key default gen_random_uuid(),
    conference_id uuid,
    title         text not null,
    start_time    timestamptz not null,
    created_at    timestamptz not null default now()
);
create table speakers (
    id         uuid primary key default gen_random_uuid(),
    name       text not null,
    bio        text,
    created_at timestamptz not null default now()
);
create table session_reviews (
    id         uuid primary key default gen_random_uuid(),
    rating     int check (rating between 1 and 5),
    review     text,
    created_at timestamptz not null default now()
);

create table marketing.scans (
    scan_id    serial primary key,
    qr_code_id int,
    ip_address text,
    user_agent text,
    scan_time  timestamptz not null default now()
);
create table marketing.signup_link_clicks (
    click_id   uuid primary key default gen_random_uuid(),
    referrer   text,
    clicked_at timestamptz not null default now()
);

-- 520 members.
insert into users (primary_email, default_username, first_name, last_name, created_at)
select
    lower(fn || '.' || ln || case when random() < 0.3 then (floor(random()*900) + 10)::text else '' end || '@' || dom),
    lower(fn || ln) || (floor(random()*99) + 1)::text,
    initcap(fn), initcap(ln),
    now() - (random() * interval '160 days')
from (
    select
        (array['olivia','liam','emma','noah','ava','ethan','sophia','mason','isabella','lucas',
               'mia','oliver','amelia','elijah','harper','priya','mateo','aisha','chen','diego',
               'fatima','noor','yuki','omar'])[1 + floor(random()*24)::int] as fn,
        (array['smith','johnson','williams','brown','garcia','miller','davis','rodriguez',
               'martinez','patel','nguyen','kim','singh','okafor','rossi','mueller','silva',
               'hernandez','wilson','anderson','tanaka','ali','haddad','novak'])[1 + floor(random()*24)::int] as ln,
        (array['gmail.com','outlook.com','proton.me','yahoo.com','hey.com','icloud.com'])[1 + floor(random()*6)::int] as dom
    from generate_series(1, 520)
) picks;

-- 38 conferences.
insert into conferences (name, start_date, location, is_online_only, created_at)
select
    base || ' ' || yr,
    make_date(yr, 1 + floor(random()*12)::int, 1 + floor(random()*28)::int),
    (array['San Francisco','Berlin','Online','Austin','London','Singapore','Remote','New York'])[1 + floor(random()*8)::int],
    random() < 0.3,
    now() - (random() * interval '220 days')
from (
    select
        (array['DevWorld','CloudSummit','PyConf','RustConf','DataCon','SRECon','FrontierJS','SecNorth','AICon','ScaleConf'])[1 + floor(random()*10)::int] as base,
        (2021 + floor(random()*5)::int) as yr
    from generate_series(1, 38)
) picks;

-- 900 sessions.
insert into sessions (conference_id, title, start_time, created_at)
select
    gen_random_uuid(),
    (array['Scaling','Rethinking','Inside','The Future of','Hands-on','Lessons from','Debugging','Building'])[1 + floor(random()*8)::int]
        || ' ' ||
    (array['Postgres','Kubernetes','Event Streams','LLMs','Observability','Rust','Edge Compute','Design Systems','Zero Trust','Data Pipelines'])[1 + floor(random()*10)::int],
    now() - (random() * interval '150 days'),
    now() - (random() * interval '150 days')
from generate_series(1, 900);

-- 610 speakers.
insert into speakers (name, bio, created_at)
select
    initcap(fn) || ' ' || initcap(ln),
    'Engineer, author and conference speaker.',
    now() - (random() * interval '150 days')
from (
    select
        (array['olivia','liam','emma','noah','ava','ethan','sophia','mason','isabella','lucas',
               'mia','oliver','amelia','elijah','harper','priya','mateo','aisha','chen','diego'])[1 + floor(random()*20)::int] as fn,
        (array['smith','johnson','williams','brown','garcia','miller','davis','rodriguez',
               'martinez','patel','nguyen','kim','singh','okafor','rossi','mueller'])[1 + floor(random()*16)::int] as ln
    from generate_series(1, 610)
) picks;

-- 7200 session reviews.
insert into session_reviews (rating, review, created_at)
select
    1 + floor(random()*5)::int,
    (array['Great talk','Loved it','A bit basic','Really insightful','Could go deeper',
           'Excellent speaker','Well paced','Slides were dense', null])[1 + floor(random()*9)::int],
    now() - (random() * interval '120 days')
from generate_series(1, 7200);

-- 15000 QR scans (marketing schema).
insert into marketing.scans (qr_code_id, ip_address, user_agent, scan_time)
select
    1 + floor(random()*400)::int,
    (floor(random()*254) + 1)::text || '.' || floor(random()*255)::text || '.'
        || floor(random()*255)::text || '.' || (floor(random()*254) + 1)::text,
    (array['Mozilla/5.0 (iPhone)','Mozilla/5.0 (Android)','Mozilla/5.0 (Windows NT)','Mozilla/5.0 (Macintosh)'])[1 + floor(random()*4)::int],
    now() - (random() * interval '45 days')
from generate_series(1, 15000);

-- 33000 signup-link clicks (marketing schema).
insert into marketing.signup_link_clicks (referrer, clicked_at)
select
    (array['https://twitter.com','https://news.ycombinator.com','https://reddit.com',
           'https://linkedin.com','https://google.com','direct', null])[1 + floor(random()*7)::int],
    now() - (random() * interval '45 days')
from generate_series(1, 33000);

-- No ANALYZE here: n_live_tup is already populated correctly by insert
-- tracking. Running ANALYZE in this same init session races with the inserts'
-- pending stat deltas and ends up double-counting n_live_tup (which is exactly
-- what the collector reads). Autovacuum will analyze later for the planner.

create role metrics_reader login password 'metrics_reader';
grant connect on database talktopus to metrics_reader;
