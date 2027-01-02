BIN_ROOT ?= $(abspath ../../bin)
include $(BIN_ROOT)/build/make/help.mak
include lean.mk

.PHONY: events

# Score apps changed by the last successful update.
kube-score:
	@./release kube-score

# Score all live resources in the namespace.
kube-score-all:
	@./release kube-score-all

# Check live configuration for apps changed by the last successful update.
kubescape:
	@./release kubescape

# Check live configuration for all apps.
kubescape-all:
	@./release kubescape-all

# Lint apps changed by the last successful update.
lint: kube-score kubescape

# Lint live configuration throughout the namespace.
lint-all: kube-score-all kubescape-all

# Save kubeconfig.
save-config:
	@$(MAKE) -C ../k8s save-config

# Create the Lean application namespace.
setup: setup-lean

# Delete the Lean namespace, including its Secrets and persistent volume claims.
delete: delete-lean

# Rollout all apps.
rollout-all:
	@./release rollout-all

# Rollout release app changes.
rollout:
	@./release rollout

# Verify all apps.
verify-all:
	@./release verify-all

# Verify release app changes.
verify:
	@./release verify

# Publish deployment events from the last successful update.
events:
	@./release events

# Load all apps.
load-all:
	@./release load-all

# Load release app changes.
load:
	@./release load
