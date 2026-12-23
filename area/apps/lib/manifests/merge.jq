def shared_resource:
  .metadata.labels["app.kubernetes.io/name"] == null or
  (.kind == "NetworkPolicy" and .spec.podSelector == {}) or
  (.kind == "PodDisruptionBudget" and .spec.selector == {});

.[0].items as $selected
| [.[1].items[] | select(shared_resource)] as $shared
| {
    apiVersion: "v1",
    kind: "List",
    items: ($selected + $shared | unique_by([.apiVersion, .kind, .metadata.namespace, .metadata.name]))
  }
