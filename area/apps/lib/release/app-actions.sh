#!/usr/bin/env bash
# Run Kubernetes operations and dispatch per-app release actions.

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
  local manifest_dir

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
    kube-score)
      "$SCRIPT_DIR/kube-score" lean "$app"
      ;;
    kubescape)
      (
        manifest_dir="$(mktemp -d)"
        trap 'rm -rf -- "$manifest_dir"' EXIT
        "$SCRIPT_DIR/manifests" lean "$app" > "$manifest_dir/manifests.yaml"
        "$SCRIPT_DIR/kubescape" "$manifest_dir/manifests.yaml"
      )
      ;;
    images)
      scan_app_images "$app"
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

# Scans all apps in the namespace with kubescape.
kubescape_all() {
  if [[ "${APPS_RELEASE_DRY_RUN:-}" == "true" ]]; then
    printf 'make -C %s kubescape-lean\n' "$APP_MAKE_DIR"
  else
    make -C "$REPO_ROOT/$APP_MAKE_DIR" kubescape-lean
  fi
}

# Image scans are explicit operator actions, separate from deployment lint.
scan_app_images() {
  local app
  local image
  local images

  app="$1"
  images="$(kubectl get deployment "$app" --namespace lean --output json \
    | jq -er '[.spec.template.spec | (.containers[]?, .initContainers[]?) | .image] | unique | .[]')"
  while IFS= read -r image; do
    kubescape scan image "$image"
  done <<< "$images"
}

# Restart Abgleich in the lean namespace.
rollout_abgleich() {
  kubectl rollout restart deployment/abgleich -n lean
}

# Restart Einblick in the lean namespace.
rollout_einblick() {
  kubectl rollout restart deployment/einblick -n lean
}

# Rolls out standort.
rollout_standort() {
  kubectl rollout restart deployment/standort -n lean
}

# Rolls out bezeichner.
rollout_bezeichner() {
  kubectl rollout restart deployment/bezeichner -n lean
}

# Rolls out web.
rollout_web() {
  kubectl rollout restart deployment/web -n lean
}
