# Accepted design for deployment

Part of the [accepted-design index](../accepted-design.md).

## Application release handoff

Each application's own CircleCI pipeline opens pull requests against `area/apps/apps.hjson` titled `release(<app>): upgraded to vX.Y.Z`. The app pipeline uses the shared `alexfalkowski/release` Docker image. Its Dockerfile pins `cmd/bump` via `install-go-tool`, so the pipeline uses the version packaged in that image.

When diagnosing a release, check the app's `.circleci/config.yml`, `../docker/release/Dockerfile`, and `../docker/release/deploy` alongside the InfraOps update workflow.

`area/apps/release` loads Bash libraries from `area/apps/lib/release/`. The helper checks the Git diff to decide which CI steps to skip and which apps to restart during manual rollouts. It uses the Pulumi update to select apps for checks and events, so configuration and infrastructure changes also get validated.

[Application deployment instructions](../../application-deployment.md)

## Application helper scripts

The release and Secret helpers keep multi-line JSON filters in `.jq` files under [area/apps/lib](../../../area/apps/lib/). The [manifest filter](../../../area/k8s/lib/manifests/merge.jq) lives with the Kubernetes tools. Bash runs them with `jq -f` so maintainers can read and check rules such as [app selection](../../../area/apps/lib/release/update-selection.jq) and [Secret construction](../../../area/apps/lib/secrets/manifest.jq) independently. Short lookups stay inline.

## Deployment event sender

`cmd/events` uses the official CDEvents SDK to construct and validate events, the standard-webhooks Go library to sign the request bytes, and Go's `net/http` to send them. This keeps the standalone command's dependencies focused on the wire contract.

The sender uses the configured `/events` URL directly and treats redirects as delivery failures. The apps update sends signed events over HTTPS through Einblick's production Ingress.

The signing key stays in the existing `infraops` CircleCI context. Only `apps_update` publishes events, but authorized preview jobs also receive the key because they share that context.

[Deployment events](../../application-deployment.md#deployment-events)

## CircleCI validation and updates

The setup workflow uses path filtering to enable Pulumi area jobs. It also selects when `build` runs `make build-bump`, `make build-format` and `make build-secrets`.

The `build` job runs `make lint`, `make scripts-lint`, `make api-lint`, and `make sec`. The `specs` job runs `make specs`, `make coverage`, and `make codecov-upload`. Both jobs can skip app version-only changes.

Area previews run on non-`master` branches. Updates run on `master` and are serialized per area. The apps update also runs `make -C area/apps verify`, `load`, and `lint` after applying the change. It then attempts to publish deployment events using the successful update's selection.

Non-`master` workflows run `sync` after `build`, `specs`, and applicable previews. The `master` workflow runs the `version` release job after `build` and `specs`. `wait-all` is the final aggregate gate for both paths.

[CircleCI setup](../../../.circleci/config.yml) · [CircleCI jobs and workflow](../../../.circleci/continue_config.yml)

## Kubernetes operations

[Lean application targets](../../../area/apps/lean.mk) own `create-lean` and `delete-lean`. They pass `namespace=lean` to the generic `create-namespace` and `delete-namespace` targets in the [Kubernetes Makefile](../../../area/k8s/Makefile). The [namespace script](../../../area/k8s/namespace) validates arguments and runs kubectl so the Make recipes stay easy to read.

The [release helper](../../../area/apps/release) selects the apps to restart or check. The apps area owns the [Kubescape policies](../../../area/apps/lib/kubescape/). [Kubernetes tools](../../../area/k8s/) handle cluster access, rollouts, live manifests and scanning. The apps workflow uses these tools for cluster access and linting. Changes to the Kubernetes Makefile and deployment scripts select the apps workflow.

## Manual Kubernetes add-ons

Operators run `make -C area/k8s setup` locally to sync all add-ons with Helmfile. The [Helmfile](../../../area/k8s/helmfile.yaml) keeps chart versions and repositories together while preserving independent Helm releases and namespaces. Commit the [lockfile](../../../area/k8s/helmfile.lock) with version changes. Only the [CircleCI values template](../../../area/k8s/circleci/values.yaml.gotmpl) requires `CIRCLECI_K8S_TOKEN`. CircleCI area workflows operate the Pulumi stacks.

[Add-ons Makefile](../../../area/k8s/Makefile) · [Cluster add-ons instructions](../../cluster-add-ons.md)
