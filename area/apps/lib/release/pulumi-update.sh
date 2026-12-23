#!/usr/bin/env bash
# Record and validate the app selection from a Pulumi update.

readonly UPDATE_SELECTION="$REPO_ROOT/$APP_MAKE_DIR/.release-selection.json"

# Invalidate the previous selection before any update, including failed or interrupted attempts.
update_apps() (
  local events
  local revision

  if [[ "${APPS_RELEASE_DRY_RUN:-}" == "true" ]]; then
    printf 'pulumi update --yes --stack alexfalkowski/apps/prod --cwd %s --json\n' "$APP_MAKE_DIR"
    return
  fi

  printf 'null\n' > "$UPDATE_SELECTION"
  revision="$(git -C "$REPO_ROOT" rev-parse HEAD)"
  events="$(mktemp)"
  trap 'rm -f "$events"' EXIT

  pulumi update --yes --stack alexfalkowski/apps/prod --cwd "$REPO_ROOT/$APP_MAKE_DIR" --json \
    | tee "$events" \
    | jq --unbuffered -r -f "$SCRIPT_DIR/lib/release/update-progress.jq"

  jq -s --arg revision "$revision" --arg apps "${APPS[*]}" \
    -f "$SCRIPT_DIR/lib/release/update-selection.jq" "$events" > "$UPDATE_SELECTION"
)

# A missing, partial, or stale update must never be interpreted as an empty successful selection.
update_selection() {
  if [[ ! -s "$UPDATE_SELECTION" ]]; then
    printf 'missing update selection; run make area=apps pulumi-update or use an explicit *-all/per-app check\n' >&2
    return 1
  fi

  jq -se --arg revision "$(git -C "$REPO_ROOT" rev-parse HEAD)" --arg apps "${APPS[*]}" \
    -f "$SCRIPT_DIR/lib/release/validate-selection.jq" "$UPDATE_SELECTION"
}
