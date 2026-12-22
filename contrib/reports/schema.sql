CREATE TABLE person (username text primary key, zone text not null, timeout_s int not null);
CREATE TABLE event (
 id bigint primary key, username text not null, at timestamptz not null, project text, branch text,
 language text, editor text, os text, machine text, category text, model text, entity text, kind text,
 saved boolean, added int, removed int, ai_lines int, human_lines int, inputs int, outputs int,
 cached int, prompt_chars int, session text);
CREATE INDEX event_person_time ON event(username, at, id);
CREATE INDEX event_time ON event(at);
CREATE TABLE membership (username text primary key, team text not null check(length(trim(team))>0));
CREATE TABLE goal (id bigint generated always as identity primary key, username text not null,
 name text not null, cadence text not null check(cadence in ('day','week')),
 minutes int not null check(minutes>0), project text, language text,
 since date not null default (now() at time zone 'America/Guatemala')::date,
 until_date date, check(until_date is null or until_date>=since), unique(username,name));
CREATE TABLE sync_state (singleton boolean primary key default true check(singleton), refreshed timestamptz, reconciled date);
CREATE VIEW activity AS
WITH seq AS (
 SELECT e.*,p.zone,p.timeout_s,lead(at) over(partition by e.username order by at,id) AS following
 FROM event e JOIN person p USING(username)
 WHERE (kind,category) IS DISTINCT FROM ('app'::text,'ai coding'::text)
)
SELECT seq.*,coalesce(m.team,'Sin equipo') AS team,
 CASE WHEN (at at time zone zone)::date=(following at time zone zone)::date
 AND following-at < make_interval(secs=>timeout_s) THEN extract(epoch from following-at) ELSE 0 END AS seconds
FROM seq LEFT JOIN membership m USING(username);
CREATE VIEW goal_progress AS
WITH periods AS (
 SELECT g.*,d::date AS start_day, (d::date+case when cadence='day' then 1 else 7 end) AS end_day
 FROM goal g CROSS JOIN LATERAL generate_series(date_trunc(cadence,since::timestamp),
 least(coalesce(until_date,current_date), (now() at time zone 'America/Guatemala')::date)::timestamp,
 case when cadence='day' then interval '1 day' else interval '7 days' end) d
)
SELECT g.id,g.username,g.name,g.cadence,g.start_day,g.end_day,g.minutes,coalesce(sum(a.seconds),0)/60 AS actual
FROM periods g LEFT JOIN activity a ON a.username=g.username
 AND a.at >= greatest(g.since,g.start_day)::timestamp at time zone 'America/Guatemala'
 AND a.at < least(coalesce(g.until_date+1,g.end_day),g.end_day)::timestamp at time zone 'America/Guatemala'
 AND (g.project IS NULL OR a.project=g.project) AND (g.language IS NULL OR a.language=g.language)
GROUP BY g.id,g.username,g.name,g.cadence,g.start_day,g.end_day,g.minutes;
