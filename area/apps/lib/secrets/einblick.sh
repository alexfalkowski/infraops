#!/usr/bin/env bash
# Generate Einblick credentials and check the token pair used by Abgleich.

# Create a local password and bcrypt hash for one session user.
generate_user() {
  local dir password hash
  if [[ ! "$1" =~ ^[a-zA-Z0-9][a-zA-Z0-9._-]*$ ]]; then
    printf '%s\n' 'name must start with a letter or digit and contain only letters, digits, dots, underscores or hyphens' >&2
    return 1
  fi

  dir="${HOME:?}/keys/einblick"
  password="$dir/${1}_passwd"
  hash="$dir/${1}_hash"
  if [[ -e "$hash" || -L "$hash" ]]; then
    printf 'Refusing to overwrite %s\n' "$hash" >&2
    return 1
  fi

  umask 077
  mkdir -p -- "$dir"
  "$SCRIPT_DIR/../../secrets" generate password -out "$password"
  if ! "$SCRIPT_DIR/../../secrets" hash bcrypt -out "$hash" < "$password"; then
    rm -f -- "$password"
    return 1
  fi
  printf '%s\n' "$password" "$hash"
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
  local name pair token hash
  name=$1
  validate_app "$name"
  if [[ "$name" == einblick ]]; then
    printf '%s\n' 'A separate Einblick client name is required' >&2
    return 1
  fi

  check_destination "$name" einblick-api
  check_destination einblick "$name-hash"

  pair=$("$SCRIPT_DIR/../../secrets" generate opaque -service einblick -id "$name")
  token=$(jq -er '.bearer' <<< "$pair")
  hash=$(jq -er '.hash' <<< "$pair")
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
  webhook=$("$SCRIPT_DIR/../../secrets" generate webhook)
  printf '%s' "$webhook" | save_secret einblick webhook
}

# Use -j to hash the validated bearer without adding a newline.
abgleich_token_hash() {
  jq -j '."einblick-api"' | "$SCRIPT_DIR/../../secrets" hash sha256
}

# Validate every client hash and return the one Einblick expects from Abgleich.
registered_abgleich_hash() {
  jq -er --arg keys "$1" -f "$SCRIPT_DIR/lib/secrets/validate-hashes.jq"
}
