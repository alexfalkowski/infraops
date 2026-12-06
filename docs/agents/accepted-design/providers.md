# Accepted design for providers

Part of the [accepted-design index](../accepted-design.md).

## DigitalOcean control plane

New Kubernetes clusters use the standard control plane to avoid the HA charge.
The Pulumi program sets `ha` to `false` explicitly because DigitalOcean enables
HA by default for new clusters on Kubernetes 1.36.0 and later. Switching an
existing HA cluster to the standard control plane requires creating a
replacement cluster and migrating workloads.

[Cluster configuration](../../../internal/do/do.go) ·
[DigitalOcean cluster creation](https://docs.digitalocean.com/products/kubernetes/how-to/create-clusters/)

## Cloudflare account

Cloudflare resources require `CLOUDFLARE_ACCOUNT_ID`. The Cloudflare package
reads it at package scope so account-scoped resource constructors can share the
same input.

[Cloudflare account input](../../../internal/cf/cf.go)

## Einblick backup retention

The Einblick R2 bucket expires completed backups 72 hours after upload and
protects them against deletion and overwrites during that window. This keeps
roughly three daily recovery points and leaves more room in R2's monthly free
storage allowance. The bucket's `expiration` also controls when R2 aborts
incomplete multipart uploads, measured from initiation.

[Einblick bucket configuration](../../../area/cf/cf.hjson) ·
[R2 retention and locks](../../providers.md#-r2-bucket-locks)

## GitHub branch protection

The solo-maintainer workflow requires zero approving pull request reviews on
`master`. Required status checks are the primary merge gate.

[GitHub branch protection](../../../internal/gh/protection.go)

## GitHub repository creation

GitHub Pages and collaborators can be enabled in the initial repository
configuration. Vulnerability alerts, Pages, and collaborators consume repository
outputs so Pulumi waits for repository creation within the same update.

The live workflow was verified by creating an auto-initialized repository with
Pages and a collaborator invitation, then removing its configuration and
applying the update that deleted the repository.

[Repository settings](../../../internal/gh/repository.go) ·
[Collaborators](../../../internal/gh/collaborator.go)
