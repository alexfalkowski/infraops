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
    | jq --unbuffered -r '
      if .diagnosticEvent then .diagnosticEvent.message
      elif .resourcePreEvent then
        .resourcePreEvent | select(.planning != true) | .metadata | "\(.op) \(.urn)"
      elif .summaryEvent then .summaryEvent | "Update summary: \(.resourceChanges)"
      else empty end
    '

  jq -s --arg revision "$revision" --arg apps "${APPS[*]}" '
    def owner:
      (.new.inputs.metadata // .new.outputs.metadata // .old.inputs.metadata // .old.outputs.metadata // {})
      | .labels["app.kubernetes.io/name"] // "";
    def images($state):
      [$state.inputs.spec.template.spec | (.containers[]?, .initContainers[]?) | {name, image}]
      | sort_by(.name, .image);
    def app_image($state; $name):
      first($state.inputs.spec.template.spec.containers[]? | select(.name == $name) | .image) // "";

    ($apps | split(" ")) as $supported |
    [.[] | select(.summaryEvent.isPreview == false)] as $summaries |
    if ($summaries | length) != 1 or $summaries[0].summaryEvent.maybeCorrupt != false
      or ($summaries[0].summaryEvent.result // "succeeded") != "succeeded"
      or any(.[]; .resOpFailedEvent != null or .errorEvent != null)
    then error("missing or unsuccessful Pulumi update summary") else . end |
    [.[] | .resOutputsEvent // empty | select(.planning != true) | .metadata] as $steps |
    [$steps[] | select(.op != "same" and .op != "read" and .op != "read-replacement")
      | select((.type | startswith("kubernetes:")) or .type == "pulumi:providers:kubernetes")
    ] as $changed |
    if any($changed[]; . as $step |
      (["create", "update", "replace", "create-replacement", "delete", "delete-replaced",
        "import", "import-replacement"] | index($step.op)) == null)
    then error("unsupported Pulumi resource operation") else . end |
    if any($changed[]; owner as $name | $name != "" and ($supported | index($name)) == null)
    then error("changed application has no release helpers") else . end |
    if any($changed[]; (.new.inputs.metadata.namespace // .old.inputs.metadata.namespace // "lean") != "lean")
    then error("changed application is outside the supported lean namespace") else . end |
    any($changed[]; owner as $name |
      .type == "pulumi:providers:kubernetes" or $name == "" or
      (.type == "kubernetes:networking.k8s.io/v1:NetworkPolicy" and
        (.new.inputs.spec // .old.inputs.spec).podSelector.matchLabels.app != $name) or
      (.type == "kubernetes:policy/v1:PodDisruptionBudget" and
        (.new.inputs.spec // .old.inputs.spec).selector.matchLabels.app != $name)
    ) as $shared |
    [$changed[] | select(.type == "kubernetes:apps/v1:Deployment" and .op == "delete") | owner] as $deleted |
    [$steps[] | select(.type == "kubernetes:apps/v1:Deployment" and .new != null and
      .op != "delete" and .op != "delete-replaced") | owner] as $present |
    ($deleted - $present) as $removed |
    {
      revision: $revision,
      completed: $summaries[0].timestamp,
      shared: $shared,
      apps: ((if $shared then $supported else [$changed[] | owner | select(. != "")] end) - $removed | unique),
      inactive: [$steps[] | select(.type == "kubernetes:apps/v1:Deployment" and .new != null and
        (.new.inputs.spec.replicas // 1) == 0) | owner] | unique,
      images: ([$changed[] | select(.type == "kubernetes:apps/v1:Deployment" and .new != null and
        .op != "delete" and .op != "delete-replaced" and images(.old) != images(.new)) | owner]
        - $removed | unique),
      deployments: [$changed[] | select(.type == "kubernetes:apps/v1:Deployment" and .new != null and
        (.op == "create" or .op == "update" or .op == "create-replacement") and
        (.new.inputs.spec.replicas // 1) > 0)
        | owner as $name | select($name != "" and ($removed | index($name)) == null)
        | app_image(.new; $name) as $image
        | select($image != "")
        | (.op == "create" or (.old.inputs.spec.replicas // 1) == 0) as $deployed
        | select($deployed or app_image(.old; $name) != $image)
        | {app: $name, action: (if $deployed then "deployed" else "upgraded" end), image: $image}
      ] | unique_by(.app)
    }
  ' "$events" > "$UPDATE_SELECTION"
)

# A missing, partial, or stale update must never be interpreted as an empty successful selection.
update_selection() {
  if [[ ! -s "$UPDATE_SELECTION" ]]; then
    printf 'missing update selection; run make area=apps pulumi-update or use an explicit *-all/per-app check\n' >&2
    return 1
  fi

  jq -se --arg revision "$(git -C "$REPO_ROOT" rev-parse HEAD)" --arg apps "${APPS[*]}" '
    if length != 1 then error("invalid update selection") else .[0] end |
    ($apps | split(" ")) as $supported |
    if .revision == $revision and (.shared | type) == "boolean" and
      (.apps | type) == "array" and (.images | type) == "array" and (.inactive | type) == "array" and
      all((.apps[], .images[], .inactive[]); . as $name | ($supported | index($name)) != null) and
      ((.images - .apps) | length) == 0
    then . else error("invalid or stale update selection; run make area=apps pulumi-update") end
  ' "$UPDATE_SELECTION"
}
