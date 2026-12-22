# Accepted design for applications

Part of the [accepted-design index](../accepted-design.md).

## Network policy

Each application `NetworkPolicy` selects the application's pods and limits
ingress to its ports. Egress stays open until per-app traffic flows are modeled.
Before proposing tighter egress, check DNS, ingress, probes, telemetry, and
outbound service calls for the affected apps.

[Network policy implementation](../../../internal/app/network.go)

## Secret references

Environment variable values of the form `secret:<secretName>/<key>` become
Kubernetes `SecretKeyRef`s with Secret name `<secretName>-secret` and key
`<key>`. Shape validation is deferred to Pulumi and Kubernetes.

`Application.secrets` lists app-level dependencies on logical secrets and
supplies Secret volumes where supported. Each environment variable reference
selects its own key. Keep both behaviors aligned with the schema.

[Environment variables](../../../internal/app/environment.go) ·
[Secret volumes](../../../internal/app/secret.go) ·
[Application schema](../../../api/infraops/v2/service.proto)

## Resource profiles

`Application.resource` falls back to `small` for unknown values. The profile
sets CPU requests and limits to `125m` and `250m`, memory to `64Mi` and `128Mi`,
and ephemeral storage to `1Gi` and `2Gi`.

The `medium` profile requests `250m` CPU with a `500m` limit. The `large`
profile doubles `medium`'s CPU and ephemeral storage requests and limits. It
requests `1Gi` of memory with a `2Gi` limit. Einblick uses `large` for CPU
headroom during telemetry ingestion and memory headroom during backup.

[Resource profiles](../../../internal/app/resource.go) ·
[Application schema](../../../api/infraops/v2/service.proto)

## Einblick HTTP query tokens

Each client name identifies an opaque token with subject `service:<name>`.
Production registers `abgleich` as `service:abgleich` and `infraops` as
`service:infraops`. The client keeps `<name>_api`. Einblick reads the
SHA-256 digest from the mounted Secret at
startup, keeping the bearer out of both the ConfigMap and Einblick's Secret.
Adding a client requires its own registry entry and hash file.

[Production configuration](../../../area/apps/lean/einblick.yaml) ·
[Token generation](../../application-deployment.md#http-query-token)

## Einblick HTTP rate limit

Einblick allows each client IP one request per second on each of `GET /logs`,
`GET /metrics`, and `GET /traces`. Each route has its own allowance across all
query strings. This limits repeated full-page queries without consuming the
shared five requests per second per IP for PUT searches, activity charts,
uncached assets, and other rate-limited HTTP requests.

Clients behind one public IP share these allowances. Revisit the limits if
normal page loads receive HTTP 429 responses.

The IP key relies on trusted forwarding headers from the ingress path.
The gRPC limiter keeps a separate allowance per method.

[Production configuration](../../../area/apps/lean/einblick.yaml) ·
[go-service per-path quotas](https://github.com/alexfalkowski/go-service/blob/v3.58.0/docs/limiter.md#per-path-quotas) ·
[Ingress configuration](../../../area/k8s/contour/values.yaml)

## Einblick telemetry volume

Repeated requests put pressure on Einblick's storage. Its logger has no
built-in sampling option, so Einblick temporarily uses `error` to drop
informational and warning logs. Restore `info` once the load issue is resolved.

Einblick exports its own metrics every two minutes and samples 1% of new
root traces. It honors incoming parent sampling decisions so a sampled
request can be traced across services.

The other Lean apps receive less traffic and keep their existing settings.
In particular, Abgleich logs the commit SHA needed for
[branch recovery](https://github.com/alexfalkowski/abgleich/blob/v2.17.0/docs/operations.md#-cleanup-recovery)
at `info`.

[Production configuration](../../../area/apps/lean/einblick.yaml) ·
[Deployment guide](../../application-deployment.md#telemetry-volume)

## Einblick trace exports

Production uses the OpenTelemetry default batch size for Einblick's own trace
exports. Einblick v2.30.0 batches span lookups and writes on ingestion, so
production dropped the temporary 64-span export cap.

[Production configuration](../../../area/apps/lean/einblick.yaml) ·
[Einblick trace ingestion change](https://github.com/alexfalkowski/einblick/pull/115)

## Einblick telemetry retention

Production uses a seven-day event-time window for logs, traces, and metrics.
Browser presets and custom searches support up to seven days. With backups
enabled, Einblick expires older rows after a verified snapshot covers them.

[Production configuration](../../../area/apps/lean/einblick.yaml) ·
[Einblick retention requirements](https://github.com/alexfalkowski/einblick/blob/v2.93.0/docs/requirements.md#85-retention-and-delivery-semantics)

## Einblick backup compression

Production explicitly uses Zstandard for new backup snapshots. This matches
the Einblick v2.58.0 default and keeps the codec choice visible during upgrades.

[Production configuration](../../../area/apps/lean/einblick.yaml) ·
[Einblick v2.58.0 backup configuration](https://github.com/alexfalkowski/einblick/blob/v2.58.0/docs/configuration.md)

## Einblick startup recovery

Production allows 5 minutes per R2 HTTP request and 6 minutes for the full
DuckDB snapshot restore. Einblick's 7-minute 30-second startup probe allowance
leaves additional time for migrations and server startup after recovery.

Application startup allowances are capped at eight minutes to fit the default
ten-minute Kubernetes and Pulumi rollout deadlines. The configuration guide
and startup probe tests use examples independent of the production app list.

[Application configuration](../../../area/apps/apps.hjson) ·
[Production configuration](../../../area/apps/lean/einblick.yaml)

## ConfigMap sources

App ConfigMaps read `<namespace>/<app>.yaml` relative to the Pulumi working
directory. The root Makefile previews the apps stack with `--cwd area/apps`.
Updates go through the apps release helper, which uses the same directory.

[ConfigMap implementation](../../../internal/app/config.go) ·
[Root Makefile](../../../Makefile) ·
[Pulumi update dispatcher](../../../area/pulumi-update) ·
[Apps release helper](../../../area/apps/release)

## Abgleich review budgets

Production gives Astra code and security reviews longer job budgets than Sol
test reviews after both Astra reviews timed out on a large pull request.
Abgleich gives inference half the remaining job time. The shared OpenAI HTTP
timeout covers the longest inference budget for an individual request.

[Production configuration](../../../area/apps/lean/abgleich.yaml) ·
[Abgleich inference design](https://github.com/alexfalkowski/abgleich/blob/v1.44.0/docs/agents/accepted-design/reviews.md#inference-boundaries)
