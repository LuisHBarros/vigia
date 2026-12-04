# Vigia — Go Uptime Monitor: Milestones

Dec 2, 2026 · @Luis

## Overview

Vigia is a self-hosted uptime and synthetic monitor written in Go. It runs on the Hostinger VPS (k3s, Debian 13) and watches your real services. Seven milestones take it from an empty repo to a distributed system with remote probe agents in about 15 weeks part-time. The MVP is live on the VPS after M2, at about week 6.

**Goals**

- Learn Go concurrency by necessity: worker pools, channels, `context`, fan-in/fan-out, graceful shutdown.
- Have a portfolio piece for international backend roles that runs 24/7 and has a public status page.
- Actually use it: monitor luisbarros.dev, the produz.ai page, Instantune and the k3s cluster itself.

**Stack**

| Layer | Choice | Why |
| --- | --- | --- |
| Language | Latest stable Go | `testing/synctest` and `sync.WaitGroup.Go` (Go 1.25+) make concurrent code easier to test |
| HTTP | stdlib `net/http` (1.22+ routing) | Idiomatic; reviewers abroad value no-framework Go |
| Database | Postgres + `pgx` v5 + `sqlc` | Type-safe SQL, `CopyFrom` for batch inserts |
| Migrations | `goose` | Simple, SQL files in repo |
| Logs / metrics | `log/slog` (JSON) + Prometheus client | Standard in every Go shop |
| Remote agents (v3) | gRPC + Protobuf (`buf`) | Bidirectional streaming |
| Deploy | Distroless image, Helm chart, k3s, GitHub Actions | Same pipeline you are learning on the VPS |

**How to use this doc:** each milestone lists issues as checkboxes (copy them into GitHub Issues), what "done" means, and the Go concepts it teaches. Durations assume about 8 to 10 hours a week.

## M0 · Foundations (week 1)

Goal: an empty service that boots with Postgres, passes CI and has a layout that won't need restructuring later.

- [ ] Create `github.com/LuisHBarros/vigia` (MIT license), Go module, `.editorconfig`
- [ ] Set up the repo layout below
- [ ] `Makefile` targets: `up` (compose), `run`, `test` (always `-race`), `lint`, `migrate`, `generate` (sqlc)
- [ ] `golangci-lint` config (errcheck, govet, staticcheck, revive, gosec)
- [ ] `docker-compose.yml`: Postgres + Vigia, with a healthcheck on Postgres
- [ ] `goose` migrations folder + first empty migration
- [ ] Config from env vars (`VIGIA_DB_URL`, `VIGIA_HTTP_ADDR`, `VIGIA_WORKERS`) plus an optional YAML file for static checks
- [ ] `slog` JSON logger, with the level set from env
- [ ] `GET /healthz` and `GET /readyz` (`readyz` pings the DB)
- [ ] GitHub Actions: lint, `go test -race ./...`, build on every PR

```text
vigia/
├── cmd/
│   ├── vigia/           # control plane binary
│   └── agent/           # remote probe agent (M5)
├── internal/
│   ├── scheduler/       # min-heap + dispatch
│   ├── worker/          # worker pool
│   ├── probe/           # http, tcp, tls, dns probers
│   ├── store/           # sqlc-generated queries + batch writer
│   ├── alert/           # state machine, incidents
│   ├── notify/          # discord, telegram, webhook
│   ├── discovery/       # k8s + docker sources (M4)
│   ├── api/             # REST + SSE
│   └── config/
├── migrations/
├── proto/               # gRPC definitions (M5)
├── deploy/helm/vigia/
├── docs/adr/
└── web/                 # status page (embedded with embed.FS)
```

**Done when:** `make up` starts Postgres and Vigia, `/readyz` returns 200, and CI is green on a PR.

**Go concepts:** module layout, `internal/` visibility, `net/http` routing patterns, `slog`.

## M1 · MVP core: the concurrency engine (weeks 2–4)

Goal: checks run on schedule through a bounded worker pool, results land in Postgres in batches, and shutdown loses nothing. This is the milestone where you learn the most Go.

