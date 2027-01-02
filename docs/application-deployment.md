# 📦 Application deployment

[← Back to README](../README.md)

## 🏗️ Prepare the cluster

Install `doctl`, `kubectl`, and the Pulumi CLI. For a new cluster, save the kubeconfig if needed and check the current context before you create the `lean` namespace. You only need to create it once.

```bash
make -C area/k8s save-config
kubectl config current-context
make -C area/apps create-lean
```

You can also use `make -C area/apps setup` to create `lean`. Once it exists, [install the cluster add-ons](cluster-add-ons.md). For public Ingresses, [set up ingress TLS](cluster-add-ons.md#-ingress-and-tls) before you deploy the apps.

Preview and apply Cloudflare DNS changes before deploying an app with a new public hostname. Contour's load balancer allows Cloudflare CIDRs, so use a proxied record for this ingress.

> [!CAUTION]
> Both `make -C area/apps delete-lean` and `make -C area/apps delete` delete the entire `lean` namespace, including its Secrets and persistent volume claims. See [application storage](application-storage.md#-change-or-migrate-a-claim) for the effects on retained disks.

## ⚙️ Deployment configuration

Edit [apps.hjson](../area/apps/apps.hjson) to configure an application's image version, replicas, resources, and rollout strategy. Pulumi reads `area/apps/<namespace>/<app>.yaml` into a ConfigMap and mounts it at `/etc/<app>/<app>.yaml`. A config-only change requires a rollout because existing pods use a `subPath` mount.

The files under [`area/apps/fiction/`](../area/apps/fiction) are examples. For YAML fields, service endpoints, and runtime behavior, see the application's own docs.

Set `replicas` explicitly. If you leave it out, InfraOps requests zero pods. The default `rolling` strategy allows one extra pod and one unavailable pod, so an app with a single replica can go offline during a rollout or disruption.

Set `strategy: recreate` to stop the old pods before starting their replacements. Allow for downtime during the rollout.

If only one pod can write to storage at a time, use one replica. Even with `recreate`, pods may overlap when Kubernetes replaces a pod outside a rollout. See the [Application schema](../api/infraops/v2/service.proto) and [application storage](application-storage.md).

NetworkPolicies restrict ingress to each application's configured ports and allow egress. See the [network policy decision](agents/accepted-design/applications.md#network-policy).

Application release pipelines update image versions in `apps.hjson`. The release helper currently supports the `lean` namespace. See the [release handoff](agents/accepted-design/deployment.md#application-release-handoff) for details about the shared release image.

When you add an app, include it in `APPS` in the [release entry point](../area/apps/release) and in `is_app` in [app-actions.sh](../area/apps/lib/release/app-actions.sh). Update the [release libraries](../area/apps/lib/release/) to handle verification and specify whether the app supports load checks. The [rollout script](../area/k8s/rollout) restarts the Deployment with the app’s name.

### Telemetry volume

[Einblick](../area/apps/lean/einblick.yaml) logs at `info`. Routine HTTP and gRPC request summaries follow the trace sampling decision. Requests without a valid trace follow the log level. Use metrics for request totals, including rate-limited requests.

Trace sampling preserves warnings, errors, and explicit backup and restore messages. Look for `DuckDB backup verified` or `DuckDB snapshot restored` in stdout or OTLP logs. Check the `einblick` R2 bucket under `snapshots/v2/` for the snapshot and its matching `.sha256` marker.

Web, Bezeichner and Standort sample about 50% of new root traces across each app. Abgleich and Einblick omit `telemetry.tracer.sampler`, so the OpenTelemetry SDK samples every new root trace by default. All five [Lean apps](../area/apps/lean/) follow incoming parent sampling decisions.

All five apps export metrics every minute. Request counters and duration histograms include requests between exports regardless of trace sampling.

Keep each service's `metrics_interval` in Einblick's `services` list in sync with that service's `telemetry.metrics.interval`. This sets the minimum bucket width for its Metrics charts.

Deploy or roll back the Einblick image and catalog together. Version 2.127.1 requires a positive interval for every service at startup, and 2.127.0 rejects the key.

Expect downtime when Einblick's single pod is replaced. If the apps update keeps the existing pod, [restart Einblick](#-restart-applications) with `(cd area/apps && ./release rollout-einblick)`.

After changing [sampling or export intervals](agents/accepted-design/applications.md#einblick-telemetry-volume), check storage growth over [Einblick's seven-day retention window](agents/accepted-design/applications.md#einblick-telemetry-retention).

### Einblick backup prefix

Before switching from `snapshots/v1` to `snapshots/v2`, copy the latest verified snapshot with its original filename and `sha256` metadata. Verify the copied bytes against the SHA-256 in the filename. R2 can change the ETag during a copy, so write the adjacent `.sha256` marker using the checksum, a newline and the destination's quoted ETag with no trailing newline. Set the marker's `sha256` metadata to the SHA-256 of that body.

Before restarting, check that both prefixes still have the same latest verified capture. [Einblick](https://github.com/alexfalkowski/einblick/blob/v2.132.0/docs/operations.md#-duckdb-snapshot-publication) takes a new backup if the capture is at least 24 hours old or no snapshot verifies. Copying preserves the original capture time. Leave the old objects to [expire](providers.md#-r2-object-expiration).

## 🔐 Create application Secrets

Pulumi ESC stores app credentials and Einblick's access policy under `alexfalkowski/lean`. Sync them from your workstation before the first deployment and whenever you change credentials or permissions. CircleCI doesn't run the sync.

Follow the [bootstrap instructions](../README.md#-bootstrap) and install `jq` and a Pulumi CLI that supports `pulumi env set --file` and `--string`. To download existing credentials, [pull them into this checkout](#pull-secrets-into-this-checkout). For generation or Kubernetes sync, build the [offline secrets CLI](configuration.md#-offline-secrets) and log in to Pulumi from the repository root.

```bash
make build-secrets
make pulumi-login
```

> [!CAUTION]
> Check who can read the credentials before you upload them. If CircleCI uses your [personal Pulumi token](https://www.pulumi.com/docs/administration/concepts/access-tokens/), jobs with that token can read the same secrets you can. Keep credentials out of Git, command arguments, logs and terminal output.

### Pull secrets into this checkout

> [!CAUTION]
> Use a separate worktree for revisions that predate [keys/.gitignore](../keys/.gitignore). Switching a populated checkout to one of those revisions removes the ignore rules and leaves plaintext files on disk where `git add -A` can stage them.

After cloning, log in with an account that can open the Lean environments. From the repository root, use the Pulumi CLI and `jq` to download all accessible environments in `alexfalkowski/lean`, including external clients. To download just one, use the second form instead.

```bash
make pulumi-login
make -C area/apps secrets-pull
# For Einblick alone
make -C area/apps secrets-pull app=einblick
```

The command writes each value in the ESC `secrets` object to `keys/<app>/<key>` exactly as stored. For example, Einblick's account registry is `keys/einblick/users.htpasswd`. The pull leaves ESC and Kubernetes unchanged. The files are plaintext with mode `0600` in private directories. Never force-add them or share the directory.

The pull rejects filenames ending in `.go` because `make specs` can run Go tests even in Git-ignored directories. If you used an earlier version of the pull command, move any downloaded Go files outside the checkout before running tests. Pulling again leaves obsolete files in place.

Pull before editing a registry or policy. If a local file differs, the pull stops before replacing any files. Back up local edits first, then run `make -C area/apps secrets-pull app=einblick overwrite=true` to refresh that environment from ESC. Remove obsolete copies when you no longer need them.

The pull checks all selected environments first, then replaces files one at a time. If replacement fails, some files may already have changed. Fix the cause and repeat the same pull successfully before editing or publishing any of the files.

If you used a separate key directory before, keep it until you have verified the download and reconciled any local changes. The generators now use this checkout's `keys/einblick` directory. ESC cannot restore plaintext passwords from their hashes.

### Set up Pulumi ESC

Skip environments that already exist. Create a separate environment for each external client. The examples use `reports` as a fictional client and `alice` as a fictional user. Replace them with the names from your private files.

```bash
make -C area/apps secrets-init app=abgleich
make -C area/apps secrets-init app=einblick
make -C area/apps secrets-init app=reports
```

For an upgrade from Einblick v2.148.0, [migrate the registries](#migrate-einblick-credentials) before syncing. For other running apps, import the credentials they use today. Skip generation for credentials you already have and keep your original files outside the repository until you've verified the import.

For a fresh install, create private directories with `mkdir -p -m 700 keys/abgleich keys/einblick` and use `secrets-set` to import the middle column, including locally generated files. The webhook generator writes directly to ESC.

| Environment | Imported keys | Generated keys |
| --- | --- | --- |
| `abgleich` | `github-app-private-key.pem`, `github-webhook-secret`, `openai-api-key`, `einblick-api` | |
| `einblick` | `r2-access-key-id`, `r2-secret-access-key`, `users.htpasswd`, `http-tokens.csv`, `access_policy.csv` | `webhook` |
| External client | `einblick-api` | |

### Add or update a key

For a new key, first add its file path to the app's YAML. For example, Abgleich reads `openai-api-key` from `file:/etc/secrets/abgleich/openai-api-key`. If you're replacing a value, leave the YAML as it is.

Run `secrets-set` from the repository root to add or replace a key in ESC. Use `$PWD` because Make changes to `area/apps` before reading the file. It preserves the file contents, including any trailing newline.

```bash
make -C area/apps secrets-set app=abgleich key=openai-api-key file="$PWD/keys/abgleich/openai-api-key"
make -C area/apps secrets-set app=abgleich key=github-app-private-key.pem file="$PWD/keys/abgleich/github-app-private-key.pem"
```

When you're ready, [sync the app to Kubernetes](#sync-to-kubernetes).

### Sync to Kubernetes

Before switching from an inline policy, [import the existing grants](#http-query-access). For a new deployment, [prepare the registries](#local-session-credentials) and policy first.

Check that `kubectl` points to the right cluster and that ESC has the intended values. Sync overwrites conflicting changes to the selected keys, including manual edits in Kubernetes. Choose one of the two sync commands.

```bash
kubectl config current-context
make -C area/apps secrets-sync
# For a change to Abgleich alone
make -C area/apps secrets-sync app=abgleich
```

The [sync helper](../area/apps/lib/secrets/sync.sh) reads the unquoted `file:/etc/secrets/<app>/<key>` paths in `lean/<app>.yaml`. The keys in Pulumi ESC must match those paths exactly.

For a new app, use the same app name in the ESC environment, the file paths and the `secrets` list in `apps.hjson`. The script skips shared Secrets and credentials used only through environment variables.

A full sync checks that Abgleich's token matches the hash in Einblick. A single-app sync reads only that app's environment.

The script checks all selected apps before updating their Kubernetes Secrets one at a time. If an update fails, fix the problem and run the command again. Restart any app that reads its credentials only at startup.

### Abgleich

See the [deployed YAML](../area/apps/lean/abgleich.yaml) for the mounted file paths and [Abgleich configuration](https://github.com/alexfalkowski/abgleich/blob/master/docs/configuration.md) for service credential requirements.

After an application release PR merges to `master`, maintainers with write access can comment `/ab diagnose release` on the PR to inspect the `apps/prod` rollout.

Abgleich reads the Pulumi and CircleCI results from GitHub and authenticates to Einblick for log excerpts. It validates the raw token at startup and reads it again for each request. See the [release diagnosis settings](https://github.com/alexfalkowski/abgleich/blob/v2.17.0/docs/configuration.md#-release-diagnosis-settings).

### Einblick

Before rollout, verify HTTPS and edge access controls for the browser and HTTP query API. Einblick reads the policy and both registries from `einblick-secret` at startup. Sync all three before deploying the [configuration](../area/apps/lean/einblick.yaml). CircleCI does not provision these files.

Apply the Cloudflare stack first. Verify the R2 bucket's expiration and lock against [cf.hjson](../area/cf/cf.hjson), then create the credentials with Object Read & Write access scoped to that bucket. See the [R2 guide](providers.md#-cloudflare-r2) for how rules take effect.

After rollout, open [Einblick](https://einblick.lean-thoughts.com/) in a private window with JavaScript enabled. Sign in to reach Logs, check Metrics, Traces and Events, then sign out. Sessions expire after 30 minutes of inactivity or 8 hours total. Automatic refresh counts as activity. Restarting Einblick clears all sessions.

See the [deployed YAML](../area/apps/lean/einblick.yaml) for the mounted file paths and [Einblick operations](https://github.com/alexfalkowski/einblick/blob/master/docs/operations.md) for backup and recovery.

#### Migrate Einblick credentials

For upgrades from v2.148.0, keep the current ESC revision for rollback. Preserve the existing credentials. Use the [offline secrets CLI](configuration.md#-offline-secrets) to consolidate the individual bcrypt hashes in `keys/einblick/users.htpasswd` and client SHA-256 digests in `keys/einblick/http-tokens.csv`. Verify each entry against its original hash.

After [logging in to Pulumi](#-create-application-secrets), import the two complete files.

```bash
make -C area/apps secrets-set app=einblick key=users.htpasswd file="$PWD/keys/einblick/users.htpasswd"
make -C area/apps secrets-set app=einblick key=http-tokens.csv file="$PWD/keys/einblick/http-tokens.csv"
```

Remove the individual hash keys from the Einblick ESC environment. Keep the R2 keys and `webhook`. [Import the policy](#http-query-access), then run a [full sync](#sync-to-kubernetes) to check the mounted bearer against the CSV.

Deploy the new image and configuration together immediately after sync. The old pod cannot restart with the new files. Verify browser sign-in and query access. To roll back, restore the previous ESC revision and sync from a [separate worktree](#pull-secrets-into-this-checkout) at v2.148.0 before restoring its image and configuration.

#### Local session credentials

For a new installation, build the [offline secrets CLI](configuration.md#-offline-secrets) with `make build-secrets`. To add another account, [pull the current registry](#pull-secrets-into-this-checkout) into `keys/einblick/users.htpasswd` first. Importing the file replaces the complete account list.

```bash
make -C area/apps generate-einblick-user name=alice
```

The command runs offline. It creates a private `alice_passwd` under `keys/einblick`, adds a `name:bcrypt-hash` line to `users.htpasswd` and prints both paths. Store the password in a password manager and remove the plaintext file after transfer. Upload only `users.htpasswd`.

For browser access, add `g, user:alice, role:viewer` to the [private policy](#http-query-access). A signed-in user without the required permission receives HTTP 403.

```bash
make -C area/apps secrets-set app=einblick key=users.htpasswd file="$PWD/keys/einblick/users.htpasswd"
```

On a fresh install, import the R2 keys and prepare the [HTTP query tokens](#http-query-token) and [webhook key](#deployment-events). [Import the policy and sync Einblick](#http-query-access) after every account change that affects access.

Einblick reads hashes and grants at startup. Without `transport.http.session.store`, investigations return HTTP 401 and Einblick has no sign-in page.

#### HTTP query token

Generate each client's credentials offline, one client at a time. Create a registry entry for the app that mounts `einblick-api` even if you have no external clients. Use its app name as the client ID. For later changes, start with the current `keys/einblick/http-tokens.csv`. The generator updates this file and writes each bearer to a private `<name>_api` file. Existing bearer files are protected against replacement.

```bash
make -C area/apps generate-einblick-token name=reports
make -C area/apps secrets-set app=reports key=einblick-api file="$PWD/keys/einblick/reports_api"
make -C area/apps secrets-set app=einblick key=http-tokens.csv file="$PWD/keys/einblick/http-tokens.csv"
```

Each client's ESC environment stores its bearer in `secrets.einblick-api` without a trailing newline. Einblick's `http-tokens.csv` has the header `id,subject,hash,expires_at`. The generator adds the client ID, `service:<id>`, the SHA-256 digest of the full bearer and an empty expiry. Rotation preserves existing UTC expiries and all other clients.

For an external diagnosis collector, set `EINBLICK_API_TOKEN` to the full bearer. For a mounted client, sync its Secret after Einblick has loaded the matching registry and grants.

#### HTTP query access

**Before deploying the file reference**, copy the complete contents of the previous `transport.access.policy` block into `keys/einblick/access_policy.csv`. Strip the YAML indentation and omit the `policy: |` line. Keep the file private and preserve all existing grants. No password or token rotation is needed.

For a fresh installation, define the viewer permissions and add one membership per browser user. Grant each client only the permissions it needs. This example allows one client to read logs. Each [read permission](https://github.com/alexfalkowski/einblick/blob/v2.149.0/docs/configuration.md#-query-api-authentication) applies to HTTP and authenticated gRPC queries for that signal.

```csv
p, role:viewer, site:logs
p, role:viewer, site:metrics
p, role:viewer, site:traces
p, role:viewer, site:events
p, role:viewer, site:sign-out
g, user:alice, role:viewer
p, service:reports, logs:read
```

Use unquoted, three-field rows. Sync requires at least one browser user and checks users and clients named in the policy against their registries. It rejects missing entries, duplicate IDs, malformed hashes, mismatched subjects and invalid expiry formats before writing to Kubernetes.

For later changes, start with the current `keys/einblick/access_policy.csv`. Import the complete file and [check the cluster context](#sync-to-kubernetes) before syncing. Use the checkout with the file reference. Older checkouts reject the extra ESC key.

```bash
make -C area/apps secrets-set app=einblick key=access_policy.csv file="$PWD/keys/einblick/access_policy.csv"
make -C area/apps secrets-sync app=einblick
```

On migration, deploy the updated ConfigMap after the sync. For a policy-only change, [restart Einblick](#-restart-applications) with `(cd area/apps && ./release rollout-einblick)`. Verify browser sign-in and check that a logs-only client can call `ListLogs` and receives HTTP 403 for `ListTraces`. If necessary, reimport the last working policy, sync and restart.

#### Deployment events

The production Ingress routes `POST /events` to Einblick. The receiver verifies each request using the Standard Webhooks signing key in `transport.hooks`.

For initial setup, generate the signing key in Einblick's ESC environment.

```bash
make -C area/apps generate-einblick-hook
```

In CircleCI's `infraops` context, set `INFRAOPS_WEBHOOK_SECRET` to the value of Einblick's `secrets.webhook`. Preview jobs that use this context also receive the key.

After the Pulumi update and deployment checks pass, the CircleCI `apps_update` job runs `make -C area/apps events`. It uses the publisher in the Kubernetes image and the signing key from the `infraops` context.

The release helper publishes `deployed` for new or reactivated workloads and `upgraded` when a running workload's application image changes. It uses the Pulumi update's completion time and sends the signed event to `https://einblick.lean-thoughts.com/events`.

If delivery fails, the release script logs a warning. To retry, use the action, service, artifact, timestamp, and event ID from the job output.

For manual delivery, build the sender with `make build-events`. After [pulling the latest key](#pull-secrets-into-this-checkout), supply it in `INFRAOPS_WEBHOOK_SECRET` through the calling process's environment. Pass the full `/events` URL with `-url`. The sender treats redirects as failed deliveries. This example uses a local receiver.

```sh
INFRAOPS_WEBHOOK_SECRET="$(cat keys/einblick/webhook)" ./events -url http://127.0.0.1:11000/events \
  -action upgraded -id web-rollout-123 -time 2026-12-18T12:00:00Z \
  -service web -environment production -artifact 'pkg:docker/alexfalkowski/web@v2.40.0'
```

Replace the example ID and timestamp with the original event ID and occurrence time of the confirmed rollout. Use the exact OpenTelemetry service name. Supported actions are `deployed`, `upgraded`, and `rolledback`.

When you retry a delivery, reuse the original event fields. The sender keeps the webhook ID and signs with the current delivery time. Use a UUID or another header-safe ID without periods, since the sender also uses it as the Standard Webhooks header ID.

### Rotate credentials

To replace a session password, verify that `keys/einblick/users.htpasswd` matches ESC. Store the previous password securely and remove its local plaintext file. Run `make -C area/apps generate-einblick-user name=alice rotate=true` with the account name, store the new password and [import the updated file](#local-session-credentials). Sync and [restart Einblick](#-restart-applications).

Before rotating a token, verify that `keys/einblick/http-tokens.csv` matches ESC. A pull saves the bearer in `keys/<name>/einblick-api` and local generation writes it to `keys/einblick/<name>_api`. Move each existing copy to a private backup and keep the backups until you have verified the replacement.

Replace `reports` with the client ID. Generate and import the new pair, sync Einblick and restart it so it loads the new hash. Expect downtime while Einblick restarts. Queries can fail until the client picks up the new token.

```bash
make -C area/apps generate-einblick-token name=reports rotate=true
make -C area/apps secrets-set app=reports key=einblick-api file="$PWD/keys/einblick/reports_api"
make -C area/apps secrets-set app=einblick key=http-tokens.csv file="$PWD/keys/einblick/http-tokens.csv"
make -C area/apps secrets-sync app=einblick
(cd area/apps && ./release rollout-einblick)
kubectl -n lean rollout status deployment/einblick
```

If either import fails, stop before syncing. Repeat the failed import from the same files so the bearer and registry match.

After both imports succeed, run `make -C area/apps secrets-pull app=reports` with the client ID to refresh the downloaded bearer.

For a client that mounts the token, run `make -C area/apps secrets-sync app=reports` with the client's app name. For an external diagnosis collector, update `EINBLICK_API_TOKEN`.

To rotate the webhook key, run `make -C area/apps generate-einblick-hook rotate=true`, then sync and restart Einblick. Update `INFRAOPS_WEBHOOK_SECRET` in CircleCI to match. Avoid publishing events until both sides use the new key.

## 🧪 Deploy and check

Run the update through Make to record which apps the checks should cover. Install `jq` for update selection, `curl` for verification, `vegeta` for load checks, and `kube-score` and `kubescape` for live manifest linting. Kubescape requires access to GitHub policies or a usable local policy cache. Run from the repository root.

```bash
make area=apps pulumi-preview
make area=apps pulumi-update
make -C area/apps verify
make -C area/apps load
make -C area/apps lint
```

The checks use the ignored `area/apps/.release-selection.json` from the last successful update at the current Git revision. Failed updates and missing, invalid, or stale selections cause the checks to fail.

| Update result | Check behavior |
| ------------- | -------------- |
| No relevant resource changes | Skip checks |
| App config or resource changes | Check affected apps |
| Shared or unlabelled resources change | Expand to supported apps and namespace-wide manifest scans |
| App deleted | Exclude it from checks |
| App scaled to zero | Lint it and skip verification and load |
| Unknown app or namespace | Fail selection until helper support is added |

Verification uses bounded HTTP requests for apps with URL checks. Load checks run for apps with scenarios and require every request to succeed. Load reports are ignored files under `area/apps/lean/*.bin`. See the [release libraries](../area/apps/lib/release/) for current coverage.

To check an existing deployment independently of the last update, use the `*-all` targets.

```bash
make -C area/apps verify-all
make -C area/apps load-all
make -C area/apps lint-all
```

`lint-all` checks live manifests throughout the namespace. The [kube-score wrapper](../area/k8s/kube-score) leaves replica count and pod placement to operators. The [Kubescape wrapper](../area/k8s/kubescape) uses the `allcontrols` framework and reports resource-level findings.

The checked-in [control settings](../area/apps/lib/kubescape/controls.json) and [exceptions](../area/apps/lib/kubescape/exceptions.json) define registry and digest rules and namespace exceptions for SELinux and image signing. Cluster and operator controls excluded by the wrapper still require separate review.

When you refresh the defaults with `kubescape download controls-inputs`, preserve `imageRepositoryAllowList` and `imageDigestExemptRepositories` because `--controls-config` replaces defaults.

Live [manifest checks](../area/k8s/manifests) skip images and hosts. The [image scanner](../area/k8s/images) checks each distinct image from the selected Deployment, including init containers. Use `(cd area/apps && ./release images)` for changed images, or `(cd area/apps && ./release images-all)` for all supported apps.

## 🔄 Restart applications

To restart a single app, run a command such as `(cd area/apps && ./release rollout-web)`. Check its progress with `kubectl -n lean rollout status deployment/web`.

If the Git diff contains only app version bumps, `make -C area/apps rollout` restarts just those apps. Otherwise it restarts all supported apps. Use `rollout-all` to restart every supported app regardless of the diff.

By default, the helper compares the current commit with its parent. If the parent is unavailable, it uses `origin/master`. Set `APPS_RELEASE_BASE` and `APPS_RELEASE_HEAD` to compare different revisions.

Post-update checks use the apps selected by the Pulumi update, independently of the Git diff. Set `APPS_RELEASE_DRY_RUN=true` to print the actions. Selective checks still need a valid selection.
