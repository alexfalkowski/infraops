#!/usr/bin/env bash
# Generate Einblick credentials and check the token pair used by Abgleich.

# Keep the private credential separate from the shared registry. Only publish
# the new pair once the CLI has checked every existing record.
generate_credential() (
  local kind name dir credential registry temp pair cli
  local -a options=()
  kind=$1
  name=$2
  dir="$keys_root/einblick"
  cli="$SCRIPT_DIR/../../secrets"
  case "$kind" in
    htpasswd)
      if [[ ! "$name" =~ ^[a-zA-Z0-9][a-zA-Z0-9._-]*$ ]]; then
        printf '%s\n' 'name must start with a letter or digit and contain only letters, digits, dots, underscores or hyphens' >&2
        return 1
      fi
      credential="$dir/${name}_passwd"
      registry="$dir/users.htpasswd"
      ;;
    opaque-csv)
      validate_app "$name"
      if [[ "$name" == einblick ]]; then
        printf '%s\n' 'A separate Einblick client name is required' >&2
        return 1
      fi
      credential="$dir/${name}_api"
      registry="$dir/http-tokens.csv"
      ;;
  esac

  umask 077
  prepare_keys einblick
  if [[ -e "$credential" || -L "$credential" ]]; then
    printf 'Refusing to overwrite %s\n' "$credential" >&2
    return 1
  fi
  if [[ -e "$registry" || -L "$registry" ]]; then
    if [[ ! -f "$registry" || -L "$registry" ]]; then
      printf 'Expected a regular file at %s\n' "$registry" >&2
      return 1
    fi
    options+=(-registry "$registry")
  fi
  if [[ "${rotate:-}" == true ]]; then
    options+=(-rotate)
  fi

  temp=$(mktemp -d "$dir/.credential.XXXXXXXX")
  trap 'rm -f -- "$temp/credential" "$temp/registry"; rmdir -- "$temp"' EXIT
  if [[ "$kind" == htpasswd ]]; then
    "$cli" generate password -out "$temp/credential"
    "$cli" hash bcrypt < "$temp/credential" |
      "$cli" update htpasswd -id "$name" "${options[@]}" -out "$temp/registry"
  else
    pair=$("$cli" generate opaque -service einblick -id "$name")
    jq -ej '.bearer' <<< "$pair" > "$temp/credential"
    chmod 600 -- "$temp/credential"
    jq -ej '.hash' <<< "$pair" |
      "$cli" update opaque-csv -id "$name" "${options[@]}" -out "$temp/registry"
  fi
  ln "$temp/credential" "$credential"
  mv -f -- "$temp/registry" "$registry"
  printf '%s\n' "$credential" "$registry"
)

# Require explicit rotation before replacing an existing credential.
check_destination() {
  if [[ -n "${keys_dir:-}" ]]; then
    printf '%s\n' 'Generation now writes to Pulumi ESC. Remove keys_dir to proceed.' >&2
    return 1
  fi
  pulumi env open "$project/$1" --format json |
    jq -e --arg key "$2" --arg rotate "${rotate:-}" -f "$SCRIPT_DIR/lib/secrets/check-destination.jq" >/dev/null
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

# Check the users and clients named in the policy against the complete registries.
# Only the digest for the mounted client goes back to the full sync.
check_einblick_credentials() {
  local values subjects kind id
  values=$(cat)
  subjects=$(jq -ej '."access_policy.csv"' <<< "$values" |
    awk -F ',[[:space:]]*' '
      /^[[:space:]]*#/ || /^$/ { next }
      NF != 3 || $1 !~ /^[pg]$/ || $3 == "" { exit 1 }
      $2 ~ /^role:/ { next }
      $2 !~ /^(user|service):[a-zA-Z0-9][a-zA-Z0-9._-]*$/ { exit 1 }
      $2 ~ /^user:/ { user = 1 }
      !seen[$2]++ { print $2 }
      END { if (!user) exit 1 }
    ') || {
    printf '%s\n' 'Expected policy grants and at least one browser user in access_policy.csv' >&2
    return 1
  }

  # The CLI refuses character devices, including /dev/null. Discard unused hashes through a pipe.
  while IFS=: read -r kind id; do
    if [[ "$kind" == user ]]; then
      jq -ej '."users.htpasswd"' <<< "$values" |
        "$SCRIPT_DIR/../../secrets" check htpasswd -id "$id" | cat >/dev/null || return 1
    elif [[ "$id" != abgleich ]]; then
      jq -ej '."http-tokens.csv"' <<< "$values" |
        "$SCRIPT_DIR/../../secrets" check opaque-csv -id "$id" | cat >/dev/null || return 1
    fi
  done <<< "$subjects"
  jq -ej '."http-tokens.csv"' <<< "$values" |
    "$SCRIPT_DIR/../../secrets" check opaque-csv -id abgleich
}
