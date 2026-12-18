include bin/build/make/help.mak
include bin/build/make/go.mak
include bin/build/make/git.mak
include bin/build/make/claude.mak
include bin/build/make/codex.mak

# Log into Pulumi.
pulumi-login:
	@pulumi login --cloud-url https://api.pulumi.com

# Preview Pulumi changes (requires area=apps|cf|do|gh).
pulumi-preview:
	@pulumi preview --stack alexfalkowski/$(area)/prod --cwd area/$(area) --diff

# Update Pulumi changes (requires area=apps|cf|do|gh).
pulumi-update:
	@./area/pulumi-update "$(area)"

# Cancel Pulumi changes (requires area=apps|cf|do|gh).
pulumi-cancel:
	@pulumi cancel --yes --stack alexfalkowski/$(area)/prod --cwd area/$(area)

# Delete Pulumi stack (requires area=apps|cf|do|gh).
pulumi-delete:
	@pulumi stack rm --yes --force --stack alexfalkowski/$(area)/prod --cwd area/$(area)

# Refresh Pulumi stack (requires area=apps|cf|do|gh).
pulumi-refresh:
	@pulumi refresh --yes --stack alexfalkowski/$(area)/prod --cwd area/$(area)

# Lint the API.
api-lint:
	@make -C api lint

# Lint repository shell workflow helpers.
scripts-lint:
	@shellcheck --external-sources --check-sourced --source-path=SCRIPTDIR area/pulumi-update area/apps/release area/apps/manifests area/apps/kube-score area/apps/kubescape area/apps/lean/abgleich area/apps/lean/einblick area/k8s/contour/certificate

# Check the API for breaking changes.
api-breaking:
	@make -C api breaking

# Generate the API.
api-generate:
	@make -C api generate

# Build bump.
build-bump: dep
	@go build -ldflags="-s -w" -mod vendor -tags netgo -a cmd/bump/bump.go

# Build the deployment event publisher.
build-events: dep
	@go build -ldflags="-s -w" -mod vendor -tags netgo -a ./cmd/events

# Build format.
build-format: dep
	@go build -ldflags="-s -w" -mod vendor -tags netgo -a cmd/format/format.go
