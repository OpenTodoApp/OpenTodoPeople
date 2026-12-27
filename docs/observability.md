# Watching the server

How to know that People is well, from the simplest question to the full picture. None of it is needed: a server with
nothing set logs what matters and answers all of this to whoever is signed in. Nothing is sent anywhere unless you name the place.

| You want | Use |
| --- | --- |
| Is it up? | `GET /healthz` |
| Can it do its work? | `GET /readyz` |
| What is going on, now | `otpe health`, `GET /api/v1/health`, the MCP tool `server_health` |
| Graphs and alerts over time | `GET /metrics`, for Prometheus or anything that reads its format |
| Why this request was slow | Traces to your OpenTelemetry collector |
| What happened | The log |

No metric, span or request line in the log names a person, a search or an address someone opened. Which calendar or
address book fails, and why, is in Settings and in `otpe links`.

## Up, and ready

- `/healthz` answers 200 while the database answers. The image's health check uses it.
- `/readyz` answers 200 while the server can do its work and 503 otherwise, naming the part that cannot:
  `{"ok": false, "checks": {"database": "down"}}`. Point an uptime monitor (Uptime Kuma, Healthchecks) at this one.

Both are public and say nothing else.

## Now: `otpe health`

```
ready: version 0.1.0, up 26h3m0s, 71.2 MB of memory
requests: 4210, 0 failed; half within 6 ms, 95% within 71 ms
database: 12.4 MB (log 4.1 MB), 214 people, 3120 moments; 21.4 GB free on the disk
jobs:
  backup    2027-01-01 03:12:30 in 0.31 s
  calendars 2027-01-01 09:20:11 in 0.84 s
  …
```

`GET /api/v1/health` is the same as JSON ([api.md](api.md)), for your session or token.

## Prometheus

`/metrics` answers your session or one of your tokens, or a token that opens only this:

1. Set `OTPE_METRICS_TOKEN` to a long random value (20 characters or more): `openssl rand -hex 24`.
2. Give it to Prometheus as the `authorization` credentials of the job. A complete job is in
   [`deploy/observability/prometheus.yml`](../deploy/observability/prometheus.yml).

Beside it, [`alerts.yml`](../deploy/observability/alerts.yml) has the alerts worth waking up for, and
[`grafana-dashboard.json`](../deploy/observability/grafana-dashboard.json) a dashboard to import in Grafana
(**Dashboards → New → Import**).

| Metric | What it says |
| --- | --- |
| `otpe_http_request_duration_seconds{route,status}` | Requests answered and how long they took, by route |
| `otpe_mcp_calls_total{tool,result}` | What agents call |
| `otpe_job_duration_seconds{job,result}` | Runs of each background job |
| `otpe_job_last_run_seconds{job}`, `otpe_job_failures{job}` | When each last ran, and how many times in a row it failed |
| `otpe_ai_request_duration_seconds{task,result}` | Requests to the AI model you configured |
| `otpe_ai_tokens_total{task,direction}` | The tokens it counted, `in` and `out` |
| `otpe_database_bytes{part}` | The database, its write-ahead log (`wal`), and free space inside it (`free`) |
| `otpe_database_waits_total{pool}`, `otpe_database_wait_seconds_total{pool}` | Waiting for a database connection |
| `otpe_people`, `otpe_moments` | People, and moments written down |
| `otpe_disk_free_bytes` | Space left where the data folder is (Linux and macOS) |
| `otpe_database_up`, `otpe_info{version}` | 1 when the database answers; the version that runs |
| `process_resident_memory_bytes`, `process_start_time_seconds`, `go_goroutines`, `go_memstats_heap_alloc_bytes` | The process |

The jobs are `calendars` (calendars, address books), `opentodo`, `webhooks`, `digest` (the day's notification), `backup` (looks
every hour, makes one a day) and `sweep` (removes what expired: sign-ins, history older than 30 days). Durations are histograms: `histogram_quantile(0.95, sum by (le) (rate(…_bucket[5m])))`.

## Traces

Set `OTPE_OTLP_URL` to an OpenTelemetry collector, Jaeger, Tempo or any service that takes OTLP over HTTP, such as
`http://collector:4318` (People adds `/v1/traces`). A service that wants a key takes it in `OTPE_OTLP_HEADERS`:
`Authorization=Basic …,X-Scope-OrgID=people`.

Every request and background job is a span; a trace begun by your proxy (`traceparent`) goes on. Spans
wait in memory and are dropped when the collector does not answer: tracing never slows People down. With traces on, each
request line in the log has its `trace`.

## The log

Lines go to the standard error, as `key=value` text.

| Variable | Default | |
| --- | --- | --- |
| `OTPE_LOG_LEVEL` | `info` | `debug` adds a line per request; `warn` and `error` say less. |
| `OTPE_LOG_FORMAT` | `text` | `json` for Loki, Elasticsearch and the like. |

A request that failed (5xx) or took more than two seconds is always there:

```
level=WARN msg=request route="GET /api/v1/people" status=200 ms=2310.4 bytes=18211
```