- [ ] **Schema:** `checks` (id, name, type, target, interval, timeout, expect, enabled, source) and `results` (check\_id, at, status, latency\_ms, error). Index on `(check_id, at DESC)`.
- [ ] **Prober interface:** `Probe(ctx context.Context, c Check) Result`. HTTP prober checks status range, optional body substring, custom headers and no redirect following by default. TCP prober is a dial with a timeout. Share one tuned `http.Transport` across all HTTP probes.
- [ ] **Scheduler:** one goroutine that owns a `container/heap` ordered by next run time. A single `time.Timer` is reset to the earliest item, and due checks are sent to the jobs channel. Add random jitter on first run so 50 checks don't fire in the same millisecond.
- [ ] **Worker pool:** N workers (`VIGIA_WORKERS`, default 32) read from a buffered jobs channel and run the probe under `context.WithTimeout(check.Timeout)`. If the jobs channel is full, the scheduler uses `select` with `default`, increments a `jobs_dropped` counter and moves on. That makes the backpressure policy explicit; write it down in an ADR.
- [ ] **Batch writer:** one goroutine reads the results channel and flushes with `pgx.CopyFrom` every 500 results or every 1 s, whichever comes first.
- [ ] **REST API (v1):** `POST/GET/PATCH/DELETE /api/v1/checks`, `GET /api/v1/checks/{id}/results?since=`. Input validation, consistent JSON errors, API key in the `Authorization` header.
- [ ] **Graceful shutdown:** `signal.NotifyContext` cancels the root context. The scheduler stops, the jobs channel closes, workers drain, the results channel closes and the writer does a final flush. Wire everything with `errgroup` so one component's failure stops all of them.
- [ ] **Tests:** table-driven prober tests against `httptest.Server`, scheduler tests with `testing/synctest` (fake time, no sleeps), `go.uber.org/goleak` in `TestMain`, everything under `-race`.

**Done when:** 50 checks run locally for 24 h with a flat `runtime.NumGoroutine()`, and Ctrl+C during load loses zero results (count sent vs. stored).

**Go concepts:** buffered vs. unbuffered channels, `select`, `context` propagation and cancellation, `sync.WaitGroup`, `errgroup`, `container/heap`, closing channels as a signal, ownership (only the sender closes).

## M2 · Alerting + first deploy: MVP live (weeks 5–6)

Goal: Vigia runs on the VPS, watches your real services and pings Discord when one goes down. **After this milestone, put it on your CV.**

- [ ] **Fan-out results:** a tee goroutine sends every result to both the batch writer and the alert engine.
- [ ] **Alert state machine:** UP → DEGRADED → DOWN per check. Open an incident after 3 consecutive failures and resolve it after 2 consecutive successes (both configurable). One goroutine owns the state map, so there are no mutexes: share memory by communicating.
- [ ] **Incidents table:** id, check\_id, opened\_at, resolved\_at, cause (last error).
- [ ] **Notifier interface + Discord webhook.** Notifications go to an outbox channel drained by notifier workers, so a slow Discord never blocks alert evaluation. Retries use exponential backoff with jitter (max 5), with a per-channel rate limit from `golang.org/x/time/rate`.
- [ ] **Dedup:** exactly one message when an incident opens and one when it resolves.
- [ ] **Dockerfile:** multi-stage, `CGO_ENABLED=0`, `gcr.io/distroless/static:nonroot`, image under 20 MB.
- [ ] **Postgres on k3s:** the CloudNativePG operator (it also teaches you operators) or a plain StatefulSet on k3s `local-path` storage. Schedule a daily `pg_dump` backup either way.
- [ ] **Helm chart:** Deployment, Service, ConfigMap, Secret (DB URL, Discord webhook, API key), liveness/readiness probes on `/healthz` and `/readyz`, resource requests and limits.
- [ ] **Ingress:** Traefik (k3s default) + cert-manager with Let's Encrypt for `vigia.luisbarros.dev`.
- [ ] **CI/CD:** on a git tag, GitHub Actions builds the image, pushes it to GHCR and runs `helm upgrade` with a namespace-scoped kubeconfig stored as a secret.
- [ ] **Seed real checks:** luisbarros.dev, the produz.ai page, Instantune, the k3s API (TCP 6443).

**Done when:** scaling a monitored Deployment to 0 sends a Discord alert within 3 intervals, scaling it back sends a resolve, and a release is just `git tag v0.x && git push --tags`.

**Go concepts:** fan-out with a tee, single-owner state vs. mutex, non-blocking sends, retry with backoff, rate limiting, static binaries.

## M3 · v2: observability, live status page, hot reload (weeks 7–8)

Goal: Vigia monitors itself, shows a live public status page, and accepts new checks without a restart.

