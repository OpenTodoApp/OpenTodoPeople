# Watching the server

How to know that Read is well, from the simplest question to the full picture. None of it is needed: a server with
nothing set logs what matters and answers all of this to whoever is signed in. Nothing is sent anywhere unless you name the place.

| You want | Use |
| --- | --- |
| Is it up? | `GET /healthz` |
| Can it do its work? | `GET /readyz` |
| What is going on, now | `otpe health`, `GET /api/v1/health`, the MCP tool `server_health` |
| Graphs and alerts over time | `GET /metrics`, for Prometheus or anything that reads its format |
| Why this request was slow | Traces to your OpenTelemetry collector |
| What happened | The log |

No metric, span or request line in the log names an article, a search, an address a person opened or a person. `otpe
health`, which needs you signed in, names the sources that fail, with why.

## Up, and ready

- `/healthz` answers 200 while the database answers. The image's health check uses it.
- `/readyz` answers 200 while the server can do its work and 503 otherwise, naming the part that cannot:
  `{"ok": false, "checks": {"database": "ok", "fetcher": "late"}}`. The fetcher is late when it has not handed out
  due sources for more than ten minutes. Point an uptime monitor (Uptime Kuma, Healthchecks) at this one.

Both are public and say nothing else. Do not restart the container on `/readyz`: a slow night of feeds is no reason to.

## Now: `otpe health`

```
ready: version 0.2.0, up 26h3m0s, 96.4 MB of memory
requests: 4210, 0 failed; half within 6 ms, 95% within 71 ms
database: 412.0 MB (log 4.1 MB), 51230 articles, 256 kept; 21.4 GB free on the disk
sources: 183, 1 failing, 0 due
  k3n…  Old Blog: the server answered 404 (12 times)
search, articles: 51230 in 88412 vectors, 33.6 MB
jobs:
  fetch     2027-01-01 09:41:30 in 0.84 s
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
| `otpe_fetch_duration_seconds{result}` | Sources asked: `ok`, `not_modified`, `error` |
| `otpe_articles_added_total` | New articles kept |
| `otpe_sources{state}` | Sources followed: `ok`, `failing` |
| `otpe_sources_due`, `otpe_fetch_lag_seconds` | The fetcher's queue, and how long its first source has waited |
| `otpe_job_duration_seconds{job,result}` | Runs of each background job |
| `otpe_job_last_run_seconds{job}`, `otpe_job_failures{job}` | When each last ran, and how many times in a row it failed |
| `otpe_ai_request_duration_seconds{task,result}` | Requests to the AI model you configured |
| `otpe_ai_tokens_total{task,direction}` | The tokens it counted, `in` and `out` |
| `otpe_database_bytes{part}` | The database, its write-ahead log (`wal`), and free space inside it (`free`) |
| `otpe_database_waits_total{pool}`, `otpe_database_wait_seconds_total{pool}` | Waiting for a database connection |
| `otpe_articles`, `otpe_kept` | Articles in the database, and kept in the memory |
| `otpe_vectors{index}`, `otpe_vector_index_bytes{index}` | The indexes that search by meaning, held in memory |
| `otpe_disk_free_bytes` | Space left where the data folder is (Linux and macOS) |
| `otpe_database_up`, `otpe_info{version}` | 1 when the database answers; the version that runs |
| `process_resident_memory_bytes`, `process_start_time_seconds`, `go_goroutines`, `go_memstats_heap_alloc_bytes` | The process |

The jobs are `fetch` (sources), `vectors` and `memory` (search by meaning, ordering what is kept), `tag` (who and what
articles are about), `watchers`, `opentodo`, `mail`, `backup` (looks every hour, makes one a day) and `sweep` (removes
what expired). Durations are histograms: `histogram_quantile(0.95, sum by (le) (rate(…_bucket[5m])))`.

## Traces

Set `OTPE_OTLP_URL` to an OpenTelemetry collector, Jaeger, Tempo or any service that takes OTLP over HTTP, such as
`http://collector:4318` (Read adds `/v1/traces`). A service that wants a key takes it in `OTPE_OTLP_HEADERS`:
`Authorization=Basic …,X-Scope-OrgID=read`.

Every request, background job and source fetched is a span; a trace begun by your proxy (`traceparent`) goes on. Spans
wait in memory and are dropped when the collector does not answer: tracing never slows Read down. With traces on, each
request line in the log has its `trace`.

## The log

Lines go to the standard error, as `key=value` text.

| Variable | Default | |
| --- | --- | --- |
| `OTPE_LOG_LEVEL` | `info` | `debug` adds a line per request; `warn` and `error` say less. |
| `OTPE_LOG_FORMAT` | `text` | `json` for Loki, Elasticsearch and the like. |

A request that failed (5xx) or took more than two seconds is always there:

```
level=WARN msg=request route="GET /api/v1/items" status=200 ms=2310.4 bytes=18211
```
