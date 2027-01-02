# ⚓ Cluster add-ons

[← Back to README](../README.md)

## 🏗️ Install add-ons

Once the cluster is ready, install Contour with Envoy, the CircleCI release agent, and metrics-server from your workstation. You'll need [Helmfile](https://helmfile.readthedocs.io/), Helm and kubectl.

Export `CIRCLECI_K8S_TOKEN` for the release agent. If you need to save the kubeconfig first, use `doctl` through the Make target below.

```bash
make -C area/k8s save-config
kubectl config current-context
```

The CircleCI chart creates a Role and RoleBinding in `lean`. If the namespace is missing, create it with `make -C area/apps create-lean` before installing the add-ons.

Run `setup` to install or upgrade all three releases in the current context. It runs `helmfile sync` and waits up to five minutes per release. Existing releases keep their names and namespaces.

```bash
make -C area/k8s setup
make -C area/k8s pods
```

Helmfile can sync the releases concurrently, so some may succeed even if `setup` fails. Check each release's result in the Helmfile output. Fix the cause of the failure, then retry only the affected releases as shown below.

> [!CAUTION]
> `make -C area/k8s delete` deletes the `contour`, `circleci`, and `metrics-server` namespaces. The separate `make -C area/apps delete-lean` command deletes the application namespace, including its Secrets and persistent volume claims. See [application storage](application-storage.md#-change-or-migrate-a-claim) before removing it.

## 📦 Update add-ons

From the repository root, compare the pinned chart versions with the latest stable releases. This check requires `jq`.

```bash
make -C area/k8s outdated
```

Check the [Contour compatibility matrix](https://projectcontour.io/resources/compatibility-matrix/) before upgrading Contour. The chart installs Contour's CRDs. Applications use Kubernetes Ingress with class `contour`.

Edit the versions you want to upgrade in [helmfile.yaml](../area/k8s/helmfile.yaml), then refresh the [lockfile](../area/k8s/helmfile.lock). Commit both files together. Neither command needs a CircleCI token or changes the cluster.

```bash
make -C area/k8s dep
```

Set resource budgets for Contour, Envoy and the shutdown manager in the [Contour values](../area/k8s/contour/values.yaml) and for the release agent in the [CircleCI values](../area/k8s/circleci/values.yaml.gotmpl).

To preview Contour locally without changing the cluster or supplying a CircleCI token, select its release by name.

```bash
helmfile -f area/k8s/helmfile.yaml -l name=contour-release template
```

Use `sync` to apply changes only to Contour in the current cluster context.

```bash
helmfile -f area/k8s/helmfile.yaml -l name=contour-release sync
```

For another add-on, replace `contour-release` with `metrics-server-release` or `circleci-release`. Only `circleci-release` requires `CIRCLECI_K8S_TOKEN`. Use `make -C area/k8s setup` to sync all three releases.

## 🔒 Ingress and TLS

Cloudflare uses `full` SSL mode and connects to Envoy over HTTPS. Envoy forwards HTTP to app port `8080`. Contour trusts one forwarded-header hop for Cloudflare behind the TCP load balancer. Review the hop count if you add another HTTP proxy.

Each namespace with public app Ingresses needs an `ingress-tls` TLS Secret that covers its configured hosts. After [bootstrap](../README.md#-bootstrap), build the [offline secrets CLI](configuration.md#-offline-secrets) from the repository root before generating a self-signed certificate for `*.lean-thoughts.com`. Each successful generation replaces `tls.crt` and `tls.key` in `keys_dir`.

```bash
make build-secrets
make -C area/k8s generate-ingress-cert keys_dir="$PWD/keys/ingress"
make -C area/k8s create-ingress-cert keys_dir="$PWD/keys/ingress"
```

The install target uses the current kubeconfig context and the existing `lean` namespace. It validates the local certificate and key, deletes `ingress-tls` if present, and creates it from the supplied files.

HTTPS traffic may fail while the Secret is absent. Cloudflare `full (strict)` needs a trusted origin certificate, such as Cloudflare Origin CA.

## 📦 Move an existing Contour installation

Schedule a maintenance window to move Contour from `projectcontour` to `contour`. Traffic will be unavailable until the replacement load balancer is ready and Cloudflare points to its address.

Export any custom Contour resources before you uninstall the old Helm release. Uninstalling it removes the old load balancer and the Contour CRDs managed by the chart. The new release can then recreate the cluster-scoped resources under its own name.

```bash
helm uninstall contour-release --namespace projectcontour --wait --timeout 5m
kubectl delete namespace projectcontour
helmfile -f area/k8s/helmfile.yaml -l name=contour-release sync
make -C area/k8s contour-address
```

Wait for `EXTERNAL-IP`, then set `balancer_zones[0].ipv4` in [cf.hjson](../area/cf/cf.hjson) to that address. Reuse class `contour` and the existing `lean/ingress-tls` Secret. Apply DNS and verify the public routes.

```bash
make area=cf pulumi-preview
make area=cf pulumi-update
make -C area/apps verify-all
```

For any public route skipped by `verify-all`, use the readiness check in that application's own docs.
