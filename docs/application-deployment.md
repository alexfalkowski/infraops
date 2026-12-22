# 📦 Application deployment

[← Back to README](../README.md)

## 🏗️ Prepare the cluster

Install `doctl`, `kubectl`, and the Pulumi CLI. On a new cluster, save
kubeconfig if needed, confirm the intended context, and create the `lean`
namespace once.

```bash
make -C area/apps save-config
kubectl config current-context
make -C area/apps setup
```

Once `lean` exists, [install the cluster add-ons](cluster-add-ons.md).
For public Ingresses, [set up ingress TLS](cluster-add-ons.md#-ingress-and-tls)
before the apps update. Preview and apply Cloudflare DNS changes before
deploying an app with a new public hostname. Contour's load balancer allows
Cloudflare CIDRs, so use a proxied record for this ingress.

> [!CAUTION]
> `make -C area/apps delete` deletes the entire `lean` namespace, including
> its Secrets and persistent volume claims. See
> [application storage](application-storage.md#-change-or-migrate-a-claim)
> for the effects on retained disks.

## ⚙️ Deployment configuration

Edit [apps.hjson](../area/apps/apps.hjson) to configure an application's image
version, replicas, resources, and rollout strategy. Pulumi reads
`area/apps/<namespace>/<app>.yaml` into a ConfigMap and mounts it at
`/etc/<app>/<app>.yaml`. A config-only change requires a rollout because
existing pods use a `subPath` mount. The files under
[`area/apps/fiction/`](../area/apps/fiction) are examples. For YAML fields,
service endpoints, and runtime behavior, see the application's own docs.

Set `replicas` explicitly. Omission means zero pods. The default `rolling`
strategy allows one extra pod and one unavailable pod. A single replica can
become unavailable during rollout or disruption. Use `strategy: recreate` to
terminate old pods before creating replacements during a rollout. Expect
downtime with `recreate`. For workloads that require a single writer, also use
one replica and account for possible overlap during pod replacement outside a
deployment rollout. See the [Application schema](../api/infraops/v2/service.proto)
and [application storage](application-storage.md).

NetworkPolicies restrict ingress to each application's configured ports and
allow egress. See the [network policy decision](agents/accepted-design/applications.md#network-policy).

Application release pipelines bump image versions in `apps.hjson`. When
adding an app, update the supported names in the [release entry point](../area/apps/release)
and the verification and rollout commands and load eligibility in the
[release libraries](../area/apps/lib/release/).
Keep `APPS` in sync with the names accepted by `is_app` in
[app-actions.sh](../area/apps/lib/release/app-actions.sh).
The helper currently supports the `lean` namespace. See the
[release handoff](agents/accepted-design/deployment.md#application-release-handoff)
for the shared release image.

### Telemetry volume

[Einblick](../area/apps/lean/einblick.yaml) temporarily logs only errors.
HTTP 5xx responses still appear in request logs. Use metrics to track 4xx
responses, including rate-limited requests.

Einblick still logs backup failures. Successful backups and restores no
longer appear in stdout or OTLP logs. To check the latest completed backup,
look for the snapshot in R2 and its matching `.sha256` marker.

Einblick exports its own metrics every two minutes. Its one-hour Metrics
view groups those readings into two-minute buckets. Request counters and
duration histograms still include requests between exports. Einblick samples
about 1% of new root traces and follows the sampling decision of an incoming
parent.

Keep each service's `metrics_interval` in Einblick's `services` list in sync
with that service's `telemetry.metrics.interval`. This sets the minimum
bucket width for its Metrics charts. Deploy or roll back the Einblick image
and catalog together. Version 2.127.1 requires a positive interval for every
service at startup, and 2.127.0 rejects the key.

Expect downtime when Einblick's single pod is replaced. If the apps update
keeps the existing pod, [restart Einblick](#-restart-applications) with
`(cd area/apps && ./release rollout-einblick)`. Once the load issue is
resolved, restore `telemetry.logger.level` to `info` and follow the same
rollout procedure.

These [settings](agents/accepted-design/applications.md#einblick-telemetry-volume)
apply only to Einblick's own telemetry. Existing records follow
[Einblick's seven-day retention policy](agents/accepted-design/applications.md#einblick-telemetry-retention).

## 🔐 Create application Secrets

Create the required `<secretName>-secret` objects in the app's namespace
before deploying. The apps stack references existing Secrets. Listed volumes
mount at `/etc/secrets/<secretName>`. Environment references of the form
`secret:<secretName>/<key>` select a key from the same named Secret.

Before deploying Abgleich v2.17.0, [generate its Einblick token](#http-query-token)
and install both Secrets below. Keep the existing `infraops` token and hash.
For a new installation, generate both pairs.

> [!CAUTION]
> Both helpers replace the entire Secret in `lean` using `kubectl replace --force`.
> Confirm your kubeconfig context and supply all current credential files from
> outside the repository. A replacement pod cannot start while its Secret is absent.

### Abgleich

```bash
make -C area/apps abgleich-secret \
  github_app_private_key_file=/absolute/path/to/private-key.pem \
  github_webhook_secret_file=/absolute/path/to/github-webhook-secret \
  openai_api_key_file=/absolute/path/to/openai-api-key \
  einblick_api_file="$HOME/keys/einblick/abgleich_api"
```

See the [deployed YAML](../area/apps/lean/abgleich.yaml) for the mounted file
paths and [Abgleich configuration](https://github.com/alexfalkowski/abgleich/blob/master/docs/configuration.md)
for service credential requirements.

After an application release PR merges to `master`, maintainers with write
access can comment `/ab diagnose release` on the PR to inspect the `apps/prod`
rollout. Abgleich reads the Pulumi and CircleCI results from GitHub and
authenticates to Einblick for log excerpts. It validates the raw token at
startup and reads it again for each request. See the
[release diagnosis settings](https://github.com/alexfalkowski/abgleich/blob/v2.17.0/docs/configuration.md#-release-diagnosis-settings).

### Einblick

Before rollout, verify that edge access controls restrict both the log browser
and the HTTP query API to authorized users. The browser has no application
login. HTTP API queries also require a bearer token.

Apply the Cloudflare stack first. Verify the R2 bucket's expiration and lock
against [cf.hjson](../area/cf/cf.hjson), then create the credentials with
Object Read & Write access scoped to that bucket. See the
[R2 guide](providers.md#-cloudflare-r2) for how rules take effect.

See the [deployed YAML](../area/apps/lean/einblick.yaml) for the mounted file
paths and [Einblick operations](https://github.com/alexfalkowski/einblick/blob/master/docs/operations.md)
for backup and recovery.

#### HTTP query token

Generate Abgleich's credential with OpenSSL.

```bash
make -C area/apps generate-einblick-token name=abgleich keys_dir="$HOME/keys/einblick"
```

On a new installation, also generate the InfraOps credential.

```bash
make -C area/apps generate-einblick-token name=infraops keys_dir="$HOME/keys/einblick"
```

The target requires `keys_dir` and creates the directory if needed. It writes
two private files there, prints their paths and refuses to overwrite either file.

- Supply `abgleich_api` to [Abgleich](#abgleich) without a `Bearer ` prefix
  or trailing newline.
- Keep `infraops_api` with InfraOps. The diagnosis collector reads the
  complete token from `EINBLICK_API_TOKEN`.
- Supply `abgleich_hash` and `infraops_hash` to
  [Einblick](#install-einblick-credentials). It reads both SHA-256 hashes at
  startup. Keep the raw tokens out of Einblick's Secret.

For another client, choose a name starting with a letter or digit and use
only letters, digits, dots and hyphens. Generating files alone grants no
access. Register the name as the token ID with subject `service:<name>` in
[Einblick's configuration](../area/apps/lean/einblick.yaml) and add its hash
file to the [Secret helper](../area/apps/lean/einblick).

#### Deployment events

Einblick v2.96.0 registers `POST /events` when `hooks` is configured. The
production Ingress routes this path to Einblick. The receiver verifies each
request using the Standard Webhooks signing key.

For initial setup, generate the signing key locally with OpenSSL. The target
requires `keys_dir`, writes `webhook` there and prints its path. Each
successful run replaces the existing key.

```bash
make -C area/apps generate-einblick-hook keys_dir="$HOME/keys/einblick"
```

Set `INFRAOPS_WEBHOOK_SECRET` in CircleCI's existing `infraops` context to
the contents of the webhook file. Authorized preview jobs also receive
this key because they use the same context.

After the Pulumi update and deployment checks pass, the CircleCI `apps_update`
job runs `make -C area/apps events`. It uses the publisher in the Kubernetes
image and the signing key from the `infraops` context. The release helper
publishes `deployed` for new or reactivated workloads and `upgraded` when a
running workload's application image changes. It uses the Pulumi update's
completion time and sends the signed event to
`https://einblick.lean-thoughts.com/events`. The release script logs delivery
failures as warnings. To retry an attempted delivery, use the action,
service, artifact, timestamp, and event ID printed by the step.

For manual delivery, build the sender with `make build-events`. Supply the
same signing key in `INFRAOPS_WEBHOOK_SECRET` through the calling process's
environment. Pass the full `/events` URL with `-url`. The sender
treats redirects as failed deliveries. This example uses a local receiver.

```sh
./events -url http://127.0.0.1:11000/events \
  -action upgraded -id web-rollout-123 -time 2026-12-18T12:00:00Z \
  -service web -environment production -artifact 'pkg:docker/alexfalkowski/web@v2.40.0'
```

Replace the example ID and timestamp with the original event ID and occurrence
time of the confirmed rollout. Use the exact OpenTelemetry service name.
Supported actions are `deployed`, `upgraded`, and `rolledback`. Reuse the same
event fields when retrying a delivery. The sender keeps the webhook ID and
signs with the current delivery time. Use a UUID or another header-safe ID
without periods, since the sender also uses it as the Standard Webhooks header ID.

#### Install Einblick credentials

Install both hashes alongside the existing R2 and webhook credentials.
Use the current files' paths if they live elsewhere. Each hash must contain
exactly 64 hexadecimal characters with no trailing newline.

```bash
make -C area/apps einblick-secret \
  r2_access_key_id_file=/absolute/path/to/access \
  r2_secret_access_key_file=/absolute/path/to/secret \
  webhook_secret_file="$HOME/keys/einblick/webhook" \
  abgleich_hash_file="$HOME/keys/einblick/abgleich_hash" \
  infraops_hash_file="$HOME/keys/einblick/infraops_hash"
```

After the apps update, restart Einblick if the deployment kept the existing
pod so it loads the new registry and hashes. Einblick uses `recreate`, so
expect downtime.

```bash
(cd area/apps && ./release rollout-einblick)
kubectl -n lean rollout status deployment/einblick
```

### Rotate credentials

To rotate a query token, generate a pair with the same name in a fresh
`keys_dir`, install the new hash and restart Einblick. Switch the client
to the matching token. For Abgleich, rerun [`abgleich-secret`](#abgleich)
with the new `abgleich_api` file. Queries can fail until the mounted token
and the active hash match. Reuse all unchanged files in both commands.
If you rotate the webhook signing key, update `INFRAOPS_WEBHOOK_SECRET` in
`infraops` to match.

## 🧪 Deploy and check

Run the update through Make to record which apps the checks should cover.
Install `jq` for update selection, `curl` for verification, `vegeta` for load
checks, and `kube-score` and `kubescape` for live manifest linting. Kubescape
requires access to GitHub policies or a usable local policy cache. Run from
the repository root.

```bash
make area=apps pulumi-preview
make area=apps pulumi-update
make -C area/apps verify
make -C area/apps load
make -C area/apps lint
```

The checks use the ignored `area/apps/.release-selection.json` from the last
successful update at the current Git revision. Failed updates and missing,
invalid, or stale selections cause the checks to fail.

| Update result | Check behavior |
| ------------- | -------------- |
| No relevant resource changes | Skip checks |
| App config or resource changes | Check affected apps |
| Shared or unlabelled resources change | Expand to supported apps and namespace-wide manifest scans |
| App deleted | Exclude it from checks |
| App scaled to zero | Lint it and skip verification and load |
| Unknown app or namespace | Fail selection until helper support is added |

Verification uses bounded HTTP requests for apps with URL checks. Load checks
run for apps with scenarios and require every request to succeed. Load reports
are ignored files under `area/apps/lean/*.bin`. See the
[release libraries](../area/apps/lib/release/) for current coverage.

To check an existing deployment independently of the last update, use the
`*-all` targets.

```bash
make -C area/apps verify-all
make -C area/apps load-all
make -C area/apps lint-all
```

`lint-all` checks live manifests throughout the namespace. The
[kube-score wrapper](../area/apps/kube-score) leaves replica count and pod
placement to operators. The [Kubescape wrapper](../area/apps/kubescape) uses
the `allcontrols` framework and reports resource-level findings. The checked-in
[control settings](../area/apps/lib/kubescape/controls.json) and
[exceptions](../area/apps/lib/kubescape/exceptions.json) define registry and
digest rules and namespace exceptions for SELinux and image signing. Cluster
and operator controls excluded by the wrapper still require separate review.
When refreshing defaults with `kubescape download controls-inputs`,
preserve `imageRepositoryAllowList` and `imageDigestExemptRepositories` because
`--controls-config` replaces defaults. Image and host scans are outside
live manifest linting. Use `(cd area/apps && ./release images)` for changed
images, or `(cd area/apps && ./release images-all)` for all supported apps.

## 🔄 Restart applications

For a single app, use a command such as
`(cd area/apps && ./release rollout-web)`, then check
`kubectl -n lean rollout status deployment/web`. The
`make -C area/apps rollout` target limits restarts to the changed apps
when the Git diff contains only app version bumps. Otherwise it restarts
all supported apps.
It compares the current commit to its parent, falling back to
`origin/master` when the parent is unavailable. Override the comparison
with `APPS_RELEASE_BASE` and `APPS_RELEASE_HEAD`, or use `rollout-all` to
restart all supported apps explicitly. Post-update checks use the Pulumi
selection independently of the Git diff. Set `APPS_RELEASE_DRY_RUN=true`
to print actions. Selective checks still need a valid selection.
