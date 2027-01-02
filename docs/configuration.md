# 🧾 Configuration

[← Back to README](../README.md)

## 🗂️ Area files

Each Pulumi area has a `main.go`, a `Pulumi.yaml`, and an HJSON configuration file under `area/<name>/`. The program reads the HJSON into the protobuf configuration and converts it to Go models for Pulumi. The [schema](../api/infraops/v2/service.proto) defines the fields and deployment defaults.

| Area | Configuration |
| ---- | ------------- |
| Applications | [apps.hjson](../area/apps/apps.hjson) |
| Cloudflare | [cf.hjson](../area/cf/cf.hjson) |
| DigitalOcean | [do.hjson](../area/do/do.hjson) |
| GitHub | [gh.hjson](../area/gh/gh.hjson) |

The top-level `version` identifies the configuration schema. The HJSON reader rejects duplicate keys within an object and omits configuration values from duplicate-key diagnostics. For an application, this includes duplicate `storage` keys that differ only in capitalization. Pulumi and the providers validate additional resource constraints during preview or update.

## Application startup

Set `startup_timeout` in the app's `apps.hjson` entry to give each pod time to start accepting TCP connections on port 8080. Use a positive Go duration of up to eight minutes. This leaves two minutes for scheduling and readiness within the default ten-minute rollout window.

Kubernetes probes every 10 seconds. InfraOps rounds partial intervals up, so `startup_timeout: "65s"` allows seven consecutive failures. If you omit the field or set it to `""`, the default is five failures, or about 50 seconds.

The updated `cmd/bump` ships after the InfraOps release that adds `startup_timeout`. Older helpers rewrite all of `apps.hjson` and drop this field even when bumping another app. Before resuming automated bumps, publish a release image with the updated helper and switch every app pipeline to it.

## 🧰 Maintainer tools

Both helpers rewrite HJSON in place. Build and run them from the repository root.

| Task | Build | Example |
| ---- | ----- | ------- |
| Normalize an area's configuration | `make build-format` | `./format -k cf` |
| Update an application version | `make build-bump` | `./bump -n "$app_name" -v 1.2.3` |

Both commands accept `-p <path>` to override the default configuration file. The formatter supports `apps`, `cf`, `do`, and `gh`, defaults to `area/<kind>/<kind>.hjson`, and rejects mismatched area fields before writing.

For the version helper example, set `app_name` to an application's `name` in the configuration. The helper defaults to `area/apps/apps.hjson` and expects a semantic version from automation. Use `-h` for the full flags.

## 🔐 Offline secrets

Before going offline, [bootstrap the repository](../README.md#-bootstrap) and run `make build-secrets` from the repository root. Setup and the build may need network access to fetch the tooling and Go dependencies. The compiled `./secrets` binary runs offline.

Use the Git-ignored `keys/` directory in this checkout. Keep these plaintext files private. If either file exists, choose new filenames before running the example.

```bash
./secrets -h
mkdir -p -m 700 keys/example
./secrets generate password -out keys/example/alice-password
./secrets hash bcrypt < keys/example/alice-password |
  ./secrets update htpasswd -id alice -out keys/example/users.htpasswd
```

Store the password in a password manager and remove the temporary plaintext file after transfer. Give the service only `users.htpasswd`. Restart instances that load credentials at startup. To provision an existing password, supply its exact bytes through a pipe or protected file. A trailing newline becomes part of the password.

The area Make targets for [Einblick credentials](application-deployment.md#einblick) and [ingress TLS](cluster-add-ons.md#-ingress-and-tls) use the existing `./secrets` binary. Run `make build-secrets` again after changes to the CLI or its dependencies.

| Command after `./secrets` | Result |
| --- | --- |
| `generate random` | 32 random bytes encoded as unpadded Base64URL. Select `-encoding base64url`, `base64`, `hex` or `alphanumeric`. |
| `generate password` | 32 alphanumeric characters. Both random and password accept `-length` from 1 to 65536, counting input bytes or alphanumeric characters. |
| `generate opaque -service einblick -id reports` | JSON with the client's `bearer` and the server's `hash`, the lowercase SHA-256 hex digest of the full bearer. Store them separately. |
| `generate webhook` | 32 random bytes in padded standard Base64 for Standard Webhooks. |
| `generate aes`, `generate hmac` | 32 or 64 alphanumeric characters respectively. Store them verbatim. |
| `generate ed25519 -out keys/example` | PKIX public and PKCS#8 private PEM files named `ed25519_public` and `ed25519_private`. |
| `generate rsa -out keys/example` | 4096-bit PKCS#1 PEM files named `rsa_public` and `rsa_private`. |
| `generate tls -dns example.org -out keys/example` | A self-signed server certificate and RSA key in `tls.crt` and `tls.key`. |
| `hash bcrypt` | A cost-10 bcrypt hash of 1 to 72 input bytes. |
| `hash sha256`, `hash sha512` | Lowercase hexadecimal digest of the exact input bytes. |
| `update htpasswd -id alice` | A complete htpasswd file with a bcrypt hash of cost 10 or higher for each account. |
| `update opaque-csv -id reports` | CSV with header `id,subject,hash,expires_at`. New clients use `service:<id>`, a SHA-256 hex digest and no expiry. |
| `check htpasswd -id alice`, `check opaque-csv -id reports` | Validate every row and return the selected hash. A missing ID or duplicate entry fails the check. |

Both update commands read the exact hash from stdin without a trailing newline. Pass `-registry FILE` to retain existing entries and write the result to a new path. Omit `-registry` only for a new list. Use `-rotate` to replace an existing entry. Updates retain other entries and preserve any RFC 3339 UTC expiry ending in `Z`. Both check commands read the registry directly from stdin. Keep hashes out of command arguments and terminal output.

Use `-out` for a new file or pipe the result directly to a trusted consumer. Single values have no trailing newline. Service names and client IDs must start with a letter or digit and contain only ASCII letters, digits, dots or hyphens. Key pairs require an existing directory. The CLI creates files with mode `0600` and refuses to overwrite them. Shell redirection with `>` bypasses those file protections. The CLI rejects terminal input and output, reports errors on stderr and exits nonzero on failure.

## 🧬 Schema changes

After editing [service.proto](../api/infraops/v2/service.proto), run `make api-generate` and include the generated `service.pb.go` in the same change. Run `make dep` before local validation.

Use `make help` for the command catalog and the [CircleCI configuration](../.circleci/continue_config.yml) for the checks run in CI. The golangci-lint wrapper skips its check when the tool is absent from `PATH`.

CI runs `make api-lint`. The optional `make api-breaking` compares against GitHub `master` and requires network access. See the [accepted schema decision](agents/accepted-design/configuration.md#protobuf-validation) for the current CI baseline.

Adding `startup_timeout` renumbers `secrets`, `env_vars`, and `storage`. Rebuild binary protobuf producers and consumers together when upgrading across the field renumbering or the earlier move to named storage. See [application storage](application-storage.md) for migrating HJSON configurations that still use the old storage layout.