- [ ] **TLS prober:** days until certificate expiry. Warn at 14 days, alert at 7.
- [ ] **DNS prober:** resolve A/AAAA/CNAME, optionally match an expected value, with a configurable resolver.
- [ ] **Prometheus `/metrics` on an internal port:** `vigia_check_duration_seconds` (histogram, labels `check`, `type`), `vigia_check_up` (gauge), `vigia_scheduler_lag_seconds`, `vigia_jobs_dropped_total`, `vigia_batch_flush_seconds`, plus the Go runtime defaults.
- [ ] **Grafana dashboard:** commit the JSON to `deploy/grafana/`. Reuse Instantune's Prometheus/Grafana if it's already on the cluster.
- [ ] **SSE hub:** `GET /api/v1/stream`. One hub goroutine owns register/unregister/broadcast channels, and each client gets a buffered channel (16). If a client's buffer is full, disconnect it (slow-consumer policy). Send a heartbeat comment every 15 s.
- [ ] **Status page:** `html/template` + a little vanilla JS `EventSource`, embedded with `embed.FS`, served at `status.luisbarros.dev`. Good low-stakes UI practice: one page, uptime bars, current state.
- [ ] **Hot reload:** API writes publish add/update/remove events on a control channel that the scheduler `select`s on. Each check gets its own cancel func, so removing a check also cancels its in-flight probe.
- [ ] **Rollups + retention:** an hourly job aggregates raw results into `results_hourly` (count, failures, p50/p95 latency). Raw results are kept for 30 days; partition `results` by day and drop old partitions instead of running `DELETE`.
- [ ] **Uptime endpoint:** `GET /api/v1/checks/{id}/uptime?window=30d` computed from rollups.

**Done when:** the status page updates live with no refresh, a check added through the API starts probing within one interval, and Grafana shows p95 latency per check.

**Go concepts:** the pub/sub hub pattern, slow-consumer handling, `embed`, `html/template`, per-item cancellation, Prometheus instrumentation and label cardinality.

## M4 · v2: Kubernetes and Docker auto-discovery (weeks 9–10)

Goal: annotate a Service or label a container and Vigia starts monitoring it, with no API call. Pod crashes alert even when Kubernetes restarts the pod silently.

```yaml
metadata:
  annotations:
    vigia.luisbarros.dev/enabled: "true"
    vigia.luisbarros.dev/path: "/healthz"
    vigia.luisbarros.dev/interval: "30s"
    vigia.luisbarros.dev/expect-status: "200-299"
```

- [ ] **Source interface:** `Run(ctx context.Context, out chan<- DiscoveryEvent) error`. Discovered checks are stored with `source = k8s|docker` and are read-only through the API.
- [ ] **Kubernetes source:** `client-go` `SharedInformerFactory` for Services and Ingresses. Add/update/delete handlers turn annotations into `DiscoveryEvent`s.
- [ ] **Reconciler:** compares the desired set (discovered) with the current set (DB + scheduler) and applies the difference idempotently. A full resync on startup and every 10 min covers missed events.
- [ ] **Pod event alerts:** watch Pods for `CrashLoopBackOff`, `OOMKilled` and `ImagePullBackOff`. Dedup by pod + reason with a 10 min cooldown. These go through the same notifier outbox.
- [ ] **RBAC (least privilege):** ServiceAccount + ClusterRole with only `get/list/watch` on `services`, `ingresses` (networking.k8s.io), `pods` and `events`. Document it in the README.
- [ ] **Docker source:** stream Docker Engine API events and map container labels (`vigia.enabled=true`, `vigia.path`, ...) to checks. Reconnect with backoff when the daemon restarts.
- [ ] **Socket safety:** never mount `/var/run/docker.sock` directly. Go through `tecnativa/docker-socket-proxy` with only `CONTAINERS=1` and `EVENTS=1`.
- [ ] **Tests:** `client-go` fake clientset for unit tests, plus a `kind` cluster job in CI for one end-to-end test.

**Done when:** annotating a Service creates a check in under 10 s, removing the annotation deletes it, and forcing a pod into `OOMKilled` (a tiny memory limit) sends a Discord alert.

**Go concepts:** informers and event handlers, reconciliation loops, long-lived streams with reconnect, interface-based plug-in sources.

## M5 · v3: distributed probe agents (weeks 11–14)

Goal: probes run from 3 locations, and a check is DOWN only when at least 2 of them agree. This turns Vigia into a small distributed system, and it's the part interviewers will ask about.

