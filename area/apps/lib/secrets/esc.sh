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

# Keep both downloaded and generated files in a private, ignored directory.
prepare_keys() {
  local dir="$keys_root/$1" tracked
  if [[ -L "$keys_root" || -L "$dir" ]] || ! git -C "$keys_root" check-ignore -q -- "$1/" ||
    ! tracked=$(git -C "$keys_root" ls-files -- "$1/") || [[ -n "$tracked" ]]; then
    printf '%s\n' 'Expected an ignored keys directory without symlinks or tracked files' >&2
    return 1
  fi
  mkdir -p -- "$dir"
  chmod 700 -- "$keys_root" "$dir"
}

# Stage every selected environment before replacing any local files.
pull_secrets() (
  local apps app values keys key path temp
  local -a files=()
  umask 077
  set -o noclobber

  apps=$1
  if [[ -n "$apps" ]]; then
    validate_app "$apps"
  else
    apps=$(pulumi env ls --organization "${project%/*}" --project "${project#*/}" --output json |
      jq -er '.environments[] | split("/") | last') || {
      printf '%s\n' 'Could not list any Lean environments. Check your Pulumi login and project access.' >&2
      return 1
    }
  fi

  while IFS= read -r app; do
    validate_app "$app"
    prepare_keys "$app"
    if [[ -z "$temp" ]]; then
      temp=$(mktemp -d "$keys_root/.pull.XXXXXXXX")
      trap 'rm -rf -- "$temp"' EXIT
      git -C "$keys_root" check-ignore -q -- "${temp##*/}/"
    fi
    mkdir -- "$temp/$app"
    printf 'Pulling %s\n' "$project/$app"
    if ! values=$(pulumi env open "$project/$app" secrets --format json 2>/dev/null); then
      printf '%s\n' 'Could not read ESC secrets. Check your Pulumi login and environment access.' >&2
      return 1
    fi
    keys=$(jq -ers -f "$SCRIPT_DIR/lib/secrets/pull-keys.jq" <<< "$values")
    while IFS= read -r key; do
      path="$app/$key"
      if [[ -L "$keys_root/$path" || ( -e "$keys_root/$path" && ! -f "$keys_root/$path" ) ]]; then
        printf 'Expected a regular file at keys/%s\n' "$path" >&2
        return 1
      fi
      jq -ej --arg key "$key" '.[$key]' <<< "$values" > "$temp/$path"
      chmod 600 -- "$temp/$path"
      if [[ -e "$keys_root/$path" && "${overwrite:-}" != true ]] && ! cmp -s "$temp/$path" "$keys_root/$path"; then
        printf 'Local keys/%s differs from ESC. Back it up before specifying overwrite=true.\n' "$path" >&2
        return 1
      fi
      files+=("$path")
    done <<< "$keys"
  done <<< "$apps"

  for path in "${files[@]}"; do
    mv -f -- "$temp/$path" "$keys_root/$path"
  done
)

# Only return credentials when the app mounts exactly the keys stored in ESC.
read_mounted_secrets() {
  local app keys

  app="$1"
  keys="$2"
  pulumi env open "$project/$app" secrets --format json |
    jq -ce --arg app "$app" --arg keys "$keys" -f "$SCRIPT_DIR/lib/secrets/validate-secrets.jq"
}
