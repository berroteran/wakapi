CREATE TABLE feature (project text,branch text,name text not null,primary key(project,branch));
CREATE TABLE revision (project text,branch text,sha text,username text not null,at timestamptz not null,primary key(project,branch,sha));
CREATE INDEX revision_lookup ON revision(project,branch,username,at);
CREATE TABLE pull_request (project text,number int,branch text,state text,opened timestamptz,closed timestamptz,merged timestamptz,primary key(project,number));
CREATE TABLE pull_commit (project text,number int,sha text,primary key(project,number,sha));
CREATE VIEW revision_time AS
SELECT a.id,a.project,a.username,a.at,a.seconds,c.sha FROM activity a JOIN LATERAL
 (SELECT r.sha FROM revision r WHERE r.project=a.project AND r.username=a.username AND r.branch=a.branch
 AND r.at>=a.at AND r.at<=a.at+interval '24 hours' ORDER BY r.at,r.sha LIMIT 1) c ON true WHERE a.seconds>0;
CREATE TABLE model_price (model text primary key,input_usd_m numeric not null check(input_usd_m>=0),output_usd_m numeric not null check(output_usd_m>=0),cached_usd_m numeric not null check(cached_usd_m>=0));
