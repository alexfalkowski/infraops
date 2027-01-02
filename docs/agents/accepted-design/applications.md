# Accepted design for applications

Part of the [accepted-design index](../accepted-design.md).

## Network policy

Each application `NetworkPolicy` selects the application's pods and limits ingress to its ports. Egress stays open until per-app traffic flows are modeled. Before proposing tighter egress, check DNS, ingress, probes, telemetry, and outbound service calls for the affected apps.

[Network policy implementation](../../../internal/app/network.go)

## Secret references

Environment variable values of the form `secret:<secretName>/<key>` become Kubernetes `SecretKeyRef`s with Secret name `<secretName>-secret` and key `<key>`. Shape validation is deferred to Pulumi and Kubernetes.

`Application.secrets` lists app-level dependencies on logical secrets and supplies Secret volumes where supported. Each environment variable reference selects its own key. Keep both behaviors aligned with the schema.

[Environment variables](../../../internal/app/environment.go) · [Secret volumes](../../../internal/app/secret.go) · [Application schema](../../../api/infraops/v2/service.proto)

## Lean application credentials

We store Lean credentials and the Einblick access policy in Pulumi ESC under `alexfalkowski/lean/<app>`. Operators sync them from their workstations when credentials or grants change. The apps stack references the existing Kubernetes Secrets.

