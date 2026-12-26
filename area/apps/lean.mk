override export app := $(value app)
override export key := $(value key)
override export file := $(value file)
override export rotate := $(value rotate)
override export keys_dir := $(value keys_dir)
override export name := $(value name)

# Run kube-score for lean.
kube-score-lean:
	@./kube-score lean

# Check lean's live configuration without image or host scans.
kubescape-lean:
	@./kubescape --include-namespaces lean

# Delete lean.
delete-lean:
	@kubectl delete namespaces lean

# Create lean.
create-lean:
	@kubectl create namespace lean

# Create a Pulumi ESC environment for app=<name>.
secrets-init:
	@./secrets init "$$app"

# Add or update an ESC key with app=<name> key=<key> file=<path>.
secrets-set:
	@./secrets set "$$app" "$$key" "$$file"

# Sync all mounted Lean Secrets from Pulumi ESC, or select one with app=<name>.
secrets-sync:
	@./secrets sync "$$app"

# Generate Einblick's webhook signing key in Pulumi ESC.
generate-einblick-hook:
	@./secrets generate-hook

generate-einblick-secret: generate-einblick-hook

# Generate a client's Einblick API token and hash in Pulumi ESC.
generate-einblick-token:
	@./secrets generate-token "$$name"

# Generate a local Einblick password and bcrypt hash for name=<username>.
generate-einblick-user:
	@./secrets generate-user "$$name"

# Setup lean.
setup-lean: create-lean
