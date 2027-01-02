include bin/build/make/help.mak
include bin/build/make/go.mak
include bin/build/make/git.mak
include bin/build/make/claude.mak
include bin/build/make/codex.mak

# Log into Pulumi.
pulumi-login:
	@pulumi login --cloud-url https://api.pulumi.com

# Preview changes to the area's production stack.
pulumi-preview:
	@pulumi preview --stack alexfalkowski/$(area)/prod --cwd area/$(area) --diff

# Apply changes to the area's production stack.
pulumi-update:
	@./area/pulumi-update "$(area)"

# Cancel the area's active Pulumi update.
pulumi-cancel:
	@pulumi cancel --yes --stack alexfalkowski/$(area)/prod --cwd area/$(area)

# Remove the area's production stack from Pulumi.
pulumi-delete:
	@pulumi stack rm --yes --force --stack alexfalkowski/$(area)/prod --cwd area/$(area)

# Refresh the area's production stack state from live resources.
pulumi-refresh:
	@pulumi refresh --yes --stack alexfalkowski/$(area)/prod --cwd area/$(area)

# Lint the API.
api-lint:
	@make -C api lint

# Lint repository shell workflow helpers.
scripts-lint:
	@shellcheck --external-sources --check-sourced --source-path=SCRIPTDIR area/pulumi-update area/apps/release area/apps/secrets area/k8s/namespace area/k8s/manifests area/k8s/kube-score area/k8s/kubescape area/k8s/images area/k8s/rollout area/k8s/contour/certificate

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

# Build the offline secrets CLI.
build-secrets: dep
	@go build -ldflags="-s -w" -mod vendor -tags netgo -a ./cmd/secrets