Authorized operators [pull ESC secrets](../../application-deployment.md#pull-secrets-into-this-checkout) into the checkout's Git-ignored `keys/<app>/<key>` files. This gives each clone a local copy without checking credentials into Git. Pulling is separate from publishing values to ESC and syncing mounted keys to Kubernetes.

A single operator runs credential generation commands sequentially. The operator maintains `users.htpasswd`, `http-tokens.csv` and `access_policy.csv` in `keys/einblick` and imports the complete files into ESC after changes. Each registry replaces individual hash files so generation and sync use the same formats as Einblick. The webhook generator checks and writes ESC directly.

ESC is authoritative for mounted keys. Sync uses server-side apply with [`--force-conflicts`](https://kubernetes.io/docs/reference/using-api/server-side-apply/#conflicts) so keys created by the old `kubectl replace` helpers can rotate without a separate ownership transfer.

Manual sync keeps credential changes separate from releases. One command handles all apps without adding a cluster controller. Revisit automatic sync if updates become frequent.

[Secret management](../../application-deployment.md#-create-application-secrets) · [Command entry point](../../../area/apps/secrets) · [ESC access](../../../area/apps/lib/secrets/esc.sh) · [Einblick credentials](../../../area/apps/lib/secrets/einblick.sh) · [Kubernetes sync](../../../area/apps/lib/secrets/sync.sh)

## Resource profiles

`Application.resource` falls back to `small` for unknown values. The profile sets CPU requests and limits to `125m` and `250m`, memory to `64Mi` and `128Mi`, and ephemeral storage to `1Gi` and `2Gi`.

The `medium` profile requests `250m` CPU with a `500m` limit. The `large` profile doubles `medium`'s CPU and ephemeral storage requests and limits. It requests `1Gi` of memory with a `2Gi` limit. Einblick uses `large` for CPU headroom during telemetry ingestion and memory headroom during backup.

[Resource profiles](../../../internal/app/resource.go) · [Application schema](../../../api/infraops/v2/service.proto)

## Einblick HTTP query tokens

Each client keeps its own opaque token.

Einblick v2.149.0 reads `http-tokens.csv` from its mounted Secret at startup. ESC stores the complete CSV. Each client has one row with its ID, `service:<name>` subject, SHA-256 digest and optional UTC expiry. The raw token stays out of Einblick's ConfigMap and Secret. Run generation sequentially across all clients because they share one registry.

Einblick embeds the Casbin model. The policy contains no credentials, but it maps users and services to permissions. Keep those assignments out of Git and the ConfigMap. The [configuration](../../../area/apps/lean/einblick.yaml) points to `access_policy.csv` in the mounted Secret. [Access changes](../../application-deployment.md#http-query-access) require an ESC import, Secret sync and restart. The private policy determines which users and clients sync checks against the registries. A full sync also checks the mounted client token against its registered digest.

[Production configuration](../../../area/apps/lean/einblick.yaml) · [Token generation](../../application-deployment.md#http-query-token)

## Einblick browser access

Einblick requires sign-in for browser investigations. The mounted `users.htpasswd` file holds bcrypt hashes. The viewer role grants access to the home redirect, investigations, fragments and sign-out. Service token grants remain separate.

The single pod stores sessions in memory with `ttlcache`. Sessions expire after 30 minutes of inactivity or 8 hours total and end on restart. Revisit the store before adding replicas.

[Browser access](https://github.com/alexfalkowski/einblick/blob/v2.149.0/docs/configuration.md#-browser-access) · [Local session credentials](../../application-deployment.md#local-session-credentials)

## Einblick HTTP rate limit

The public sign-in form and password submission each have an independent limit of one request per second per client IP. Loading `GET /sign-in` leaves the allowance for `POST /sign-in` available.

With sign-in required, investigation pages share the allowance of five requests per second per IP with in-page searches, activity charts, uncached assets and other rate-limited HTTP requests.

Clients behind one public IP share these allowances. Revisit the limits if normal page loads receive HTTP 429 responses.

The IP key relies on trusted forwarding headers from the ingress path. The gRPC limiter keeps a separate allowance per method.

[Production configuration](../../../area/apps/lean/einblick.yaml) · [go-service per-path quotas](https://github.com/alexfalkowski/go-service/blob/v4.8.0/docs/limiter.md#per-path-quotas) · [Ingress configuration](../../../area/k8s/contour/values.yaml)

## Einblick telemetry volume

Einblick uses `info` so operators can see warnings, successful backups, and restores. Starting with [Einblick v2.128.0](https://github.com/alexfalkowski/einblick/blob/v2.128.0/docs/configuration.md#-self-telemetry), HTTP and gRPC request summaries include intake or query results. Einblick skips routine successes on unsampled traces to limit storage writes.

Web, Bezeichner and Standort sample 50% of new root traces to limit writes from public traffic and [deployment load checks](../../../area/apps/lib/release/load.sh). The [go-service sampler](https://github.com/alexfalkowski/go-service/blob/v4.14.0/docs/telemetry.md#tracing) applies to the whole app, including requests on other routes.

Abgleich and Einblick use the OpenTelemetry SDK default to sample every new root trace. This captures each [Abgleich background run](https://github.com/alexfalkowski/abgleich/blob/v2.40.0/docs/configuration.md#-trace-sampling) and increases the volume of Einblick's routine success logs. Revisit sampling if storage growth puts the seven-day retention window at risk. Abgleich keeps `info` logging for the commit SHA needed for [branch recovery](https://github.com/alexfalkowski/abgleich/blob/v2.17.0/docs/operations.md#-cleanup-recovery).

All five apps honor incoming parent sampling decisions and export metrics every minute.

[Production configuration](../../../area/apps/lean/einblick.yaml) · [Deployment guide](../../application-deployment.md#telemetry-volume)

## Einblick trace exports

Production uses the OpenTelemetry default batch size for Einblick's own trace exports. Einblick v2.30.0 batches span lookups and writes on ingestion, so production dropped the temporary 64-span export cap.

[Production configuration](../../../area/apps/lean/einblick.yaml) · [Einblick trace ingestion change](https://github.com/alexfalkowski/einblick/pull/115)

## Einblick telemetry retention

Production uses a seven-day event-time window for logs, traces, and metrics. Browser presets and custom searches support up to seven days. With backups enabled, Einblick expires older rows after a verified snapshot covers them.

[Production configuration](../../../area/apps/lean/einblick.yaml) · [Einblick retention requirements](https://github.com/alexfalkowski/einblick/blob/v2.93.0/docs/requirements.md#85-retention-and-delivery-semantics)

## Einblick backup compression

Production explicitly uses Zstandard for new backup snapshots. This matches the Einblick v2.58.0 default and keeps the codec choice visible during upgrades.

[Production configuration](../../../area/apps/lean/einblick.yaml) · [Einblick v2.58.0 backup configuration](https://github.com/alexfalkowski/einblick/blob/v2.58.0/docs/configuration.md)

## Einblick startup recovery

Production allows 5 minutes per R2 HTTP request and 6 minutes for the full DuckDB snapshot restore. Einblick's 7-minute 30-second startup probe allowance leaves additional time for migrations and server startup after recovery.

Application startup allowances are capped at eight minutes to fit the default ten-minute Kubernetes and Pulumi rollout deadlines. The configuration guide and startup probe tests use examples independent of the production app list.

[Application configuration](../../../area/apps/apps.hjson) · [Production configuration](../../../area/apps/lean/einblick.yaml)

## ConfigMap sources

App ConfigMaps read `<namespace>/<app>.yaml` relative to the Pulumi working directory. The root Makefile previews the apps stack with `--cwd area/apps`. Updates go through the apps release helper, which uses the same directory.

[ConfigMap implementation](../../../internal/app/config.go) · [Root Makefile](../../../Makefile) · [Pulumi update dispatcher](../../../area/pulumi-update) · [Apps release helper](../../../area/apps/release)

## Abgleich review budgets

Production uses Astra at high reasoning effort for code, security, test, and documentation reviews. Each job has the same 40-minute limit adopted after code and security reviews timed out on a large pull request.

Abgleich gives inference half the remaining job time, up to 20 minutes. The shared OpenAI HTTP timeout covers that window. Revisit reasoning effort if reviews regularly time out.

[Production configuration](../../../area/apps/lean/abgleich.yaml) · [Abgleich inference design](https://github.com/alexfalkowski/abgleich/blob/v2.24.0/docs/agents/accepted-design/reviews.md#inference-boundaries)
