-- Sample source database: "Apres Apply" (a job-application tracker).
-- Row counts are fixed to match the pre-baked snapshot history in
-- docker/central-seed.sql, so the live collector's first snapshot continues the
-- dashboard charts smoothly. n_live_tup (what the collector reads) is populated
-- correctly by insert tracking — see the note where ANALYZE would normally go.

create table users (
    id serial primary key,
    email text not null,
    created_at timestamptz not null default now()
);
create table companies (
    id serial primary key,
    name text not null,
    created_at timestamptz not null default now()
);
create table applications (
    id serial primary key,
    user_id int not null,
    company text not null,
    status text not null,
    created_at timestamptz not null default now()
);
create table redirects (
    id serial primary key,
    slug text not null,
    created_at timestamptz not null default now()
);
create table clicks (
    id serial primary key,
    redirect_id int not null,
    created_at timestamptz not null default now()
);

-- 480 users with realistic, varied emails, spread over the last ~120 days.
insert into users (email, created_at)
select
    lower(
        (array['olivia','liam','emma','noah','ava','ethan','sophia','mason','isabella','lucas',
               'mia','oliver','amelia','elijah','harper','priya','mateo','aisha','chen','diego',
               'fatima','noor','yuki','omar'])[1 + floor(random()*24)::int]
        || (array['.', '_', ''])[1 + floor(random()*3)::int]
        || (array['smith','johnson','williams','brown','garcia','miller','davis','rodriguez',
                  'martinez','patel','nguyen','kim','singh','okafor','rossi','mueller','silva',
                  'hernandez','wilson','anderson','tanaka','ali','haddad','novak'])[1 + floor(random()*24)::int]
        || case when random() < 0.4 then (floor(random()*900) + 10)::text else '' end
        || '@'
        || (array['gmail.com','outlook.com','proton.me','yahoo.com','hey.com','icloud.com'])[1 + floor(random()*6)::int]
    ),
    now() - (random() * interval '120 days')
from generate_series(1, 480);

-- 42 companies people are applying to.
insert into companies (name, created_at)
select c, now() - (random() * interval '150 days')
from unnest(array[
    'Stripe','Notion','Figma','Vercel','Linear','Datadog','Snowflake','Databricks','Airbnb','Shopify',
    'Cloudflare','GitLab','HashiCorp','Plaid','Ramp','Brex','Retool','Supabase','Render','Twilio',
    'Segment','Amplitude','Mixpanel','Confluent','MongoDB','Postman','Asana','Miro','Webflow','Loom',
    'Airtable','Zapier','Calendly','Algolia','Sentry','Auth0','Vanta','Mercury','Rippling','Gusto',
    'Fivetran','Census'
]) as c;

-- 1850 applications, each tying a user to a real company, with a status mix.
-- Random picks are computed per row in the inner select, then joined to the
-- companies table by id (a plain join — keeps the count exact and varied).
insert into applications (user_id, company, status, created_at)
select picks.user_id, c.name, picks.status, picks.created_at
from (
    select
        1 + floor(random()*480)::int as user_id,
        1 + floor(random()*42)::int as company_id,
        (array['applied','applied','applied','screening','interview','offer','rejected'])[1 + floor(random()*7)::int] as status,
        now() - (random() * interval '90 days') as created_at
    from generate_series(1, 1850)
) picks
join companies c on c.id = picks.company_id;

-- 210 shared short links (e.g. job postings).
insert into redirects (slug, created_at)
select
    lower(regexp_replace(c.name, '[^a-zA-Z0-9]+', '-', 'g')) || '-' || picks.role || '-' || picks.hex,
    picks.created_at
from (
    select
        1 + floor(random()*42)::int as company_id,
        (array['swe','pm','design','data','sales','ops','eng','intern'])[1 + floor(random()*8)::int] as role,
        substr(md5(random()::text), 1, 6) as hex,
        now() - (random() * interval '90 days') as created_at
    from generate_series(1, 210)
) picks
join companies c on c.id = picks.company_id;

-- 41000 clicks on those links (the high-volume event table).
insert into clicks (redirect_id, created_at)
select
    1 + floor(random()*210)::int,
    now() - (random() * interval '45 days')
from generate_series(1, 41000);

-- No ANALYZE here: n_live_tup is already correct from insert tracking. Running
-- ANALYZE in this same init session races with the inserts' pending stat deltas
-- and double-counts n_live_tup — exactly the value the collector reads.
-- Autovacuum will analyze later for the planner.

-- Least-privilege reader the collector authenticates as.
create role metrics_reader login password 'metrics_reader';
grant connect on database apres_apply_prod to metrics_reader;
