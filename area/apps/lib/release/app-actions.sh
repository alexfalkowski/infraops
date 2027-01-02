#!/usr/bin/env bash
# Dispatch release actions for supported apps.

# Reports whether an app has release helper commands.
is_app() {
  case "$1" in
    abgleich | bezeichner | einblick | standort | web)
      return 0
      ;;
    *)
      return 1
      ;;
  esac
}

# Reports whether an app action has release helper commands.
is_action() {
  case "$1" in
    kube-score | kubescape | images | load | rollout | verify)
      return 0
      ;;
    *)
      return 1
      ;;
  esac
}

# Runs an app action, or prints it when dry-run mode is enabled.
run_app_action() {
  local action
  local app

  action="$1"
  app="$2"

  if ! is_action "$action"; then
    printf 'invalid action: %s\n' "$action" >&2
    return 1
  fi

  if ! is_app "$app"; then
    printf 'invalid app name: %s\n' "$app" >&2
    return 1
  fi

  if [[ "$action" == "load" && ( "$app" == "abgleich" || "$app" == "einblick" ) ]]; then
    printf 'load %s: skipped; no load scenario.\n' "$app"
    return
  fi

  if [[ "${APPS_RELEASE_DRY_RUN:-}" == "true" ]]; then
    printf './%s/release %s-%s\n' "$APP_MAKE_DIR" "$action" "$app"
    return
  fi

  case "$action" in
    kube-score | images | rollout)
      "$K8S_DIR/$action" lean "$app"
      ;;
    kubescape)
      "$K8S_DIR/kubescape" "$SCRIPT_DIR/lib/kubescape" lean "$app"
      ;;
    *)
      "${action}_${app}"
      ;;
  esac
}

# Runs an app action for every supported app.
run_all_apps() {
  local action
  local app

  action="$1"
  if ! is_action "$action"; then
    printf 'invalid action: %s\n' "$action" >&2
    return 1
  fi

  for app in "${APPS[@]}"; do
    run_app_action "$action" "$app"
  done
}

# Run a namespace-wide lint check for shared changes or an explicit all-app scan.
run_namespace_lint() {
  if [[ "${APPS_RELEASE_DRY_RUN:-}" == "true" ]]; then
    printf 'make -C %s %s-lean\n' "$APP_MAKE_DIR" "$1"
  else
    make -C "$REPO_ROOT/$APP_MAKE_DIR" "${1}-lean"
  fi
}
