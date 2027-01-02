![Gopher](assets/gopher.png)
[![DigitalOcean Referral Badge](https://web-platforms.sfo2.cdn.digitaloceanspaces.com/WWW/Badge%202.svg)](https://www.digitalocean.com/?refcode=b80d3d6467e1&utm_campaign=Referral_Invite&utm_medium=Referral_Program&utm_source=badge)

[![Lean Thoughts](https://badge.uptimerobot.com/psp/3ab5daf656ffb740d82c8df39c2328e0.svg?style=logo&theme=light)](https://stats.uptimerobot.com/GcWygK84MD?utm_source=status_badge&utm_medium=referral)
[![CircleCI](https://circleci.com/gh/alexfalkowski/infraops.svg?style=shield)](https://circleci.com/gh/alexfalkowski/infraops)
[![codecov](https://codecov.io/gh/alexfalkowski/infraops/graph/badge.svg?token=U3X5JGAA8I)](https://codecov.io/gh/alexfalkowski/infraops)
[![Go Reference](https://pkg.go.dev/badge/github.com/alexfalkowski/infraops/v2.svg)](https://pkg.go.dev/github.com/alexfalkowski/infraops/v2)
[![Stability: Active](https://masterminds.github.io/stability/active.svg)](https://masterminds.github.io/stability/active.html)

# 🧭 InfraOps

Infrastructure configuration and deployment for personal services, built with Go and Pulumi.
Operators manage Kubernetes applications, Cloudflare, DigitalOcean, and GitHub from this repository.
For application features, runtime settings, and usage, see each application's own README.

## 🗺️ Overview

| Area | Manages | Configuration |
| ---- | ------- | ------------- |
| `apps` | Kubernetes application resources | [apps.hjson](area/apps/apps.hjson) |
| `cf` | Cloudflare zones, DNS, and R2 buckets | [cf.hjson](area/cf/cf.hjson) |
| `do` | DigitalOcean VPC and Kubernetes cluster | [do.hjson](area/do/do.hjson) |
| `gh` | GitHub repositories, settings, and branch protection | [gh.hjson](area/gh/gh.hjson) |
| `k8s` | Cluster access, namespaces, deployment operations and manual add-ons | [Makefile](area/k8s/Makefile) |

The [protobuf schema](api/infraops/v2/service.proto) defines the Pulumi areas'
HJSON fields and deployment defaults.

## 🚚 Bootstrap

Install Go at the version declared in [go.mod](go.mod), Make, and Ruby for the
shared tooling. From the repository root, initialize the tooling and prepare the
Go dependencies.

```bash
git submodule sync
git submodule update --init
make dep
make help
```

If you have Pulumi ESC access, [pull the Lean secrets](docs/application-deployment.md#pull-secrets-into-this-checkout) into this checkout's Git-ignored `keys/` directory with the Pulumi CLI and `jq`.

Use a separate worktree for revisions that predate `keys/.gitignore`. Switching this checkout to one of those revisions leaves the plaintext files exposed to `git add -A`.

```bash
make pulumi-login
make -C area/apps secrets-pull
```

## 🚀 Preview a change

Install the Pulumi CLI and set up [access for the area](docs/providers.md#-pulumi-access).
Log in and preview from the repository root. This example previews Cloudflare.

```bash
make pulumi-login
make area=cf pulumi-preview
```

See the [Pulumi guide](docs/providers.md#-pulumi-workflow) for applying changes
and managing stack state.

## 📚 Documentation

- [Configuration](docs/configuration.md) covers HJSON, the schema, and maintainer tools.
- [Offline secrets](docs/configuration.md#-offline-secrets) covers credential generation, key pairs and password hashing.
- [Application deployment](docs/application-deployment.md) covers cluster preparation,
  Secrets, rollouts, and post-update checks.
- [Application storage](docs/application-storage.md) covers persistent volumes,
  migration, and disk cleanup.
- [Cluster add-ons](docs/cluster-add-ons.md) covers Helm setup, Contour, and ingress TLS.
- [Pulumi and providers](docs/providers.md) covers provider access, DigitalOcean
  upgrades, and GitHub repositories. See [Cloudflare R2](docs/providers.md#-cloudflare-r2)
  for object expiration and bucket locks.
