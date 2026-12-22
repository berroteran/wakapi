# Native development reports

This fork adds **Reportes** to the Wakapi administrator menu. The six sections cover personal activity, projects, teams, goals, AI usage and Git. Each report supports a table, and suitable reports also render a chart with the Chart.js library bundled with Wakapi. The date range uses Guatemala calendar days. The browser and the reporting route operate independently of Grafana.

## Installation

The supported source for the supplied collector is Wakapi 2.20.0 using SQLite. PostgreSQL stores the reporting copy, goals, team assignments, prices and repository metadata. The collector and optional Git importer live in this directory. Use Python 3 with psycopg2. The example systemd units assume a Unix user named `wakapi`, SQLite at `/var/lib/wakapi/wakapi_db.db` and local PostgreSQL peer authentication.

1. Build the fork with Go 1.27 using `CGO_ENABLED=0 go build -o wakapi .` at the repository root.
2. For a fresh installation, create a PostgreSQL login role `wakapi` and a database `wakapi_reports` it owns. Apply `schema.sql` and then `extensions.sql` to that database as the owner using `psql -1 -v ON_ERROR_STOP=1`. Existing deployments with those tables and views can reuse them.
3. Install `sync.py` as `/usr/local/libexec/wakapi-report-sync` and `configure.py` as `/usr/local/libexec/wakapi-report-config` with executable permissions. Install the included services and timers. Initialize `/etc/wakapi/reportes.json` from `config.json` on fresh systems. Preserve existing configuration during upgrades.
4. Start the sync service and enable its timer. For public GitHub repository statistics, configure the optional importer and enable its timer.
5. Set the Wakapi service environment variable `WAKAPI_REPORTS_DSN` to `host=/run/postgresql dbname=wakapi_reports user=wakapi`. Restart Wakapi. A blank or absent setting disables the extension. The web account used to access reports must be a Wakapi administrator.
6. Open **Reportes** from the menu. In **Metas personales** create a daily or weekly goal with optional project and language filters. In **Equipos** assign users to teams by their Wakapi usernames. These actions change analytics only. Membership does not grant access to reports.

## Definitions and optional integrations

Activity uses the interval between successive heartbeats from each person while the gap is below their timeout and both events belong to the same local day. Report hours by team are person-hours. Assignments and prices apply retrospectively. The collector ingests new IDs every five minutes and reconciles old edits and deletions daily. A summary-only import cannot reconstruct individual heartbeats.

Administrators can also seed definitions using the JSON configuration. Apply it with `wakapi-report-config`. Membership and goal entries update matching records. Feature and price lists replace their respective mappings. Choose names and values matching the metadata sent by your IDEs.

```json
{
  "membresias": [],
  "metas": [],
  "funcionalidades": [{"project":"example","branch":"feature/search","name":"Search"}],
  "tarifas": [{"model":"example-model","input_usd_m":1,"output_usd_m":2,"cached_usd_m":0.1}],
  "repositorios_github": [{
    "repositorio":"owner/repository","proyecto":"example","ramas":["main"],
    "desde":"2026-01-01T00:00:00Z","usuarios":{"github-login":"wakapi-user"}
  }]
}
```

The Git importer reads public GitHub metadata hourly. It estimates effort by matching an activity interval to the next known commit by that author on the same project and branch within 24 hours. A pull request can share commits with other pull requests. AI panels depend on client-reported fields. Prices are optional USD per million tokens and assume distinct uncached input, cached input and output counts. Billing records, private repository auth, email reminders and feature attribution without branch mappings require additional integrations.

Back up both databases and local configuration for recovery. Removing the environment setting disables the web extension while preserving its data. Keep production data, database connection strings containing credentials and deployment configuration outside this repository.
