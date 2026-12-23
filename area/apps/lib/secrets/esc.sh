#!/usr/bin/env bash
# Read and write Lean credentials in Pulumi ESC.

readonly project=alexfalkowski/lean

# App and client names must stay within the Lean ESC project.
validate_app() {
  if [[ ! "$1" =~ ^[a-zA-Z0-9][a-zA-Z0-9.-]*$ ]]; then
    printf '%s\n' 'app must start with a letter or digit and contain only letters, digits, dots or hyphens' >&2
    return 1
  fi
}

# Each app and each external Einblick client has its own environment.
init_environment() {
  validate_app "$1"
  pulumi env init "$project/$1"
}

# Read from stdin to preserve line breaks and keep values out of command arguments.
save_secret() {
  pulumi env set "$project/$1" "secrets[\"$2\"]" --secret --string --file -
}

# Import the file verbatim, including any trailing newline.
import_secret() {
  local app key file

  app="$1"
  key="$2"
  file="$3"

  validate_app "$app"
  if [[ ! "$key" =~ ^[a-zA-Z0-9._-]+$ || "$key" == . || "$key" == ..* ]]; then
    printf '%s\n' 'A valid Kubernetes Secret key is required' >&2
    return 1
  fi
  if [[ ! -f "$file" || ! -r "$file" || ! -s "$file" ]]; then
    printf '%s\n' 'file must be a readable, nonempty file' >&2
    return 1
  fi
  save_secret "$app" "$key" < "$file"
}

# Only return credentials when the app mounts exactly the keys stored in ESC.
read_mounted_secrets() {
  local app keys

  app="$1"
  keys="$2"
  pulumi env open "$project/$app" secrets --format json |
    jq -ce --arg app "$app" --arg keys "$keys" -f "$SCRIPT_DIR/lib/secrets/validate-secrets.jq"
}
