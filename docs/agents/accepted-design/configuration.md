# Accepted design for configuration

Part of the [accepted-design index](../accepted-design.md).

## Helper commands and test scope

`cmd/bump` writes the semantic version that automation passes through `-v`. The version updater reads and writes `v2.Kubernetes` through `internal/config` so that `cmd/bump` builds independently of Pulumi.

Other testing environments verify the CLI behavior of `cmd/bump` and `cmd/format`. Existing in-repo tests cover version updates and rejection of a mismatched format kind. Limit test-gap findings to behavior with a concrete coverage gap beyond the absence of an in-repo command-level suite.

[Bump command](../../../cmd/bump/bump.go) · [Version updater](../../../internal/app/version/version.go) · [Version tests](../../../internal/app/version/version_test.go) · [Format tests](../../../cmd/format/format_test.go)

## Offline secret generation

`cmd/secrets` uses the Go standard library. Bcrypt password hashing and cost validation are the sole exceptions and use `golang.org/x/crypto/bcrypt` from our existing `x/crypto` dependency. Keep the CLI independent of `go-service` and Pulumi. The entrypoint passes streams and arguments to [cmd.Run](../../../cmd/secrets/internal/cmd/cmd.go). The command has several subcommands, so its private packages handle dispatch, [flag parsing](../../../cmd/secrets/internal/flag/values.go) and [I/O](../../../cmd/secrets/internal/io/io.go). `internal/secrets` owns credential generation, hashing, htpasswd and opaque CSV updates, registry validation and private file creation. The application and ingress helpers use it for local generation and retain responsibility for rotation and deployment.

Operators build `./secrets` explicitly with `make build-secrets` at the repository root. The area scripts call that binary directly so the root Makefile owns the build and the area Makefiles need no list of Go source dependencies.

[Operator commands](../../configuration.md#-offline-secrets) · [CLI](../../../cmd/secrets/secrets.go) · [Implementation](../../../internal/secrets)

## HJSON writes

`internal/config.Write` preserves the existing file mode and appends a trailing newline. Standalone tests for those two narrow behaviors are outside the accepted test scope.

[HJSON writer](../../../internal/config/config.go)

## Protobuf validation

CircleCI keeps the `make api-breaking` step commented out for the intentional Application field renumbering and named storage schema change. Retain the step for re-enabling against the updated `master` baseline. `make api-breaking` remains available for local comparison, and `make api-lint` runs in CI.

`Application.startup_timeout` follows `strategy` at field 10. The field order intentionally moves `secrets`, `env_vars`, and `storage` to fields 11–13 and breaks binary protobuf compatibility with the preceding schema.

The release image adopts the updated `cmd/bump` after the InfraOps release that adds `startup_timeout`. The [configuration guide](../../configuration.md#application-startup) covers the handoff for application release pipelines.

Schema changes require `make api-generate` and the resulting `service.pb.go` in the same change. Treat the absence of a CI regeneration-and-diff step as a generated-code freshness gap only when there is additional evidence.

[Configuration schema](../../../api/infraops/v2/service.proto) · [CircleCI validation](../../../.circleci/continue_config.yml)
