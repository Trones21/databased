-- Sample source database: "Frame by Frame Social" (a film-still guessing game).
-- Row counts are fixed to match the pre-baked snapshot history in
-- docker/central-seed.sql, so the live collector's first snapshot continues the
-- dashboard charts smoothly. n_live_tup (what the collector reads) is populated
-- correctly by insert tracking — see the note where ANALYZE would normally go.

create table users (
    id serial primary key,
    handle text not null,
    created_at timestamptz not null default now()
);
create table films (
    id serial primary key,
    title text not null,
    year int,
    created_at timestamptz not null default now()
);
create table scenes (
    id serial primary key,
    film_id int not null,
    created_at timestamptz not null default now()
);
create table captures (
    id serial primary key,
    scene_id int not null,
    created_at timestamptz not null default now()
);
create table guesses (
    id serial primary key,
    user_id int not null,
    capture_id int not null,
    correct boolean not null,
    created_at timestamptz not null default now()
);

-- 560 players with social-style handles.
insert into users (handle, created_at)
select
    (array['pixel','reel','frame','cinema','noir','indie','matinee','flick','silver','grain',
           'mubi','cult','arthouse','vhs','kino','splice'])[1 + floor(random()*16)::int]
    || (array['_', '', '.'])[1 + floor(random()*3)::int]
    || (array['fan','buff','head','watcher','critic','nerd','geek','lover','addict','hound'])[1 + floor(random()*10)::int]
    || case when random() < 0.6 then (floor(random()*99) + 1)::text else '' end,
    now() - (random() * interval '120 days')
from generate_series(1, 560);

-- 80 films with generated-but-plausible titles. Words are picked per row in
-- the inner select (array indexing in the select list varies per row; a lateral
-- with random() would be evaluated once and repeat the same title).
insert into films (title, year, created_at)
select
    case picks.shape
        when 0 then 'The ' || picks.adj || ' ' || picks.noun
        when 1 then picks.noun || ' of ' || picks.noun2
        else picks.adj || ' ' || picks.noun
    end,
    picks.year,
    picks.created_at
from (
    select
        floor(random()*3)::int as shape,
        (array['Last','Silent','Crimson','Golden','Hidden','Broken','Eternal','Distant','Forgotten','Wild',
               'Quiet','Northern','Burning','Velvet','Pale','Restless'])[1 + floor(random()*16)::int] as adj,
        (array['Horizon','Empire','Shadow','Echo','Harbor','Mirage','Lantern','Voyage','Requiem','Garden',
               'Hour','Tide','Summit','Orchard','Avenue','Coast'])[1 + floor(random()*16)::int] as noun,
        (array['Winter','Glass','Smoke','Embers','Saints','Wolves','Strangers','Ghosts','Rivers','Stars'])[1 + floor(random()*10)::int] as noun2,
        1968 + floor(random()*57)::int as year,
        now() - (random() * interval '200 days') as created_at
    from generate_series(1, 80)
) picks;

-- 1080 scenes across those films.
insert into scenes (film_id, created_at)
select
    1 + floor(random()*80)::int,
    now() - (random() * interval '180 days')
from generate_series(1, 1080);

-- 4300 captured stills.
insert into captures (scene_id, created_at)
select
    1 + floor(random()*1080)::int,
    now() - (random() * interval '120 days')
from generate_series(1, 4300);

-- 17500 guesses (the high-volume event table), ~55% correct.
insert into guesses (user_id, capture_id, correct, created_at)
select
    1 + floor(random()*560)::int,
    1 + floor(random()*4300)::int,
    random() < 0.55,
    now() - (random() * interval '45 days')
from generate_series(1, 17500);

-- No ANALYZE here: n_live_tup is already correct from insert tracking. Running
-- ANALYZE in this same init session races with the inserts' pending stat deltas
-- and double-counts n_live_tup — exactly the value the collector reads.
-- Autovacuum will analyze later for the planner.

create role metrics_reader login password 'metrics_reader';
grant connect on database fxf_prod to metrics_reader;
