#!/usr/bin/python3
"""Mirror selected Wakapi fields. Refresh timestamps and all inserts atomically."""
import sqlite3
from contextlib import closing
import psycopg2
from psycopg2.extras import execute_values

def synchronize(source, target):
    source.execute('BEGIN')
    with target, target.cursor() as cursor:
        cursor.execute("select pg_advisory_xact_lock(821605)")
        cursor.execute("select reconciled=current_date from sync_state")
        state = cursor.fetchone()
        rebuild = not state or not state[0]
        if rebuild:
            cursor.execute("delete from event")
        cursor.execute("select coalesce(max(id),0) from event")
        checkpoint = cursor.fetchone()[0]
        cursor.execute("delete from person")
        for username, zone, timeout in source.execute("select id,location,heartbeats_timeout_sec from users"):
            cursor.execute("""insert into person select %s,coalesce((select name from pg_timezone_names where name=%s),'America/Guatemala'),%s""",
                           (username, zone, timeout or 600))
        query = """select id,user_id,time,project,branch,language,editor,operating_system,machine,category,
        ai_model,entity,type,is_write,line_additions,line_deletions,ai_line_changes,human_line_changes,
        ai_input_tokens,ai_output_tokens,ai_cached_input_tokens,a_iprompt_length,ai_session
        from heartbeats where id>? order by id"""
        rows = source.execute(query,(checkpoint,))
        template = "(%s,%s,to_timestamp(%s/1000.0)," + ",".join(["%s"]*10+["%s::int::boolean"]+["%s"]*9) + ")"
        while batch := rows.fetchmany(1000):
            execute_values(cursor,"insert into event values %s",batch,template=template,page_size=500)
        cursor.execute("""insert into sync_state values(true,now(),current_date)
                       on conflict(singleton) do update set refreshed=excluded.refreshed,reconciled=excluded.reconciled""")

if __name__ == '__main__':
    with closing(sqlite3.connect('file:/var/lib/wakapi/wakapi_db.db?mode=ro',uri=True)) as source, closing(psycopg2.connect(dbname='wakapi_reports')) as target:
        synchronize(source,target)
