override export app := $(value app)
override export key := $(value key)
override export file := $(value file)
override export overwrite := $(value overwrite)
override export rotate := $(value rotate)
override export keys_dir := $(value keys_dir)
override export name := $(value name)

# Run kube-score for lean.
kube-score-lean:
	@../k8s/kube-score lean

# Check lean's live configuration without image or host scans.
kubescape-lean:
	@../k8s/kubescape lib/kubescape lean

# Delete the Lean namespace, including its Secrets and persistent volume claims.
delete-lean:
	@$(MAKE) -C ../k8s delete-namespace namespace=lean

# Create the Lean application namespace.
create-lean:
	@$(MAKE) -C ../k8s create-namespace namespace=lean

# Create a Pulumi ESC environment for app=<name>.
secrets-init:
	@./secrets init "$$app"

# Add or update an ESC key with app=<name> key=<key> file=<path>.
secrets-set:
	@./secrets set "$$app" "$$key" "$$file"

# Pull Lean ESC secrets into keys/ or select one environment with app=<name>.
secrets-pull:
	@./secrets pull "$$app"

# Sync mounted Lean Secrets from Pulumi ESC to Kubernetes, optionally for app=<name>.
secrets-sync:
	@./secrets sync "$$app"

# Generate Einblick's webhook signing key in Pulumi ESC.
generate-einblick-hook:
	@./secrets generate-hook

# Generate a local API token and update http-tokens.csv for name=<client>.
generate-einblick-token:
	@./secrets generate-token "$$name"

# Generate a local password and update users.htpasswd for name=<username>.
generate-einblick-user:
	@./secrets generate-user "$$name"

# Create the Lean application namespace.
setup-lean: create-lean
