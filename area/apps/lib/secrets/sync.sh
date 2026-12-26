#!/usr/bin/env bash
# Sync the credentials mounted by Lean applications to Kubernetes.

# Only unquoted file references under this app's mount belong to its Secret.
mounted_keys() {
  awk -v field="${3:-}" -v prefix="file:/etc/secrets/$1/" '
    $1 ~ /^#/ || $2 ~ /^#/ { next }
    {
      # In "- hash: file:..." the list marker shifts the value to field three.
      key = ($1 == "-" && $2 ~ /:$/) ? 2 : 1
      name = $key
      # Strip matching quotes from the YAML key only. \047 is a single quote.
      if (name ~ /^".*":$/ || name ~ /^\047.*\047:$/) {
        name = substr(name, 2, length(name) - 3) ":"
      }
      value = $(key + 1)
      if ((field == "" || name == field) && index(value, prefix) == 1) {
        print substr(value, length(prefix) + 1)
      }
    }
  ' "$2"
}

# Kubernetes Secret data stores each value as base64.
secret_manifest() {
  jq -ce --arg name "$1-secret" -f "$SCRIPT_DIR/lib/secrets/manifest.jq"
}

# Prepare every selected Secret and check the token pair before the first write.
sync_secrets() {
  local app config keys values manifest
  local client_hash server_hash token_keys
  local -a manifests=()

  for config in lean/*.yaml; do
    app=${config#lean/}
    app=${app%.yaml}
    if [[ -n "$1" && "$1" != "$app" ]]; then
      continue
    fi

    keys=$(mounted_keys "$app" "$config")
    if [[ -z "$keys" ]]; then
      continue
    fi

    printf 'Checking %s\n' "$project/$app"
    values=$(read_mounted_secrets "$app" "$keys")
    case "$app" in
      abgleich)
        client_hash=$(printf '%s' "$values" | abgleich_token_hash)
        ;;
      einblick)
        token_keys=$(mounted_keys "$app" "$config" hash:)
        server_hash=$(printf '%s' "$values" | registered_abgleich_hash "$token_keys")
        ;;
    esac

    manifest=$(printf '%s' "$values" | secret_manifest "$app")
    manifests+=("$manifest")
  done

  if ((${#manifests[@]} == 0)); then
    printf 'No mounted secrets found for %s\n' "${1:-lean}" >&2
    return 1
  fi
  if [[ -n "$client_hash" && -n "$server_hash" && "$client_hash" != "$server_hash" ]]; then
    printf '%s\n' 'The Abgleich token does not match the Einblick hash. Check both ESC environments.' >&2
    return 1
  fi

  for manifest in "${manifests[@]}"; do
    if ! printf '%s\n' "$manifest" | kubectl apply --server-side --force-conflicts --namespace lean -f - 2>/dev/null; then
      printf 'Could not apply %s in lean. Check the context and permissions.\n' \
        "$(printf '%s' "$manifest" | jq -r '.metadata.name')" >&2
      return 1
    fi
  done
}
