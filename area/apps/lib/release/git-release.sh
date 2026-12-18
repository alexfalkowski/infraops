#!/usr/bin/env bash
# Select app version bumps from the Git diff.

readonly APP_CONFIG="area/apps/apps.hjson"

# Prints the revision to inspect for app release changes.
head_revision() {
  printf '%s\n' "${APPS_RELEASE_HEAD:-HEAD}"
}

# Prints the revision to compare against the inspected revision.
base_revision() {
  local head

  head="$(head_revision)"
  if [[ -n "${APPS_RELEASE_BASE:-}" ]]; then
    printf '%s\n' "$APPS_RELEASE_BASE"
    return
  fi

  if git -C "$REPO_ROOT" rev-parse --verify "${head}^" >/dev/null 2>&1; then
    printf '%s\n' "${head}^"
    return
  fi

  if git -C "$REPO_ROOT" rev-parse --verify origin/master >/dev/null 2>&1; then
    printf '%s\n' "origin/master"
    return
  fi

  printf 'could not determine release diff base\n' >&2
  return 1
}

# Reports whether the inspected diff only touches the apps config.
has_only_app_config_changed() {
  local base
  local changed
  local head

  base="$(base_revision)"
  head="$(head_revision)"
  changed="$(git -C "$REPO_ROOT" diff --name-only "$base" "$head" --)"

  [[ "$changed" == "$APP_CONFIG" ]]
}

# Reports whether the apps config diff only changes application version fields.
has_only_application_versions_changed() {
  local base
  local head

  base="$(base_revision)"
  head="$(head_revision)"

  git -C "$REPO_ROOT" diff --unified=0 --no-ext-diff --no-color "$base" "$head" -- "$APP_CONFIG" \
    | awk '
      BEGIN { valid = 1 }
      /^(---|\+\+\+|@@)/ { next }
      /^[-+]/ {
        seen = 1
        if ($0 !~ /^[-+][[:space:]]+version:[[:space:]]+[0-9]+\.[0-9]+\.[0-9]+$/) {
          valid = 0
        }
      }
      END {
        if (!seen || !valid) {
          exit 1
        }
      }
    '
}

# Reports whether the inspected diff is a release-only apps change.
has_release_only_changes() {
  has_only_app_config_changed && has_only_application_versions_changed
}

# Prints application names with changed release versions.
changed_release_apps() {
  local base
  local head

  base="$(base_revision)"
  head="$(head_revision)"

  git -C "$REPO_ROOT" diff --unified=80 --no-ext-diff --no-color "$base" "$head" -- "$APP_CONFIG" \
    | awk '
      /^[ +][[:space:]]+name:[[:space:]]/ { name = $2 }
      /^\+[[:space:]]+version:[[:space:]]+[0-9]+\.[0-9]+\.[0-9]+$/ && name != "" { print name }
    ' \
    | sort -u
}

# Prints release-only changed apps, or fails when the diff is not targeted.
release_apps() {
  local app
  local apps=()

  if ! has_release_only_changes; then
    return 1
  fi

  while IFS= read -r app; do
    [[ -n "$app" ]] && apps+=("$app")
  done < <(changed_release_apps)

  ((${#apps[@]} > 0)) || return 1
  printf '%s\n' "${apps[@]}"
}
