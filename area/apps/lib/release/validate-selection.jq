if length != 1 then error("invalid update selection") else .[0] end
| ($apps | split(" ")) as $supported
| if .revision == $revision and (.shared | type) == "boolean" and
    (.apps | type) == "array" and (.images | type) == "array" and (.inactive | type) == "array" and
    all((.apps[], .images[], .inactive[]); . as $name | ($supported | index($name)) != null) and
    ((.images - .apps) | length) == 0
  then .
  else error("invalid or stale update selection; run make area=apps pulumi-update")
  end
