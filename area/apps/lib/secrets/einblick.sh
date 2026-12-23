#!/usr/bin/env bash
# Generate Einblick credentials and check the token pair used by Abgleich.

# Generation and sync hash the same raw bearer bytes, without a trailing newline.
token_hash() {
  openssl dgst -sha256 -r | awk '{print $1}'
}

# Require explicit rotation before replacing an existing credential.
check_destination() {
  if [[ -n "${keys_dir:-}" ]]; then
    printf '%s\n' 'Generation now writes to Pulumi ESC. Remove keys_dir to proceed.' >&2
    return 1
  fi
  pulumi env open "$project/$1" --format json |
    jq -e --arg key "$2" --arg rotate "${rotate:-}" -f "$SCRIPT_DIR/lib/secrets/check-destination.jq" >/dev/null
}

# Check both destinations before writing either half of a token pair.
generate_token() {
  local name token hash
  name=$1
  validate_app "$name"
  if [[ "$name" == einblick ]]; then
    printf '%s\n' 'A separate Einblick client name is required' >&2
    return 1
  fi

  check_destination "$name" einblick-api
  check_destination einblick "$name-hash"

  token="einblick_${name}_$(openssl rand 32 | openssl base64 -A | tr '+/' '-_' | tr -d '=')"
  hash=$(printf '%s' "$token" | token_hash)
  printf '%s' "$token" | save_secret "$name" einblick-api
  if ! printf '%s' "$hash" | save_secret einblick "$name-hash"; then
    printf 'Saved the %s token but could not save its hash. Rerun generation before syncing.\n' "$name" >&2
    return 1
  fi
}

# The webhook key is shared with the deployment event sender.
generate_hook() {
  local webhook

  check_destination einblick webhook
  webhook=$(openssl rand 32 | openssl base64 -A)
  printf '%s' "$webhook" | save_secret einblick webhook
}

# Use -j to hash the validated bearer without adding a newline.
abgleich_token_hash() {
  jq -j '."einblick-api"' | token_hash
}

# Validate every client hash and return the one Einblick expects from Abgleich.
registered_abgleich_hash() {
  jq -er -f "$SCRIPT_DIR/lib/secrets/validate-hashes.jq"
}
