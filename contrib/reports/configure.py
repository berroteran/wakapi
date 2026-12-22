#!/usr/bin/python3
import json
import re
import sys
from urllib.parse import urlencode
from urllib.request import urlopen,Request
import psycopg2

def pages(path, params=None):
    params=dict(params or {}, per_page=100)
    page=1
    while True:
        url='https://api.github.com/repos/'+path+'?'+urlencode(dict(params,page=page))
        with urlopen(Request(url,headers={'Accept':'application/vnd.github+json','User-Agent':'wakapi-private-reports'}),timeout=25) as r:
            batch=json.load(r)
        yield from batch
        if len(batch)<100:return
        page+=1

def import_repo(cur,repo):
    name=repo['repositorio']
    if not re.fullmatch(r'[\w.-]+/[\w.-]+',name):raise ValueError('Nombre de repositorio inválido')
    project=repo['proyecto']
    cur.execute('delete from revision where project=%s',(project,))
    cur.execute('delete from pull_request where project=%s',(project,))
    cur.execute('delete from pull_commit where project=%s',(project,))
    for branch in repo['ramas']:
        for commit in pages(name+'/commits',{'sha':branch,'since':repo['desde']}):
            login=(commit.get('author') or {}).get('login')
            user=repo['usuarios'].get(login)
            if user:
                cur.execute('insert into revision values (%s,%s,%s,%s,%s) on conflict do nothing',(project,branch,commit['sha'],user,commit['commit']['author']['date']))
    for pr in pages(name+'/pulls',{'state':'all','sort':'updated','direction':'desc'}):
        if pr['updated_at'] < repo['desde']:break
        number=pr['number']
        cur.execute('insert into pull_request values (%s,%s,%s,%s,%s,%s,%s)',(project,number,pr['head']['ref'],pr['state'],pr['created_at'],pr['closed_at'],pr['merged_at']))
        for commit in pages(name+f'/pulls/{number}/commits'):
            cur.execute('insert into pull_commit values (%s,%s,%s) on conflict do nothing',(project,number,commit['sha']))
            user=repo['usuarios'].get((commit.get('author') or {}).get('login'))
            if user:cur.execute('insert into revision values (%s,%s,%s,%s,%s) on conflict do nothing',(project,pr['head']['ref'],commit['sha'],user,commit['commit']['author']['date']))

def main():
    with open('/etc/wakapi/reportes.json') as f: config=json.load(f)
    with psycopg2.connect(dbname='wakapi_reports') as db, db.cursor() as cur:
        if sys.argv[1:]==['github']:
            projects=[r['proyecto'] for r in config['repositorios_github']]
            for table in ('revision','pull_request','pull_commit'):
                cur.execute('delete from '+table+' where not (project=any(%s))',(projects,))
            for repo in config['repositorios_github']:import_repo(cur,repo)
            return
        if sys.argv[1:]:raise ValueError('Argumento desconocido')
        for table,key,cols in [('membership','membresias','username team'),('goal','metas','username name cadence minutes project language since until_date'),('feature','funcionalidades','project branch name'),('model_price','tarifas','model input_usd_m output_usd_m cached_usd_m')]:
            rows=config[key]
            # Web-managed teams and goals survive imports of unrelated settings.
            if table not in ('membership','goal'):
                cur.execute('delete from '+table)
            fields=cols.split()
            for row in rows:
                statement = 'insert into '+table+'('+','.join(fields)+') values('+','.join(['%s']*len(fields))+')'
                if table == 'membership':
                    statement += ' on conflict(username) do update set team=excluded.team'
                if table == 'goal':
                    changes = [f'{field}=excluded.{field}' for field in fields if field not in ('username','name')]
                    statement += ' on conflict(username,name) do update set '+','.join(changes)
                cur.execute(statement,[row.get(c) for c in fields])
if __name__=='__main__': main()
