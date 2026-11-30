# 🧾 Configuration

[← Back to README](../README.md)

## 🗂️ Area files

Each Pulumi area has a `main.go`, a `Pulumi.yaml`, and an HJSON configuration
file under `area/<name>/`. The program reads the HJSON into the protobuf
configuration and converts it to Go models for Pulumi. The [schema](../api/infraops/v2/service.proto)
defines the fields and deployment defaults.

| Area | Configuration |
| ---- | ------------- |
| Applications | [apps.hjson](../area/apps/apps.hjson) |
| Cloudflare | [cf.hjson](../area/cf/cf.hjson) |
| DigitalOcean | [do.hjson](../area/do/do.hjson) |
| GitHub | [gh.hjson](../area/gh/gh.hjson) |

The top-level `version` identifies the configuration schema. The HJSON reader
rejects duplicate keys within an object and omits configuration values from
duplicate-key diagnostics. For an application, this includes duplicate
`storage` keys that differ only in capitalization. Pulumi and the providers
validate additional resource constraints during preview or update.

## 🧰 Maintainer tools

Both helpers rewrite HJSON in place. Build and run them from the repository root.

| Task | Build | Example |
| ---- | ----- | ------- |
| Normalize an area's configuration | `make build-format` | `./format -k cf` |
| Update an application version | `make build-bump` | `./bump -n bezeichner -v 1.2.3` |

Both commands accept `-p <path>` to override the default configuration file.
The formatter supports `apps`, `cf`, `do`, and `gh`, defaults to
`area/<kind>/<kind>.hjson`, and rejects mismatched area fields before writing.
The version helper defaults to `area/apps/apps.hjson` and expects a semantic
version from automation. Use `-h` for the full flags.

## 🧬 Schema changes

After editing [service.proto](../api/infraops/v2/service.proto), run
`make api-generate` and include the generated `service.pb.go` in the same
change. Run `make dep` before local validation. Use `make help` for the command
catalog and the [CircleCI configuration](../.circleci/continue_config.yml) for the
checks run in CI. The golangci-lint wrapper skips its check when the tool is
absent from `PATH`.

CI runs `make api-lint`. The optional `make api-breaking` compares against
GitHub `master` and requires network access. See the
[accepted schema decision](agents/accepted-design/configuration.md#protobuf-validation)
for the current CI baseline. The field renumbering and move to named storage
require rebuilding binary protobuf consumers together when moving from the
old schema. See [application storage](application-storage.md) for migrating
HJSON configurations.
