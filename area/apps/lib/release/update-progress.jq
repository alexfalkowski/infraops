if .diagnosticEvent then
  .diagnosticEvent.message
elif .resourcePreEvent then
  .resourcePreEvent | select(.planning != true) | .metadata | "\(.op) \(.urn)"
elif .summaryEvent then
  "Update summary: \(.summaryEvent.resourceChanges)"
else
  empty
end