- [ ] **Split binaries:** `cmd/vigia` (control plane, owns the DB) and `cmd/agent` (probe runner only, no DB). The agent reuses `internal/probe` and `internal/worker`.
- [ ] **Protobuf + gRPC bidirectional stream**, generated with `buf`. The agent connects and registers (region, version). The server streams check assignments, and the agent streams back results and heartbeats.
- [ ] **mTLS:** your own small CA (cert-manager `CA` issuer) with one client certificate per agent. Reject unknown agents.
- [ ] **Agent liveness:** heartbeat every 10 s. An agent missing 3 heartbeats is marked offline, and its results stop counting toward quorum.
- [ ] **Reconnect:** agents use exponential backoff with jitter. While disconnected, they buffer results in a bounded ring buffer (drop oldest) and replay them on reconnect, tagged with the original timestamps.
- [ ] **Quorum rule:** DOWN = failures from at least 2 online locations within the same window. A failure from only 1 location = `DEGRADED (regional)`, with a separate, lower-priority notification. With fewer than 2 agents online, fall back to the local result and flag it.
- [ ] **Deploy 3 locations:** the VPS (in-cluster agent), your desktop at home (a residential network, useful for spotting ISP or routing issues) and a free cloud VM such as Oracle Cloud Always Free.
- [ ] **Chaos tests:** kill an agent, drop one agent's traffic with `nft` and restart the control plane mid-stream. Record each scenario and its outcome in the README.

**Done when:** stopping any single agent causes zero false alerts, blocking one location yields `DEGRADED (regional)` rather than DOWN, and agents resume automatically after a control-plane restart.

**Go concepts:** gRPC streaming in both directions, `context` across network boundaries, mTLS with `crypto/tls`, ring buffers, timeouts as failure detectors, quorum logic.

## M6 · Portfolio polish (week 15, plus ongoing)

Goal: a recruiter understands the project in 30 seconds, and an engineer finds real numbers and real decisions behind it. Write the ADRs as you go, not at the end.

- [ ] **Load test:** a stub target server in Go plus 10k checks. Measure checks/min, p99 scheduler lag, memory and goroutine count, and publish the table in the README with the hardware used (2 vCPU, etc.).
- [ ] **Profiling:** `/debug/pprof` on the internal port. Capture a flame graph, make one optimization (e.g. transport reuse, fewer allocations in the result path, `sync.Pool`) and show before and after numbers.
- [ ] **ADRs in `docs/adr/`:** 0001 worker pool vs. goroutine per check; 0002 batch `COPY` vs. per-row insert; 0003 single-owner state vs. mutex; 0004 drop-on-full backpressure; 0005 gRPC streaming vs. polling; 0006 quorum rule; 0007 database choice.
- [ ] **README:** one-paragraph pitch, a GIF of the live status page, the architecture diagram, a quickstart (`docker compose up`), Helm install, benchmarks, and links to the ADRs.
- [ ] **Releases:** GoReleaser for binaries + multi-arch images (amd64/arm64), semantic version tags, release notes.
- [ ] **Public proof:** status.luisbarros.dev linked from your CV, LinkedIn and luisbarros.dev.
- [ ] **Blog post** on luisbarros.dev, in English: "Building a distributed uptime monitor in Go: what broke and what I learned". Share it on LinkedIn.

**Done when:** a stranger runs it in 2 commands, and the README answers *why* each design choice was made, not just *how* to run it.

## Timeline, definition of done, interview talking points

&#91;embedded content: Sentinel timeline · 7 milestones, MVP gate in week 6\]

Treat the dates as a pace, not a deadline. If M1 runs long, that's fine, because that's where the learning is. Hold the M2 date, though: an MVP that's online beats a perfect engine that isn't.

**Definition of done for every issue**

- Tests pass under `-race`, and `goleak` finds no leaked goroutines.
- Every new goroutine has one owner and one way to stop (a cancelled `context` or a closed channel).
- New behavior has a metric or log line you would actually use during an incident.
- If you made a design choice, it's in an ADR.
- Merged through a PR with a written description in English (good practice for remote teams).

**Interview talking points this project gives you**

- *Why a bounded worker pool instead of a goroutine per check?* Predictable memory, explicit backpressure, and your own benchmark numbers from M6.
- *What happens when the database is slow?* Walk the chain: the writer falls behind, the results channel fills, workers block, the jobs channel fills, and the scheduler drops and counts. Then show the metric.
- *How do you avoid false alerts?* Consecutive-failure thresholds, then 2-of-3 location quorum.
- *How do you shut down without losing data?* Ordered channel closing plus a final flush, proven by the sent vs. stored count.
- *How did you find a performance problem?* The pprof flame graph, with before and after numbers.
- *What if discovery misses a Kubernetes event?* The reconciler compares desired and current state and resyncs periodically, so a missed event only delays the fix; it doesn't leave the state wrong.
