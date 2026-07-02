-- Sample source database: "Insights Mesh" (a crowd idea / insight platform).
-- Modeled on the real insightsmesh schema (text user ids, idea/vote/comment
-- graph, feed impressions). Row counts are fixed to match the pre-baked history
-- in docker/central-seed.sql. User references use the same usr_NNNNNN format as
-- the users table, so the graph is roughly consistent; other links are nominal.

create table users (
    user_id          text primary key,
    kind             text not null default 'clerk',
    handle           text,
    lifecycle_state  text not null default 'free',
    reputation_score int not null default 0,
    reputation_tier  text not null default 'new',
    created_at       timestamptz not null default now()
);
create table target_companies (
    target_company_id bigserial primary key,
    slug              text unique not null,
    display_name      text not null,
    domain            text,
    created_at        timestamptz not null default now()
);
create table tags (
    tag_id       bigserial primary key,
    slug         text unique not null,
    display_name text not null,
    created_at   timestamptz not null default now()
);
create table ideas (
    idea_id           bigserial primary key,
    target_company_id bigint not null,
    author_user_id    text not null,
    title             text not null,
    body              text not null,
    status            text not null default 'active',
    upvote_count      int not null default 0,
    created_at        timestamptz not null default now()
);
create table comments (
    comment_id     bigserial primary key,
    idea_id        bigint not null,
    author_user_id text not null,
    body           text not null,
    status         text not null default 'active',
    created_at     timestamptz not null default now()
);
create table votes (
    vote_id       bigserial primary key,
    idea_id       bigint not null,
    voter_user_id text not null,
    weight        int not null default 1,
    created_at    timestamptz not null default now()
);
create table feed_impressions (
    impression_id    bigserial primary key,
    idea_id          bigint not null,
    shown_to_user_id text not null,
    surface          text not null,
    shown_at         timestamptz not null default now()
);

-- 640 users (user_id is usr_NNNNNN; other tables reference this format).
insert into users (user_id, kind, handle, lifecycle_state, reputation_score, reputation_tier, created_at)
select
    'usr_' || lpad(g::text, 6, '0'),
    case when random() < 0.8 then 'clerk' else 'anon' end,
    (array['pixel','data','mesh','signal','north','quiet','vivid','ember','delta','flux',
           'orbit','cobalt','aero','lumen','ridge','sable'])[1 + floor(random()*16)::int]
        || (array['_', '', '.'])[1 + floor(random()*3)::int]
        || (array['fox','owl','wave','byte','spark','loop','dev','maker','scout','sage'])[1 + floor(random()*10)::int]
        || (floor(random()*99) + 1)::text,
    (array['anon','free','free','free','churned'])[1 + floor(random()*5)::int],
    floor(random()*500)::int,
    (array['new','new','trusted','verified','elite'])[1 + floor(random()*5)::int],
    now() - (random() * interval '160 days')
from generate_series(1, 640) g;

-- 75 target companies.
insert into target_companies (slug, display_name, domain, created_at)
select
    'co-' || g,
    (array['Northwind','Globex','Initech','Umbrella','Hooli','Acme','Soylent','Vandelay','Stark',
           'Wayne','Cyberdyne','Tyrell','Wonka','Gekko','Pied Piper','Massive Dynamic'])[1 + floor(random()*16)::int]
        || ' ' || (array['Inc','Labs','AI','Systems','Cloud','Technologies','Group'])[1 + floor(random()*7)::int],
    'example' || g || '.com',
    now() - (random() * interval '200 days')
from generate_series(1, 75) g;

-- 110 tags.
insert into tags (slug, display_name, created_at)
select
    'tag-' || g,
    (array['pricing','onboarding','mobile','api','billing','search','performance','ux',
           'security','integrations','dashboard','export','notifications','accessibility'])[1 + floor(random()*14)::int],
    now() - (random() * interval '180 days')
from generate_series(1, 110) g;

-- 2400 ideas.
insert into ideas (target_company_id, author_user_id, title, body, status, upvote_count, created_at)
select
    1 + floor(random()*75)::int,
    'usr_' || lpad((1 + floor(random()*640)::int)::text, 6, '0'),
    (array['Add','Improve','Fix','Rethink','Support','Automate','Simplify'])[1 + floor(random()*7)::int]
        || ' ' ||
    (array['dark mode','SSO','the mobile app','bulk export','search','pricing tiers','the public API',
           'onboarding','notifications','team dashboards','offline mode','audit logs'])[1 + floor(random()*12)::int],
    'A detailed proposal describing the problem and a suggested solution.',
    (array['active','active','active','active','expired','merged_into','removed_platform'])[1 + floor(random()*7)::int],
    floor(random()*200)::int,
    now() - (random() * interval '150 days')
from generate_series(1, 2400);

-- 5600 comments.
insert into comments (idea_id, author_user_id, body, status, created_at)
select
    1 + floor(random()*2400)::int,
    'usr_' || lpad((1 + floor(random()*640)::int)::text, 6, '0'),
    (array['Strong +1.','We hit this too.','Not sure this scales.','Would pay for this.',
           'Duplicate of an earlier idea?','Great write-up.','Edge cases worry me.'])[1 + floor(random()*7)::int],
    (array['active','active','active','removed_by_author','removed_platform'])[1 + floor(random()*5)::int],
    now() - (random() * interval '130 days')
from generate_series(1, 5600);

-- 28000 votes.
insert into votes (idea_id, voter_user_id, weight, created_at)
select
    1 + floor(random()*2400)::int,
    'usr_' || lpad((1 + floor(random()*640)::int)::text, 6, '0'),
    1,
    now() - (random() * interval '45 days')
from generate_series(1, 28000);

-- 96000 feed impressions (the high-volume event table).
insert into feed_impressions (idea_id, shown_to_user_id, surface, shown_at)
select
    1 + floor(random()*2400)::int,
    'usr_' || lpad((1 + floor(random()*640)::int)::text, 6, '0'),
    (array['home_feed','company_page','tag_page','search','digest_email'])[1 + floor(random()*5)::int],
    now() - (random() * interval '45 days')
from generate_series(1, 96000);

-- No ANALYZE here: n_live_tup is already correct from insert tracking. Running
-- ANALYZE in this same init session races with the inserts' pending stat deltas
-- and double-counts n_live_tup — exactly the value the collector reads.
-- Autovacuum will analyze later for the planner.

create role metrics_reader login password 'metrics_reader';
grant connect on database insightsmesh to metrics_reader;
