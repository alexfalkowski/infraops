def owner:
  (.new.inputs.metadata // .new.outputs.metadata // .old.inputs.metadata // .old.outputs.metadata // {})
  | .labels["app.kubernetes.io/name"] // "";

def images($state):
  [$state.inputs.spec.template.spec | (.containers[]?, .initContainers[]?) | {name, image}]
  | sort_by(.name, .image);

def app_image($state; $name):
  first($state.inputs.spec.template.spec.containers[]? | select(.name == $name) | .image) // "";

def supported_operation:
  .op as $op
  | ["create", "update", "replace", "create-replacement", "delete", "delete-replaced", "import", "import-replacement"]
  | index($op) != null;

# A policy or budget can affect other apps even when it has an owner label.
def shared_resource:
  owner as $name
  | .type == "pulumi:providers:kubernetes" or $name == "" or
    (.type == "kubernetes:networking.k8s.io/v1:NetworkPolicy" and
      (.new.inputs.spec // .old.inputs.spec).podSelector.matchLabels.app != $name) or
    (.type == "kubernetes:policy/v1:PodDisruptionBudget" and
      (.new.inputs.spec // .old.inputs.spec).selector.matchLabels.app != $name);

def is_deployment:
  .type == "kubernetes:apps/v1:Deployment";

def is_present:
  .new != null and .op != "delete" and .op != "delete-replaced";

def deployment_event($removed):
  select(.op == "create" or .op == "update" or .op == "create-replacement")
  | select(.new != null)
  | select((.new.inputs.spec.replicas // 1) > 0)
  | owner as $name
  | select($name != "" and ($removed | index($name)) == null)
  | app_image(.new; $name) as $image
  | select($image != "")
  | (.op == "create" or (.old.inputs.spec.replicas // 1) == 0) as $deployed
  | select($deployed or app_image(.old; $name) != $image)
  | {app: $name, action: (if $deployed then "deployed" else "upgraded" end), image: $image};

($apps | split(" ")) as $supported
| [.[] | select(.summaryEvent.isPreview == false)] as $summaries
| if ($summaries | length) != 1 or $summaries[0].summaryEvent.maybeCorrupt != false
    or ($summaries[0].summaryEvent.result // "succeeded") != "succeeded"
    or any(.[]; .resOpFailedEvent != null or .errorEvent != null)
  then error("missing or unsuccessful Pulumi update summary") else . end

| [.[] | .resOutputsEvent // empty | select(.planning != true) | .metadata] as $steps
| [$steps[]
    | select(.op != "same" and .op != "read" and .op != "read-replacement")
    | select((.type | startswith("kubernetes:")) or .type == "pulumi:providers:kubernetes")
  ] as $changed
| if any($changed[]; supported_operation | not) then
    error("unsupported Pulumi resource operation")
  elif any($changed[]; owner as $name | $name != "" and ($supported | index($name)) == null) then
    error("changed application has no release helpers")
  elif any($changed[]; (.new.inputs.metadata.namespace // .old.inputs.metadata.namespace // "lean") != "lean") then
    error("changed application is outside the supported lean namespace")
  else . end

# A replacement can delete and recreate the same deployment in one update.
| any($changed[]; shared_resource) as $shared
| [$changed[] | select(is_deployment)] as $deployments
| [$deployments[] | select(.op == "delete") | owner] as $deleted
| [$steps[] | select(is_deployment and is_present)] as $present
| ($deleted - [$present[] | owner]) as $removed
| {
    revision: $revision,
    completed: $summaries[0].timestamp,
    shared: $shared,
    apps: ((if $shared then $supported else [$changed[] | owner | select(. != "")] end) - $removed | unique),
    inactive: [$present[] | select((.new.inputs.spec.replicas // 1) == 0) | owner] | unique,
    images: ([$deployments[]
      | select(is_present)
      | select(images(.old) != images(.new))
      | owner
    ] - $removed | unique),
    deployments: [$deployments[] | deployment_event($removed)] | unique_by(.app)
  }
