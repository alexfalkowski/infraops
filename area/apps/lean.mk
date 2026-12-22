override export github_app_private_key_file := $(value github_app_private_key_file)
override export github_webhook_secret_file := $(value github_webhook_secret_file)
override export openai_api_key_file := $(value openai_api_key_file)
override export einblick_api_file := $(value einblick_api_file)
override export r2_access_key_id_file := $(value r2_access_key_id_file)
override export r2_secret_access_key_file := $(value r2_secret_access_key_file)
override export webhook_secret_file := $(value webhook_secret_file)
override export abgleich_hash_file := $(value abgleich_hash_file)
override export infraops_hash_file := $(value infraops_hash_file)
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

# Create or replace Abgleich's Secret in lean.
abgleich-secret:
	@./lean/abgleich

# Generate or replace Einblick's webhook signing key.
generate-einblick-hook:
	@./lean/einblick generate-hook "$$keys_dir"

generate-einblick-secret: generate-einblick-hook

# Generate an Einblick API token and its SHA-256 hash.
generate-einblick-token:
	@./lean/einblick generate-token "$$name" "$$keys_dir"

# Create or replace Einblick's Secret in lean.
einblick-secret:
	@./lean/einblick

# Setup lean.
setup-lean: create-lean
