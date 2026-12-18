#!/usr/bin/env bash
# Publish deployment events for image changes in the update selection.

# Report delivery failure after attempting every deployment event.
publish_deployment_events() {
  local action app artifact event_id time
  local deployments failed=0 selection

  selection="$(update_selection)" || return
  deployments="$(jq -r '
    if (.deployments | type) != "array" then error("missing deployment selection") else . end
    | . as $selection | .deployments[]
    | . as $deployment
    | if ($selection.apps | index($deployment.app)) == null
        or ($selection.inactive | index($deployment.app)) != null
        or (.action != "deployed" and .action != "upgraded")
      then error("invalid deployment selection") else . end
    | (.image | capture("^docker\\.io/(?<name>alexfalkowski/[a-z0-9-]+):(?<tag>[A-Za-z0-9_.-]+)$") // null)
      as $image
    | if $image == null or $image.name != ("alexfalkowski/" + .app)
      then error("invalid deployment image") else . end
    | [.app, .action, "pkg:docker/\($image.name)@\($image.tag)",
      "\($selection.revision)-\($selection.completed)-\(.app)", ($selection.completed | todateiso8601)]
    | @tsv
  ' <<< "$selection")" || return
  if [[ -z "$deployments" ]]; then
    printf 'events: skipped; no application images rolled out in the last update.\n'
    return
  fi

  if [[ "${APPS_RELEASE_DRY_RUN:-}" == "true" ]]; then
    printf '%s\n' "$deployments"
    return
  fi

  if [[ -z "${INFRAOPS_WEBHOOK_SECRET:-}" ]]; then
    printf 'events: INFRAOPS_WEBHOOK_SECRET is required.\n' >&2
    return 1
  fi

  while IFS=$'\t' read -r app action artifact event_id time; do
    printf 'Publishing %s event for %s (%s) at %s with ID %s\n' "$action" "$app" "$artifact" "$time" "$event_id"
    if ! events -url https://einblick.lean-thoughts.com/events -action "$action" -id "$event_id" -time "$time" \
      -service "$app" -environment production -artifact "$artifact"; then
      failed=1
    fi
  done <<< "$deployments"
  return "$failed"
}
