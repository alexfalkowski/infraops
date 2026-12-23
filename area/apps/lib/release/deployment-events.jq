# Only publish events for active apps in the successful update.
if (.deployments | type) != "array" then error("missing deployment selection") else . end
| . as $selection
| .deployments[]
| . as $deployment
| if ($selection.apps | index($deployment.app)) == null
    or ($selection.inactive | index($deployment.app)) != null
    or (.action != "deployed" and .action != "upgraded")
  then error("invalid deployment selection") else . end
| (.image | capture("^docker\\.io/(?<name>alexfalkowski/[a-z0-9-]+):(?<tag>[A-Za-z0-9_.-]+)$") // null) as $image
| if $image == null or $image.name != ("alexfalkowski/" + .app)
  then error("invalid deployment image") else . end
| [
    .app,
    .action,
    "pkg:docker/\($image.name)@\($image.tag)",
    "\($selection.revision)-\($selection.completed)-\(.app)",
    ($selection.completed | todateiso8601)
  ]
| @tsv
